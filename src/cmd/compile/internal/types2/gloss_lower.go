// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements the lowering of Gloss constructs that are not
// lowered by the compiler's IR writer: after a Gloss package is checked
// successfully, these constructs are rewritten, in place, to Go syntax
// with complete type information. Later compiler passes (the
// range-over-func rewrite and the IR writer) see only Go.

package types2

import (
	"cmd/compile/internal/syntax"
	"go/constant"
	"strconv"
)

// lowerGloss lowers the Gloss constructs of the checked package files.
func (check *Checker) lowerGloss(files []*syntax.File) {
	check.lowerSpecializedCalls(files)
	for _, ps := range check.patternSwitches {
		check.lowerPatternSwitch(ps)
	}
	check.patternSwitches = nil
	for _, n := range check.narrowings {
		check.lowerNarrowing(n)
	}
	check.narrowings = nil
	for _, n := range check.exprNarrowings {
		check.lowerExprNarrowing(n)
	}
	check.exprNarrowings = nil
	check.lowerNilCompares(files)
	check.lowerTemplates(files)
	check.flattenGloss(files)
	check.lowerContext(files)
}

// A lowerer builds Go syntax with type information at a position.
type lowerer struct {
	check *Checker
	pos   syntax.Pos
}

// newVar declares a new local variable of type typ and returns it with
// the name defining it.
func (l *lowerer) newVar(name string, typ Type) (*Var, *syntax.Name) {
	v := newVar(LocalVar, l.pos, l.check.pkg, name, typ)
	n := syntax.NewName(l.pos, name)
	l.check.recordDef(n, v)
	return v, n
}

// use returns a new name referring to the variable v.
func (l *lowerer) use(v *Var) *syntax.Name {
	n := syntax.NewName(l.pos, v.name)
	l.check.recordUse(n, v)
	l.check.recordTypeAndValue(n, variable, v.typ, nil)
	return n
}

// field returns the selection x.f of field f with index index of the
// struct value x of type recv.
func (l *lowerer) field(x syntax.Expr, recv Type, f *Var, index int) *syntax.SelectorExpr {
	sel := new(syntax.SelectorExpr)
	sel.SetPos(l.pos)
	sel.X = x
	sel.Sel = syntax.NewName(l.pos, f.name)
	l.check.recordSelection(sel, FieldVal, recv, f, []int{index}, false)
	l.check.recordTypeAndValue(sel, variable, f.typ, nil)
	return sel
}

// intConst returns the constant v of the integer type typ.
func (l *lowerer) intConst(typ Type, v int64) *syntax.BasicLit {
	lit := new(syntax.BasicLit)
	lit.SetPos(l.pos)
	lit.Value = strconv.FormatInt(v, 10)
	lit.Kind = syntax.IntLit
	l.check.recordTypeAndValue(lit, constant_, typ, constant.MakeInt64(v))
	return lit
}

// binary returns the operation x op y with result type typ.
func (l *lowerer) binary(op syntax.Operator, x, y syntax.Expr, typ Type) *syntax.Operation {
	o := new(syntax.Operation)
	o.SetPos(l.pos)
	o.Op = op
	o.X = x
	o.Y = y
	l.check.recordTypeAndValue(o, value, typ, nil)
	return o
}

// and returns x && y, where either may be nil (true).
func (l *lowerer) and(x, y syntax.Expr) syntax.Expr {
	switch {
	case x == nil:
		return y
	case y == nil:
		return x
	}
	return l.binary(syntax.AndAnd, x, y, Typ[Bool])
}

// or returns x || y, where either may be nil (true).
func (l *lowerer) or(x, y syntax.Expr) syntax.Expr {
	if x == nil || y == nil {
		return nil
	}
	return l.binary(syntax.OrOr, x, y, Typ[Bool])
}

