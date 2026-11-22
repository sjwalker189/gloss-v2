// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements the expansion of calls of the prelude's slice
// methods with arrow function arguments into loops:
//
//	n := xs.Filter(x => x > 0).Map(x => x * 2)
//
// becomes (with the receiver evaluated once, into a temporary)
//
//	t1 := make(List[int], 0, len(xs))
//	for _, x := range xs {
//		if x > 0 {
//			t1 = append(t1, x)
//		}
//	}
//	t2 := make(List[int], len(t1))
//	for i, x := range t1 {
//		t2[i] = x * 2
//	}
//	n := t2
//
// The arrow functions' bodies run in the loops, in the same order as the
// calls would run them, so the expansion doesn't change behavior. It saves
// compiling a closure for each arrow function: the inliner already
// inlines these calls and the arrow functions, but each arrow function
// was still compiled on its own, which made idiomatic Gloss compile about
// twice as slowly as the equivalent Go loops.

package types2

import (
	"cmd/compile/internal/syntax"
	"go/constant"
)

// A loopCall is a call of a prelude slice method that is expanded into a
// loop.
type loopCall struct {
	method string
	fns    []*syntax.FuncLit // the arrow function arguments
	init   syntax.Expr       // the initial accumulator of Reduce

	// For a call of a terminal method of a lazy sequence (Seq.Reduce,
	// ForEach, Collect): the stages of the chain it consumes and its
	// source.
	seq *seqChain
}

// A seqChain is a chain of lazy sequence stages, s.Iter().Filter(f).Map(g)
// or q.Take(n)..., consumed by a terminal method call.
type seqChain struct {
	base      syntax.Expr // the slice s (fromSlice) or the sequence q
	fromSlice bool
	stages    []seqStage
}

type seqStage struct {
	kind string // Filter, Map or Take
	call *syntax.CallExpr
	fn   *syntax.FuncLit // Filter, Map
	n    syntax.Expr     // Take
}

// loopMethods lists the expandable methods of the prelude's Slice type and
// the number of parameters of their function argument.
var loopMethods = map[string]int{
	"Map":       1,
	"MapIndex":  2,
	"Filter":    1,
	"Reduce":    2,
	"FlatMap":   1,
	"ForEach":   2,
	"Find":      1,
	"FindIndex": 1,
	"Any":       1,
	"All":       1,
	"Count":     1,
}

// findLoopCalls records the calls in files that can be expanded into
// loops.
func (check *Checker) findLoopCalls(files []*syntax.File) {
	if check.Selections == nil || check.Defs == nil {
		return
	}
	for _, file := range files {
		syntax.Inspect(file, func(n syntax.Node) bool {
			if call, ok := n.(*syntax.CallExpr); ok {
				if lc := check.loopCallOf(call); lc != nil {
					if check.loopCalls == nil {
						check.loopCalls = make(map[*syntax.CallExpr]*loopCall)
					}
					check.loopCalls[call] = lc
					if check.expandedFns == nil {
						check.expandedFns = make(map[*syntax.FuncLit]bool)
					}
					for _, fn := range lc.fns {
						check.expandedFns[fn] = true
					}
				}
			}
			return true
		})
	}
}

