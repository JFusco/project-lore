// Command calls resolves field selectors for publication or independently
// inventories static calls to the journal Checkout in a committed snapshot.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"

	"golang.org/x/tools/go/packages"
)

type declaration struct {
	File  string
	Line  int
	Label string
}
type edge struct {
	From, To declaration
	Line     int
	Field    bool
}
type inventory struct {
	Methods []declaration
	Calls   []edge
}

type source struct {
	root        string
	ui, journal *packages.Package
}

func load(root string) (*source, error) {
	// Only the embed pattern needs to match for type checking. Keep compiled
	// web assets out of both the source snapshot and the extractor.
	cfg := &packages.Config{
		Dir: root, Mode: packages.LoadSyntax, BuildFlags: []string{"-mod=readonly"},
		Overlay: map[string][]byte{filepath.Join(root, "internal/webui/dist/index.html"): {}},
	}
	pkgs, err := packages.Load(cfg, "./internal/webui", "./internal/journal")
	if err != nil {
		return nil, err
	}
	s := &source{root: root}
	for _, p := range pkgs {
		if len(p.Errors) > 0 || p.IllTyped || len(p.Syntax) == 0 {
			return nil, errors.New("package unavailable")
		}
		switch p.Name {
		case "journal":
			s.journal = p
		case "webui":
			s.ui = p
		}
	}
	if s.ui == nil || s.journal == nil {
		return nil, errors.New("missing package")
	}
	return s, nil
}

func (s *source) position(pos token.Pos) (string, int) {
	p := s.ui.Fset.PositionFor(pos, false)
	file, err := filepath.Rel(s.root, p.Filename)
	if err != nil || !filepath.IsLocal(file) {
		return "", 0
	}
	return filepath.ToSlash(file), p.Line
}

func (s *source) decl(fn *types.Func) declaration {
	file, line := s.position(fn.Pos())
	label := fn.Name() + "()"
	if fn.Signature().Recv() != nil {
		label = "." + label
	}
	return declaration{file, line, label}
}

func main() {
	if len(os.Args) != 3 {
		os.Exit(2)
	}
	s, err := load(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Go package load failed.")
		os.Exit(1)
	}
	var result inventory
	switch os.Args[1] {
	case "fields":
		result = s.fields()
	case "audit":
		result, err = s.audit()
	default:
		os.Exit(2)
	}
	if err != nil || json.NewEncoder(os.Stdout).Encode(result) != nil {
		os.Exit(1)
	}
}

// Only the publishing pass follows selections. A promoted field may have
// several indices. A dynamic receiver has no concrete method to publish.
func (s *source) fields() inventory {
	var out inventory
	info := s.ui.TypesInfo
	for _, file := range s.ui.Syntax {
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			caller := info.Defs[fn.Name].(*types.Func)
			for n := range ast.Preorder(fn.Body) {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					continue
				}
				sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok {
					continue
				}
				method := info.Selections[sel]
				if method == nil || method.Kind() != types.MethodVal || types.IsInterface(method.Recv()) {
					continue
				}
				recv, _ := ast.Unparen(sel.X).(*ast.SelectorExpr)
				field := info.Selections[recv]
				if field == nil || field.Kind() != types.FieldVal {
					continue
				}
				target := method.Obj().(*types.Func).Origin()
				if target.Pkg() != s.journal.Types || types.IsInterface(target.Signature().Recv().Type()) {
					continue
				}
				_, line := s.position(call.Pos())
				out.Calls = append(out.Calls, edge{s.decl(caller), s.decl(target), line, true})
			}
		}
	}
	return out
}
