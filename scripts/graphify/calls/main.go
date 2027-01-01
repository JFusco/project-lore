// Command calls resolves field selectors for publication or independently
// inventories review and learning calls in a committed snapshot.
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
	"slices"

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
	root                         string
	ui, journal                  *packages.Package
	connection, delivery, repair *packages.Package
}

func load(root string) (*source, error) {
	// Only the embed pattern needs to match for type checking. Keep compiled
	// web assets out of both the source snapshot and the extractor.
	cfg := &packages.Config{
		Dir: root, Mode: packages.LoadSyntax, BuildFlags: []string{"-mod=readonly"},
		Overlay: map[string][]byte{filepath.Join(root, "internal/webui/dist/index.html"): {}},
	}
	pkgs, err := packages.Load(cfg, "./internal/webui", "./internal/journal",
		"./internal/connection", "./internal/delivery", "./internal/repair")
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
		case "connection":
			s.connection = p
		case "delivery":
			s.delivery = p
		case "repair":
			s.repair = p
		}
	}
	if s.ui == nil || s.journal == nil || s.connection == nil || s.delivery == nil || s.repair == nil {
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
	var result any
	switch os.Args[1] {
	case "fields":
		fields := s.fields(s.ui, s.journal.Types)
		fields = append(fields, s.fields(s.connection, s.delivery.Types, s.repair.Types, s.journal.Types)...)
		result = inventory{Calls: fields}
	case "audit":
		result, err = s.audit()
	default:
		os.Exit(2)
	}
	if err != nil || json.NewEncoder(os.Stdout).Encode(result) != nil {
		os.Exit(1)
	}
}

// Only the publishing pass follows selections. Include calls through
// concrete local variables as well as fields for the learning operator.
// It uses both when reserving, reviewing and verifying a repair.
func (s *source) fields(pkg *packages.Package, targets ...*types.Package) []edge {
	var out []edge
	info := pkg.TypesInfo
	for _, file := range pkg.Syntax {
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
				isField := field != nil && field.Kind() == types.FieldVal
				if !isField && pkg != s.connection {
					continue
				}
				target := method.Obj().(*types.Func).Origin()
				if !slices.Contains(targets, target.Pkg()) || types.IsInterface(target.Signature().Recv().Type()) {
					continue
				}
				_, line := s.position(call.Pos())
				out = append(out, edge{s.decl(caller), s.decl(target), line, isField})
			}
		}
	}
	return out
}