// loopCallOf returns the loopCall for call, or nil if call is not a call
// of an expandable prelude method with arrow functions that can be
// expanded.
func (check *Checker) loopCallOf(call *syntax.CallExpr) *loopCall {
	if call.HasDots {
		return nil
	}
	sel, ok := call.Fun.(*syntax.SelectorExpr)
	if !ok {
		return nil
	}
	s := check.Selections[sel]
	if s == nil || s.Kind() != MethodVal {
		return nil
	}
	f, _ := s.Obj().(*Func)
	if f == nil || f.pkg == nil || f.pkg.path != "gloss/core" {
		return nil
	}
	rt, _ := deref(f.typ.(*Signature).Recv().Type())
	named, _ := Unalias(rt).(*Named)
	if named == nil {
		return nil
	}
	if named.Origin().obj.name == "Seq" {
		return check.seqCallOf(call, sel, f)
	}
	if named.Origin().obj.name != "List" {
		return nil
	}
	if lc := check.fusedListCall(call, sel, f); lc != nil {
		return lc
	}
	nparams, ok := loopMethods[f.name]
	if !ok {
		return nil
	}
	lc := &loopCall{method: f.name}
	args := call.ArgList
	if f.name == "Reduce" {
		if len(args) != 2 {
			return nil
		}
		lc.init = args[1]
		args = args[:1]
	}
	if len(args) != 1 {
		return nil
	}
	fn, ok := syntax.Unparen(args[0]).(*syntax.FuncLit)
	if !ok || !fn.Arrow || len(fn.Type.ParamList) > nparams || fn.Body == nil || len(fn.Body.List) != 1 {
		return nil
	}
	switch st := fn.Body.List[0].(type) {
	case *syntax.ReturnStmt:
		if st.Results == nil {
			return nil
		}
		if _, ok := st.Results.(*syntax.ListExpr); ok {
			return nil
		}
	case *syntax.ExprStmt:
		if f.name != "ForEach" {
			return nil
		}
	default:
		return nil
	}
	// A ? in the body would return from the arrow function, which the
	// loop can't express.
	if containsTry(fn.Body) {
		return nil
	}
	lc.fns = []*syntax.FuncLit{fn}
	return lc
}

// expandableArrow returns the arrow function arg if it can be expanded
// into a loop: it has at most nparams parameters and its body is a single
// return statement (or, if stmt, an expression statement) without ?.
func expandableArrow(arg syntax.Expr, nparams int, stmt bool) *syntax.FuncLit {
	fn, ok := syntax.Unparen(arg).(*syntax.FuncLit)
	if !ok || !fn.Arrow || len(fn.Type.ParamList) > nparams || fn.Body == nil || len(fn.Body.List) != 1 {
		return nil
	}
	switch st := fn.Body.List[0].(type) {
	case *syntax.ReturnStmt:
		if st.Results == nil {
			return nil
		}
		if _, ok := st.Results.(*syntax.ListExpr); ok {
			return nil
		}
	case *syntax.ExprStmt:
		if !stmt {
			return nil
		}
	default:
		return nil
	}
	if containsTry(fn.Body) {
		return nil
	}
	return fn
}

// preludeMethod returns the prelude method of type name (Slice or Seq)
// called by call, or nil.
func (check *Checker) preludeMethod(call *syntax.CallExpr, typeName string) (*syntax.SelectorExpr, *Func) {
	sel, ok := call.Fun.(*syntax.SelectorExpr)
	if !ok || call.HasDots {
		return nil, nil
	}
	s := check.Selections[sel]
	if s == nil || s.Kind() != MethodVal {
		return nil, nil
	}
	f, _ := s.Obj().(*Func)
	if f == nil || f.pkg == nil || f.pkg.path != "gloss/core" {
		return nil, nil
	}
	rt, _ := deref(f.typ.(*Signature).Recv().Type())
	if named, _ := Unalias(rt).(*Named); named == nil || named.Origin().obj.name != typeName {
		return nil, nil
	}
	return sel, f
}

