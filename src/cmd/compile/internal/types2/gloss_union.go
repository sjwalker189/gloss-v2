// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements type checking of Gloss union types.
//
// A union type T1 | T2 | ... holds a value of one of its member types.
// Like an enum, it is represented as a struct:
//
//	struct {
//		_tag uint8 `gloss:"union"`
//		Nil  struct{} `gloss:"variant"` // if nil is a member
//		V1   T1       `gloss:"variant"`
//		V2   T2       `gloss:"variant"`
//		...
//	}
//
// The members are in a canonical order (nil first, then by type), so that
// T1 | T2 and T2 | T1 are identical, and the zero value of a union with
// nil is nil. A value of a member type (or nil) is assignable to the union.
// A switch on a union value matches its member types; when the switched
// expression is a variable, it has the matched member type in the case.
// Likewise, x is T reports whether x holds a T, and x has type T in the
// then branch of if x is T.

package types2

import (
	"cmd/compile/internal/syntax"
	"reflect"
	"slices"
	"strconv"
	"strings"

	. "internal/types/errors"
)

const unionTag = `gloss:"union"`

// AsUnionType returns the struct type representing the union type t, or
// nil if t is not a union type.
func AsUnionType(t Type) *Struct {
	if t == nil || declaring(t) {
		return nil
	}
	s, _ := t.Underlying().(*Struct)
	if s == nil || len(s.tags) == 0 || s.tags[0] != unionTag {
		return nil
	}
	return s
}

// unionMember returns the type of member i of union u, or nil for the
// nil member.
func unionMember(u *Struct, i int) Type {
	f := u.fields[i+1]
	if f.name == "Nil" {
		return nil
	}
	return f.typ
}

// unionMemberIndex returns the index of the member typ (nil for the nil
// member) of union u, or -1.
func unionMemberIndex(u *Struct, typ Type) int {
	for i := range len(u.fields) - 1 {
		m := unionMember(u, i)
		if m == nil && typ == nil || m != nil && typ != nil && Identical(m, typ) {
			return i
		}
	}
	return -1
}

// unionKey returns the key ordering the member types of unions.
func unionKey(t Type) string {
	if t == nil {
		return ""
	}
	return TypeString(t, func(p *Package) string { return p.path })
}

// newUnionType returns the union of the member types (nil for nil). It
// returns the single member if there is only one.
func (check *Checker) newUnionType(members []Type) Type {
	var flat []Type
	hasNil := false
	for _, m := range members {
		if m == nil {
			hasNil = true
			continue
		}
		if u := AsUnionType(m); u != nil && Unalias(m) == m.Underlying() {
			for i := range len(u.fields) - 1 {
				if mt := unionMember(u, i); mt == nil {
					hasNil = true
				} else {
					flat = append(flat, mt)
				}
			}
			continue
		}
		flat = append(flat, m)
	}
	// dedupe and sort
	var uniq []Type
	for _, m := range flat {
		if !slices.ContainsFunc(uniq, func(t Type) bool { return Identical(t, m) }) {
			uniq = append(uniq, m)
		}
	}
	slices.SortStableFunc(uniq, func(a, b Type) int { return strings.Compare(unionKey(a), unionKey(b)) })
	if len(uniq) == 1 && !hasNil {
		return uniq[0]
	}
	fields := []*Var{NewField(nopos, check.pkg, enumTagFld, Typ[Uint8], false)}
	tags := []string{unionTag}
	if hasNil {
		fields = append(fields, NewField(nopos, check.pkg, "Nil", NewStruct(nil, nil), false))
		tags = append(tags, variantTag)
	}
	for i, m := range uniq {
		fields = append(fields, NewField(nopos, check.pkg, "V"+strconv.Itoa(i+1), m, false))
		tags = append(tags, variantTag)
	}
	return NewStruct(fields, tags)
}

// unionTypeExpr type-checks the union type expression with members elems.
func (check *Checker) unionTypeExpr(elems []syntax.Expr) Type {
	members := make([]Type, len(elems))
	for i, e := range elems {
		if n, ok := e.(*syntax.Name); ok && n.Value == "nil" {
			if _, isNil := check.lookup("nil").(*Nil); isNil {
				members[i] = nil
				continue
			}
		}
		members[i] = check.varType(e)
		if !isValid(members[i]) {
			return Typ[Invalid]
		}
	}
	return check.newUnionType(members)
}

