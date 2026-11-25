// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package reflectdata

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"

	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

// Gloss's clone x and matches(a, b) call the prelude's generic functions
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
	if e, _ := glossEnumOf(t); e != nil {
		for _, v := range e.variants {
			for _, f := range v.fields {
				if needsDeepClone(f.typ) {
					return true
				}
			}
		}
		return false
	}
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
	if e, split := glossEnumOf(t); e != nil {
		if split {
			return true
		}
		for _, v := range e.variants {
			for _, f := range v.fields {
				if needsDeepEq(f.typ) {
					return true
				}
			}
		}
		return !types.IsComparable(t)
	}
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
		if e, _ := glossEnumOf(t); e != nil {
			// out := x; then, for the variant x holds, clone the payload
			// fields that need it, read from and written back to their
			// slots.
			out := typecheck.TempAt(pos, fn, t)
			body = append(body, ir.NewAssignStmt(pos, out, x))
			for i, v := range e.variants {
				var list []ir.Node
				for _, f := range v.fields {
					if !needsDeepClone(f.typ) || len(f.slots) != 1 {
						continue // strings are immutable
					}
					c := clone(f.decode(pos, x), f.typ)
					slot := ir.NewSelectorExpr(pos, ir.OXDOT, out, f.slots[0].Sym)
					if !types.Identical(f.slots[0].Type, f.typ) {
						c = typecheck.Conv(typecheck.Expr(c), f.slots[0].Type)
					}
					list = append(list, ir.NewAssignStmt(pos, slot, c))
				}
				if len(list) > 0 {
					body = append(body, ir.NewIfStmt(pos, e.isVariant(pos, x, i), list, nil))
				}
			}
			body = append(body, ret(out))
			break
		}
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
		if e, _ := glossEnumOf(t); e != nil {
			// The tags, then the payload fields of the variant.
			body = append(body, ifNot(e.sameVariant(pos, a, b)))
			for i, v := range e.variants {
				var list []ir.Node
				for _, f := range v.fields {
					list = append(list, ifNot(eq(f.decode(pos, a), f.decode(pos, b), f.typ)))
				}
				if len(list) > 0 {
					body = append(body, ir.NewIfStmt(pos, e.isVariant(pos, a, i), list, nil))
				}
			}
			body = append(body, retBool(true))
			break
		}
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

// ----------------------------------------------------------------------------
// Equality and hashing of enums with split strings

// A Gloss enum (see types2's gloss_enum.go) can store a string payload
// split into a data pointer slot and a length slot shared with other
// variants' payloads. Comparing such an enum as the struct it is made of
// would compare string pointers, so its equality and hash functions are
// generated: they compare (or hash) the tags, then the fields of the
// variant, read from their slots with their own types. Equality
// signatures (see eqSignature) refer to such an enum as sigGlossEnum
// followed by a fixed-length key; eqFunc and hashFunc call the enum's
// functions for it.

const (
	sigGlossEnum    = 'X' // followed by glossEnumKeyLen bytes identifying the enum type
	glossEnumKeyLen = 16
)

// glossEnumSigs maps the keys of enum types in signatures to the types.
var glossEnumSigs = map[string]*types.Type{}

// glossEnumKey returns the signature key of the enum type t.
func glossEnumKey(t *types.Type) string {
	h := fnv.New64a()
	h.Write([]byte(types.TypeSymName(t)))
	key := fmt.Sprintf("%016x", h.Sum64())
	glossEnumSigs[key] = t
	return key
}

// glossEnum describes the layout of a Gloss enum struct type.
type glossEnum struct {
	tag      *types.Field // the tag field
	niche    bool         // stored as a pointer: the tag field has size 0
	variants []glossVariant
}

type glossVariant struct {
	fields []glossPayloadField
}

type glossPayloadField struct {
	typ   *types.Type
	slots []*types.Field // one, or two (data, length) for a split string
}

// glossEnumOf returns the layout of t if it is a Gloss enum struct, and
// whether any of its strings are split.
func glossEnumOf(t *types.Type) (*glossEnum, bool) {
	if !t.IsStruct() || t.NumFields() < 2 {
		return nil, false
	}
	fs := t.Fields()
	if fs[0].Note != `gloss:"variants"` || fs[len(fs)-1].Note != `gloss:"enum"` || !fs[0].Type.IsArray() {
		return nil, false
	}
	e := &glossEnum{tag: fs[len(fs)-1], niche: types.IsGlossNicheEnum(t)}
	split := false
	for _, v := range fs[0].Type.Elem().Fields() {
		atoms := strings.TrimSuffix(strings.TrimPrefix(v.Note, `gloss:"variant`), `"`)
		var gv glossVariant
		var payload []*types.Field
		if v.Type.IsStruct() {
			payload = v.Type.Fields()
		}
		i := 0
		for _, f := range strings.Split(atoms, ",") {
			if f == "" {
				continue
			}
			pf := glossPayloadField{typ: payload[i].Type}
			for _, a := range strings.Split(f, "+") {
				n, _ := strconv.Atoi(a)
				pf.slots = append(pf.slots, fs[n])
			}
			if len(pf.slots) == 2 {
				split = true
			}
			gv.fields = append(gv.fields, pf)
			i++
		}
		e.variants = append(e.variants, gv)
	}
	return e, split
}

