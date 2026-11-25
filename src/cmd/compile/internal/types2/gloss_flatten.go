// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file lowers the Gloss expressions that need statements, switch
// expressions and x?, by flattening the statements containing them: the
// statements computing such an expression are emitted before the
// statement, and the expression is replaced by a temporary holding its
// value.
//
// Go evaluates function calls, method calls, and receive operations in
// lexical left-to-right order. To preserve that order, the operands with
// such operations that are evaluated before a flattened expression are
// evaluated into temporaries first. The right operand of && and || is
// evaluated only if needed.

package types2

import (
	"cmd/compile/internal/syntax"

	. "internal/types/errors"
)

// flattenGloss lowers the switch expressions and x? expressions in the
// function bodies of files.
func (check *Checker) flattenGloss(files []*syntax.File) {
	if len(check.tries) == 0 && len(check.chains) == 0 && len(check.coalesces) == 0 && len(check.switchExprs) == 0 && len(check.goResults) == 0 && len(check.todos) == 0 && len(check.echos) == 0 && len(check.loopCalls) == 0 {
		return
	}
	var bodies []*syntax.BlockStmt
	for _, file := range files {
		syntax.Inspect(file, func(n syntax.Node) bool {
			switch n := n.(type) {
			case *syntax.FuncDecl:
				if n.Body != nil {
					bodies = append(bodies, n.Body)
				}
			case *syntax.FuncLit:
				if !check.expandedFns[n] { // see gloss_loops.go
					bodies = append(bodies, n.Body)
				}
			}
			return true
		})
	}
	for _, body := range bodies {
		if check.containsFlattened(body) {
			body.List = check.flattenList(body.List)
		}
	}
}

// containsFlattened reports whether the syntax tree n contains an
// expression to flatten, not counting nested function literals.
func (check *Checker) containsFlattened(n syntax.Node) bool {
	if n == nil {
		return false
	}
	found := false
	syntax.Inspect(n, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.TryExpr, *syntax.SwitchExpr, *syntax.TodoExpr, *syntax.EchoExpr, *syntax.ChainExpr:
			found = true
		case *syntax.Operation:
			if isCoalesce(n) {
				found = true
			}
		case *syntax.Name:
			if _, ok := check.todos[n]; ok {
				found = true
			}
		case *syntax.CallExpr:
			if check.goResults[n] != nil {
				found = true
			}
			if _, ok := check.echos[n]; ok {
				found = true
			}
			if check.loopCalls[n] != nil {
				found = true
			}
		case *syntax.FuncLit:
			return false
		}
		return !found
	})
	return found
}

// hasSideEffects reports whether evaluating e may call a function or
// receive from a channel (not counting nested function literals).
func hasSideEffects(e syntax.Expr) bool {
	found := false
	syntax.Inspect(e, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.CallExpr, *syntax.TryExpr, *syntax.SwitchExpr:
			found = true
		case *syntax.Operation:
			if n.Op == syntax.Recv && n.Y == nil {
				found = true
			}
		case *syntax.FuncLit:
			return false
		}
		return !found
	})
	return found
}

// exprType returns the recorded type of e.
func (check *Checker) exprType(e syntax.Expr) Type {
	if check.Types != nil {
		if tv, ok := check.Types[e]; ok {
			return tv.Type
		}
	}
	if t, ok := e.GetTypeInfo().Type.(Type); ok {
		return t
	}
	panic("no type recorded for " + syntax.String(e))
}

// flattenList flattens the statements of list.
func (check *Checker) flattenList(list []syntax.Stmt) []syntax.Stmt {
	var out []syntax.Stmt
	for _, s := range list {
		out = append(out, check.flattenStmt(s)...)
	}
	return out
}

// flattenStmt flattens the statement s and returns the statements
// replacing it.
func (check *Checker) flattenStmt(s syntax.Stmt) []syntax.Stmt {
	list := check.flattenStmt1(s)
	if len(list) > 1 {
		// The statements executed before s open their scopes at s.
		clampScopes(list[:len(list)-1], s.Pos())
	}
	return list
}

