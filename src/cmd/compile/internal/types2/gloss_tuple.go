// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements type checking of Gloss tuples.
//
// A tuple type (T0, T1, ...) is represented as the struct type
//
//	struct {
//		F0 T0 `gloss:"tuple"`
//		F1 T1 `gloss:"tuple"`
//		...
//	}
//
// so that tuples are ordinary values to the rest of the compiler: they
// can be stored, compared, passed and returned like structs. The tag
// distinguishes tuple types from user-defined structs with the same
// fields, and the exported field names make tuple types identical
// across packages. Tuple element i is selected with t.i.
//
// A call of a function with several results is a tuple value when it is
// used where a single value is expected. A tuple value is destructured
// when assigned to as many variables as it has elements, and spread into
// the arguments of a call with f(...t).

package types2

import (
	"cmd/compile/internal/syntax"
	"strconv"

	. "internal/types/errors"
)

// tupleTag is the struct tag of each field of a tuple type.
const tupleTag = `gloss:"tuple"`

// tupleFieldName returns the name of the field holding tuple element i.
func tupleFieldName(i int) string { return "F" + strconv.Itoa(i) }

// NewTupleType returns the Gloss tuple type with the given element types,
// for package pkg.
func NewTupleType(pkg *Package, elems ...Type) *Struct {
	fields := make([]*Var, len(elems))
	tags := make([]string, len(elems))
	for i, t := range elems {
		fields[i] = NewField(nopos, pkg, tupleFieldName(i), t, false)
		tags[i] = tupleTag
	}
	return NewStruct(fields, tags)
}

// AsTupleType returns the tuple type underlying t, or nil if t is not a
// tuple type.
func AsTupleType(t Type) *Struct {
	if t == nil || declaring(t) {
		return nil
	}
	s, _ := t.Underlying().(*Struct)
	if s == nil || !isTupleStruct(s) {
		return nil
	}
	return s
}

// isTupleStruct reports whether s represents a tuple type.
func isTupleStruct(s *Struct) bool {
	if len(s.fields) == 0 || len(s.tags) != len(s.fields) {
		return false
	}
	for _, tag := range s.tags {
		if tag != tupleTag {
			return false
		}
	}
	return true
}

// tupleIndex returns i if name is the decimal number i, as in the tuple
// selector t.i.
func tupleIndex(name string) (int, bool) {
	if name == "" || name[0] < '0' || name[0] > '9' {
		return 0, false
	}
	i, err := strconv.Atoi(name)
	return i, err == nil
}

// tupleTypeExpr type-checks the tuple type expression e.
func (check *Checker) tupleTypeExpr(e *syntax.TupleType) Type {
	elems := make([]Type, len(e.ElemList))
	for i, el := range e.ElemList {
		elems[i] = check.varType(el)
	}
	return NewTupleType(check.pkg, elems...)
}

// tupleExpr type-checks the tuple expression e. If the expected type hint
// is a tuple type with as many elements, the elements are checked against
// its element types and the tuple has that type; otherwise each element
// has its default type.
func (check *Checker) tupleExpr(x *operand, e *syntax.TupleExpr, hint Type) {
	if hint != nil && !check.isUnknown(hint) && isConstructible(hint) {
		// Gloss: (1, 2) constructs a value of the expected struct type.
		check.tupleConstruction(x, e, hint)
		return
	}
	want := AsTupleType(hint)
	if want != nil && len(want.fields) != len(e.ElemList) {
		want = nil
	}
	// If the expected type mentions type parameters that are not inferred
	// yet, the tuple has its own type, but its elements still use the
	// known element types.
	useHint := want != nil && !check.isUnknown(hint)

	elems := make([]Type, len(e.ElemList))
	valid := true
	for i, el := range e.ElemList {
		var y operand
		var eh Type
		if want != nil && !check.isUnknown(want.fields[i].typ) {
			eh = want.fields[i].typ
		}
		check.exprExpected(nil, &y, el, eh)
		if !y.isValid() {
			valid = false
			continue
		}
		t := eh
		if t == nil {
			t = y.typ()
			if isUntyped(t) {
				if t == Typ[UntypedNil] {
					check.error(el, UntypedNilUse, "use of untyped nil in tuple")
					valid = false
					continue
				}
				t = Default(t)
			}
		}
		check.assignment(&y, t, "tuple element")
		if !y.isValid() {
			valid = false
		}
		elems[i] = t
	}
	if !valid {
		x.invalidate()
		return
	}

	x.mode_ = value
	if useHint {
		x.typ_ = hint
	} else {
		x.typ_ = NewTupleType(check.pkg, elems...)
	}
}