// seqCallOf returns the loopCall for call, a call of the method f of a lazy
// sequence, if it is a terminal method consuming a chain of expandable
// stages.
func (check *Checker) seqCallOf(call *syntax.CallExpr, sel *syntax.SelectorExpr, f *Func) *loopCall {
	lc := &loopCall{method: f.name, seq: new(seqChain)}
	switch f.name {
	case "Reduce":
		if len(call.ArgList) != 2 {
			return nil
		}
		fn := expandableArrow(call.ArgList[0], 2, false)
		if fn == nil {
			return nil
		}
		lc.fns, lc.init = []*syntax.FuncLit{fn}, call.ArgList[1]
	case "ForEach":
		if len(call.ArgList) != 1 {
			return nil
		}
		fn := expandableArrow(call.ArgList[0], 1, true)
		if fn == nil {
			return nil
		}
		lc.fns = []*syntax.FuncLit{fn}
	case "Collect":
		if len(call.ArgList) != 0 {
			return nil
		}
	default:
		return nil
	}
	// Collect the stages, from the terminal back to the source.
	recv := syntax.Unparen(sel.X)
	for {
		c, ok := recv.(*syntax.CallExpr)
		if !ok {
			break
		}
		if s, m := check.preludeMethod(c, "Seq"); m != nil {
			st := seqStage{kind: m.name, call: c}
			switch m.name {
			case "Filter", "Map":
				if len(c.ArgList) != 1 {
					return nil
				}
				if st.fn = expandableArrow(c.ArgList[0], 1, false); st.fn == nil {
					return nil
				}
			case "Take":
				if len(c.ArgList) != 1 {
					return nil
				}
				st.n = c.ArgList[0]
			default:
				return nil
			}
			lc.seq.stages = append([]seqStage{st}, lc.seq.stages...)
			lc.fns = append(lc.fns, st.fn)
			recv = syntax.Unparen(s.X)
			continue
		}
		if s, m := check.preludeMethod(c, "List"); m != nil && m.name == "Iter" && len(c.ArgList) == 0 {
			lc.seq.base, lc.seq.fromSlice = s.X, true
			return lc
		}
		break
	}
	lc.seq.base = recv
	return lc
}

// seqElem returns the element type of the lazy sequence type t
// (func(yield func(T) bool)).
func seqElem(t Type) Type {
	if s, ok := t.Underlying().(*Slice); ok {
		return s.elem // a List, in a fused chain (see fusedListCall)
	}
	sig := t.Underlying().(*Signature)
	return sig.params.vars[0].typ.Underlying().(*Signature).params.vars[0].typ
}