// unionElems returns the members of the union type expression e, which is
// a UnionType or (in type argument lists) an | operation.
func unionElems(e syntax.Expr) []syntax.Expr {
	switch e := e.(type) {
	case *syntax.UnionType:
		return e.ElemList
	case *syntax.Operation:
		if e.Op == syntax.Or && e.Y != nil {
			return append(unionElems(e.X), unionElems(e.Y)...)
		}
	}
	return []syntax.Expr{e}
}

// unionAssignment checks the assignment of x to the union type T (with
// struct u). It reports whether it handled the assignment.
func (check *Checker) unionAssignment(x *operand, T Type, u *Struct, context string) bool {
	if x.mode() == invalid || Identical(x.typ(), T) {
		return false
	}
	switch {
	case x.isNil():
		if unionMemberIndex(u, nil) < 0 {
			check.errorf(x, IncompatibleAssign, "cannot use nil as %s value in %s: nil is not a member", T, context)
			x.invalidate()
			return true
		}
		// The nil is the union's zero value (its nil member is first).
		delete(check.untyped, x.expr)
		check.recordTypeAndValue(x.expr, value, T, nil)
		x.mode_ = value
		x.typ_ = T
		return true

	case isUntyped(x.typ()):
		// Use the member of the default type, or else the only member
		// the constant is representable as.
		var target Type
		if i := unionMemberIndex(u, Default(x.typ())); i >= 0 {
			target = unionMember(u, i)
		} else {
			for i := range len(u.fields) - 1 {
				m := unionMember(u, i)
				if m == nil {
					continue
				}
				y := *x
				if ok, _ := y.assignableTo(check, m, nil); ok {
					if target != nil {
						check.errorf(x, IncompatibleAssign, "cannot use %s as %s value in %s: ambiguous member type (%s or %s)", x, T, context, target, m)
						x.invalidate()
						return true
					}
					target = m
				}
			}
		}
		if target == nil {
			check.errorf(x, IncompatibleAssign, "cannot use %s as %s value in %s: no member type", x, T, context)
			x.invalidate()
			return true
		}
		check.assignment(x, target, context)
		return true

	default:
		if unionMemberIndex(u, x.typ()) >= 0 {
			return true
		}
		if src := AsUnionType(x.typ()); src != nil {
			// widening: every member of the source must be a member of T
			for i := range len(src.fields) - 1 {
				if unionMemberIndex(u, unionMember(src, i)) < 0 {
					m := "nil"
					if mt := unionMember(src, i); mt != nil {
						m = check.sprintf("%s", mt)
					}
					check.errorf(x, IncompatibleAssign, "cannot use %s as %s value in %s: member %s is not a member of %s", x, T, context, m, T)
					x.invalidate()
					return true
				}
			}
			return true
		} else {
			check.errorf(x, IncompatibleAssign, "cannot use %s as %s value in %s: %s is not a member of the union", x, T, context, x.typ())
		}
		x.invalidate()
		return true
	}
}

// ----------------------------------------------------------------------------
// Narrowing

// A narrowing declares, at the start of a block, the variable v (which
// shadows the variable orig) holding member index of the union value of
// orig.
type narrowing struct {
	block *syntax.BlockStmt
	v     *Var
	orig  *Var
	typ   Type // union type
	index int
}

// isExpr type-checks x is T.
func (check *Checker) isExpr(x *operand, e *syntax.IsExpr) {
	check.expr(nil, x, e.X)
	if !x.isValid() {
		return
	}
	u := AsUnionType(x.typ())
	if u == nil {
		check.errorf(x, InvalidExprSwitch, "cannot use is on %s: not a union", x)
		x.invalidate()
		return
	}
	index := check.unionMemberOf(e.Type, u, x.typ())
	if index < 0 {
		x.invalidate()
		return
	}
	if check.isExprs == nil {
		check.isExprs = make(map[*syntax.IsExpr]int)
	}
	check.isExprs[e] = index
	if m := check.IsExprs; m != nil {
		m[e] = index
	}
	x.mode_ = value
	x.typ_ = Typ[UntypedBool]
}