// packTuple turns the value x of the multi-valued call x.expr, with
// results t, into a tuple value.
func (check *Checker) packTuple(x *operand, t *Tuple) {
	if check.asGoResult(x, t) {
		return
	}
	elems := make([]Type, t.Len())
	for i := range elems {
		elems[i] = t.At(i).typ
	}
	typ := NewTupleType(check.pkg, elems...)
	x.mode_ = value
	x.typ_ = typ
	if m := check.TuplePacks; m != nil {
		m[syntax.Unparen(x.expr)] = typ
	}
}

// packResults packs the results rhs of the multi-valued call e into a
// single tuple value.
func (check *Checker) packResults(e syntax.Expr, rhs []*operand) []*operand {
	vars := make([]*Var, len(rhs))
	for i, r := range rhs {
		vars[i] = NewVar(nopos, nil, "", r.typ())
	}
	x := &operand{mode_: value, expr: e}
	check.packTuple(x, NewTuple(vars...))
	return []*operand{x}
}

// unpackTuple returns the elements of the tuple value x, which is assigned
// to n variables, or nil if x is not a tuple value with n elements.
func (check *Checker) unpackTuple(x *operand, n int) []*operand {
	if !x.isValid() {
		return nil
	}
	tup := AsTupleType(x.typ())
	if tup == nil || len(tup.fields) != n {
		return nil
	}
	if m := check.TupleUnpacks; m != nil {
		m[syntax.Unparen(x.expr)] = true
	}
	list := make([]*operand, n)
	for i, f := range tup.fields {
		dummy := syntax.NewName(syntax.StartPos(x.expr), nth(i+1, "tuple element"))
		list[i] = &operand{mode_: value, expr: dummy, typ_: f.typ}
	}
	return list
}

// tupleSelector type-checks the tuple element selector e = x.i.
func (check *Checker) tupleSelector(x *operand, e *syntax.SelectorExpr, i int) {
	if t, ok := x.typ().(*Tuple); ok && x.mode() == value {
		check.packTuple(x, t)
	}
	if x.mode() == typexpr {
		check.errorf(e.X, MissingFieldOrMethod, "cannot select tuple element of type %s", x.typ())
		x.invalidate()
		x.expr = e
		return
	}

	typ := x.typ()
	if p, _ := typ.Underlying().(*Pointer); p != nil {
		typ = p.base
	}
	tup := AsTupleType(typ)
	if tup == nil {
		check.errorf(e.Sel, MissingFieldOrMethod, "%s.%s undefined (type %s is not a tuple)", x.expr, e.Sel.Value, x.typ())
		x.invalidate()
		x.expr = e
		return
	}
	if i >= len(tup.fields) {
		check.errorf(e.Sel, MissingFieldOrMethod, "invalid tuple index %d (tuple of type %s has %d elements)", i, x.typ(), len(tup.fields))
		x.invalidate()
		x.expr = e
		return
	}

	obj, index, indirect := lookupFieldOrMethod(x.typ(), x.mode() == variable, check.pkg, tupleFieldName(i), false)
	fld := obj.(*Var)
	check.recordSelection(e, FieldVal, x.typ(), fld, index, indirect)
	if x.mode() == variable || indirect {
		x.mode_ = variable
	} else {
		x.mode_ = value
	}
	x.typ_ = fld.typ
	x.expr = e
}

// glossArgList type-checks the call arguments elist, which contain tuple
// spreads ...t. Each spread is replaced by one argument per element of t.
// Arguments that need their parameter type are deferred (see
// checkDeferredArgs).
func (check *Checker) glossArgList(elist []syntax.Expr) []*operand {
	var list []*operand
	for _, e := range elist {
		if s, _ := e.(*syntax.SpreadExpr); s != nil {
			var x operand
			check.expr(nil, &x, s.X)
			if !x.isValid() {
				x.expr = s
				list = append(list, &x)
				continue
			}
			tup := AsTupleType(x.typ())
			if tup == nil && e == elist[len(elist)-1] && isSliceSpreadable(x.typ()) {
				// ...s spreads the slice s into a variadic parameter,
				// like Go's s... (see applySliceSpread).
				check.sliceSpread = s
				list = append(list, &x)
				continue
			}
			if tup == nil {
				check.errorf(s.X, InvalidCall, "cannot spread %s into arguments: not a tuple or the last argument", &x)
				x.invalidate()
				x.expr = s
				list = append(list, &x)
				continue
			}
			for _, f := range tup.fields {
				list = append(list, &operand{mode_: value, expr: s.X, typ_: f.typ})
			}
			continue
		}
		if check.needsExpected(e) {
			list = append(list, &operand{mode_: deferred, expr: e})
			continue
		}
		var x operand
		check.genericExpr(&x, e, nil)
		list = append(list, &x)
	}
	return list
}

