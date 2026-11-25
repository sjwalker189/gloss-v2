// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements type checking of Gloss enums.
//
// An enum type
//
//	enum { Circle{r float64}; Rect(float64, float64); Empty }
//
// is represented as the struct type
//
//	struct {
//		_    [0]struct {                       `gloss:"variants"`
//			Circle struct{ r float64 }        `gloss:"variant,1"`
//			Rect   (float64, float64)         `gloss:"variant,1,2"`
//			Empty  struct{}                   `gloss:"variant"`
//		}
//		_0   float64
//		_1   float64
//		_tag uint8                            `gloss:"enum"`
//	}
//
// The zero-size first field describes the variants: their names, their
// payloads (a struct for a struct variant, a tuple for a tuple variant,
// struct{} for a unit variant), and in each variant's tag the indices of
// the struct fields (slots) that hold its payload's fields. The last
// field holds the index of the value's variant.
//
// The payloads share storage (see enumLayout): a value holds only one
// variant's payload, so each payload field is stored in slots that other
// variants use too. Pointer (and Ref) fields share unsafe.Pointer slots,
// 8-byte integer fields share uint64 slots, a string field may be split
// into a data pointer slot and a length slot, and other fields share
// slots of their own type. Because every slot keeps a Go type, the
// garbage collector's pointer maps stay static and floats compare as
// floats. Only the slots of the value's variant are set; the others are
// zero, so that enum values compare equal exactly when they have the
// same variant and equal payloads (an enum with a split string has
// compiler-generated equality and hash functions). The tag is last so
// that it fits in the slots' trailing padding.
//
// Values of enum types are constructed with T.V (unit variants),
// T.V(args) (tuple variants), and T.V{elems} (struct variants), where T
// may be omitted (.V) if the context expects an enum type. They are
// examined with switch statements and expressions (see gloss_pattern.go).
// The variant fields cannot be accessed directly.

package types2

import (
	"cmd/compile/internal/syntax"
	"strconv"
	"strings"

	. "internal/types/errors"
)

const (
	enumTag     = `gloss:"enum"`
	variantsTag = `gloss:"variants"`
	variantTag  = `gloss:"variant` // followed by ,slot... and "
	enumTagFld  = "_tag"
)

// AsEnumType returns the struct type representing the enum type t, or
// nil if t is not an enum type.
func AsEnumType(t Type) *Struct {
	if t == nil || declaring(t) {
		return nil
	}
	s, _ := t.Underlying().(*Struct)
	if s == nil || !isEnumStruct(s) {
		return nil
	}
	return s
}

// isEnumStruct reports whether s represents an enum type.
func isEnumStruct(s *Struct) bool {
	return len(s.fields) >= 2 && len(s.tags) == len(s.fields) && s.tags[len(s.tags)-1] == enumTag && s.tags[0] == variantsTag
}

// IsNicheEnum reports whether the enum struct s is stored as a bare
// pointer: it has two variants, the first with no payload and the second
// with a single pointer, as Option<*T> has. Its tag is then not stored:
// the nil pointer is the first variant. The compiler's back end gives
// such a struct a zero-size tag field (see types.IsGlossNicheEnum).
func IsNicheEnum(s *Struct) bool {
	if !isEnumStruct(s) || len(s.fields) != 3 {
		return false
	}
	vs := enumVariants(s)
	if len(vs.fields) != 2 || len(vs.tags) != 2 || vs.tags[0] != variantTag+`"` || vs.tags[1] != variantTag+`,1"` {
		return false
	}
	switch t := s.fields[1].typ.Underlying().(type) {
	case *Pointer:
		return true
	case *Basic:
		return t.kind == UnsafePointer
	}
	return false
}

// enumVariants returns the struct describing the variants of the enum
// struct s: the element type of its zero-size first field.
func enumVariants(s *Struct) *Struct {
	return s.fields[0].typ.(*Array).elem.(*Struct)
}