// unionMemberOf returns the index of the member denoted by the type
// expression e (or nil) of the union typ, or -1 after reporting an error.
func (check *Checker) unionMemberOf(e syntax.Expr, u *Struct, typ Type) int {
	var m Type
	if n, ok := e.(*syntax.Name); ok && n.Value == "nil" {
		if _, isNil := check.lookup("nil").(*Nil); !isNil {
			m = check.varType(e)
		}
	} else {
		m = check.varType(e)
		if !isValid(m) {
			return -1
		}
	}
	i := unionMemberIndex(u, m)
	if i < 0 {
		if m == nil {
			check.errorf(e, MismatchedTypes, "nil is not a member of %s", typ)
		} else {
			check.errorf(e, MismatchedTypes, "%s is not a member of %s", m, typ)
		}
	}
	return i
}

// narrowedVar returns the variable denoted by the expression e, if e is
// the name of a local variable (which can be narrowed).
func (check *Checker) narrowedVar(e syntax.Expr) *Var {
	n, ok := syntax.Unparen(e).(*syntax.Name)
	if !ok {
		return nil
	}
	v, _ := check.lookup(n.Value).(*Var)
	if v == nil || v.pkg != check.pkg || v.Kind() == PackageVar {
		return nil
	}
	return v
}

// narrow declares, in the current scope, the variable orig narrowed to
// member index of its union type, and records the narrowing for the
// block. It returns the new variable.
func (check *Checker) narrow(block *syntax.BlockStmt, orig *Var, index int) *Var {
	u := AsUnionType(orig.typ)
	m := unionMember(u, index)
	if m == nil {
		return nil
	}
	v := newVar(LocalVar, orig.pos, check.pkg, orig.name, m)
	check.declare(check.scope, nil, v, block.Pos())
	check.usedVars[v] = true
	check.usedVars[orig] = true
	check.narrowings = append(check.narrowings, narrowing{block, v, orig, orig.typ, index})
	return v
}

// lowerNarrowing prepends to the narrowing's block the declaration of the
// narrowed variable: v := orig.V.
func (check *Checker) lowerNarrowing(n narrowing) {
	l := &lowerer{check, n.block.Pos()}
	u := AsUnionType(n.typ)
	name := syntax.NewName(l.pos, n.v.name)
	check.recordDef(name, n.v)
	sel := l.field(l.use(n.orig), n.typ, u.fields[n.index+1], n.index+1)
	n.block.List = append([]syntax.Stmt{l.define(name, sel)}, n.block.List...)
}

// constraintUnion returns the Go type set expression A | B | ... for the
// Gloss union type u written as a type parameter constraint.
func constraintUnion(u *syntax.UnionType) syntax.Expr {
	x := u.ElemList[0]
	for _, y := range u.ElemList[1:] {
		op := new(syntax.Operation)
		op.SetPos(y.Pos())
		op.Op = syntax.Or
		op.X = x
		op.Y = y
		x = op
	}
	return x
}

// A narrowableIs is a test x is T of a local variable x.
type narrowableIs struct {
	is *syntax.IsExpr
	v  *Var
}

// narrowable returns the tests x is T of local variables among the
// operands of the && chain cond (or cond itself) that type-checked.
func (check *Checker) narrowable(cond syntax.Expr) []narrowableIs {
	var list []narrowableIs
	seen := make(map[*Var]bool)
	var walk func(e syntax.Expr)
	walk = func(e syntax.Expr) {
		switch e := syntax.Unparen(e).(type) {
		case *syntax.Operation:
			if e.Op == syntax.AndAnd && e.Y != nil {
				walk(e.X)
				walk(e.Y)
			}
		case *syntax.IsExpr:
			if _, ok := check.isExprs[e]; !ok {
				return
			}
			if v := check.narrowedVar(e.X); v != nil && !seen[v] {
				seen[v] = true
				list = append(list, narrowableIs{e, v})
			}
		}
	}
	walk(cond)
	return list
}

// An exprNarrowing is a variable narrowed in the right operand of &&.
type exprNarrowing struct {
	and   syntax.Expr // the && operation
	orig  *Var
	typ   Type // union type
	index int
	names map[*syntax.Name]bool // uses of the narrowed variable
}

func asVar(obj Object) *Var {
	v, _ := obj.(*Var)
	return v
}