// seqLoop expands the call e of a terminal method of a lazy sequence
// chain (see loopCall) into a single loop, appended to f.out, and returns
// the expression for its result (nil for ForEach). The stages run for each
// element in turn, as the lazy sequence would run them.
func (f *flattener) seqLoop(e *syntax.CallExpr, lc *loopCall) syntax.Expr {
	l := f.l
	check := l.check
	chain := lc.seq

	// Evaluate the source, then the arguments of the stages and of the
	// terminal call, in order.
	base := f.temp(f.expr(chain.base))
	type take struct{ n, i *Var }
	takes := make(map[int]take)
	var takeOrder []take
	for k, st := range chain.stages {
		if st.kind == "Take" {
			n := f.temp(f.expr(st.n))
			l.pos = st.call.Pos()
			iv, iname := l.newVar(".taken", Typ[Int])
			f.out = append(f.out, l.define(iname, l.intConst(Typ[Int], 0)))
			t := take{check.Uses[n.(*syntax.Name)].(*Var), iv}
			takes[k] = t
			takeOrder = append(takeOrder, t)
		}
	}
	l.pos = e.Pos()
	res := check.exprType(e)
	var acc *Var
	var out *Var
	switch lc.method {
	case "Reduce":
		init := f.expr(lc.init)
		fn := lc.fns[0]
		var accName *syntax.Name
		if n := l.param(fn, 0); n != nil {
			acc, accName = check.Defs[fn.Type.ParamList[0].Name].(*Var), n
		} else {
			acc, accName = l.newVar(".acc", res)
		}
		f.out = append(f.out, l.define(accName, init))
	case "Collect":
		var outName *syntax.Name
		out, outName = l.newVar(".collect", res)
		decl := new(syntax.VarDecl)
		decl.SetPos(l.pos)
		decl.NameList = []*syntax.Name{outName}
		ds := new(syntax.DeclStmt)
		ds.SetPos(l.pos)
		ds.DeclList = []syntax.Decl{decl}
		f.out = append(f.out, ds)
	}

	// bind defines the first parameter of fn, if named, as cur.
	bind := func(fn *syntax.FuncLit, i int, cur *Var) []syntax.Stmt {
		if n := l.param(fn, i); n != nil {
			return []syntax.Stmt{l.define(n, l.use(cur))}
		}
		return nil
	}
	var build func(k int, cur *Var) []syntax.Stmt
	build = func(k int, cur *Var) []syntax.Stmt {
		if k == len(chain.stages) {
			switch lc.method {
			case "Reduce":
				fn := lc.fns[0]
				return append(bind(fn, 1, cur), l.assign(l.use(acc), 0, arrowBody(fn)))
			case "ForEach":
				fn := lc.fns[0]
				st := new(syntax.ExprStmt)
				st.SetPos(l.pos)
				st.X = arrowBody(fn)
				return append(bind(fn, 0, cur), st)
			default: // Collect
				return []syntax.Stmt{l.assign(l.use(out), 0, l.appendTo(l.use(out), res, l.use(cur), false))}
			}
		}
		st := chain.stages[k]
		switch st.kind {
		case "Filter":
			list := bind(st.fn, 0, cur)
			return append(list, l.ifStmt(arrowBody(st.fn), build(k+1, cur)))
		case "Map":
			list := bind(st.fn, 0, cur)
			mv, mname := l.newVar(".m", seqElem(check.exprType(st.call)))
			list = append(list, l.define(mname, arrowBody(st.fn)))
			return append(list, build(k+1, mv)...)
		default: // Take
			t := takes[k]
			return append([]syntax.Stmt{l.assign(l.use(t.i), syntax.Add, l.intConst(Typ[Int], 1))}, build(k+1, cur)...)
		}
	}

	xv, xname := l.newVar(".x", seqElem(check.exprType(chain.stages0Type(check, e))))
	var loop *syntax.ForStmt
	if chain.fromSlice {
		loop = l.rangeLoop(nil, xname, base, nil)
	} else {
		loop = l.rangeLoop(xname, nil, base, nil)
	}
	body := build(0, xv)
	// A Take stage stops the loop once it has passed on n elements (after
	// the last of them has been processed downstream).
	for _, t := range takeOrder {
		body = append(body, l.ifStmt(l.binary(syntax.Geq, l.use(t.i), l.use(t.n), Typ[Bool]), []syntax.Stmt{l.breakTo(loop)}))
	}
	loop.Body.List = body
	var stmt syntax.Stmt = loop
	// A Take stage with n <= 0 doesn't run the stages before it at all.
	var cond syntax.Expr
	for _, t := range takeOrder {
		cond = l.and(cond, l.binary(syntax.Gtr, l.use(t.n), l.intConst(Typ[Int], 0), Typ[Bool]))
	}
	if cond != nil {
		stmt = l.ifStmt(cond, []syntax.Stmt{loop})
	}
	f.out = append(f.out, check.flattenStmt(stmt)...)

	switch lc.method {
	case "Reduce":
		return l.use(acc)
	case "Collect":
		return l.use(out)
	}
	return nil
}

// stages0Type returns the type of the sequence the first stage (or the
// terminal call e) consumes: the type of Iter() or of the source.
func (c *seqChain) stages0Type(check *Checker, e *syntax.CallExpr) syntax.Expr {
	if len(c.stages) > 0 {
		return c.stages[0].call.Fun.(*syntax.SelectorExpr).X
	}
	return e.Fun.(*syntax.SelectorExpr).X
}

// containsTry reports whether n contains a ? expression, not counting
// nested function literals.
func containsTry(n syntax.Node) bool {
	found := false
	syntax.Inspect(n, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.TryExpr:
			found = true
		case *syntax.FuncLit:
			return false
		}
		return !found
	})
	return found
}

