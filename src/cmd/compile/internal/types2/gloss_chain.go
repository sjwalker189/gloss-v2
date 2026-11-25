// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements Gloss's shorthands for Options, borrowed from
// JavaScript: the type ?T (Option<T>), optional chaining x?.f... and
// x ?? y.

package types2

import (
	"cmd/compile/internal/syntax"

	. "internal/types/errors"
)

// optionTypeExpr returns the type ?T, which is Option<T>.
func (check *Checker) optionTypeExpr(e *syntax.OptionType) Type {
	elem := check.varType(e.Elem)
	if !isValid(elem) {
		return Typ[Invalid]
	}
	if t := check.preludeOption(e.Pos(), elem); t != nil {
		return t
	}
	// The prelude itself declares Option.
	if tname, _ := check.pkg.scope.Lookup("Option").(*TypeName); tname != nil {
		if n, _ := tname.typ.(*Named); n != nil {
			return check.instance(e.Pos(), n, []Type{elem}, nil, check.context())
		}
	}
	check.error(e, UndeclaredName, "?T needs the prelude's Option")
	return Typ[Invalid]
}

// optionSome returns the index of the Some variant of t and its element
// type, if t is an Option (an enum with variants Some(T) and None).
func optionSome(t Type) (some int, elem Type, ok bool) {
	some, _, option, ok := tryVariants(t)
	if !ok || !option {
		return 0, nil, false
	}
	return some, variantElem(t, some), true
}

// A chainInfo describes a checked x?.f... (see ChainExpr).
type chainInfo struct {
	opt    Type // the type of x, an Option
	some   int  // the index of its Some variant
	v      *Var // x's Some value, which the chain's body starts from
	result Type // the type of the chain, an Option; nil if the body has no value
	wrap   bool // the body's value is wrapped in Some
}

// chainExpr type-checks the optional chain e. It is a statement if its
// body has no value, like a call of a function without results.
func (check *Checker) chainExpr(x *operand, e *syntax.ChainExpr) {
	check.expr(nil, x, e.X)
	if !x.isValid() {
		return
	}
	some, elem, ok := optionSome(x.typ())
	if !ok {
		check.errorf(x, InvalidCall, "cannot use ?. on %s: not an Option", x)
		x.invalidate()
		return
	}
	if check.sig == nil {
		check.error(e, InvalidCall, "?. is only allowed in functions")
		x.invalidate()
		return
	}
	info := &chainInfo{opt: x.typ(), some: some}

	// The body refers to x's Some value as "?".
	if check.chainVars == nil {
		check.chainVars = make(map[*syntax.Name]*syntax.ChainExpr)
	}
	check.chainVars[e.Var] = e
	info.v = newVar(LocalVar, e.Var.Pos(), check.pkg, e.Var.Value, elem)
	outer := check.scope
	check.scope = NewScope(outer, e.Pos(), syntax.EndPos(e), "optional chain")
	check.scope.Insert(info.v)
	var y operand
	check.rawExpr(nil, &y, e.Body, nil, false)
	check.scope = outer

	switch y.mode() {
	case invalid:
		x.invalidate()
		return
	case novalue:
		// x?.f() of a function without results
		x.mode_ = novalue
	default:
		check.singleValue(&y)
		if !y.isValid() {
			x.invalidate()
			return
		}
		if isUntyped(y.typ()) {
			check.assignment(&y, nil, "optional chain")
			if !y.isValid() {
				x.invalidate()
				return
			}
		}
		if _, _, ok := optionSome(y.typ()); ok {
			// a?.b where b is an Option is that Option: it doesn't nest.
			info.result = y.typ()
		} else {
			info.result = check.preludeOption(e.Pos(), y.typ())
			if info.result == nil {
				check.error(e, UndeclaredName, "?. needs the prelude's Option")
				x.invalidate()
				return
			}
			info.wrap = true
		}
		x.mode_ = value
		x.typ_ = info.result
	}
	x.expr = e
	if check.chains == nil {
		check.chains = make(map[*syntax.ChainExpr]*chainInfo)
	}
	check.chains[e] = info
}

// A coalesceInfo describes a checked x ?? y.
type coalesceInfo struct {
	opt    Type // the type of x, an Option
	some   int  // the index of its Some variant
	result Type // the type of x ?? y: x's element type, or x's type
}