// enumVariantField returns the field describing variant i of the enum
// struct s: its name is the variant's name and its type the payload's.
func enumVariantField(s *Struct, i int) *Var { return enumVariants(s).fields[i] }

// EnumVariant returns the name and payload type of variant i of the enum
// struct s.
func EnumVariant(s *Struct, i int) (name string, payload Type) {
	f := enumVariantField(s, i)
	return f.name, f.typ
}

// NumEnumVariants returns the number of variants of the enum struct s.
func NumEnumVariants(s *Struct) int { return len(enumVariants(s).fields) }

// EnumPayloadSlots returns, for each field of the payload of variant i of
// the enum struct s, the index of the first slot holding it (see
// EnumPayloadAtoms).
func EnumPayloadSlots(s *Struct, i int) []int {
	var slots []int
	for _, a := range EnumPayloadAtoms(s, i) {
		slots = append(slots, a[0])
	}
	return slots
}

// enumVariantIndex returns the index of the variant named name, or -1.
func enumVariantIndex(s *Struct, name string) int {
	for i, f := range enumVariants(s).fields {
		if f.name == name {
			return i
		}
	}
	return -1
}

// payloadFields returns the fields of a variant's payload (a struct or
// tuple type), or nil for a unit variant.
func payloadFields(payload Type) []*Var {
	if s, _ := payload.Underlying().(*Struct); s != nil {
		return s.fields
	}
	return nil
}

// A variantKind describes the payload of a variant.
type variantKind int

const (
	unitVariant   variantKind = iota // V
	tupleVariant                     // V(T, ...)
	structVariant                    // V{f T; ...}
)

func kindOfVariant(payload Type) variantKind {
	s, _ := payload.Underlying().(*Struct)
	switch {
	case s == nil || len(s.fields) == 0:
		return unitVariant
	case isTupleStruct(s):
		return tupleVariant
	}
	return structVariant
}

// enumType type-checks the enum type expression e.
func (check *Checker) enumType(e *syntax.EnumType) Type {
	if len(e.VariantList) == 0 {
		check.error(e, DuplicateDecl, "enum type must have at least one variant")
	}
	if len(e.VariantList) > 255 {
		check.error(e, DuplicateDecl, "enum type has more than 255 variants")
	}
	var variants []*Var
	seen := make(map[string]bool)
	for _, v := range e.VariantList {
		name := v.Name.Value
		if name == "_" || name[0] == '_' {
			check.errorf(v.Name, DuplicateDecl, "invalid variant name %s", name)
			continue
		}
		if seen[name] {
			check.errorf(v.Name, DuplicateDecl, "duplicate variant %s", name)
			continue
		}
		seen[name] = true

		var payload Type
		switch {
		case v.Tuple:
			elems := make([]Type, len(v.ElemList))
			for i, el := range v.ElemList {
				elems[i] = check.varType(el)
			}
			payload = NewTupleType(check.pkg, elems...)
		case v.Struct:
			st := new(syntax.StructType)
			st.SetPos(v.Pos())
			st.FieldList = v.FieldList
			st.TagList = v.TagList
			s := new(Struct)
			saved := check.variantFields
			check.variantFields = true
			check.structType(s, st)
			check.variantFields = saved
			payload = s
		default:
			payload = NewStruct(nil, nil)
		}
		fld := NewField(v.Name.Pos(), check.pkg, name, payload, false)
		check.recordDef(v.Name, fld)
		variants = append(variants, fld)
	}
	slots, vtags := enumLayout(check.pkg, e.Pos(), variants)
	fields := []*Var{NewField(e.Pos(), check.pkg, "_", NewArray(NewStruct(variants, vtags), 0), false)}
	tags := []string{variantsTag}
	for _, sl := range slots {
		fields = append(fields, sl)
		tags = append(tags, "")
	}
	fields = append(fields, NewField(e.Pos(), check.pkg, enumTagFld, Typ[Uint8], false))
	tags = append(tags, enumTag)
	return NewStruct(fields, tags)
}

