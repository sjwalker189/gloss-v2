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
	check.lowerConstructs(files)
	check.lowerSpecializedCalls(files)
	check.lowerRefs()
	for _, ps := range check.patternSwitches {
		check.lowerPatternSwitch(ps)
	}
	check.patternSwitches = nil
	for _, s := range check.ifLets {
		check.lowerIfLet(s)
	}
	check.ifLets = nil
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
	check.findLoopCalls(files)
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

// endBlock sets the end of the block of the if statement (or block) s to
// end, and returns s.
func endBlock(s syntax.Stmt, end syntax.Pos) syntax.Stmt {
	switch s := s.(type) {
	case *syntax.IfStmt:
		s.Then.Rbrace = end
	case *syntax.BlockStmt:
		s.Rbrace = end
	}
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
	if check.lowerTagSwitch(ps) {
		return
	}
	s := ps.stmt
	l := &lowerer{check, s.Pos()}

	tmp, tmpName := l.newVar(".subject", ps.subject)
	list := []syntax.Stmt{l.define(tmpName, s.Tag)}
	var defaultBody []syntax.Stmt
	var defaultPos syntax.Pos
	for ci, pc := range ps.clauses {
		c := pc.clause
		l.pos = c.Pos()
		// The blocks made for the clause end where the clause ends, so
		// that the scopes of statements in its body nest inside them.
		end := s.Rbrace
		if ci+1 < len(ps.clauses) {
			end = ps.clauses[ci+1].clause.Pos()
		}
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
			then = append(then, endBlock(l.ifStmt(c.Guard, body), end))
		} else {
			then = append(then, body...)
		}
		list = append(list, endBlock(l.ifStmt(cond, then), end))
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

// lowerTagSwitch lowers the pattern switch ps, if it is a switch on the
// variant of an enum (or the member of a union) of a simple form, to a
// switch on the tag:
//
//	switch .subject := x; .subject._tag {
//	case 0:
//		if <rest of first pattern for variant 0> { binds; body; break }
//		...
//	case 1:
//		...
//	default:
//		<default body>
//	}
//
// which the compiler can dispatch with a jump table or binary search
// instead of testing the cases in turn. Breaks in the bodies still leave
// the switch. It reports whether it lowered ps; if not, ps is lowered
// case by case (see lowerPatternSwitch).
//
// The form requires that every case has a single variant or member
// pattern, that the cases of each variant are adjacent (so that the
// cases stay in source order), that the switch has no init statement,
// and, if there is a default body, that the last case of each variant
// always matches (otherwise a variant whose cases all fail would have to
// continue with the default body).
func (check *Checker) lowerTagSwitch(ps patternSwitchStmt) bool {
	s := ps.stmt
	if s.Init != nil {
		return false
	}
	var tagF *Var
	var tagIdx int
	if e := AsEnumType(ps.subject); e != nil {
		tagF, tagIdx = enumTagField(e), EnumTagIndex(e)
	} else if u := AsUnionType(ps.subject); u != nil {
		tagF, tagIdx = u.fields[0], 0
	} else {
		return false
	}

	l := &lowerer{check, s.Pos()}

	// Without guards, no code runs between the dispatch on the tag and
	// the bindings, so a subject that is a local variable v or *v can be
	// read in place instead of being copied first.
	var subject path
	var tmpName *syntax.Name
	if v, deref := check.localSubject(s.Tag); v != nil && !hasGuards(ps) {
		subject = path{v: v, deref: deref}
	} else {
		var tmp *Var
		tmp, tmpName = l.newVar(".subject", ps.subject)
		subject = path{v: tmp}
	}

	// Group the cases by tag, in source order.
	type group struct {
		tag   int
		items []*patternClause
	}
	var groups []*group
	var dflt *patternClause
	seen := make(map[int]bool)
	for i := range ps.clauses {
		pc := ps.clauses[i]
		if pc.pats == nil {
			dflt = ps.clauses[i]
			groups = append(groups, nil) // the default's position
			continue
		}
		if len(pc.pats) != 1 || pc.pats[0] == nil {
			return false
		}
		p := pc.pats[0]
		if p.kind != patVariant && p.kind != patUnion {
			return false
		}
		if n := len(groups); n > 0 && groups[n-1] != nil && groups[n-1].tag == p.index {
			groups[n-1].items = append(groups[n-1].items, pc)
			continue
		}
		if seen[p.index] {
			return false // not adjacent
		}
		seen[p.index] = true
		groups = append(groups, &group{tag: p.index, items: []*patternClause{pc}})
	}
	if dflt != nil && len(dflt.clause.Body) > 0 {
		for _, g := range groups {
			if g == nil {
				continue
			}
			last := g.items[len(g.items)-1]
			if last.clause.Guard != nil || l.restTest(last.pats[0], subject) != nil {
				return false
			}
		}
	}

	// The end of each source case: the start of the next one.
	ends := make(map[*syntax.CaseClause]syntax.Pos)
	for i, pc := range ps.clauses {
		end := s.Rbrace
		if i+1 < len(ps.clauses) {
			end = ps.clauses[i+1].clause.Pos()
		}
		ends[pc.clause] = end
	}

	var clauses []*syntax.CaseClause
	for _, g := range groups {
		if g == nil {
			clauses = append(clauses, dflt.clause)
			continue
		}
		first := g.items[0].clause
		cc := new(syntax.CaseClause)
		cc.SetPos(first.Pos())
		cc.Colon = first.Colon
		l.pos = first.Pos()
		cc.Cases = l.intConst(tagF.typ, int64(g.tag))
		for _, pc := range g.items {
			c := pc.clause
			l.pos = c.Pos()
			end := ends[c]
			p := pc.pats[0]
			then := l.patternBinds(p, subject)
			body := append(append([]syntax.Stmt(nil), c.Body...), l.breakTo(s))
			if c.Guard != nil {
				then = append(then, endBlock(l.ifStmt(c.Guard, body), end))
			} else {
				then = append(then, body...)
			}
			cc.Body = append(cc.Body, endBlock(l.ifStmt(l.restTest(p, subject), then), end))
		}
		clauses = append(clauses, cc)
	}

	l.pos = s.Pos()
	if tmpName != nil {
		s.Init = l.define(tmpName, s.Tag)
	}
	s.Tag = l.expr(subject.sel(ps.subject, tagF, tagIdx))
	s.Body = clauses
	return true
}

// localSubject returns the local variable v if the switch subject e is v
// or *v, and reports whether it is *v.
func (check *Checker) localSubject(e syntax.Expr) (v *Var, deref bool) {
	e = syntax.Unparen(e)
	if op, ok := e.(*syntax.Operation); ok && op.Op == syntax.Mul && op.Y == nil {
		e, deref = syntax.Unparen(op.X), true
	}
	n, ok := e.(*syntax.Name)
	if !ok || check.Uses == nil {
		return nil, false
	}
	v, _ = check.Uses[n].(*Var)
	if v == nil || v.Kind() == PackageVar || v.Kind() == FieldVar {
		return nil, false
	}
	if deref {
		if _, ok := v.typ.Underlying().(*Pointer); !ok {
			return nil, false
		}
	}
	return v, deref
}

func hasGuards(ps patternSwitchStmt) bool {
	for _, pc := range ps.clauses {
		if pc.clause.Guard != nil {
			return true
		}
	}
	return false
}

// restTest returns the test of the pattern p, a variant or union member
// pattern, on the value at x, without the test of the tag: the tests of
// its sub-patterns, or nil if there are none.
func (l *lowerer) restTest(p *pattern, x path) syntax.Expr {
	if p.kind != patVariant {
		return nil
	}
	enum := AsEnumType(p.typ)
	slots := EnumPayloadSlots(enum, p.index)
	var cond syntax.Expr
	for _, el := range p.elems {
		cond = l.and(cond, l.patternTest(el.pat, x.sel(p.typ, enum.fields[slots[el.field]], slots[el.field])))
	}
	return cond
}

// A path is an access path to a part of a matched value: a variable
// followed by field selections.
type path struct {
	v     *Var
	deref bool // the path starts at *v
	steps []pathStep
}

type pathStep struct {
	recv  Type
	f     *Var // nil: the step dereferences a Ref of type recv
	index int
}

// derefStep returns the path *p, for a p of the Ref type recv.
func (p path) derefStep(recv Type) path {
	steps := append(append([]pathStep(nil), p.steps...), pathStep{recv, nil, 0})
	return path{p.v, p.deref, steps}
}

// sel returns the path p.f.
func (p path) sel(recv Type, f *Var, index int) path {
	steps := append(append([]pathStep(nil), p.steps...), pathStep{recv, f, index})
	return path{p.v, p.deref, steps}
}

// expr returns a new expression for the path p.
func (l *lowerer) expr(p path) syntax.Expr {
	var x syntax.Expr = l.use(p.v)
	if p.deref {
		op := new(syntax.Operation)
		op.SetPos(l.pos)
		op.Op = syntax.Mul
		op.X = x
		l.check.recordTypeAndValue(op, variable, p.v.typ.Underlying().(*Pointer).base, nil)
		x = op
	}
	for _, st := range p.steps {
		if st.f == nil {
			op := new(syntax.Operation)
			op.SetPos(l.pos)
			op.Op = syntax.Mul
			op.X = x
			l.check.recordTypeAndValue(op, variable, refBase(st.recv), nil)
			x = op
			continue
		}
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

	case patDeref:
		// A nil Ref (the zero value of a Ref field) matches nothing.
		notNil := l.binary(syntax.Neq, l.expr(x), l.nilOf(p.typ), Typ[Bool])
		return l.and(notNil, l.patternTest(p.elems[0].pat, x.derefStep(p.typ)))

	case patVariant:
		enum := AsEnumType(p.typ)
		tag := enumTagField(enum)
		cond := syntax.Expr(l.binary(syntax.Eql, l.expr(x.sel(p.typ, tag, EnumTagIndex(enum))), l.intConst(tag.typ, int64(p.index)), Typ[Bool]))
		slots := EnumPayloadSlots(enum, p.index)
		for _, el := range p.elems {
			px := x.sel(p.typ, enum.fields[slots[el.field]], slots[el.field])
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

	case patDeref:
		return l.patternBinds(p.elems[0].pat, x.derefStep(p.typ))

	case patVariant:
		enum := AsEnumType(p.typ)
		slots := EnumPayloadSlots(enum, p.index)
		var list []syntax.Stmt
		for _, el := range p.elems {
			px := x.sel(p.typ, enum.fields[slots[el.field]], slots[el.field])
			list = append(list, l.patternBinds(el.pat, px)...)
		}
		return list
	}
	return nil
}