// arrowBody returns the expression the body of the arrow function fn
// evaluates (its return value or expression statement).
func arrowBody(fn *syntax.FuncLit) syntax.Expr {
	switch st := fn.Body.List[0].(type) {
	case *syntax.ReturnStmt:
		return st.Results
	case *syntax.ExprStmt:
		return st.X
	}
	panic("unreachable")
}

// param returns a name defining the i'th parameter of the arrow function
// fn as a loop variable, or nil if fn has no such (named) parameter.
func (l *lowerer) param(fn *syntax.FuncLit, i int) *syntax.Name {
	if i >= len(fn.Type.ParamList) {
		return nil
	}
	p := fn.Type.ParamList[i]
	if p.Name == nil || p.Name.Value == "_" {
		return nil
	}
	v, _ := l.check.Defs[p.Name].(*Var)
	if v == nil {
		return nil
	}
	n := syntax.NewName(l.pos, v.name)
	l.check.recordDef(n, v)
	return n
}

// rangeLoop returns the statement for idx, elem := range x { body }, where
// idx and elem may be nil.
func (l *lowerer) rangeLoop(idx, elem *syntax.Name, x syntax.Expr, body []syntax.Stmt) *syntax.ForStmt {
	r := new(syntax.RangeClause)
	r.SetPos(l.pos)
	r.X = x
	switch {
	case elem != nil:
		if idx == nil {
			idx = syntax.NewName(l.pos, "_")
		}
		list := new(syntax.ListExpr)
		list.SetPos(l.pos)
		list.ElemList = []syntax.Expr{idx, elem}
		r.Lhs = list
		r.Def = true
	case idx != nil:
		r.Lhs = idx
		r.Def = true
	}
	s := new(syntax.ForStmt)
	s.SetPos(l.pos)
	s.Init = r
	s.Body = l.block(body)
	return s
}

// builtinCall returns the call of the predeclared function name with
// signature sig.
func (l *lowerer) builtinCall(name string, sig *Signature, res Type, dots bool, args ...syntax.Expr) *syntax.CallExpr {
	fun := syntax.NewName(l.pos, name)
	l.check.recordUse(fun, Universe.Lookup(name))
	l.check.recordBuiltinType(fun, sig)
	c := new(syntax.CallExpr)
	c.SetPos(l.pos)
	c.Fun = fun
	c.ArgList = args
	c.HasDots = dots
	l.check.recordTypeAndValue(c, value, res, nil)
	return c
}

// typeExpr returns an expression denoting the type typ.
func (l *lowerer) typeExpr(typ Type) syntax.Expr {
	n := syntax.NewName(l.pos, "T")
	l.check.recordTypeAndValue(n, typexpr, typ, nil)
	return n
}

func (l *lowerer) lenOf(x syntax.Expr) syntax.Expr {
	return l.builtinCall("len", makeSig(Typ[Int], l.check.exprType(x)), Typ[Int], false, x)
}

func (l *lowerer) makeSlice(typ Type, args ...syntax.Expr) syntax.Expr {
	params := []Type{typ}
	for range args {
		params = append(params, Typ[Int])
	}
	return l.builtinCall("make", makeSig(typ, params...), typ, false, append([]syntax.Expr{l.typeExpr(typ)}, args...)...)
}

func (l *lowerer) appendTo(s syntax.Expr, typ Type, x syntax.Expr, dots bool) syntax.Expr {
	elem := typ.Underlying().(*Slice).elem
	sig := makeSig(typ, typ, NewSlice(elem))
	sig.variadic = true
	return l.builtinCall("append", sig, typ, dots, s, x)
}

// assign returns the statement lhs op= rhs (lhs = rhs if op is 0).
func (l *lowerer) assign(lhs syntax.Expr, op syntax.Operator, rhs syntax.Expr) *syntax.AssignStmt {
	s := new(syntax.AssignStmt)
	s.SetPos(l.pos)
	s.Op = op
	s.Lhs = lhs
	s.Rhs = rhs
	return s
}

