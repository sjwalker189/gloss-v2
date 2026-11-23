// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements type checking of Gloss switch expressions and the
// postfix ? operator. Both are lowered to statements by gloss_flatten.go.

package types2

import (
	"cmd/compile/internal/syntax"
	"go/constant"

	. "internal/types/errors"
)

// A switchExprInfo describes a checked switch expression.
type switchExprInfo struct {
	typ Type           // type of the switch expression
	ps  *patternSwitch // non-nil for a pattern switch
}

// switchExpr type-checks the switch expression e. Its type is the type
// expected by the context, if any, or else the type of its first typed
// clause value (or the default type of its untyped values). A switch
// expression must have a default clause, unless it is an exhaustive
// pattern switch.
func (check *Checker) switchExpr(x *operand, e *syntax.SwitchExpr, hint Type) {
	if check.sig == nil {
		check.error(e, InvalidCall, "switch expressions are only allowed in functions")
		x.invalidate()
		return
	}
	if hint != nil && check.isUnknown(hint) {
		hint = nil
	}

	check.openScope(e, "switch")
	defer check.closeScope()
	if e.Init != nil {
		check.simpleStmt(e.Init)
	}

	info := new(switchExprInfo)
	var values []*operand
	armValue := func(c *syntax.CaseClause) {
		if c.Value == nil {
			check.error(c, InvalidCall, "missing switch expression value")
			return
		}
		y := new(operand)
		check.exprExpected(nil, y, c.Value, hint)
		values = append(values, y)
	}

	// Gloss: switch typeof(x), rewritten to a type switch (or a union
	// switch, checked below).
	typeSwitched := false
	if check.rewriteTypeof(e.Pos(), &e.Init, &e.Tag, e.Body) {
		if g, ok := e.Tag.(*syntax.TypeSwitchGuard); ok {
			check.typeSwitchExpr(e, g, armValue)
			typeSwitched = true
		}
	}
	if !typeSwitched {
		var tag operand
		if e.Tag != nil {
			check.expr(nil, &tag, e.Tag)
			check.assignment(&tag, nil, "switch expression")
		} else {
			tag.mode_ = constant_
			tag.typ_ = Typ[Bool]
			tag.val = constant.MakeBool(true)
			tag.expr = syntax.NewName(e.Pos(), "true")
		}

		switch {
		case !tag.isValid():
			for _, c := range e.Body {
				check.use(c.Cases, c.Guard, c.Value)
			}
			x.invalidate()
			return

		case e.Tag != nil && isPatternSubject(tag.typ()):
			if r := check.refGetSubject(e.Tag, &tag, e.Body); r != nil {
				e.Tag = r
			}
			saved := check.narrowVar
			check.narrowVar = nil
			if AsUnionType(tag.typ()) != nil {
				check.narrowVar = check.narrowedVar(e.Tag)
			}
			info.ps = check.patternClauses(e, tag.typ(), e.Body, func(c *syntax.CaseClause) {
				nv := check.narrowVar
				check.narrowVar = saved
				armValue(c)
				check.narrowVar = nv
			})
			check.narrowVar = saved

		default:
			if !Comparable(tag.typ()) {
				check.errorf(&tag, InvalidExprSwitch, "cannot switch on %s (%s is not comparable)", &tag, tag.typ())
			}
			check.multipleSwitchDefaults(e.Body)
			hasDefault := false
			seen := make(valueMap)
			for _, c := range e.Body {
				if c.Cases == nil {
					hasDefault = true
				}
				check.caseValues(&tag, syntax.UnpackListExpr(c.Cases), seen)
				if c.Guard != nil {
					check.error(c.Guard, InvalidCall, "case guards are only allowed when switching on an enum or tuple")
				}
				check.openScope(c, "case")
				armValue(c)
				check.closeScope()
			}
			if !hasDefault {
				check.error(e, InvalidExprSwitch, "switch expression must have a default clause (or switch exhaustively on an enum or tuple)")
			}
		}
	}

	// determine the type of the switch expression
	typ := hint
	if typ == nil {
		for _, v := range values {
			if v.isValid() && !isUntyped(v.typ()) {
				typ = v.typ()
				break
			}
		}
	}
	if typ == nil {
		var max Type
		for _, v := range values {
			if !v.isValid() {
				continue
			}
			if max == nil {
				max = v.typ()
			} else if m := maxType(max, v.typ()); m != nil {
				max = m
			}
		}
		if max == nil {
			x.invalidate()
			return
		}
		if max == Typ[UntypedNil] {
			check.error(e, UntypedNilUse, "cannot infer type of switch expression from untyped nil")
			x.invalidate()
			return
		}
		typ = Default(max)
	}

	valid := true
	for _, v := range values {
		if !v.isValid() {
			valid = false
			continue
		}
		check.assignment(v, typ, "switch expression value")
		if !v.isValid() {
			valid = false
		}
	}
	if !valid {
		x.invalidate()
		return
	}

	info.typ = typ
	if check.switchExprs == nil {
		check.switchExprs = make(map[*syntax.SwitchExpr]*switchExprInfo)
	}
	check.switchExprs[e] = info
	x.mode_ = value
	x.typ_ = typ
}

// ----------------------------------------------------------------------------
// The ? operator

// A tryInfo describes a checked x? expression.
type tryInfo struct {
	typ     Type   // type of x
	okIndex int    // index of the Ok or Some variant
	failIdx int    // index of the Err or None variant
	option  bool   // x is an Option (Some/None), not a Result (Ok/Err)
	goError bool   // the function returns (..., error): return the Err value as the error
	isError bool   // x is an error value (not a Result): x? returns x if it is not nil
	result  Type   // for !goError: the function's result type
	results *Tuple // the function's results
}

