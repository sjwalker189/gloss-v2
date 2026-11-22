// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package reflectdata

import (
	"strings"

	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

// Gloss's clone x and cmp(a, b) call the prelude's generic functions
// Gloss_clone[T] and Gloss_cmp[T], which use reflection. For each call
// whose T is known (not a shape, as in generic code), GlossDeepCalls
// substitutes a function generated for T, as the compiler does for ==:
//
//	clone of []T        make, then clone each element (or copy)
//	clone of map[K]V    make, then clone each key and value
//	clone of *T (Ref)   new, then clone the pointee
//	clone of a struct   copy, then clone the fields that need it
//	clone of an array   copy, then clone each element
//	cmp of the same     lengths, then elements, keys, pointees, fields
//
// Values without slices, maps, pointers or interfaces are copied and
// compared directly. Interface values use the prelude's reflective
// Gloss_cloneAny and Gloss_cmpAny.

const glossCorePath = "gloss/core"

// GlossDeepCalls replaces the calls of Gloss_clone and Gloss_cmp in the
// functions of pkg, and then drops the instantiations of the generic
// versions that are no longer called: compiling them, with the type
// information reflection needs, would cost more than the generated code.
func GlossDeepCalls(pkg *ir.Package) {
	if _, ok := types.PkgMap()[glossCorePath]; !ok {
		return // no Gloss code
	}
	replaced := map[*ir.Func]bool{}
	for _, fn := range pkg.Funcs {
		ir.WithFunc(fn, func() {
			var edit func(n ir.Node) ir.Node
			edit = func(n ir.Node) ir.Node {
				ir.EditChildren(n, edit)
				if call, ok := n.(*ir.CallExpr); ok && call.Op() == ir.OCALLFUNC {
					if r := glossDeepCall(call); r != nil {
						replaced[call.Fun.(*ir.Name).Func] = true
						return r
					}
				}
				return n
			}
			ir.EditChildren(fn, edit)
		})
	}
	if len(replaced) == 0 {
		return
	}
	// Drop the instantiations of Gloss_clone and Gloss_cmp (shaped, and
	// the wrappers for concrete types) that nothing else still uses.
	isDeep := func(fn *ir.Func) bool {
		s := fn.Sym()
		return s != nil && s.Pkg != nil && s.Pkg.Path == glossCorePath &&
			(strings.HasPrefix(s.Name, "Gloss_clone[") || strings.HasPrefix(s.Name, "Gloss_cmp["))
	}
	used := map[*ir.Func]bool{}
	var mark func(fn *ir.Func)
	mark = func(fn *ir.Func) {
		ir.Visit(fn, func(n ir.Node) {
			if n, ok := n.(*ir.Name); ok && n.Class == ir.PFUNC && n.Func != nil && isDeep(n.Func) && !used[n.Func] {
				used[n.Func] = true
				mark(n.Func)
			}
		})
	}
	for _, fn := range pkg.Funcs {
		if !isDeep(fn) {
			mark(fn)
		}
	}
	funcs := pkg.Funcs[:0]
	for _, fn := range pkg.Funcs {
		if !isDeep(fn) || used[fn] {
			funcs = append(funcs, fn)
		}
	}
	pkg.Funcs = funcs
}

// glossDeepCall returns the replacement of call if it calls Gloss_clone
// or Gloss_cmp for a known type, and nil otherwise.
func glossDeepCall(call *ir.CallExpr) ir.Node {
	name, ok := call.Fun.(*ir.Name)
	if !ok || name.Class != ir.PFUNC || name.Sym().Pkg == nil || name.Sym().Pkg.Path != glossCorePath {
		return nil
	}
	s := name.Sym().Name
	var clone bool
	switch {
	case strings.HasPrefix(s, "Gloss_clone["):
		clone = true
	case strings.HasPrefix(s, "Gloss_cmp["):
	default:
		return nil
	}
	args := call.Args[1:] // drop the dictionary
	if len(args) == 0 {
		return nil
	}
	t := args[0].Type()
	if t == nil || t.HasShape() {
		return nil
	}
	pos := call.Pos()
	if clone {
		if !needsDeepClone(t) {
			return ir.NewConvExpr(pos, ir.OCONVNOP, call.Type(), args[0])
		}
		r := typecheck.Call(pos, cloneFunc(t).Nname, []ir.Node{args[0]}, false)
		if !types.Identical(r.Type(), call.Type()) {
			r = ir.NewConvExpr(pos, ir.OCONVNOP, call.Type(), r)
		}
		return r
	}
	return typecheck.Call(pos, deepEqFunc(t).Nname, []ir.Node{args[0], args[1]}, false)
}

// needsDeepClone reports whether copying a value of type t shares
// mutable state that clone must copy.
func needsDeepClone(t *types.Type) bool {
	switch t.Kind() {
	case types.TPTR, types.TSLICE, types.TMAP, types.TINTER:
		return true
	case types.TARRAY:
		return t.NumElem() > 0 && needsDeepClone(t.Elem())
	case types.TSTRUCT:
		for _, f := range t.Fields() {
			if !f.Sym.IsBlank() && needsDeepClone(f.Type) {
				return true
			}
		}
	}
	return false
}

// needsDeepEq reports whether == is not the deep comparison of values of
// type t.
func needsDeepEq(t *types.Type) bool {
	switch t.Kind() {
	case types.TPTR, types.TSLICE, types.TMAP, types.TINTER, types.TFUNC:
		return true
	case types.TARRAY:
		return t.NumElem() > 0 && needsDeepEq(t.Elem())
	case types.TSTRUCT:
		for _, f := range t.Fields() {
			if !f.Sym.IsBlank() && needsDeepEq(f.Type) {
				return true
			}
		}
	}
	return !types.IsComparable(t)
}

// glossCoreFunc returns the prelude function name with signature sig.
func glossCoreFunc(name string, sig *types.Type) *ir.Name {
	sym := types.NewPkg(glossCorePath, "core").Lookup(name)
	if n, ok := sym.Def.(*ir.Name); ok {
		return n
	}
	fn := ir.NewFunc(src.NoXPos, src.NoXPos, sym, sig)
	sym.Def = fn.Nname
	return fn.Nname
}

// cloneFunc returns the generated function func(x T) T that returns a
// deep copy of x.
func cloneFunc(t *types.Type) *ir.Func {
	sym := types.TypeSymLookup(".glossclone." + types.TypeSymName(t))
	if sym.Def != nil {
		return sym.Def.(*ir.Name).Func
	}
	pos := base.AutogeneratedPos
	base.Pos = pos
	fn := ir.NewFunc(pos, pos, sym, types.NewSignature(nil,
		[]*types.Field{types.NewField(pos, typecheck.Lookup("x"), t)},
		[]*types.Field{types.NewField(pos, nil, t)}))
	sym.Def = fn.Nname
	fn.SetDupok(true)
	fn.Pragma |= ir.Noinline // generated after the unified frontend, like the hash functions
	typecheck.DeclFunc(fn)
	x := fn.Dcl[0]
	ret := func(n ir.Node) ir.Node { return ir.NewReturnStmt(pos, []ir.Node{n}) }
	isNil := func(n ir.Node) ir.Node { return ir.NewBinaryExpr(pos, ir.OEQ, n, typecheck.NodNil()) }
	// clone returns the deep copy of v, of type et.
	clone := func(v ir.Node, et *types.Type) ir.Node {
		if !needsDeepClone(et) {
			return v
		}
		return typecheck.Call(pos, cloneFunc(et).Nname, []ir.Node{v}, false)
	}
	var body []ir.Node
	switch t.Kind() {
	case types.TPTR:
		// if x == nil { return nil }; p := new(E); *p = clone(*x); return p
		p := typecheck.TempAt(pos, fn, t)
		body = append(body,
			ir.NewIfStmt(pos, isNil(x), []ir.Node{ret(typecheck.NodNil())}, nil),
			ir.NewAssignStmt(pos, p, ir.NewUnaryExpr(pos, ir.ONEW, ir.TypeNode(t.Elem()))),
			ir.NewAssignStmt(pos, ir.NewStarExpr(pos, p), clone(ir.NewStarExpr(pos, x), t.Elem())),
			ret(p))
	case types.TSLICE:
		// if x == nil { return nil }; out := make(T, len(x));
		// for i := range x { out[i] = clone(x[i]) } (or copy(out, x)); return out
		out := typecheck.TempAt(pos, fn, t)
		mk := ir.NewCallExpr(pos, ir.OMAKE, nil, []ir.Node{ir.TypeNode(t), ir.NewUnaryExpr(pos, ir.OLEN, x)})
		body = append(body,
			ir.NewIfStmt(pos, isNil(x), []ir.Node{ret(typecheck.NodNil())}, nil),
			ir.NewAssignStmt(pos, out, mk))
		if needsDeepClone(t.Elem()) {
			i := typecheck.TempAt(pos, fn, types.Types[types.TINT])
			set := ir.NewAssignStmt(pos, ir.NewIndexExpr(pos, out, i), clone(ir.NewIndexExpr(pos, x, i), t.Elem()))
			body = append(body, ir.NewRangeStmt(pos, i, nil, x, []ir.Node{set}, false))
		} else {
			body = append(body, ir.NewBinaryExpr(pos, ir.OCOPY, out, x))
		}
		body = append(body, ret(out))
	case types.TMAP:
		// if x == nil { return nil }; out := make(T, len(x));
		// for k, v := range x { out[clone(k)] = clone(v) }; return out
		out := typecheck.TempAt(pos, fn, t)
		k := typecheck.TempAt(pos, fn, t.Key())
		v := typecheck.TempAt(pos, fn, t.Elem())
		mk := ir.NewCallExpr(pos, ir.OMAKE, nil, []ir.Node{ir.TypeNode(t), ir.NewUnaryExpr(pos, ir.OLEN, x)})
		set := ir.NewAssignStmt(pos, ir.NewIndexExpr(pos, out, clone(k, t.Key())), clone(v, t.Elem()))
		body = append(body,
			ir.NewIfStmt(pos, isNil(x), []ir.Node{ret(typecheck.NodNil())}, nil),
			ir.NewAssignStmt(pos, out, mk),
			ir.NewRangeStmt(pos, k, v, x, []ir.Node{set}, false),
			ret(out))
	case types.TARRAY:
		// out := x; for i := range x { out[i] = clone(x[i]) }; return out
		out := typecheck.TempAt(pos, fn, t)
		i := typecheck.TempAt(pos, fn, types.Types[types.TINT])
		set := ir.NewAssignStmt(pos, ir.NewIndexExpr(pos, out, i), clone(ir.NewIndexExpr(pos, x, i), t.Elem()))
		body = append(body,
			ir.NewAssignStmt(pos, out, x),
			ir.NewRangeStmt(pos, i, nil, x, []ir.Node{set}, false),
			ret(out))
	case types.TSTRUCT:
		// out := x; out.f = clone(x.f) for each field f that needs it; return out
		out := typecheck.TempAt(pos, fn, t)
		body = append(body, ir.NewAssignStmt(pos, out, x))
		for _, f := range t.Fields() {
			if f.Sym.IsBlank() || !needsDeepClone(f.Type) {
				continue
			}
			dst := ir.NewSelectorExpr(pos, ir.OXDOT, out, f.Sym)
			src := ir.NewSelectorExpr(pos, ir.OXDOT, x, f.Sym)
			body = append(body, ir.NewAssignStmt(pos, dst, clone(src, f.Type)))
		}
		body = append(body, ret(out))
	case types.TINTER:
		// if x == nil { return nil }; return Gloss_cloneAny(x).(T)
		anyT := types.Types[types.TINTER]
		sig := types.NewSignature(nil,
			[]*types.Field{types.NewField(pos, nil, anyT)},
			[]*types.Field{types.NewField(pos, nil, anyT)})
		c := typecheck.Call(pos, glossCoreFunc("Gloss_cloneAny", sig), []ir.Node{typecheck.Conv(x, anyT)}, false)
		var r ir.Node = c
		if !t.IsEmptyInterface() {
			r = ir.NewTypeAssertExpr(pos, c, t)
		}
		body = append(body,
			ir.NewIfStmt(pos, isNil(x), []ir.Node{ret(typecheck.NodNil())}, nil),
			ret(r))
	default:
		body = append(body, ret(x))
	}
	fn.Body = body
	typecheck.FinishFuncBody()
	ir.WithFunc(fn, func() {
		typecheck.Stmts(fn.Body)
	})
	return fn
}

// deepEqFunc returns the generated function func(a, b T) bool that
// reports whether a and b are deeply equal.
func deepEqFunc(t *types.Type) *ir.Func {
	sym := types.TypeSymLookup(".glosscmp." + types.TypeSymName(t))
	if sym.Def != nil {
		return sym.Def.(*ir.Name).Func
	}
	pos := base.AutogeneratedPos
	base.Pos = pos
	fn := ir.NewFunc(pos, pos, sym, types.NewSignature(nil,
		[]*types.Field{
			types.NewField(pos, typecheck.Lookup("a"), t),
			types.NewField(pos, typecheck.Lookup("b"), t),
		},
		[]*types.Field{types.NewField(pos, nil, types.Types[types.TBOOL])}))
	sym.Def = fn.Nname
	fn.SetDupok(true)
	fn.Pragma |= ir.Noinline // generated after the unified frontend, like the hash functions
	typecheck.DeclFunc(fn)
	a, b := fn.Dcl[0], fn.Dcl[1]
	ret := func(n ir.Node) ir.Node { return ir.NewReturnStmt(pos, []ir.Node{n}) }
	retBool := func(v bool) ir.Node { return ret(ir.NewBool(pos, v)) }
	isNil := func(n ir.Node) ir.Node { return ir.NewBinaryExpr(pos, ir.OEQ, n, typecheck.NodNil()) }
	// eq returns the deep comparison of x and y, of type et.
	eq := func(x, y ir.Node, et *types.Type) ir.Node {
		if !needsDeepEq(et) {
			return ir.NewBinaryExpr(pos, ir.OEQ, x, y)
		}
		return typecheck.Call(pos, deepEqFunc(et).Nname, []ir.Node{x, y}, false)
	}
	// ifNot returns: if !cond { return false }.
	ifNot := func(cond ir.Node) ir.Node {
		return ir.NewIfStmt(pos, ir.NewUnaryExpr(pos, ir.ONOT, cond), []ir.Node{retBool(false)}, nil)
	}
	lenEq := func() ir.Node {
		return ir.NewBinaryExpr(pos, ir.OEQ, ir.NewUnaryExpr(pos, ir.OLEN, a), ir.NewUnaryExpr(pos, ir.OLEN, b))
	}
	var body []ir.Node
	switch t.Kind() {
	case types.TPTR:
		// if a == b { return true }; if a == nil || b == nil { return false }
		// return eq(*a, *b)
		body = append(body,
			ir.NewIfStmt(pos, ir.NewBinaryExpr(pos, ir.OEQ, a, b), []ir.Node{retBool(true)}, nil),
			ir.NewIfStmt(pos, ir.NewLogicalExpr(pos, ir.OOROR, isNil(a), isNil(b)), []ir.Node{retBool(false)}, nil),
			ret(eq(ir.NewStarExpr(pos, a), ir.NewStarExpr(pos, b), t.Elem())))
	case types.TSLICE, types.TARRAY:
		// if len(a) != len(b) { return false }
		// for i := range a { if !eq(a[i], b[i]) { return false } }; return true
		i := typecheck.TempAt(pos, fn, types.Types[types.TINT])
		test := ifNot(eq(ir.NewIndexExpr(pos, a, i), ir.NewIndexExpr(pos, b, i), t.Elem()))
		if t.IsSlice() {
			body = append(body, ifNot(lenEq()))
		}
		body = append(body,
			ir.NewRangeStmt(pos, i, nil, a, []ir.Node{test}, false),
			retBool(true))
	case types.TMAP:
		// if len(a) != len(b) { return false }
		// for k, va := range a { vb, ok := b[k]; if !ok || !eq(va, vb) { return false } }
		// return true
		k := typecheck.TempAt(pos, fn, t.Key())
		va := typecheck.TempAt(pos, fn, t.Elem())
		vb := typecheck.TempAt(pos, fn, t.Elem())
		ok := typecheck.TempAt(pos, fn, types.Types[types.TBOOL])
		get := ir.NewAssignListStmt(pos, ir.OAS2, []ir.Node{vb, ok}, []ir.Node{ir.NewIndexExpr(pos, b, k)})
		test := ifNot(ir.NewLogicalExpr(pos, ir.OANDAND, ok, eq(va, vb, t.Elem())))
		body = append(body,
			ifNot(lenEq()),
			ir.NewRangeStmt(pos, k, va, a, []ir.Node{get, test}, false),
			retBool(true))
	case types.TSTRUCT:
		for _, f := range t.Fields() {
			if f.Sym.IsBlank() {
				continue
			}
			x := ir.NewSelectorExpr(pos, ir.OXDOT, a, f.Sym)
			y := ir.NewSelectorExpr(pos, ir.OXDOT, b, f.Sym)
			body = append(body, ifNot(eq(x, y, f.Type)))
		}
		body = append(body, retBool(true))
	case types.TFUNC:
		// return a == nil && b == nil
		body = append(body, ret(ir.NewLogicalExpr(pos, ir.OANDAND, isNil(a), isNil(b))))
	case types.TINTER:
		// return Gloss_cmpAny(a, b)
		anyT := types.Types[types.TINTER]
		sig := types.NewSignature(nil,
			[]*types.Field{types.NewField(pos, nil, anyT), types.NewField(pos, nil, anyT)},
			[]*types.Field{types.NewField(pos, nil, types.Types[types.TBOOL])})
		body = append(body, ret(typecheck.Call(pos, glossCoreFunc("Gloss_cmpAny", sig),
			[]ir.Node{typecheck.Conv(a, anyT), typecheck.Conv(b, anyT)}, false)))
	default:
		body = append(body, ret(ir.NewBinaryExpr(pos, ir.OEQ, a, b)))
	}
	fn.Body = body
	typecheck.FinishFuncBody()
	ir.WithFunc(fn, func() {
		typecheck.Stmts(fn.Body)
	})
	return fn
}
