// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements Gloss's Gleam-style construction syntax:
//
//	User(name: "ada", age: 36)   // a struct value: T(fields)
//	User(...u, age: 37)          // with spread fields
//	(name: "ada", age: 36)       // its type inferred from the context
//	Shape.Rect(w: 2, h: 3)       // a struct variant
//	[1, 2, 3]                    // a list: List[int]
//	["a": 1, "b": 2]             // a map: Map[string, int]
//	[:]                          // the empty map
//
// Constructions are checked as composite literals. A construction written
// as a call (or as a tuple whose expected type is a struct) is replaced by
// that composite literal when the package is lowered.

package types2

import (
	"cmd/compile/internal/syntax"
	. "internal/types/errors"
)

// A construct is a call or tuple expression constructing a struct or
// variant value, and the composite literal replacing it.
type construct struct {
	e   syntax.Expr
	lit *syntax.CompositeLit
}

// isConstructible reports whether T(args) constructs a value of type T
// rather than converting a value to T: whether T is a struct type (other
// than a tuple, enum or union type).
func isConstructible(T Type) bool {
	if isTypeParam(T) {
		return false
	}
	if _, ok := T.Underlying().(*Struct); !ok {
		return false
	}
	return AsTupleType(T) == nil && AsEnumType(T) == nil && AsUnionType(T) == nil
}

// constructLit returns the composite literal replacing the construction
// call, of type typ.
func constructLit(call *syntax.CallExpr, typ syntax.Expr) *syntax.CompositeLit {
	lit := new(syntax.CompositeLit)
	lit.SetPos(call.Pos())
	lit.Type = typ
	lit.ElemList = call.ArgList
	lit.Form = syntax.ParenLit
	lit.Rbrace = call.Pos()
	for _, e := range call.ArgList {
		if _, ok := e.(*syntax.KeyValueExpr); ok {
			lit.NKeys++
		}
	}
	return lit
}

// construction type-checks the call T(args) constructing a struct value
// of type T.
func (check *Checker) construction(x *operand, call *syntax.CallExpr, T Type) {
	if call.HasDots {
		check.errorf(call, BadDotDotDotSyntax, "invalid use of ... in construction of %s", T)
	}
	lit := constructLit(call, call.Fun)
	check.compositeLitBody(x, lit, T, T, false)
	if !x.isValid() {
		return
	}
	check.recordTypeAndValue(lit, value, T, nil)
	check.constructs = append(check.constructs, construct{call, lit})
}

// variantConstruction type-checks the call of the variant ref with
// labelled arguments, or of a struct variant.
func (check *Checker) variantConstruction(x *operand, call *syntax.CallExpr, ref variantRef, hint Type) {
	lit := constructLit(call, call.Fun)
	check.variantLit(x, lit, ref, hint)
	if !x.isValid() {
		return
	}
	check.recordTypeAndValue(lit, value, x.typ(), nil)
	check.constructs = append(check.constructs, construct{call, lit})
}

// hasLabels reports whether the arguments of a call are labelled.
func hasLabels(args []syntax.Expr) bool {
	for _, a := range args {
		if _, ok := a.(*syntax.KeyValueExpr); ok {
			return true
		}
	}
	return false
}

// tupleConstruction type-checks the tuple e as the positional
// construction of a value of the expected struct type hint.
func (check *Checker) tupleConstruction(x *operand, e *syntax.TupleExpr, hint Type) {
	lit := new(syntax.CompositeLit)
	lit.SetPos(e.Pos())
	lit.ElemList = e.ElemList
	lit.Form = syntax.ParenLit
	lit.Rbrace = e.Rparen
	check.compositeLitBody(x, lit, hint, hint, true)
	if !x.isValid() {
		return
	}
	check.recordTypeAndValue(lit, value, hint, nil)
	check.constructs = append(check.constructs, construct{e, lit})
}

// lowerConstructs replaces the constructions written as calls or tuples by
// their composite literals.
func (check *Checker) lowerConstructs(files []*syntax.File) {
	if len(check.constructs) == 0 {
		return
	}
	lits := make(map[syntax.Expr]*syntax.CompositeLit, len(check.constructs))
	for _, c := range check.constructs {
		lits[c.e] = c.lit
	}
	check.constructs = nil
	replaceSome(files, func(e syntax.Expr) bool {
		_, ok := lits[e]
		return ok
	}, func(e syntax.Expr) syntax.Expr {
		return lits[e]
	})
	// A package-level initializer that is a construction is its literal.
	for _, init := range check.Info.InitOrder {
		if lit, ok := lits[init.Rhs]; ok {
			init.Rhs = lit
		}
	}
	// echo x refers to its operand x.
	for e, arg := range check.echos {
		if lit, ok := lits[syntax.Unparen(arg)]; ok {
			check.echos[e] = lit
		}
	}
}