// clampScopes sets the positions at which the statements of list open and
// close scopes to pos, so that scope positions remain monotonic (as
// required for debug information) when the statements are moved.
func clampScopes(list []syntax.Stmt, pos syntax.Pos) {
	for _, s := range list {
		syntax.Inspect(s, func(n syntax.Node) bool {
			switch n := n.(type) {
			case *syntax.FuncLit:
				return false
			case *syntax.BlockStmt:
				n.SetPos(pos)
				n.Rbrace = pos
			case *syntax.IfStmt, *syntax.ForStmt, *syntax.CaseClause, *syntax.CommClause:
				n.SetPos(pos)
			case *syntax.SwitchStmt:
				n.SetPos(pos)
				n.Rbrace = pos
			case *syntax.SelectStmt:
				n.SetPos(pos)
				n.Rbrace = pos
			}
			return true
		})
	}
}

func (check *Checker) flattenStmt1(s syntax.Stmt) []syntax.Stmt {
	f := &flattener{l: &lowerer{check, s.Pos()}}
	switch s := s.(type) {
	case *syntax.BlockStmt:
		s.List = check.flattenList(s.List)

	case *syntax.LabeledStmt:
		list := check.flattenStmt(s.Stmt)
		s.Stmt = list[len(list)-1]
		return append(list[:len(list)-1], s)

	case *syntax.ExprStmt:
		if !check.containsFlattened(s.X) {
			break
		}
		x := f.expr(s.X)
		_, isTodo := check.todos[syntax.Unparen(s.X)]
		_, isEcho := check.echos[syntax.Unparen(s.X)]
		if c, ok := syntax.Unparen(s.X).(*syntax.CallExpr); ok && check.loopCalls[c] != nil {
			isEcho = true // the value, if any, is not used
		}
		switch syntax.Unparen(s.X).(type) {
		case *syntax.TryExpr, *syntax.SwitchExpr, *syntax.ChainExpr:
			isTodo = true
		}
		if isTodo || isEcho {
			// The value is not used.
			_ = x
			return f.out
		}
		s.X = x

	case *syntax.AssignStmt:
		if !check.containsFlattened(s.Lhs) && !check.containsFlattened(s.Rhs) {
			break
		}
		if s.Op != syntax.Def {
			lhs := syntax.UnpackListExpr(s.Lhs)
			for _, x := range lhs {
				f.lhs(x)
			}
		}
		if s.Rhs != nil {
			s.Rhs = f.exprList(s.Rhs)
		}

	case *syntax.ReturnStmt:
		if check.containsFlattened(s.Results) {
			s.Results = f.exprList(s.Results)
		}

	case *syntax.DeclStmt:
		for _, d := range s.DeclList {
			if d, ok := d.(*syntax.VarDecl); ok && check.containsFlattened(d.Values) {
				d.Values = f.exprList(d.Values)
			}
		}

	case *syntax.SendStmt:
		if check.containsFlattened(s.Chan) || check.containsFlattened(s.Value) {
			f.children(&s.Chan, &s.Value)
		}

	case *syntax.CallStmt:
		if check.containsFlattened(s.Call) {
			if call, ok := s.Call.(*syntax.CallExpr); ok {
				f.call(call)
			} else {
				s.Call = f.expr(s.Call)
			}
		}

	case *syntax.IfStmt:
		var pre []syntax.Stmt
		if s.Init != nil && check.containsFlattened(s.Init) {
			list := check.flattenStmt(s.Init)
			pre, s.Init = list[:len(list)-1], list[len(list)-1].(syntax.SimpleStmt)
		}
		if check.containsFlattened(s.Cond) {
			if s.Init != nil {
				// The condition is evaluated after the init statement.
				pre = append(pre, s.Init)
				s.Init = nil
			}
			s.Cond = f.expr(s.Cond)
			pre = append(pre, f.out...)
		}
		s.Then.List = check.flattenList(s.Then.List)
		switch e := s.Else.(type) {
		case *syntax.BlockStmt:
			e.List = check.flattenList(e.List)
		case *syntax.IfStmt:
			if list := check.flattenStmt(e); len(list) > 1 {
				b := f.l.block(list)
				b.SetPos(e.Pos())
				b.Rbrace = syntax.EndPos(e)
				s.Else = b
			}
		}
		return append(pre, s)

	case *syntax.ForStmt:
		var pre []syntax.Stmt
		if r, ok := s.Init.(*syntax.RangeClause); ok {
			if check.containsFlattened(r.X) {
				r.X = f.expr(r.X)
				pre = f.out
			}
		} else if s.Init != nil && check.containsFlattened(s.Init) {
			list := check.flattenStmt(s.Init)
			pre, s.Init = list[:len(list)-1], list[len(list)-1].(syntax.SimpleStmt)
		}
		if s.Post != nil && check.containsFlattened(s.Post) {
			check.error(s.Post, InvalidCall, "switch expressions and ? are not supported in the post statement of a for loop")
		}
		s.Body.List = check.flattenList(s.Body.List)
		if check.containsFlattened(s.Cond) {
			// for init; cond; post { body } becomes
			// for init; ; post { pre; if !cond { break }; body }
			cf := &flattener{l: f.l}
			cond := cf.expr(s.Cond)
			not := new(syntax.Operation)
			not.SetPos(s.Pos())
			not.Op = syntax.Not
			not.X = cond
			check.recordTypeAndValue(not, value, Typ[Bool], nil)
			brk := f.l.ifStmt(not, []syntax.Stmt{f.l.breakTo(s)})
			s.Cond = nil
			pre := append(cf.out, brk)
			clampScopes(pre, s.Body.Pos())
			s.Body.List = append(pre, s.Body.List...)
		}
		return append(pre, s)

	case *syntax.SwitchStmt:
		var pre []syntax.Stmt
		if s.Init != nil && check.containsFlattened(s.Init) {
			list := check.flattenStmt(s.Init)
			pre, s.Init = list[:len(list)-1], list[len(list)-1].(syntax.SimpleStmt)
		}
		if s.Tag != nil && check.containsFlattened(s.Tag) {
			if s.Init != nil {
				pre = append(pre, s.Init)
				s.Init = nil
			}
			if g, ok := s.Tag.(*syntax.TypeSwitchGuard); ok {
				g.X = f.expr(g.X)
			} else {
				s.Tag = f.expr(s.Tag)
			}
			pre = append(pre, f.out...)
		}
		for _, c := range s.Body {
			if check.containsFlattened(c.Cases) {
				check.error(c.Cases, InvalidCall, "switch expressions and ? are not supported in case expressions")
			}
			c.Body = check.flattenList(c.Body)
		}
		return append(pre, s)

	case *syntax.SelectStmt:
		for _, c := range s.Body {
			if check.containsFlattened(c.Comm) {
				check.error(c.Comm, InvalidCall, "switch expressions and ? are not supported in select cases")
			}
			c.Body = check.flattenList(c.Body)
		}
	}
	return append(f.out, s)
}

