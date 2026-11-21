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
//		Circle struct{ r float64 }  `gloss:"variant"`
//		Rect   (float64, float64)   `gloss:"variant"`
//		Empty  struct{}             `gloss:"variant"`
//		_tag   uint8                `gloss:"enum"`
//	}
//
// whose last field holds the index of the value's variant and whose
// other fields (in variant order) hold the variants' payloads. The tag is
// last so that it fits in the payloads' trailing padding, and so that a
// zero-size last payload (a unit variant) does not need padding: a struct for a struct
// variant, a tuple for a tuple variant, and struct{} for a unit variant.
// Only the payload of the value's variant is set; the others are zero,
// so that enum values compare equal exactly when they have the same
// variant and equal payloads.
//
// Values of enum types are constructed with T.V (unit variants),
// T.V(args) (tuple variants), and T.V{elems} (struct variants), where T
// may be omitted (.V) if the context expects an enum type. They are
// examined with switch statements and expressions (see gloss_pattern.go).
// The variant fields cannot be accessed directly.

package types2

import (
	"cmd/compile/internal/syntax"

	. "internal/types/errors"
)

const (
	enumTag    = `gloss:"enum"`
	variantTag = `gloss:"variant"`
	enumTagFld = "_tag"
)

// AsEnumType returns the struct type representing the enum type t, or
// nil if t is not an enum type.
func AsEnumType(t Type) *Struct {
	if t == nil {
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
	return len(s.fields) > 0 && len(s.tags) == len(s.fields) && s.tags[len(s.tags)-1] == enumTag
}

// EnumVariant returns the name and payload type of variant i of the enum
// struct s, and reports whether it is a tuple variant.
func EnumVariant(s *Struct, i int) (name string, payload Type) {
	f := s.fields[i]
	return f.name, f.typ
}

// NumEnumVariants returns the number of variants of the enum struct s.
func NumEnumVariants(s *Struct) int { return len(s.fields) - 1 }

// enumVariantIndex returns the index of the variant named name, or -1.
func enumVariantIndex(s *Struct, name string) int {
	for i, f := range s.fields[:len(s.fields)-1] {
		if f.name == name {
			return i
		}
	}
	return -1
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
	var fields []*Var
	var tags []string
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
			check.structType(s, st)
			payload = s
		default:
			payload = NewStruct(nil, nil)
		}
		fld := NewField(v.Name.Pos(), check.pkg, name, payload, false)
		check.recordDef(v.Name, fld)
		fields = append(fields, fld)
		tags = append(tags, variantTag)
	}
	fields = append(fields, NewField(e.Pos(), check.pkg, enumTagFld, Typ[Uint8], false))
	tags = append(tags, enumTag)
	return NewStruct(fields, tags)
}

// ----------------------------------------------------------------------------
// Variants

// A variantRef identifies a variant of an enum type.
type variantRef struct {
	enum  Type    // enum type; a generic *Named if not instantiated
	s     *Struct // struct representing the enum type
	index int     // index of the variant
}

func (r variantRef) name() string      { return r.s.fields[r.index].name }
func (r variantRef) payload() Type     { return r.s.fields[r.index].typ }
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
		check.errorf(variantPos(e), InvalidLit, "%s is a struct variant of %s: use %s{...}", ref.name(), ref.enumName(), ref.name())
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
	if ref.kind() == structVariant {
		check.errorf(variantPos(call.Fun), InvalidCall, "%s is a struct variant of %s: use %s{...}", ref.name(), ref.enumName(), ref.name())
		check.use(call.ArgList...)
		x.invalidate()
		x.expr = call
		return statement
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
		check.errorf(variantPos(e.Type), InvalidLit, "%s is a tuple variant of %s: use %s(...)", ref.name(), ref.enumName(), ref.name())
		check.use(e.ElemList...)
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