// narrowedRhs type-checks the right operand rhs of the && operation e
// with left operand lhs, narrowing the variables tested with is in lhs.
func (check *Checker) narrowedRhs(y *operand, e, lhs, rhs syntax.Expr) {
	narrowed := check.narrowable(lhs)
	if len(narrowed) == 0 {
		check.expr(nil, y, rhs)
		return
	}
	check.openScope(rhs, "narrowing")
	defer check.closeScope()
	pos := syntax.StartPos(rhs)
	for _, n := range narrowed {
		index := check.isExprs[n.is]
		m := unionMember(AsUnionType(n.v.typ), index)
		if m == nil {
			continue
		}
		v := newVar(LocalVar, n.v.pos, check.pkg, n.v.name, m)
		check.declare(check.scope, nil, v, pos)
		check.usedVars[v] = true
		check.usedVars[n.v] = true
		if check.exprNarrowings == nil {
			check.exprNarrowings = make(map[*Var]*exprNarrowing)
		}
		check.exprNarrowings[v] = &exprNarrowing{e, n.v, n.v.typ, index, make(map[*syntax.Name]bool)}
	}
	check.expr(nil, y, rhs)
}

// lowerExprNarrowing replaces the uses of a variable narrowed in the
// right operand of && by the selection of its member: orig.V.
func (check *Checker) lowerExprNarrowing(n *exprNarrowing) {
	if len(n.names) == 0 {
		return
	}
	u := AsUnionType(n.typ)
	replaceNames(reflect.ValueOf(n.and), n.names, func(name *syntax.Name) syntax.Expr {
		l := &lowerer{check, name.Pos()}
		return l.field(l.use(n.orig), n.typ, u.fields[n.index+1], n.index+1)
	}, make(map[any]bool))
}

// A nilCompare is a comparison u == nil or u != nil of a union value u
// with a nil member, which is lowered to u is nil or !(u is nil).
type nilCompare struct {
	op    *syntax.Operation
	u     syntax.Expr // the union operand
	index int         // of the nil member
}

// nilComparison type-checks the comparison x op y if one operand is nil
// and the other is a union with a nil member, and reports whether it did.
func (check *Checker) nilComparison(x, y *operand, e syntax.Expr, op syntax.Operator) bool {
	opn, _ := e.(*syntax.Operation)
	if opn == nil {
		return false
	}
	u, other := x, y
	if u.isNil() {
		u, other = y, x
	}
	if !other.isNil() {
		return false
	}
	ut := AsUnionType(u.typ())
	if ut == nil {
		return false
	}
	index := unionMemberIndex(ut, nil)
	if index < 0 {
		return false
	}
	check.nilCompares = append(check.nilCompares, nilCompare{opn, u.expr, index})
	x.mode_ = value
	x.typ_ = Typ[UntypedBool]
	x.val = nil
	x.expr = e
	return true
}

// lowerNilCompares replaces the comparisons of unions with nil in files
// by is tests.
func (check *Checker) lowerNilCompares(files []*syntax.File) {
	if len(check.nilCompares) == 0 {
		return
	}
	byOp := make(map[syntax.Expr]nilCompare)
	for _, c := range check.nilCompares {
		byOp[c.op] = c
	}
	check.nilCompares = nil
	replaceSome(files, func(e syntax.Expr) bool {
		_, ok := byOp[e]
		return ok
	}, func(e syntax.Expr) syntax.Expr {
		c := byOp[e]
		var typ Type = Typ[Bool]
		if tv, ok := check.Types[e]; ok && tv.Type != nil {
			typ = tv.Type
		} else if tv := e.GetTypeInfo(); tv.Type != nil {
			typ = tv.Type
		}
		is := new(syntax.IsExpr)
		is.SetPos(c.op.Pos())
		is.X = c.u
		is.Type = syntax.NewName(c.op.Pos(), "nil")
		if check.isExprs == nil {
			check.isExprs = make(map[*syntax.IsExpr]int)
		}
		check.isExprs[is] = c.index
		if m := check.IsExprs; m != nil {
			m[is] = c.index
		}
		check.recordTypeAndValue(is, value, typ, nil)
		if c.op.Op == syntax.Eql {
			return is
		}
		not := new(syntax.Operation)
		not.SetPos(c.op.Pos())
		not.Op = syntax.Not
		not.X = is
		check.recordTypeAndValue(not, value, typ, nil)
		return not
	})
}

// declaring reports whether t is a named type whose declaration is being
// checked, so that it has no underlying type yet: a union or enum that
// holds itself, which validType reports as an invalid recursive type.
func declaring(t Type) bool {
	n, ok := Unalias(t).(*Named)
	if !ok {
		return false
	}
	n.unpack() // load an imported type, expand an instance
	return n.rhs() == nil && !n.allowNilRHS
}