// A flattener flattens the expressions of one statement.
type flattener struct {
	l   *lowerer
	out []syntax.Stmt // statements to execute before the statement
}

// temp evaluates x into a new temporary and returns a reference to it.
func (f *flattener) temp(x syntax.Expr) syntax.Expr {
	v, n := f.l.newVar(".t", f.l.check.exprType(x))
	f.out = append(f.out, f.l.define(n, x))
	return f.l.use(v)
}

// exprList flattens the expression list x.
func (f *flattener) exprList(x syntax.Expr) syntax.Expr {
	if l, ok := x.(*syntax.ListExpr); ok {
		ps := make([]*syntax.Expr, len(l.ElemList))
		for i := range l.ElemList {
			ps[i] = &l.ElemList[i]
		}
		f.children(ps...)
		return l
	}
	return f.expr(x)
}

// children flattens the expressions *ps in evaluation order. Expressions
// with side effects that are evaluated before the last expression to
// flatten are evaluated into temporaries.
func (f *flattener) children(ps ...*syntax.Expr) {
	last := -1
	for i, p := range ps {
		if *p != nil && f.l.check.containsFlattened(*p) {
			last = i
		}
	}
	for i, p := range ps {
		if *p == nil || i > last {
			continue
		}
		*p = f.expr(*p)
		if i < last && hasSideEffects(*p) {
			*p = f.temp(*p)
		}
	}
}