func (l *lowerer) boolConst(b bool) syntax.Expr {
	name := "false"
	if b {
		name = "true"
	}
	n := syntax.NewName(l.pos, name)
	l.check.recordUse(n, Universe.Lookup(name))
	l.check.recordTypeAndValue(n, constant_, Typ[Bool], constant.MakeBool(b))
	return n
}

func (l *lowerer) not(x syntax.Expr) syntax.Expr {
	o := new(syntax.Operation)
	o.SetPos(l.pos)
	o.Op = syntax.Not
	o.X = x
	l.check.recordTypeAndValue(o, value, l.check.exprType(x), nil)
	return o
}

func (l *lowerer) index(x syntax.Expr, i syntax.Expr, elem Type) syntax.Expr {
	e := new(syntax.IndexExpr)
	e.SetPos(l.pos)
	e.X = x
	e.Index = i
	l.check.recordTypeAndValue(e, variable, elem, nil)
	return e
}

// loop expands the call e (see loopCall) into statements, appended to
// f.out, and returns the expression for its result (nil for ForEach).
func (f *flattener) loop(e *syntax.CallExpr, lc *loopCall) syntax.Expr {
	if lc.seq != nil {
		return f.seqLoop(e, lc)
	}
	l := f.l
	check := l.check
	sel := e.Fun.(*syntax.SelectorExpr)

	// Evaluate the receiver and then the other arguments, as the call
	// would.
	recv := f.temp(f.expr(sel.X))
	var acc *Var
	var accName *syntax.Name
	if lc.init != nil {
		init := f.expr(lc.init)
		fn := lc.fns[0]
		if n := l.param(fn, 0); n != nil {
			acc, accName = check.Defs[fn.Type.ParamList[0].Name].(*Var), n
		} else {
			acc, accName = l.newVar(".acc", check.exprType(e))
		}
		f.out = append(f.out, l.define(accName, init))
	}

	fn := lc.fns[0]
	l.pos = e.Pos()
	body := arrowBody(fn)
	res := check.exprType(e)
	sliceType := check.exprType(recv)

	var stmts []syntax.Stmt
	var result syntax.Expr
	switch lc.method {
	case "Map", "MapIndex":
		out, outName := l.newVar(".map", res)
		stmts = append(stmts, l.define(outName, l.makeSlice(res, l.lenOf(l.cloneRecv(recv)))))
		iv, iname := l.newVar(".i", Typ[Int])
		elem := res.Underlying().(*Slice).elem
		loopBody := []syntax.Stmt{l.assign(l.index(l.use(out), l.use(iv), elem), 0, body)}
		var idx *syntax.Name = iname
		if lc.method == "MapIndex" {
			if n := l.param(fn, 1); n != nil {
				// The arrow function's index parameter is the index.
				iv = check.Defs[fn.Type.ParamList[1].Name].(*Var)
				idx = n
				loopBody[0] = l.assign(l.index(l.use(out), l.use(iv), elem), 0, body)
			}
		}
		stmts = append(stmts, l.rangeLoop(idx, l.param(fn, 0), recv, loopBody))
		result = l.use(out)

	case "Filter":
		out, outName := l.newVar(".filter", res)
		stmts = append(stmts, l.define(outName, l.makeSlice(res, l.intConst(Typ[Int], 0), l.lenOf(l.cloneRecv(recv)))))
		ev, ename := l.newVar(".x", sliceType.Underlying().(*Slice).elem)
		var x syntax.Expr = l.use(ev)
		elemName := l.param(fn, 0)
		if elemName != nil {
			x = l.use(check.Defs[fn.Type.ParamList[0].Name].(*Var))
		} else {
			elemName = ename
		}
		then := []syntax.Stmt{l.assign(l.use(out), 0, l.appendTo(l.use(out), res, x, false))}
		stmts = append(stmts, l.rangeLoop(nil, elemName, recv, []syntax.Stmt{l.ifStmt(body, then)}))
		result = l.use(out)

	case "FlatMap":
		out, outName := l.newVar(".flat", res)
		decl := new(syntax.VarDecl)
		decl.SetPos(l.pos)
		decl.NameList = []*syntax.Name{outName}
		ds := new(syntax.DeclStmt)
		ds.SetPos(l.pos)
		ds.DeclList = []syntax.Decl{decl}
		stmts = append(stmts, ds)
		then := l.assign(l.use(out), 0, l.appendTo(l.use(out), res, body, true))
		stmts = append(stmts, l.rangeLoop(nil, l.param(fn, 0), recv, []syntax.Stmt{then}))
		result = l.use(out)

	case "Reduce":
		stmts = append(stmts, l.rangeLoop(nil, l.param(fn, 1), recv, []syntax.Stmt{l.assign(l.use(acc), 0, body)}))
		result = l.use(acc)

	case "ForEach":
		st := new(syntax.ExprStmt)
		st.SetPos(l.pos)
		st.X = body
		stmts = append(stmts, l.rangeLoop(l.param(fn, 1), l.param(fn, 0), recv, []syntax.Stmt{st}))

	case "Any", "All":
		r, rName := l.newVar(".r", Typ[Bool])
		stmts = append(stmts, l.define(rName, l.boolConst(lc.method == "All")))
		cond := body
		if lc.method == "All" {
			cond = l.not(body)
		}
		for_ := l.rangeLoop(nil, l.param(fn, 0), recv, nil)
		for_.Body.List = []syntax.Stmt{l.ifStmt(cond, []syntax.Stmt{l.assign(l.use(r), 0, l.boolConst(lc.method == "Any")), l.breakTo(for_)})}
		stmts = append(stmts, for_)
		result = l.use(r)

	case "Count":
		n, nName := l.newVar(".n", Typ[Int])
		stmts = append(stmts, l.define(nName, l.intConst(Typ[Int], 0)))
		then := []syntax.Stmt{l.assign(l.use(n), syntax.Add, l.intConst(Typ[Int], 1))}
		stmts = append(stmts, l.rangeLoop(nil, l.param(fn, 0), recv, []syntax.Stmt{l.ifStmt(body, then)}))
		result = l.use(n)

	case "Find", "FindIndex":
		r, rName := l.newVar(".r", res)
		var init syntax.Expr
		if lc.method == "Find" {
			init = l.variantValue(res, "None", nil)
		} else {
			init = l.intConst(Typ[Int], -1)
		}
		stmts = append(stmts, l.define(rName, init))
		iv, iname := l.newVar(".i", Typ[Int])
		ev, ename := l.newVar(".x", sliceType.Underlying().(*Slice).elem)
		var x syntax.Expr = l.use(ev)
		elemName := l.param(fn, 0)
		if elemName != nil {
			x = l.use(check.Defs[fn.Type.ParamList[0].Name].(*Var))
		} else {
			elemName = ename
		}
		var found syntax.Expr = l.use(iv)
		if lc.method == "Find" {
			found = l.variantValue(res, "Some", x)
		}
		for_ := l.rangeLoop(iname, elemName, recv, nil)
		for_.Body.List = []syntax.Stmt{l.ifStmt(body, []syntax.Stmt{l.assign(l.use(r), 0, found), l.breakTo(for_)})}
		stmts = append(stmts, for_)
		result = l.use(r)
	}

	// The arrow function's body may itself need flattening.
	for _, s := range stmts {
		f.out = append(f.out, l.check.flattenStmt(s)...)
	}
	return result
}