// The slot classes of enum payload atoms (see enumLayout).
var (
	ptrSlotType  = Typ[UnsafePointer] // a pointer or Ref, or a string's data
	wordSlotType = Typ[Uint64]        // an 8-byte integer, or a string's length
)

// payloadAtoms returns the slot types the payload field type t is stored
// in: one slot of a shared class for pointers (and Refs) and 8-byte
// integers, two (data and length) for a split string, and otherwise one
// slot of t itself.
func payloadAtoms(t Type, split bool) []Type {
	if declaring(t) {
		// A type still being declared: the enum itself, held by value,
		// which validType reports as an invalid recursive type.
		return []Type{t}
	}
	switch u := t.Underlying().(type) {
	case *Pointer:
		return []Type{ptrSlotType}
	case *Basic:
		switch {
		case u.kind == UnsafePointer:
			return []Type{ptrSlotType}
		case u.info&IsInteger != 0 && u.kind != UntypedInt && u.kind != UntypedRune && (u.kind == Int || u.kind == Uint || u.kind == Int64 || u.kind == Uint64 || u.kind == Uintptr):
			return []Type{wordSlotType}
		case u.info&IsString != 0 && u.kind != UntypedString && split:
			return []Type{ptrSlotType, wordSlotType}
		}
	}
	return []Type{t}
}

// enumLayout assigns the payload fields of the variants to the enum's
// slots and returns the slots and the variants' tags. Payload fields share
// storage with the fields of other variants (a value only holds one
// variant's payload): a field is stored in slots of its class (see
// payloadAtoms), reusing slots of the same type that other variants use,
// but each at most once per variant. Every slot keeps a Go type, so the
// garbage collector's pointer maps stay static.
//
// A string field is split into a data pointer and a length when the
// other variants' pointer and integer slots have room for them, as in
//
//	enum { Num(int); Var(string); Add(Ref[Expr], Ref[Expr]) }
//
// whose payloads fit in two pointer slots and one integer slot. An enum
// with a split string can't be compared as the struct it is made of, so
// the compiler generates its equality and hash functions (see
// EnumSplitsStrings).
func enumLayout(pkg *Package, pos syntax.Pos, variants []*Var) (slots []*Var, vtags []string) {
	// The most pointer and integer slots any variant needs without
	// splitting strings: room for split strings that costs nothing.
	maxPtr, maxWord := 0, 0
	for _, v := range variants {
		np, nw := 0, 0
		for _, pf := range payloadFields(v.typ) {
			for _, a := range payloadAtoms(pf.typ, false) {
				switch a {
				case ptrSlotType:
					np++
				case wordSlotType:
					nw++
				}
			}
		}
		maxPtr, maxWord = max(maxPtr, np), max(maxWord, nw)
	}
	for _, v := range variants {
		np, nw := 0, 0
		for _, pf := range payloadFields(v.typ) {
			for _, a := range payloadAtoms(pf.typ, false) {
				switch a {
				case ptrSlotType:
					np++
				case wordSlotType:
					nw++
				}
			}
		}
		tag := variantTag
		used := make(map[int]bool)
		for _, pf := range payloadFields(v.typ) {
			atoms := payloadAtoms(pf.typ, false)
			if split := payloadAtoms(pf.typ, true); len(split) == 2 && np < maxPtr && nw < maxWord {
				atoms = split
				np++
				nw++
			}
			tag += ","
			for j, a := range atoms {
				k := -1
				for i, sl := range slots {
					if !used[i] && Identical(sl.typ, a) {
						k = i
						break
					}
				}
				if k < 0 {
					k = len(slots)
					slots = append(slots, NewField(pos, pkg, "_"+strconv.Itoa(k), a, false))
				}
				used[k] = true
				if j > 0 {
					tag += "+"
				}
				tag += strconv.Itoa(1 + k)
			}
		}
		vtags = append(vtags, tag+`"`)
	}
	return slots, vtags
}