// coalesce type-checks x ?? y: x's Some value, or else y. If y is an
// Option like x, so is x ?? y, the first of x and y that has a value.
func (check *Checker) coalesce(x *operand, e *syntax.Operation) {
	check.expr(nil, x, e.X)
	if !x.isValid() {
		return
	}
	some, elem, ok := optionSome(x.typ())
	if !ok {
		check.errorf(x, InvalidCall, "cannot use ?? on %s: not an Option", x)
		x.invalidate()
		return
	}
	if check.sig == nil {
		check.error(e, InvalidCall, "?? is only allowed in functions")
		x.invalidate()
		return
	}
	info := &coalesceInfo{opt: x.typ(), some: some}
	var y operand
	if check.needsExpected(e.Y) {
		check.exprExpected(nil, &y, e.Y, elem)
	} else {
		check.expr(nil, &y, e.Y)
	}
	if !y.isValid() {
		x.invalidate()
		return
	}
	switch {
	case func() bool { ok, _ := y.assignableTo(check, elem, nil); return ok }():
		info.result = elem
	case func() bool { ok, _ := y.assignableTo(check, x.typ(), nil); return ok }():
		info.result = x.typ()
	default:
		check.errorf(&y, IncompatibleAssign, "cannot use %s as the default of %s: want %s or %s", &y, x, elem, x.typ())
		x.invalidate()
		return
	}
	check.assignment(&y, info.result, "default value")
	if !y.isValid() {
		x.invalidate()
		return
	}
	x.mode_ = value
	x.typ_ = info.result
	x.expr = e
	if check.coalesces == nil {
		check.coalesces = make(map[*syntax.Operation]*coalesceInfo)
	}
	check.coalesces[e] = info
}

// isCoalesce reports whether e is x ?? y.
func isCoalesce(e syntax.Node) bool {
	op, ok := e.(*syntax.Operation)
	return ok && op.Op == syntax.Coalesce && op.Y != nil
}

// declareVar emits var name T and returns the variable.
func (f *flattener) declareVar(name string, typ Type, pos syntax.Pos) *Var {
	v, n := f.l.newVar(name, typ)
	decl := new(syntax.VarDecl)
	decl.SetPos(pos)
	decl.NameList = []*syntax.Name{n}
	ds := new(syntax.DeclStmt)
	ds.SetPos(pos)
	ds.DeclList = []syntax.Decl{decl}
	f.out = append(f.out, ds)
	return v
}

// isSome returns the condition that the Option t has a value.
func (l *lowerer) isSome(t path, typ Type, some int) syntax.Expr {
	enum := AsEnumType(typ)
	tag := enumTagField(enum)
	return l.binary(syntax.Eql, l.expr(t.sel(typ, tag, EnumTagIndex(enum))), l.intConst(tag.typ, int64(some)), Typ[Bool])
}

// sub flattens e into a separate list of statements, which it returns
// with the expression replacing e.
func (f *flattener) sub(e syntax.Expr) ([]syntax.Stmt, syntax.Expr) {
	saved := f.out
	f.out = nil
	x := f.expr(e)
	list := f.out
	f.out = saved
	return list, x
}

// chain flattens the optional chain e to
//
//	t := x
//	var r R
//	if t is Some {
//		? := t's Some value
//		r = Some(body)    (or r = body if the body is an Option)
//	}
//
// and returns r (nil if the body has no value).
func (f *flattener) chain(e *syntax.ChainExpr) syntax.Expr {
	l := f.l
	check := l.check
	info := check.chains[e]
	x := f.expr(e.X)
	tv, tn := l.newVar(".c", info.opt)
	f.out = append(f.out, l.define(tn, x))
	t := path{v: tv}

	var rv *Var
	if info.result != nil {
		rv = f.declareVar(".ch", info.result, e.Pos())
	}

	vn := syntax.NewName(l.pos, info.v.name)
	check.recordDef(vn, info.v)
	bind := l.define(vn, l.expr(payloadField(t, info.opt, info.some, 0)))
	list, body := f.sub(e.Body)
	then := append([]syntax.Stmt{bind}, list...)
	if rv == nil {
		if body != nil {
			es := new(syntax.ExprStmt)
			es.SetPos(e.Pos())
			es.X = body
			then = append(then, es)
		}
	} else {
		if info.wrap {
			body = l.variantValue(info.result, "Some", body)
		}
		then = append(then, l.assign(l.use(rv), 0, body))
	}
	f.out = append(f.out, l.ifStmt(l.isSome(t, info.opt, info.some), then))
	if rv == nil {
		return nil
	}
	return l.use(rv)
}

// coalesce flattens x ?? y to
//
//	t := x
//	var r R
//	if t is Some {
//		r = t's Some value    (or r = t if R is x's type)
//	} else {
//		r = y
//	}
//
// and returns r.
func (f *flattener) coalesce(e *syntax.Operation) syntax.Expr {
	l := f.l
	info := l.check.coalesces[e]
	x := f.expr(e.X)
	tv, tn := l.newVar(".c", info.opt)
	f.out = append(f.out, l.define(tn, x))
	t := path{v: tv}
	rv := f.declareVar(".co", info.result, e.Pos())

	var val syntax.Expr
	if Identical(info.result, info.opt) {
		val = l.use(tv)
	} else {
		val = l.expr(payloadField(t, info.opt, info.some, 0))
	}
	list, y := f.sub(e.Y)
	list = append(list, l.assign(l.use(rv), 0, y))

	s := new(syntax.IfStmt)
	s.SetPos(l.pos)
	s.Cond = l.isSome(t, info.opt, info.some)
	s.Then = l.block([]syntax.Stmt{l.assign(l.use(rv), 0, val)})
	s.Else = l.block(list)
	f.out = append(f.out, s)
	return l.use(rv)
}