// define returns the statement lhs := rhs.
func (l *lowerer) define(lhs *syntax.Name, rhs syntax.Expr) *syntax.AssignStmt {
	s := new(syntax.AssignStmt)
	s.SetPos(l.pos)
	s.Op = syntax.Def
	s.Lhs = lhs
	s.Rhs = rhs
	return s
}

// define2 returns the statement lhs := rhs for a list of names lhs.
func (l *lowerer) define2(lhs *syntax.ListExpr, rhs syntax.Expr) *syntax.AssignStmt {
	s := new(syntax.AssignStmt)
	s.SetPos(l.pos)
	s.Op = syntax.Def
	s.Lhs = lhs
	s.Rhs = rhs
	return s
}

// block returns the block statement { list }.
func (l *lowerer) block(list []syntax.Stmt) *syntax.BlockStmt {
	b := new(syntax.BlockStmt)
	b.SetPos(l.pos)
	b.List = list
	b.Rbrace = l.pos
	return b
}

// ifStmt returns if cond { then }, or { then } if cond is nil (true).
func (l *lowerer) ifStmt(cond syntax.Expr, then []syntax.Stmt) syntax.Stmt {
	if cond == nil {
		return l.block(then)
	}
	s := new(syntax.IfStmt)
	s.SetPos(l.pos)
	s.Cond = cond
	s.Then = l.block(then)
	return s
}

// breakTo returns a break statement leaving target.
func (l *lowerer) breakTo(target syntax.Stmt) *syntax.BranchStmt {
	s := new(syntax.BranchStmt)
	s.SetPos(l.pos)
	s.Tok = syntax.Break
	s.Target = target
	return s
}

// ----------------------------------------------------------------------------
// Pattern switches

// lowerPatternSwitch lowers the pattern switch statement
//
//	switch init; subject {
//	case p1 if guard:
//		body1
//	case p2, p3:
//		body2
//	default:
//		body3
//	}
//
// to
//
//	switch init; {
//	default:
//		tmp := subject
//		if test(p1, tmp) {
//			bindings(p1, tmp)
//			if guard {
//				body1
//				break
//			}
//		}
//		if test(p2, tmp) || test(p3, tmp) {
//			body2
//			break
//		}
//		body3
//	}
//
// The switch statement keeps its identity, so that break statements in
// the bodies and labels on the switch remain valid.
func (check *Checker) lowerPatternSwitch(ps patternSwitchStmt) {
	s := ps.stmt
	l := &lowerer{check, s.Pos()}

	tmp, tmpName := l.newVar(".subject", ps.subject)
	list := []syntax.Stmt{l.define(tmpName, s.Tag)}
	var defaultBody []syntax.Stmt
	var defaultPos syntax.Pos
	for _, pc := range ps.clauses {
		c := pc.clause
		l.pos = c.Pos()
		if pc.pats == nil {
			defaultBody = c.Body
			defaultPos = c.Pos()
			continue
		}
		var cond syntax.Expr
		for i, p := range pc.pats {
			if p == nil {
				continue
			}
			t := l.patternTest(p, path{v: tmp})
			if i == 0 {
				cond = t
			} else {
				cond = l.or(cond, t)
			}
		}
		var then []syntax.Stmt
		for _, p := range pc.pats {
			if p != nil {
				then = append(then, l.patternBinds(p, path{v: tmp})...)
			}
		}
		body := append(append([]syntax.Stmt(nil), c.Body...), l.breakTo(s))
		if c.Guard != nil {
			then = append(then, l.ifStmt(c.Guard, body))
		} else {
			then = append(then, body...)
		}
		list = append(list, l.ifStmt(cond, then))
	}
	if defaultBody != nil && len(ps.clauses) > 0 && ps.clauses[len(ps.clauses)-1].pats != nil {
		// The default clause is not last: its body now follows the
		// other clauses.
		last := ps.clauses[len(ps.clauses)-1].clause
		if last.Pos().Cmp(defaultPos) > 0 {
			clampScopes(defaultBody, last.Pos())
		}
	}
	list = append(list, defaultBody...)

	l.pos = s.Pos()
	dflt := new(syntax.CaseClause)
	dflt.SetPos(s.Pos())
	dflt.Colon = s.Pos()
	dflt.Body = list
	s.Tag = nil
	s.Body = []*syntax.CaseClause{dflt}
}

