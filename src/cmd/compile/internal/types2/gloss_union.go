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
	"slices"
	"strconv"
	"strings"

	. "internal/types/errors"
)

const unionTag = `gloss:"union"`

// AsUnionType returns the struct type representing the union type t, or
// nil if t is not a union type.
func AsUnionType(t Type) *Struct {
	if t == nil {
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