// EnumPayloadAtoms returns, for each field of the payload of variant i of
// the enum struct s, the indices of the fields of s (the slots) holding
// it: one slot, or two (data and length) for a split string.
func EnumPayloadAtoms(s *Struct, i int) [][]int {
	tag := enumVariants(s).tags[i]
	tag = strings.TrimSuffix(strings.TrimPrefix(tag, variantTag), `"`)
	var fields [][]int
	for _, f := range strings.Split(tag, ",") {
		if f == "" {
			continue
		}
		var slots []int
		for _, a := range strings.Split(f, "+") {
			n, _ := strconv.Atoi(a)
			slots = append(slots, n)
		}
		fields = append(fields, slots)
	}
	return fields
}

// EnumSplitsStrings reports whether the enum struct s stores a string
// payload split into a data pointer and a length.
func EnumSplitsStrings(s *Struct) bool {
	for _, t := range enumVariants(s).tags {
		if strings.Contains(t, "+") {
			return true
		}
	}
	return false
}

// ----------------------------------------------------------------------------
// Variants

// A variantRef identifies a variant of an enum type.
type variantRef struct {
	enum  Type    // enum type; a generic *Named if not instantiated
	s     *Struct // struct representing the enum type
	index int     // index of the variant
}

func (r variantRef) name() string      { return enumVariantField(r.s, r.index).name }
func (r variantRef) payload() Type     { return enumVariantField(r.s, r.index).typ }
func (r variantRef) kind() variantKind { return kindOfVariant(r.payload()) }

// generic reports whether the enum type is generic and not instantiated.
func (r variantRef) generic() *Named {
	if n, _ := Unalias(r.enum).(*Named); n != nil && n.TypeParams().Len() > 0 && n.TypeArgs().Len() == 0 {
		return n
	}
	return nil
}

// variantOf reports whether e denotes a variant of an enum type, and if
// so returns it. The variant is denoted by
//
//	T.V  where T denotes an enum type, possibly generic and uninstantiated,
//	.V   for the enum type hint expected by the context, or
//	V    if V is not declared, for the enum type hint.
//
// If handled is set but ok is not, e denotes a variant but an error was
// reported.
func (check *Checker) variantOf(e syntax.Expr, hint Type) (ref variantRef, handled, ok bool) {
	switch e := syntax.Unparen(e).(type) {
	case *syntax.ImplicitSelector:
		s := AsEnumType(hint)
		if s == nil {
			if hint == nil {
				check.errorf(e.Sel, UntypedLit, "cannot infer enum type of .%s (no type expected by context)", e.Sel.Value)
			} else {
				check.errorf(e.Sel, UntypedLit, "cannot use .%s: %s is not an enum type", e.Sel.Value, hint)
			}
			return ref, true, false
		}
		i := enumVariantIndex(s, e.Sel.Value)
		if i < 0 {
			check.errorf(e.Sel, MissingFieldOrMethod, "enum %s has no variant %s", hint, e.Sel.Value)
			return ref, true, false
		}
		return variantRef{hint, s, i}, true, true

	case *syntax.Name:
		if check.lookup(e.Value) != nil {
			return ref, false, false
		}
		if s := AsEnumType(hint); s != nil {
			if i := enumVariantIndex(s, e.Value); i >= 0 {
				return variantRef{hint, s, i}, true, true
			}
		}
		return ref, false, false

	case *syntax.SelectorExpr:
		// T.V: determine whether e.X denotes an enum type, without
		// evaluating e.X unless it is certain to denote a type.
		tname := check.typeNameOf(e.X)
		if tname == nil {
			return ref, false, false
		}
		if tname.typ == nil {
			check.objDecl(tname)
		}
		var T Type
		if _, isIndex := e.X.(*syntax.IndexExpr); isIndex {
			T = check.typ(e.X)
		} else {
			T = tname.typ
		}
		s := AsEnumType(T)
		if s == nil {
			return ref, false, false
		}
		i := enumVariantIndex(s, e.Sel.Value)
		if i < 0 {
			return ref, false, false // perhaps a method expression
		}
		check.recordTypeNameUse(e.X, tname)
		return variantRef{T, s, i}, true, true
	}
	return ref, false, false
}