// isVariant returns the condition that the enum value x is of variant i.
func (e *glossEnum) isVariant(pos src.XPos, x ir.Node, i int) ir.Node {
	if e.niche {
		// The variant with the pointer, or (0) the one without.
		op := ir.ONE
		if i == 0 {
			op = ir.OEQ
		}
		return ir.NewBinaryExpr(pos, op, ir.NewSelectorExpr(pos, ir.OXDOT, x, e.variants[1].fields[0].slots[0].Sym), typecheck.NodNil())
	}
	return ir.NewBinaryExpr(pos, ir.OEQ, ir.NewSelectorExpr(pos, ir.OXDOT, x, e.tag.Sym), ir.NewInt(pos, int64(i)))
}

// sameVariant returns the condition that the enum values a and b are of
// the same variant.
func (e *glossEnum) sameVariant(pos src.XPos, a, b ir.Node) ir.Node {
	if e.niche {
		return ir.NewBinaryExpr(pos, ir.OEQ, e.isVariant(pos, a, 1), e.isVariant(pos, b, 1))
	}
	return ir.NewBinaryExpr(pos, ir.OEQ, ir.NewSelectorExpr(pos, ir.OXDOT, a, e.tag.Sym), ir.NewSelectorExpr(pos, ir.OXDOT, b, e.tag.Sym))
}

// isGlossSplitEnum reports whether t is a Gloss enum with split strings.
func isGlossSplitEnum(t *types.Type) bool {
	_, split := glossEnumOf(t)
	return split
}

// IsGlossSplitEnum reports whether t is a Gloss enum with split strings,
// which == can't compare field by field.
func IsGlossSplitEnum(t *types.Type) bool { return isGlossSplitEnum(t) }

// decode returns the value of the payload field f of the enum value x.
func (f glossPayloadField) decode(pos src.XPos, x ir.Node) ir.Node {
	slot := func(s *types.Field) ir.Node { return ir.NewSelectorExpr(pos, ir.OXDOT, x, s.Sym) }
	if len(f.slots) == 2 {
		data := typecheck.Expr(slot(f.slots[0]))
		n := typecheck.Conv(typecheck.Expr(slot(f.slots[1])), types.Types[types.TINT])
		s := typecheck.Expr(ir.NewStringHeaderExpr(pos, data, n))
		if !types.Identical(s.Type(), f.typ) {
			s = typecheck.Conv(s, f.typ)
		}
		return s
	}
	v := typecheck.Expr(slot(f.slots[0]))
	if !types.Identical(v.Type(), f.typ) {
		v = typecheck.Conv(v, f.typ)
	}
	return v
}