// A path is an access path to a part of a matched value: a variable
// followed by field selections.
type path struct {
	v     *Var
	steps []pathStep
}

type pathStep struct {
	recv  Type
	f     *Var
	index int
}

// sel returns the path p.f.
func (p path) sel(recv Type, f *Var, index int) path {
	steps := append(append([]pathStep(nil), p.steps...), pathStep{recv, f, index})
	return path{p.v, steps}
}

// expr returns a new expression for the path p.
func (l *lowerer) expr(p path) syntax.Expr {
	var x syntax.Expr = l.use(p.v)
	for _, st := range p.steps {
		x = l.field(x, st.recv, st.f, st.index)
	}
	return x
}

// patternTest returns the condition under which the value at x matches
// the pattern p, or nil if p matches every value.
func (l *lowerer) patternTest(p *pattern, x path) syntax.Expr {
	switch p.kind {
	case patWild, patBind:
		return nil

	case patValue:
		return l.binary(syntax.Eql, l.expr(x), p.value, Typ[Bool])

	case patUnion:
		u := AsUnionType(p.typ)
		tag := u.fields[0]
		return l.binary(syntax.Eql, l.expr(x.sel(p.typ, tag, 0)), l.intConst(tag.typ, int64(p.index)), Typ[Bool])

	case patTuple:
		tup := AsTupleType(p.typ)
		var cond syntax.Expr
		for _, el := range p.elems {
			cond = l.and(cond, l.patternTest(el.pat, x.sel(p.typ, tup.fields[el.field], el.field)))
		}
		return cond

	case patVariant:
		enum := AsEnumType(p.typ)
		tag := enumTagField(enum)
		cond := syntax.Expr(l.binary(syntax.Eql, l.expr(x.sel(p.typ, tag, EnumTagIndex(enum))), l.intConst(tag.typ, int64(p.index)), Typ[Bool]))
		vf := enum.fields[p.index]
		payload, _ := vf.typ.Underlying().(*Struct)
		for _, el := range p.elems {
			px := x.sel(p.typ, vf, p.index).sel(vf.typ, payload.fields[el.field], el.field)
			cond = l.and(cond, l.patternTest(el.pat, px))
		}
		return cond
	}
	panic("unreachable")
}

// patternBinds returns the statements binding the variables of pattern p
// matched by the value at x.
func (l *lowerer) patternBinds(p *pattern, x path) []syntax.Stmt {
	switch p.kind {
	case patBind:
		n := syntax.NewName(l.pos, p.v.name)
		l.check.recordDef(n, p.v)
		return []syntax.Stmt{l.define(n, l.expr(x))}

	case patUnion:
		if p.v == nil {
			return nil
		}
		u := AsUnionType(p.typ)
		n := syntax.NewName(l.pos, p.v.name)
		l.check.recordDef(n, p.v)
		return []syntax.Stmt{l.define(n, l.expr(x.sel(p.typ, u.fields[p.index+1], p.index+1)))}

	case patTuple:
		tup := AsTupleType(p.typ)
		var list []syntax.Stmt
		for _, el := range p.elems {
			list = append(list, l.patternBinds(el.pat, x.sel(p.typ, tup.fields[el.field], el.field))...)
		}
		return list

	case patVariant:
		enum := AsEnumType(p.typ)
		vf := enum.fields[p.index]
		payload, _ := vf.typ.Underlying().(*Struct)
		var list []syntax.Stmt
		for _, el := range p.elems {
			px := x.sel(p.typ, vf, p.index).sel(vf.typ, payload.fields[el.field], el.field)
			list = append(list, l.patternBinds(el.pat, px)...)
		}
		return list
	}
	return nil
}