// call flattens the call c.
func (f *flattener) call(c *syntax.CallExpr) {
	ps := []*syntax.Expr{&c.Fun}
	for i := range c.ArgList {
		ps = append(ps, &c.ArgList[i])
	}
	f.children(ps...)
}

// lhs flattens the operands of the assigned expression x.
func (f *flattener) lhs(x syntax.Expr) {
	switch x := syntax.Unparen(x).(type) {
	case *syntax.IndexExpr:
		f.children(&x.X, &x.Index)
	case *syntax.SelectorExpr:
		f.lhs(x.X)
	case *syntax.Operation:
		if x.Op == syntax.Mul && x.Y == nil { // *p
			f.children(&x.X)
		}
	}
}

// keepUnpack records that the expression replacing old is destructured if
// old was (a, b := switch ... or a, b := f()?), and returns it.
func (f *flattener) keepUnpack(old, new syntax.Expr) syntax.Expr {
	if m := f.l.check.TupleUnpacks; m != nil && m[old] {
		m[new] = true
	}
	return new
}

// expr flattens the expression e and returns the expression replacing it.
func (f *flattener) expr(e syntax.Expr) syntax.Expr {
	if e == nil || !f.l.check.containsFlattened(e) {
		return e
	}
	if _, ok := f.l.check.todos[e]; ok {
		return f.todo(e)
	}
	if arg, ok := f.l.check.echos[e]; ok {
		return f.keepUnpack(e, f.echo(e, arg))
	}
	if c, ok := e.(*syntax.CallExpr); ok {
		if lc := f.l.check.loopCalls[c]; lc != nil {
			return f.loop(c, lc)
		}
	}
	switch e := e.(type) {
	case *syntax.TryExpr:
		return f.keepUnpack(e, f.try(e))
	case *syntax.SwitchExpr:
		return f.keepUnpack(e, f.switchExpr(e))
	case *syntax.ChainExpr:
		return f.keepUnpack(e, f.chain(e))
	case *syntax.ParenExpr:
		e.X = f.expr(e.X)
	case *syntax.Operation:
		if isCoalesce(e) {
			return f.keepUnpack(e, f.coalesce(e))
		}
		if e.Y == nil {
			e.X = f.expr(e.X)
			break
		}
		if (e.Op == syntax.AndAnd || e.Op == syntax.OrOr) && f.l.check.containsFlattened(e.Y) {
			return f.shortCircuit(e)
		}
		f.children(&e.X, &e.Y)
	case *syntax.CallExpr:
		f.call(e)
		if typ := f.l.check.goResults[e]; typ != nil {
			return f.keepUnpack(e, f.goResult(e, typ))
		}
	case *syntax.SelectorExpr:
		e.X = f.expr(e.X)
	case *syntax.IndexExpr:
		f.children(&e.X, &e.Index)
	case *syntax.SliceExpr:
		f.children(&e.X, &e.Index[0], &e.Index[1], &e.Index[2])
	case *syntax.AssertExpr:
		e.X = f.expr(e.X)
	case *syntax.KeyValueExpr:
		f.children(&e.Key, &e.Value)
	case *syntax.CompositeLit:
		ps := make([]*syntax.Expr, len(e.ElemList))
		for i := range e.ElemList {
			ps[i] = &e.ElemList[i]
		}
		f.children(ps...)
	case *syntax.TupleExpr:
		ps := make([]*syntax.Expr, len(e.ElemList))
		for i := range e.ElemList {
			ps[i] = &e.ElemList[i]
		}
		f.children(ps...)
	case *syntax.ListExpr:
		return f.exprList(e)
	case *syntax.SpreadExpr:
		e.X = f.expr(e.X)
	case *syntax.AutoCastExpr:
		e.X = f.expr(e.X)
	case *syntax.TransmuteExpr:
		e.X = f.expr(e.X)
	default:
		f.l.check.errorf(e, InvalidCall, "switch expressions and ? are not supported in %s", syntax.String(e))
	}
	return e
}