// glossEnumEqFunc returns the generated func(p, q unsafe.Pointer) bool
// reporting whether the enums of type t at p and q are equal.
func glossEnumEqFunc(t *types.Type) *ir.Func {
	sym := types.TypeSymLookup(".glosseq." + types.TypeSymName(t))
	if sym.Def != nil {
		return sym.Def.(*ir.Name).Func
	}
	e, _ := glossEnumOf(t)
	pos := base.AutogeneratedPos
	base.Pos = pos
	fn := ir.NewFunc(pos, pos, sym, types.NewSignature(nil,
		[]*types.Field{
			types.NewField(pos, typecheck.Lookup("p"), types.Types[types.TUNSAFEPTR]),
			types.NewField(pos, typecheck.Lookup("q"), types.Types[types.TUNSAFEPTR]),
		},
		[]*types.Field{types.NewField(pos, nil, types.Types[types.TBOOL])}))
	sym.Def = fn.Nname
	fn.SetDupok(true)
	fn.Pragma |= ir.Noinline
	typecheck.DeclFunc(fn)
	a := ir.NewStarExpr(pos, typecheck.Conv(fn.Dcl[0], t.PtrTo()))
	b := ir.NewStarExpr(pos, typecheck.Conv(fn.Dcl[1], t.PtrTo()))
	ret := func(v bool) ir.Node { return ir.NewReturnStmt(pos, []ir.Node{ir.NewBool(pos, v)}) }
	tagA := ir.NewSelectorExpr(pos, ir.OXDOT, a, e.tag.Sym)
	tagB := ir.NewSelectorExpr(pos, ir.OXDOT, b, e.tag.Sym)
	body := []ir.Node{ir.NewIfStmt(pos, ir.NewBinaryExpr(pos, ir.ONE, tagA, tagB), []ir.Node{ret(false)}, nil)}
	for i, v := range e.variants {
		if len(v.fields) == 0 {
			continue
		}
		var tests []ir.Node
		for _, f := range v.fields {
			ne := ir.NewBinaryExpr(pos, ir.ONE, f.decode(pos, a), f.decode(pos, b))
			tests = append(tests, ir.NewIfStmt(pos, ne, []ir.Node{ret(false)}, nil))
		}
		isV := ir.NewBinaryExpr(pos, ir.OEQ, ir.NewSelectorExpr(pos, ir.OXDOT, a, e.tag.Sym), ir.NewInt(pos, int64(i)))
		body = append(body, ir.NewIfStmt(pos, isV, tests, nil))
	}
	body = append(body, ret(true))
	fn.Body = body
	typecheck.FinishFuncBody()
	ir.WithFunc(fn, func() { typecheck.Stmts(fn.Body) })
	return fn
}

// glossEnumHashFunc returns the generated func(p unsafe.Pointer, h
// uintptr) uintptr hashing the enum of type t at p.
func glossEnumHashFunc(t *types.Type) *ir.Func {
	sym := types.TypeSymLookup(".glosshash." + types.TypeSymName(t))
	if sym.Def != nil {
		return sym.Def.(*ir.Name).Func
	}
	e, _ := glossEnumOf(t)
	pos := base.AutogeneratedPos
	base.Pos = pos
	fn := ir.NewFunc(pos, pos, sym, types.NewSignature(nil,
		[]*types.Field{
			types.NewField(pos, typecheck.Lookup("p"), types.Types[types.TUNSAFEPTR]),
			types.NewField(pos, typecheck.Lookup("h"), types.Types[types.TUINTPTR]),
		},
		[]*types.Field{types.NewField(pos, nil, types.Types[types.TUINTPTR])}))
	sym.Def = fn.Nname
	fn.SetDupok(true)
	fn.Pragma |= ir.Noinline
	typecheck.DeclFunc(fn)
	np, nh := fn.Dcl[0], fn.Dcl[1]
	a := ir.NewStarExpr(pos, typecheck.Conv(np, t.PtrTo()))
	// hash hashes the value at the address p of type ft into h.
	hash := func(p ir.Node, ft *types.Type) ir.Node {
		var call ir.Node
		switch {
		case isGlossSplitEnum(ft):
			call = typecheck.Call(pos, glossEnumHashFunc(ft).Nname, []ir.Node{p, nh}, false)
		case types.AlgType(ft) == types.AMEM:
			call = typecheck.Call(pos, typecheck.LookupRuntime("memhash"), []ir.Node{p, nh, ir.NewInt(pos, ft.Size())}, false)
		default:
			call = typecheck.Call(pos, hashFunc(eqSignature(ft)).Nname, []ir.Node{p, nh}, false)
		}
		return ir.NewAssignStmt(pos, nh, call)
	}
	tag := ir.NewSelectorExpr(pos, ir.OXDOT, a, e.tag.Sym)
	body := []ir.Node{hash(typecheck.Conv(typecheck.NodAddr(tag), types.Types[types.TUNSAFEPTR]), e.tag.Type)}
	for i, v := range e.variants {
		if len(v.fields) == 0 {
			continue
		}
		var list []ir.Node
		for _, f := range v.fields {
			tmp := typecheck.TempAt(pos, fn, f.typ)
			list = append(list, ir.NewAssignStmt(pos, tmp, f.decode(pos, a)))
			list = append(list, hash(typecheck.Conv(typecheck.NodAddr(tmp), types.Types[types.TUNSAFEPTR]), f.typ))
		}
		isV := ir.NewBinaryExpr(pos, ir.OEQ, ir.NewSelectorExpr(pos, ir.OXDOT, a, e.tag.Sym), ir.NewInt(pos, int64(i)))
		body = append(body, ir.NewIfStmt(pos, isV, list, nil))
	}
	body = append(body, ir.NewReturnStmt(pos, []ir.Node{nh}))
	fn.Body = body
	typecheck.FinishFuncBody()
	ir.WithFunc(fn, func() { typecheck.Stmts(fn.Body) })
	return fn
}