// cloneRecv returns a new expression for the receiver temporary recv.
func (l *lowerer) cloneRecv(recv syntax.Expr) syntax.Expr {
	n := recv.(*syntax.Name)
	v := l.check.Uses[n].(*Var)
	return l.use(v)
}

// fusedListCall returns the loopCall for call if it ends a chain of List
// method calls that can run as a single loop, like a lazy sequence:
//
//	xs.filter(x => x%3 != 0).map(x => x * x).reduce((a, x) => a + x, 0)
//
// becomes one loop over xs with no intermediate lists. A chain is fused
// only if every arrow function in it is a side-effect-free expression
// (see pureExpr), so that running the functions element by element,
// rather than each over the whole list in turn, can't be observed. call
// must be a call of Reduce, Map or Filter whose receiver is a call of
// Filter or Map.
func (check *Checker) fusedListCall(call *syntax.CallExpr, sel *syntax.SelectorExpr, f *Func) *loopCall {
	lc := &loopCall{seq: &seqChain{fromSlice: true}}
	switch f.name {
	case "Reduce":
		if len(call.ArgList) != 2 {
			return nil
		}
		fn := expandableArrow(call.ArgList[0], 2, false)
		if fn == nil || !check.pureExpr(arrowBody(fn)) {
			return nil
		}
		lc.method, lc.fns, lc.init = "Reduce", []*syntax.FuncLit{fn}, call.ArgList[1]
	case "Map", "Filter":
		if len(call.ArgList) != 1 {
			return nil
		}
		fn := expandableArrow(call.ArgList[0], 1, false)
		if fn == nil || !check.pureExpr(arrowBody(fn)) {
			return nil
		}
		lc.method = "Collect"
		lc.seq.stages = []seqStage{{kind: f.name, call: call, fn: fn}}
		lc.fns = []*syntax.FuncLit{fn}
	default:
		return nil
	}
	recv := syntax.Unparen(sel.X)
	n := 0
	for {
		c, ok := recv.(*syntax.CallExpr)
		if !ok {
			break
		}
		s, m := check.preludeMethod(c, "List")
		if m == nil || m.name != "Filter" && m.name != "Map" || len(c.ArgList) != 1 {
			break
		}
		fn := expandableArrow(c.ArgList[0], 1, false)
		if fn == nil || !check.pureExpr(arrowBody(fn)) {
			break
		}
		lc.seq.stages = append([]seqStage{{kind: m.name, call: c, fn: fn}}, lc.seq.stages...)
		lc.fns = append(lc.fns, fn)
		recv = syntax.Unparen(s.X)
		n++
	}
	if n == 0 {
		return nil // a single call: the eager expansion is as good
	}
	lc.seq.base = recv
	return lc
}