// shortCircuit flattens x && y or x || y, where y contains expressions to
// flatten, to
//
//	t := x
//	if t {     // !t for ||
//		...
//		t = y
//	}
//
// and returns t.
func (f *flattener) shortCircuit(e *syntax.Operation) syntax.Expr {
	l := f.l
	x := f.expr(e.X)
	v, n := l.newVar(".t", Typ[Bool])
	f.out = append(f.out, l.define(n, x))

	yf := &flattener{l: l}
	y := yf.expr(e.Y)
	assign := new(syntax.AssignStmt)
	assign.SetPos(e.Pos())
	assign.Lhs = l.use(v)
	assign.Rhs = y
	var cond syntax.Expr = l.use(v)
	if e.Op == syntax.OrOr {
		not := new(syntax.Operation)
		not.SetPos(e.Pos())
		not.Op = syntax.Not
		not.X = cond
		l.check.recordTypeAndValue(not, value, Typ[Bool], nil)
		cond = not
	}
	f.out = append(f.out, l.ifStmt(cond, append(yf.out, assign)))
	return l.use(v)
}

// try flattens x? to
//
//	t := x
//	if t is the Err (or None) variant {
//		return the Err value (or None)
//	}
//
// and returns the value of t's Ok (or Some) variant.
func (f *flattener) try(e *syntax.TryExpr) syntax.Expr {
	l := f.l
	check := l.check
	info := check.tries[e]
	if c, ok := syntax.Unparen(e.X).(*syntax.CallExpr); ok && check.goResults[c] != nil && !info.option {
		return f.tryGoResult(e, c, info)
	}
	x := f.expr(e.X)
	tv, tn := l.newVar(".t", info.typ)
	f.out = append(f.out, l.define(tn, x))
	t := path{v: tv}

	if info.isError {
		// if t != nil { return ... t }
		ret := f.tryReturn(info, l.use(tv), e.Pos())
		f.out = append(f.out, l.ifStmt(l.binary(syntax.Neq, l.use(tv), l.nilOf(info.typ), Typ[Bool]), []syntax.Stmt{ret}))
		return nil
	}

	enum := AsEnumType(info.typ)
	tag := enumTagField(enum)
	cond := l.binary(syntax.Eql, l.expr(t.sel(info.typ, tag, EnumTagIndex(enum))), l.intConst(tag.typ, int64(info.failIdx)), Typ[Bool])

	var errVal syntax.Expr
	if !info.option {
		errVal = l.expr(payloadField(t, info.typ, info.failIdx, 0))
	}
	ret := f.tryReturn(info, errVal, e.Pos())
	f.out = append(f.out, l.ifStmt(cond, []syntax.Stmt{ret}))

	return l.expr(payloadField(t, info.typ, info.okIndex, 0))
}

