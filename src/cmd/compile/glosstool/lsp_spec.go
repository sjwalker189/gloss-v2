// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Methods of instantiations in the language server. The checker compiles
// a method declared for one instantiation, fn (s Server[Pending]) connect(),
// as a package function Gloss__Server__connect__N whose first parameter is
// the receiver (types2/gloss_typestate.go). These helpers find them again so
// that completion, hover and definition treat them as methods.

package main

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

// A specMethod is a method of an instantiation.
type specMethod struct {
	name string
	fn   *types2.Func // Gloss__T__name__N
}

// sig returns the method's signature as written: without the receiver.
func (m specMethod) sig() *types2.Signature {
	sig := m.fn.Type().(*types2.Signature)
	params := sig.Params()
	vars := make([]*types2.Var, 0, params.Len())
	for i := 1; i < params.Len(); i++ {
		vars = append(vars, params.At(i))
	}
	return types2.NewSignatureType(nil, nil, nil, types2.NewTuple(vars...), sig.Results(), sig.Variadic())
}

// recv returns the method's receiver.
func (m specMethod) recv() *types2.Var {
	return m.fn.Type().(*types2.Signature).Params().At(0)
}

// String returns the method as declared: fn (s Server[Pending]) connect() Server[Connected].
func (m specMethod) String(qual types2.Qualifier) string {
	r := m.recv()
	name := r.Name()
	if name == "" || name == "_" {
		name = "_"
	}
	sig := types2.TypeString(m.sig(), qual)
	return "fn (" + name + " " + types2.TypeString(r.Type(), qual) + ") " + m.name + strings.TrimPrefix(sig, "func")
}

// specMethods returns the methods of instantiations that a value of type
// t can call, as seen from package from: those whose receiver is t, a Ref
// to t, or (for a Ref t) what t refers to.
func specMethods(t types2.Type, from *types2.Package) []specMethod {
	base := t
	isPtr := false
	if p, ok := types2.Unalias(t).Underlying().(*types2.Pointer); ok {
		base = p.Elem()
		isPtr = true
	}
	named, _ := types2.Unalias(base).(*types2.Named)
	if named == nil || named.TypeArgs().Len() == 0 {
		return nil
	}
	origin := named.Origin()
	pkg := origin.Obj().Pkg()
	if pkg == nil {
		return nil
	}
	prefix := "Gloss__" + origin.Obj().Name() + "__"
	var out []specMethod
	seen := make(map[string]bool)
	for _, name := range pkg.Scope().Names() {
		rest, ok := strings.CutPrefix(name, prefix)
		if !ok {
			continue
		}
		i := strings.LastIndex(rest, "__")
		if i < 0 {
			continue
		}
		method := rest[:i]
		if pkg != from && !exportedName(method) {
			continue // as the checker: other packages see exported methods only
		}
		fn, _ := pkg.Scope().Lookup(name).(*types2.Func)
		if fn == nil {
			continue
		}
		sig, _ := fn.Type().(*types2.Signature)
		if sig == nil || sig.Params().Len() == 0 {
			continue
		}
		recv := sig.Params().At(0).Type()
		if !types2.Identical(recv, t) && !(!isPtr && types2.Identical(recv, types2.NewPointer(base))) && !(isPtr && types2.Identical(recv, base)) {
			continue
		}
		if !seen[method] {
			seen[method] = true
			out = append(out, specMethod{name: method, fn: fn})
		}
	}
	return out
}

func exportedName(name string) bool {
	r, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(r)
}

// specMethodAt returns the method of an instantiation that the name n
// selects in x.n, if it is one.
func (ps *pkgState) specMethodAt(path string, n *syntax.Name) (specMethod, bool) {
	f := ps.asts[path]
	if f == nil || ps.info == nil {
		return specMethod{}, false
	}
	var sel *syntax.SelectorExpr
	syntax.Inspect(f, func(node syntax.Node) bool {
		if sel != nil {
			return false
		}
		if s, ok := node.(*syntax.SelectorExpr); ok && s.Sel == n {
			sel = s
		}
		return true
	})
	if sel == nil {
		return specMethod{}, false
	}
	tv, ok := ps.info.Types[sel.X]
	if !ok || tv.Type == nil {
		return specMethod{}, false
	}
	for _, m := range specMethods(tv.Type, ps.pkg) {
		if m.name == n.Value {
			return m, true
		}
	}
	return specMethod{}, false
}