// hasArgSpread reports whether elist contains a tuple spread ...t.
func hasArgSpread(elist []syntax.Expr) bool {
	for _, e := range elist {
		if _, ok := e.(*syntax.SpreadExpr); ok {
			return true
		}
	}
	return false
}

// adjustTupleRhs adapts the values rhs of the single right-hand side
// expression e of an assignment to l variables: the results of a
// multi-valued call assigned to one variable are packed into a tuple,
// and a tuple value assigned to as many variables as it has elements is
// destructured.
func (check *Checker) adjustTupleRhs(e syntax.Expr, rhs []*operand, l int) []*operand {
	switch {
	case l == 1 && len(rhs) > 1:
		for _, r := range rhs {
			if !r.isValid() {
				return rhs
			}
		}
		return check.packResults(e, rhs)
	case l > 1 && len(rhs) == 1:
		if list := check.unpackTuple(rhs[0], l); list != nil {
			return list
		}
	}
	return rhs
}

// adjustTupleArgs adapts the arguments args of call to the signature
// sig: the results of a multi-valued call passed as the only argument to
// a function with a single tuple parameter are packed into a tuple. It
// reports false if an argument spread failed (the error was reported).
func (check *Checker) adjustTupleArgs(call *syntax.CallExpr, sig *Signature, args []*operand) ([]*operand, bool) {
	for _, a := range args {
		if _, ok := a.expr.(*syntax.SpreadExpr); ok && !a.isValid() {
			return args, false
		}
	}
	if len(args) > 1 && len(call.ArgList) == 1 && sig.params.Len() == 1 && !sig.variadic {
		if _, ok := syntax.Unparen(call.ArgList[0]).(*syntax.CallExpr); ok {
			if tup := AsTupleType(sig.params.At(0).typ); tup != nil && len(tup.fields) == len(args) {
				return check.packResults(call.ArgList[0], args), true
			}
		}
	}
	return args, true
}

// isSliceSpreadable reports whether a value of type t can be spread into a
// variadic parameter with ...: whether it is a slice (or a string, for
// append).
func isSliceSpreadable(t Type) bool {
	for _, u := range typeset(t) {
		if _, ok := u.(*Slice); !ok && !(u != nil && isString(u)) {
			return false
		}
	}
	return true
}

// applySliceSpread rewrites the call f(a, ...s), where s is a slice, into
// Go's f(a, s...) once its arguments args have been evaluated.
func (check *Checker) applySliceSpread(call *syntax.CallExpr, args []*operand) {
	s := check.sliceSpread
	check.sliceSpread = nil
	if s == nil || len(call.ArgList) == 0 || call.ArgList[len(call.ArgList)-1] != s {
		return
	}
	if call.HasDots {
		check.error(s, InvalidCall, "cannot use both ...s and s... in a call")
		return
	}
	call.ArgList[len(call.ArgList)-1] = s.X
	call.HasDots = true
	if n := len(args); n > 0 && args[n-1].expr == s {
		args[n-1].expr = s.X
	}
}

// appendArgs evaluates the arguments of the call of the built-in append
// in a Gloss package: ...s as the last argument is Go's s..., and the
// appended elements take the element type of the slice as their expected
// type, so that {...} literals and .Variant values can be appended.
func (check *Checker) appendArgs(call *syntax.CallExpr) []*operand {
	if n := len(call.ArgList); n > 0 && !call.HasDots {
		if s, ok := call.ArgList[n-1].(*syntax.SpreadExpr); ok {
			call.ArgList[n-1] = s.X
			call.HasDots = true
		}
	}
	if len(call.ArgList) == 0 {
		return nil
	}
	args := make([]*operand, len(call.ArgList))
	var x operand
	check.expr(nil, &x, call.ArgList[0])
	args[0] = &x
	var elem Type
	if x.isValid() {
		elem, _ = sliceElem(&x)
	}
	for i, e := range call.ArgList[1:] {
		var y operand
		if elem != nil && !call.HasDots && check.needsExpected(e) {
			check.exprExpected(nil, &y, e, elem)
		} else {
			check.expr(nil, &y, e)
		}
		args[i+1] = &y
	}
	return args
}