// tryGoResult flattens f()?, where f is a Go function returning
// (..., error) used as a Result, without constructing the Result:
//
//	r1, ..., err := f()
//	if err != nil { return ... err }
//
// and returns r1 (or the tuple of r1, ...).
func (f *flattener) tryGoResult(e *syntax.TryExpr, c *syntax.CallExpr, info *tryInfo) syntax.Expr {
	l := f.l
	f.call(c)
	results := l.check.exprType(c).(*Tuple)
	n := results.Len()
	lhs := new(syntax.ListExpr)
	lhs.SetPos(c.Pos())
	vars := make([]*Var, n)
	for i := range n {
		v, name := l.newVar(".r", results.At(i).typ)
		vars[i] = v
		lhs.ElemList = append(lhs.ElemList, name)
	}
	f.out = append(f.out, l.define2(lhs, c))
	errv := vars[n-1]
	ret := f.tryReturn(info, l.use(errv), e.Pos())
	f.out = append(f.out, l.ifStmt(l.binary(syntax.Neq, l.use(errv), l.nilOf(errv.typ), Typ[Bool]), []syntax.Stmt{ret}))
	if n == 2 {
		return l.use(vars[0])
	}
	tup := new(syntax.TupleExpr)
	tup.SetPos(c.Pos())
	for _, v := range vars[:n-1] {
		tup.ElemList = append(tup.ElemList, l.use(v))
	}
	typ := l.check.goResults[c]
	l.check.recordTypeAndValue(tup, value, variantElem(typ, enumVariantIndex(AsEnumType(typ), "Ok")), nil)
	return tup
}

// variantValue returns an expression constructing the variant name of the
// enum type typ, with the payload elem (nil for a unit variant).
func (l *lowerer) variantValue(typ Type, name string, elem syntax.Expr) syntax.Expr {
	index := enumVariantIndex(AsEnumType(typ), name)
	sel := new(syntax.ImplicitSelector)
	sel.SetPos(l.pos)
	sel.Sel = syntax.NewName(l.pos, name)
	var x syntax.Expr = sel
	if elem != nil {
		call := new(syntax.CallExpr)
		call.SetPos(l.pos)
		call.Fun = sel
		call.ArgList = []syntax.Expr{elem}
		x = call
	}
	l.check.recordTypeAndValue(x, value, typ, nil)
	l.check.recordVariant(x, index)
	return x
}

// switchExpr flattens the switch expression e to
//
//	var t T
//	switch init; tag {
//	case ...:
//		t = value
//	...
//	}
//
// (lowering the switch statement if it is a pattern switch) and returns t.
func (f *flattener) switchExpr(e *syntax.SwitchExpr) syntax.Expr {
	l := f.l
	check := l.check
	info := check.switchExprs[e]

	tv, tn := l.newVar(".sw", info.typ)
	decl := new(syntax.VarDecl)
	decl.SetPos(e.Pos())
	decl.NameList = []*syntax.Name{tn}
	ds := new(syntax.DeclStmt)
	ds.SetPos(e.Pos())
	ds.DeclList = []syntax.Decl{decl}
	f.out = append(f.out, ds)

	s := new(syntax.SwitchStmt)
	s.SetPos(e.Pos())
	s.Init = e.Init
	s.Tag = e.Tag
	s.Body = e.Body
	s.Rbrace = e.Rbrace
	for _, c := range e.Body {
		assign := new(syntax.AssignStmt)
		assign.SetPos(c.Value.Pos())
		assign.Lhs = l.use(tv)
		assign.Rhs = c.Value
		c.Body = []syntax.Stmt{assign}
		c.Value = nil
	}
	if info.ps != nil {
		check.lowerPatternSwitch(patternSwitchStmt{s, info.ps})
	}
	f.out = append(f.out, check.flattenStmt(s)...)
	return l.use(tv)
}