// collectionLit type-checks the list or map literal e (of form ListLit or
// MapLit) without a literal type. If hint is a slice, array or map type,
// the literal has that type; otherwise its type is inferred from its
// elements: a list of the elements' type, or a map of the keys' and values'
// types. It reports whether e was handled.
func (check *Checker) collectionLit(x *operand, e *syntax.CompositeLit, hint Type) {
	if u := AsUnionType(hint); u != nil {
		// The expected type is the union's only list (or map) member.
		hint = nil
		for i := range len(u.fields) - 1 {
			m := unionMember(u, i)
			if m == nil {
				continue
			}
			switch m.Underlying().(type) {
			case *Slice:
				if e.Form != syntax.ListLit {
					continue
				}
			case *Map:
				if e.Form != syntax.MapLit {
					continue
				}
			default:
				continue
			}
			if hint != nil {
				hint = nil // ambiguous: infer from the elements
				break
			}
			hint = m
		}
	}
	if hint != nil && !check.isUnknown(hint) {
		u, _ := commonUnder(hint, nil)
		switch u.(type) {
		case *Slice, *Array:
			if e.Form == syntax.ListLit {
				check.compositeLitBody(x, e, hint, hint, true)
				return
			}
		case *Map:
			if e.Form == syntax.MapLit || len(e.ElemList) == 0 {
				check.compositeLitBody(x, e, hint, hint, true)
				return
			}
		}
		if !IsInterface(hint) && !isTypeParam(hint) {
			what := "list"
			if e.Form == syntax.MapLit {
				what = "map"
			}
			check.errorf(e, IncompatibleAssign, "cannot use %s literal as %s value", what, hint)
			check.useElems(e.ElemList, true)
			x.invalidate()
			return
		}
	}

	// Infer the type from the elements.
	if len(e.ElemList) == 0 {
		if e.Form == syntax.MapLit {
			check.error(e, UntypedLit, "cannot infer type of empty map (no type expected by context)")
		} else {
			check.error(e, UntypedLit, "cannot infer type of empty list (no type expected by context)")
		}
		x.invalidate()
		return
	}
	if e.Form == syntax.ListLit {
		// Elements that need an expected type, such as .Empty, are
		// checked against the type of the others.
		var elems, deferred []syntax.Expr
		for _, el := range e.ElemList {
			if check.needsExpected(el) {
				deferred = append(deferred, el)
			} else {
				elems = append(elems, el)
			}
		}
		if len(elems) == 0 {
			// The first element must have a type of its own, as a
			// tuple does.
			elems, deferred = deferred[:1], deferred[1:]
		}
		ops := make([]*operand, len(elems))
		for i, el := range elems {
			ops[i] = new(operand)
			check.expr(nil, ops[i], el)
		}
		elem := check.commonType(ops, "list")
		if elem == nil {
			check.use(deferred...)
			x.invalidate()
			return
		}
		for _, y := range ops {
			check.assignment(y, elem, "list literal")
		}
		for _, el := range deferred {
			var y operand
			check.exprExpected(nil, &y, el, elem)
			check.assignment(&y, elem, "list literal")
		}
		x.mode_ = value
		x.typ_ = NewSlice(elem)
		return
	}
	keys := make([]*operand, 0, len(e.ElemList))
	vals := make([]*operand, 0, len(e.ElemList))
	for _, el := range e.ElemList {
		kv, _ := el.(*syntax.KeyValueExpr)
		if kv == nil {
			check.error(el, MixedStructLit, "missing key in map literal")
			check.use(el)
			continue
		}
		k, v := new(operand), new(operand)
		check.expr(nil, k, kv.Key)
		check.expr(nil, v, kv.Value)
		keys = append(keys, k)
		vals = append(vals, v)
	}
	if len(keys) < len(e.ElemList) {
		x.invalidate()
		return
	}
	kt := check.commonType(keys, "map key")
	vt := check.commonType(vals, "map value")
	if kt == nil || vt == nil {
		x.invalidate()
		return
	}
	if !Comparable(kt) {
		check.errorf(e, IncomparableMapKey, "invalid map key type %s", kt)
		x.invalidate()
		return
	}
	for i := range keys {
		check.assignment(keys[i], kt, "map literal")
		check.assignment(vals[i], vt, "map literal")
	}
	x.mode_ = value
	x.typ_ = NewMap(kt, vt)
}

// commonType returns the type of the elements xs of a list or map literal
// without an expected type: the type of the first typed element, or else
// the default type of the untyped constants (the "largest" kind among
// them, as in 1 + 2.5). It reports an error and returns nil if there is
// none.
func (check *Checker) commonType(xs []*operand, what string) Type {
	var untyped *operand
	for _, y := range xs {
		if !y.isValid() {
			return nil
		}
		t := y.typ()
		if !isUntyped(t) {
			return t
		}
		if t == Typ[UntypedNil] {
			check.errorf(y, UntypedNilUse, "cannot infer %s type from nil", what)
			return nil
		}
		if untyped == nil || t.(*Basic).kind > untyped.typ().(*Basic).kind && isNumeric(t) && isNumeric(untyped.typ()) {
			untyped = y
		}
	}
	return Default(untyped.typ())
}