// typeNameOf returns the type name denoted by the (possibly qualified,
// possibly instantiated) name e, or nil.
func (check *Checker) typeNameOf(e syntax.Expr) *TypeName {
	switch e := e.(type) {
	case *syntax.Name:
		tname, _ := check.lookup(e.Value).(*TypeName)
		return tname
	case *syntax.SelectorExpr:
		ident, _ := e.X.(*syntax.Name)
		if ident == nil {
			return nil
		}
		pname, _ := check.lookup(ident.Value).(*PkgName)
		if pname == nil || !isExported(e.Sel.Value) {
			return nil
		}
		tname, _ := pname.imported.scope.Lookup(e.Sel.Value).(*TypeName)
		return tname
	case *syntax.IndexExpr:
		return check.typeNameOf(e.X)
	}
	return nil
}

// recordTypeNameUse records the use of the type name tname by the
// (possibly qualified) name e.
func (check *Checker) recordTypeNameUse(e syntax.Expr, tname *TypeName) {
	switch e := e.(type) {
	case *syntax.Name:
		check.recordUse(e, tname)
		check.recordTypeAndValue(e, typexpr, tname.typ, nil)
	case *syntax.SelectorExpr:
		ident := e.X.(*syntax.Name)
		pname := check.lookup(ident.Value).(*PkgName)
		check.recordUse(ident, pname)
		check.usedPkgNames[pname] = true
		check.recordUse(e.Sel, tname)
		check.recordTypeAndValue(e, typexpr, tname.typ, nil)
	}
}

// instantiateVariant resolves the enum type of the variant ref, which
// is generic and not instantiated, from the expected type hint: hint must
// be an instance of the same generic type.
func (check *Checker) instantiateVariant(ref *variantRef, hint Type) bool {
	g := ref.generic()
	if g == nil {
		return true
	}
	if h, _ := Unalias(hint).(*Named); h != nil && h.Origin() == g && h.TypeArgs().Len() > 0 {
		ref.enum = h
		ref.s = AsEnumType(h)
		return true
	}
	return false
}

// recordVariant records that e constructs a value of variant index.
func (check *Checker) recordVariant(e syntax.Expr, index int) {
	if m := check.Variants; m != nil {
		m[e] = index
	}
	if check.variantExprs == nil {
		check.variantExprs = make(map[syntax.Expr]bool)
	}
	check.variantExprs[e] = true
}

// unitVariant type-checks the expression e denoting the unit variant ref.
func (check *Checker) unitVariant(x *operand, e syntax.Expr, ref variantRef, hint Type) {
	switch ref.kind() {
	case tupleVariant:
		check.errorf(variantPos(e), WrongArgCount, "%s is a tuple variant of %s: call it with its elements", ref.name(), ref.enumName())
		x.invalidate()
		return
	case structVariant:
		check.errorf(variantPos(e), InvalidLit, "%s is a struct variant of %s: use %s(...)", ref.name(), ref.enumName(), ref.name())
		x.invalidate()
		return
	}
	if !check.instantiateVariant(&ref, hint) {
		check.errorf(variantPos(e), CannotInferTypeArgs, "cannot infer type arguments for %s.%s", ref.enumName(), ref.name())
		x.invalidate()
		return
	}
	x.mode_ = value
	x.typ_ = ref.enum
	check.recordVariant(e, ref.index)
}