// tryReturn returns the statement returning from the function after x?
// failed with the error errVal (nil for an Option). It emits the
// declarations of the zero values to return, if any.
func (f *flattener) tryReturn(info *tryInfo, errVal syntax.Expr, pos syntax.Pos) *syntax.ReturnStmt {
	l := f.l
	ret := new(syntax.ReturnStmt)
	ret.SetPos(pos)
	switch {
	case info.goError:
		// return zero, ..., err
		res := info.results
		list := new(syntax.ListExpr)
		list.SetPos(pos)
		for i := range res.Len() - 1 {
			zv, zn := l.newVar(".zero", res.At(i).typ)
			decl := new(syntax.VarDecl)
			decl.SetPos(pos)
			decl.NameList = []*syntax.Name{zn}
			ds := new(syntax.DeclStmt)
			ds.SetPos(pos)
			ds.DeclList = []syntax.Decl{decl}
			f.out = append(f.out, ds)
			list.ElemList = append(list.ElemList, l.use(zv))
		}
		list.ElemList = append(list.ElemList, errVal)
		if len(list.ElemList) == 1 {
			ret.Results = errVal
		} else {
			ret.Results = list
		}
	case info.option:
		ret.Results = l.variantValue(info.result, "None", nil)
	default:
		ret.Results = l.variantValue(info.result, "Err", errVal)
	}
	return ret
}

// nilOf returns nil of type typ.
func (l *lowerer) nilOf(typ Type) syntax.Expr {
	n := syntax.NewName(l.pos, "nil")
	l.check.recordUse(n, Universe.Lookup("nil"))
	l.check.recordTypeAndValue(n, value, typ, nil)
	return n
}

// goResult flattens the call c, whose results (..., error) are used as the
// Result typ, to
//
//	t0, ..., err := c
//	var r typ
//	if err != nil {
//		r = Err(err)
//	} else {
//		r = Ok(t0) // or Ok((t0, ...)) for several values
//	}
//
// and returns r.
func (f *flattener) goResult(c *syntax.CallExpr, typ Type) syntax.Expr {
	l := f.l
	results := l.check.exprType(c).(*Tuple)
	n := results.Len()

	lhs := new(syntax.ListExpr)
	lhs.SetPos(c.Pos())
	vars := make([]*Var, n)
	for i := range n {
		v, name := l.newVar(".r", results.At(i).typ)
		vars[i] = v
		lhs.ElemList = append(lhs.ElemList, name)
	}
	f.out = append(f.out, l.define2(lhs, c))

	rv, rn := l.newVar(".res", typ)
	decl := new(syntax.VarDecl)
	decl.SetPos(c.Pos())
	decl.NameList = []*syntax.Name{rn}
	ds := new(syntax.DeclStmt)
	ds.SetPos(c.Pos())
	ds.DeclList = []syntax.Decl{decl}
	f.out = append(f.out, ds)

	errv := vars[n-1]
	var okVal syntax.Expr
	if n == 2 {
		okVal = l.use(vars[0])
	} else {
		tup := new(syntax.TupleExpr)
		tup.SetPos(c.Pos())
		for _, v := range vars[:n-1] {
			tup.ElemList = append(tup.ElemList, l.use(v))
		}
		l.check.recordTypeAndValue(tup, value, variantElem(typ, enumVariantIndex(AsEnumType(typ), "Ok")), nil)
		okVal = tup
	}
	assign := func(x syntax.Expr) *syntax.AssignStmt {
		s := new(syntax.AssignStmt)
		s.SetPos(c.Pos())
		s.Lhs = l.use(rv)
		s.Rhs = x
		return s
	}
	ifs := new(syntax.IfStmt)
	ifs.SetPos(c.Pos())
	ifs.Cond = l.binary(syntax.Neq, l.use(errv), l.nilOf(errv.typ), Typ[Bool])
	ifs.Then = l.block([]syntax.Stmt{assign(l.variantValue(typ, "Err", l.use(errv)))})
	ifs.Else = l.block([]syntax.Stmt{assign(l.variantValue(typ, "Ok", okVal))})
	f.out = append(f.out, ifs)
	return l.use(rv)
}
