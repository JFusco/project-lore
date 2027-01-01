package main

import (
	"errors"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

type checks struct {
	Checkout inventory
	Learning inventory
}

// Start from the declared method set, including uncalled methods. Inspect
// static callees via identifier uses independently of the publishing pass.
// Include non-field calls so a legitimate parameter call cannot hide a
// spurious link between the same packages.
func (s *source) audit() (checks, error) {
	var out checks
	checkout, ok := s.journal.Types.Scope().Lookup("Checkout").(*types.TypeName)
	if !ok {
		return out, errors.New("missing Checkout")
	}
	named, ok := checkout.Type().(*types.Named)
	if !ok {
		return out, errors.New("invalid Checkout")
	}
	if _, ok := named.Underlying().(*types.Struct); !ok {
		return out, errors.New("expected concrete Checkout")
	}
	targets := map[*types.Func]bool{}
	for fn := range named.Methods() {
		targets[fn] = true
		out.Checkout.Methods = append(out.Checkout.Methods, s.decl(fn))
	}
	var err error
	out.Checkout.Calls, err = s.staticCalls(s.ui, func(t *types.Func) bool { return targets[t] })
	if err != nil {
		return out, err
	}
	// Include package functions as well as methods. The field resolver alone
	// cannot tell us if the extractor lost a direct call such as RunPrepared.
	out.Learning.Calls, err = s.staticCalls(s.connection, func(t *types.Func) bool {
		return t.Pkg() == s.delivery.Types || t.Pkg() == s.repair.Types || t.Pkg() == s.journal.Types
	})
	return out, err
}

func (s *source) staticCalls(pkg *packages.Package, include func(*types.Func) bool) ([]edge, error) {
	var out []edge
	info := pkg.TypesInfo
	for _, file := range pkg.Syntax {
		for n := range ast.Preorder(file) {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				continue
			}
			target := typeutil.StaticCallee(info, call)
			if target == nil || !include(target.Origin()) {
				continue
			}
			var caller *types.Func
			for _, d := range file.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && fn.Pos() <= call.Pos() && call.End() <= fn.End() {
					caller = info.Defs[fn.Name].(*types.Func)
					break
				}
			}
			if caller == nil {
				return out, errors.New("unresolved caller")
			}
			field := false
			if method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
				if recv, ok := ast.Unparen(method.X).(*ast.SelectorExpr); ok {
					v, _ := info.Uses[recv.Sel].(*types.Var)
					field = v != nil && v.IsField()
				}
			}
			_, line := s.position(call.Pos())
			out = append(out, edge{s.decl(caller), s.decl(target.Origin()), line, field})
		}
	}
	return out, nil
}