// variantCall type-checks the call of the tuple variant ref.
func (check *Checker) variantCall(x *operand, call *syntax.CallExpr, ref variantRef, hint Type) exprKind {
	if ref.kind() == structVariant || hasLabels(call.ArgList) || hasSpread(constructLit(call, nil)) {
		// Gloss: Rect(w: 2, h: 3) or Rect(2, 3)
		check.variantConstruction(x, call, ref, hint)
		x.expr = call
		if !x.isValid() {
			return statement
		}
		return expression
	}
	if ref.kind() == unitVariant {
		check.errorf(variantPos(call.Fun), WrongArgCount, "%s is a unit variant of %s: use it without arguments", ref.name(), ref.enumName())
		check.use(call.ArgList...)
		x.invalidate()
		x.expr = call
		return statement
	}
	check.instantiateVariant(&ref, hint)

	// The variant constructor is the function func(elems...) enum,
	// which is generic if the enum type is.
	var sig *Signature
	tup := ref.payload().Underlying().(*Struct)
	params := make([]*Var, len(tup.fields))
	for i, f := range tup.fields {
		params[i] = NewParam(call.Pos(), check.pkg, "", f.typ)
	}
	if g := ref.generic(); g != nil {
		tparams := g.TypeParams().list()
		targs := make([]Type, len(tparams))
		for i, tp := range tparams {
			targs[i] = tp
		}
		res := check.instance(call.Pos(), g, targs, nil, check.context())
		sig = &Signature{tparams: &TypeParamList{tparams}, params: NewTuple(params...), results: NewTuple(NewParam(call.Pos(), check.pkg, "", res))}
	} else {
		sig = &Signature{params: NewTuple(params...), results: NewTuple(NewParam(call.Pos(), check.pkg, "", ref.enum))}
	}
	check.recordTypeAndValue(call.Fun, value, sig, nil)

	if hasArgSpread(call.ArgList) {
		check.error(call, InvalidCall, "cannot spread a tuple into the elements of a variant (not yet supported)")
		check.use(call.ArgList...)
		x.invalidate()
		x.expr = call
		return statement
	}
	if len(call.ArgList) == 0 && len(params) == 1 && isVoid(params[0].typ) {
		// Gloss: Ok() is Ok(void()) when the payload is void.
		call.ArgList = []syntax.Expr{voidValue(call.Pos())}
	}
	args, atargs := check.genericExprList(call.ArgList)
	sig = check.arguments(call, sig, nil, nil, args, atargs)
	x.expr = call
	if sig.results.Len() != 1 {
		x.invalidate()
		return statement
	}
	x.mode_ = value
	x.typ_ = sig.results.At(0).typ
	check.recordVariant(call, ref.index)
	return expression
}

// variantLit type-checks the composite literal e of the struct variant ref.
func (check *Checker) variantLit(x *operand, e *syntax.CompositeLit, ref variantRef, hint Type) {
	if ref.kind() == tupleVariant {
		if e.Form == syntax.ParenLit {
			check.errorf(variantPos(e.Type), InvalidLit, "%s is a tuple variant of %s: its elements have no labels", ref.name(), ref.enumName())
		} else {
			check.errorf(variantPos(e.Type), InvalidLit, "%s is a tuple variant of %s: use %s(...)", ref.name(), ref.enumName(), ref.name())
		}
		check.useElems(e.ElemList, false)
		x.invalidate()
		return
	}
	if !check.instantiateVariant(&ref, hint) {
		check.errorf(variantPos(e.Type), CannotInferTypeArgs, "cannot infer type arguments for %s.%s (instantiate the enum type)", ref.enumName(), ref.name())
		check.use(e.ElemList...)
		x.invalidate()
		return
	}
	payload := ref.payload()
	check.compositeLitBody(x, e, payload, payload, true)
	if !x.isValid() {
		return
	}
	x.mode_ = value
	x.typ_ = ref.enum
	check.recordVariant(e, ref.index)
}

// isEnumValue reports whether x is a value of an enum type (or of a
// pointer to one).
func isEnumValue(t Type) bool {
	if p, _ := t.Underlying().(*Pointer); p != nil {
		t = p.base
	}
	return AsEnumType(t) != nil
}