// pureExpr reports whether evaluating e has no side effects and can't
// panic: it is made of names, literals, field selections and operators
// (division and remainder only by non-zero constants).
func (check *Checker) pureExpr(e syntax.Expr) bool {
	switch e := syntax.Unparen(e).(type) {
	case *syntax.Name, *syntax.BasicLit:
		return true
	case *syntax.SelectorExpr:
		if s := check.Selections[e]; s != nil {
			return s.Kind() == FieldVal && !s.Indirect() && check.pureExpr(e.X)
		}
		// a qualified identifier, such as math.Pi
		_, isPkg := check.Uses[e.Sel].(*Const)
		return isPkg
	case *syntax.Operation:
		if e.Y == nil {
			return e.Op != syntax.Recv && e.Op != syntax.Mul && e.Op != syntax.And && check.pureExpr(e.X)
		}
		if e.Op == syntax.Div || e.Op == syntax.Rem {
			var v constant.Value
			if check.Types != nil {
				v = check.Types[e.Y].Value
			} else if c, ok := e.Y.GetTypeInfo().Value.(constant.Value); ok {
				v = c
			}
			if lit, ok := syntax.Unparen(e.Y).(*syntax.BasicLit); ok && v == nil {
				v = constant.MakeFromLiteral(lit.Value, kind2tok[lit.Kind], 0)
			}
			if v == nil || v.Kind() == constant.Unknown || constant.Sign(v) == 0 {
				return false
			}
		}
		return check.pureExpr(e.X) && check.pureExpr(e.Y)
	}
	return false
}
