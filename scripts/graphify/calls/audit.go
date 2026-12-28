package main

import (
	"errors"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// Start from the declared method set, including uncalled methods. Inspect
// static callees via identifier uses independently of the publishing pass.
// Include non-field calls so a legitimate parameter call cannot hide a
// spurious link between the same packages.
func (s *source) audit() (inventory, error) {
	var out inventory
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
		out.Methods = append(out.Methods, s.decl(fn))
	}
	info := s.ui.TypesInfo
	for _, file := range s.ui.Syntax {
		for n := range ast.Preorder(file) {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				continue
			}
			target := typeutil.StaticCallee(info, call)
			if !targets[target] {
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
			out.Calls = append(out.Calls, edge{s.decl(caller), s.decl(target), line, field})
		}
	}
	return out, nil
}