// inferFromResult infers the type arguments of the call of the generic
// function with signature sig from its arguments and from the result
// type hint expected by the context. tparams are the (renamed) type
// parameters, of which the first n are the function's, and params are the
// (renamed) parameters. It returns nil if inference fails or the hint is
// not useful; no error is reported.
func (check *Checker) inferFromResult(pos syntax.Pos, sig *Signature, tparams []*TypeParam, n int, targs []Type, params *Tuple, args []*operand, hint Type) []Type {
	if n == 0 || sig.results.Len() != 1 || IsInterface(hint) || check.isUnknown(hint) {
		return nil
	}
	targsN := make([]Type, n)
	for i := range targsN {
		targsN[i] = tparams[i]
	}
	res := check.subst(pos, sig.results.At(0).typ, makeSubstMap(sig.TypeParams().list(), targsN), nil, check.context())
	if !isParameterized(tparams[:n], res) {
		return nil
	}
	ps := make([]*Var, 0, params.Len()+1)
	for i := range params.Len() {
		ps = append(ps, params.At(i))
	}
	ps = append(ps, NewParam(pos, nil, "", res))
	as := append(append([]*operand(nil), args...), &operand{mode_: value, typ_: hint})
	return check.infer(pos, tparams, targs, NewTuple(ps...), as, false, check.newError(CannotInferTypeArgs))
}

// enumName returns the name of the enum type of r for error messages.
func (r variantRef) enumName() string {
	if g := r.generic(); g != nil {
		return g.obj.name
	}
	return TypeString(r.enum, nil)
}

// variantPos returns the position to report errors about the variant e at.
func variantPos(e syntax.Expr) poser {
	switch e := syntax.Unparen(e).(type) {
	case *syntax.SelectorExpr:
		return e.Sel
	case *syntax.ImplicitSelector:
		return e.Sel
	}
	return e
}

// enumTagField returns the field of the enum struct s holding the tag (the
// index of the value's variant): its last field.
func enumTagField(s *Struct) *Var { return s.fields[len(s.fields)-1] }

// EnumTagIndex returns the index of the tag field of the enum struct s.
func EnumTagIndex(s *Struct) int { return len(s.fields) - 1 }

// isVoid reports whether t is the unit type void, struct{}.
func isVoid(t Type) bool {
	s, _ := Unalias(t).(*Struct)
	return s != nil && len(s.fields) == 0
}

// voidValue returns the expression void() at pos.
func voidValue(pos syntax.Pos) syntax.Expr {
	fun := syntax.NewName(pos, "void")
	call := new(syntax.CallExpr)
	call.SetPos(pos)
	call.Fun = fun
	return call
}

// voidArg supplies the argument void() to the call f(), without
// arguments, of a function whose one parameter is void, so that Ok() is
// Ok(void()). If the parameter's type is a type parameter that only the
// result's expected type hint determines, as for the prelude's
// Ok<T, E>(v T) Result<T, E> in a function returning Result<void, E>,
// the hint decides.
func (check *Checker) voidArg(call *syntax.CallExpr, sig *Signature, hint Type) {
	if sig.params.Len() != 1 || sig.variadic {
		return
	}
	pt := sig.params.At(0).typ
	if tp, _ := pt.(*TypeParam); tp != nil && sig.results.Len() == 1 && hint != nil {
		res, _ := Unalias(sig.results.At(0).typ).(*Named)
		h, _ := Unalias(hint).(*Named)
		if res == nil || h == nil || res.Origin() != h.Origin() || res.TypeArgs().Len() != h.TypeArgs().Len() {
			return
		}
		for i, a := range res.TypeArgs().list() {
			if a == tp {
				pt = h.TypeArgs().At(i)
			}
		}
	}
	if isVoid(pt) {
		call.ArgList = []syntax.Expr{voidValue(call.Pos())}
	}
}