// useElems is like use for the elements of a literal that is not checked:
// it evaluates the values (and, if keys is set, the keys) of key: value
// elements, and the other elements.
func (check *Checker) useElems(elems []syntax.Expr, keys bool) {
	for _, e := range elems {
		switch e := e.(type) {
		case *syntax.KeyValueExpr:
			if keys {
				check.use(e.Key)
			}
			check.use(e.Value)
		case *syntax.SpreadExpr:
			check.use(e.X)
		default:
			check.use(e)
		}
	}
}

// inferredConversion type-checks the conversion call of a Gloss generic
// type without type arguments, such as List(xs) or Map(m): the type
// arguments are inferred by unifying the type's underlying type with the
// type of the argument. x is the generic type.
func (check *Checker) inferredConversion(x *operand, call *syntax.CallExpr) exprKind {
	G := x.typ()
	var tparams []*TypeParam
	var under Type
	switch g := Unalias(G).(type) {
	case *Named:
		tparams, under = g.TypeParams().list(), g.Underlying()
	}
	if a, ok := G.(*Alias); ok && a.TypeParams().Len() > 0 {
		tparams, under = a.TypeParams().list(), a.fromRHS
	}
	var y operand
	check.expr(nil, &y, call.ArgList[0])
	x.expr = call
	if !y.isValid() {
		x.invalidate()
		return conversion
	}
	if tparams == nil || under == nil {
		check.errorf(call.Fun, WrongTypeArgCount, "cannot use generic type %s without instantiation", call.Fun)
		x.invalidate()
		return conversion
	}
	u := newUnifier(check, tparams, nil, false)
	var targs []Type
	if u.unify(under, y.typ().Underlying(), 0) {
		targs = u.inferred(tparams)
	}
	for _, t := range targs {
		if t == nil {
			targs = nil
			break
		}
	}
	if targs == nil {
		check.errorf(call, CannotInferTypeArgs, "cannot infer type arguments of %s from %s", call.Fun, y.typ())
		x.invalidate()
		return conversion
	}
	T := check.instance(call.Fun.Pos(), G.(genericType), targs, nil, check.context())
	check.recordTypeAndValue(call.Fun, typexpr, T, nil)
	check.conversion(&y, T)
	*x = y
	x.expr = call
	return conversion
}

// labeledArgs puts the labeled arguments of the Gloss call f(a: 1, b: 2)
// in the order of the parameters of sig, replacing call.ArgList by their
// values. A call's arguments are all labeled or all positional, and a
// labeled call names every parameter except a final variadic one and
// those with default values (of the function fn, if known). It
// reports whether the arguments were valid.
func (check *Checker) labeledArgs(call *syntax.CallExpr, sig *Signature, fn *Func) bool {
	var params []*Var
	if sig.params != nil { // nil for a function without parameters
		params = sig.params.vars
	}
	n := len(params)
	if sig.variadic {
		n--
	}
	vals := make([]syntax.Expr, len(params))
	ok := true
	for _, a := range call.ArgList {
		kv, isKV := a.(*syntax.KeyValueExpr)
		if !isKV {
			check.error(a, InvalidCall, "cannot mix positional and labeled arguments")
			return false
		}
		name, isName := kv.Key.(*syntax.Name)
		if !isName {
			check.errorf(kv.Key, InvalidCall, "argument label %s is not a name", kv.Key)
			ok = false
			continue
		}
		i := -1
		for j, p := range params {
			if p.name == name.Value {
				i = j
				break
			}
		}
		switch {
		case i < 0:
			check.errorf(name, InvalidCall, "%s has no parameter named %s", call.Fun, name.Value)
			ok = false
		case i >= n:
			check.errorf(name, InvalidCall, "cannot label the variadic argument %s", name.Value)
			ok = false
		case vals[i] != nil:
			check.errorf(name, DuplicateLitField, "duplicate argument %s", name.Value)
			ok = false
		default:
			vals[i] = kv.Value
		}
	}
	if !ok {
		return false
	}
	for i := range n {
		if vals[i] == nil {
			if c := check.defaultConst(fn, i); c != nil {
				vals[i] = check.defaultArg(syntax.EndPos(call), c) // a default value
				continue
			}
			check.errorf(call, WrongArgCount, "missing argument %s in call to %s", params[i].name, call.Fun)
			return false
		}
	}
	call.ArgList = vals[:n]
	return true
}

// isConstruct reports whether e is a construction written as a call,
// T(f: v), which & may take the address of like a composite literal.
func (check *Checker) isConstruct(e syntax.Expr) bool {
	for i := len(check.constructs) - 1; i >= 0 && i >= len(check.constructs)-8; i-- {
		if check.constructs[i].e == e {
			return true
		}
	}
	return false
}