// tryVariants reports whether t is a Result-like enum type (with variants
// Ok(T) and Err(E)) or an Option-like enum type (with variants Some(T) and
// None), and returns the indices of the variants.
func tryVariants(t Type) (okIndex, failIndex int, option, ok bool) {
	s := AsEnumType(t)
	if s == nil || NumEnumVariants(s) != 2 {
		return 0, 0, false, false
	}
	oneElem := func(i int) bool {
		tup := AsTupleType(enumVariantField(s, i).typ)
		return tup != nil && len(tup.fields) == 1
	}
	if i, j := enumVariantIndex(s, "Ok"), enumVariantIndex(s, "Err"); i >= 0 && j >= 0 && oneElem(i) && oneElem(j) {
		return i, j, false, true
	}
	if i, j := enumVariantIndex(s, "Some"), enumVariantIndex(s, "None"); i >= 0 && j >= 0 && oneElem(i) && kindOfVariant(enumVariantField(s, j).typ) == unitVariant {
		return i, j, true, true
	}
	return 0, 0, false, false
}

// variantElem returns the type of the single element of tuple variant
// index of the enum type t.
func variantElem(t Type, index int) Type {
	return AsTupleType(enumVariantField(AsEnumType(t), index).typ).fields[0].typ
}

// tryExpr type-checks x?: if x is the Ok (or Some) variant, x? is its
// value; otherwise, the enclosing function returns the Err value (or None).
func (check *Checker) tryExpr(x *operand, e *syntax.TryExpr) {
	check.expr(nil, x, e.X)
	if !x.isValid() {
		return
	}
	if Identical(x.typ(), universeError) {
		check.tryError(x, e)
		return
	}
	okIndex, failIndex, option, ok := tryVariants(x.typ())
	if !ok {
		check.errorf(x, InvalidCall, "cannot use ? on %s: not a Result (with variants Ok and Err) or an Option (with variants Some and None)", x)
		x.invalidate()
		return
	}
	info := &tryInfo{typ: x.typ(), okIndex: okIndex, failIdx: failIndex, option: option}

	sig := check.sig
	if sig == nil {
		check.error(e, InvalidCall, "? is only allowed in functions")
		x.invalidate()
		return
	}
	info.results = sig.results
	if _, inferring := check.inferring[sig]; inferring {
		check.error(e, InvalidCall, "cannot use ? in an arrow function whose result type is inferred (give the function a type)")
		x.invalidate()
		return
	}

	res := sig.results
	switch {
	case res.Len() == 1:
		rt := res.At(0).typ
		rok, rfail, roption, isTry := tryVariants(rt)
		if !isTry || roption != option {
			break
		}
		_ = rok
		if !option {
			// the Err value must be assignable to the result's Err type
			y := operand{mode_: value, expr: e, typ_: variantElem(x.typ(), failIndex)}
			if ok, _ := y.assignableTo(check, variantElem(rt, rfail), nil); !ok {
				check.errorf(e, IncompatibleAssign, "cannot use ?: error type %s is not assignable to %s, the error type of the function's result", y.typ(), variantElem(rt, rfail))
				x.invalidate()
				return
			}
		}
		info.result = rt
		goto ok
	}
	if !option && res.Len() >= 1 && Identical(res.At(res.Len()-1).typ, universeError) {
		y := operand{mode_: value, expr: e, typ_: variantElem(x.typ(), failIndex)}
		if ok, _ := y.assignableTo(check, universeError, nil); !ok {
			check.errorf(e, IncompatibleAssign, "cannot use ?: error type %s does not implement error", y.typ())
			x.invalidate()
			return
		}
		info.goError = true
		goto ok
	}
	if option {
		check.error(e, InvalidCall, "cannot use ? on an Option in a function that does not return an Option")
	} else {
		check.error(e, InvalidCall, "cannot use ? on a Result in a function that does not return a Result or an error")
	}
	x.invalidate()
	return

ok:
	if check.tries == nil {
		check.tries = make(map[*syntax.TryExpr]*tryInfo)
	}
	check.tries[e] = info
	x.mode_ = value
	x.typ_ = variantElem(x.typ(), okIndex)
}

// tryError type-checks err?, where err is an error value: if err is not
// nil, the enclosing function returns it (as the Err value of its Result,
// or as its last error result). err? has no value.
func (check *Checker) tryError(x *operand, e *syntax.TryExpr) {
	info := &tryInfo{typ: x.typ(), isError: true}
	sig := check.sig
	if sig == nil {
		check.error(e, InvalidCall, "? is only allowed in functions")
		x.invalidate()
		return
	}
	if _, inferring := check.inferring[sig]; inferring {
		check.error(e, InvalidCall, "cannot use ? in an arrow function whose result type is inferred (give the function a type)")
		x.invalidate()
		return
	}
	info.results = sig.results
	res := sig.results
	switch {
	case res.Len() == 1:
		rt := res.At(0).typ
		if _, rfail, roption, ok := tryVariants(rt); ok && !roption {
			y := operand{mode_: value, expr: e, typ_: universeError}
			if ok, _ := y.assignableTo(check, variantElem(rt, rfail), nil); ok {
				info.result = rt
				break
			}
		}
		fallthrough
	default:
		if res.Len() >= 1 && Identical(res.At(res.Len()-1).typ, universeError) {
			info.goError = true
			break
		}
		check.error(e, InvalidCall, "cannot use ? on an error in a function that does not return a Result or an error")
		x.invalidate()
		return
	}
	if check.tries == nil {
		check.tries = make(map[*syntax.TryExpr]*tryInfo)
	}
	check.tries[e] = info
	x.mode_ = novalue
	x.expr = e
}
