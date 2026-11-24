// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements type checking and lowering of template literals
// and of todo and echo, which work as in Gleam:
//
//	todo                   // unfinished code: any type, panics if evaluated
//	todo("parse dates")    // with a message
//	echo x                 // prints x with its position to stderr; evaluates to x
//
// Both make the compiler warn, so they aren't forgotten. todo and echo
// are not keywords: they are predeclared in Gloss packages and can be
// shadowed (by a package named echo, say).

package types2

import (
	"cmd/compile/internal/syntax"
	"fmt"
	"go/constant"
	. "internal/types/errors"
	"path/filepath"
	"strconv"
)

// glossWarn reports a warning, if warnings are wanted.
func (check *Checker) glossWarn(at poser, format string, args ...any) {
	if w := check.conf.GlossWarn; w != nil {
		w(at.Pos(), fmt.Sprintf(format, args...))
	}
}

// isTodoName reports whether e is the predeclared todo.
func (check *Checker) isTodoName(e syntax.Expr) bool {
	n, ok := syntax.Unparen(e).(*syntax.Name)
	return ok && n.Value == "todo" && check.gloss() && check.lookup("todo") == nil
}

// isEchoCall reports whether call is echo(x) with the predeclared echo.
func (check *Checker) isEchoCall(call *syntax.CallExpr) bool {
	n, ok := call.Fun.(*syntax.Name)
	return ok && n.Value == "echo" && check.gloss() && len(call.ArgList) == 1 && !call.HasDots && check.lookup("echo") == nil
}

// isInspectCall reports whether e is a call of the prelude's inspect.
func (check *Checker) isInspectCall(e syntax.Expr) bool {
	call, ok := syntax.Unparen(e).(*syntax.CallExpr)
	if !ok {
		return false
	}
	n, ok := call.Fun.(*syntax.Name)
	if !ok || n.Value != "inspect" && n.Value != "Inspect" || check.prelude == nil {
		return false
	}
	obj := check.lookup(n.Value)
	for _, c := range glossValueNames(n.Value) {
		if obj != nil {
			break
		}
		obj = check.lookup(c)
	}
	f, _ := obj.(*Func)
	return f != nil && f.pkg == check.prelude && f.name == "Inspect"
}

// isTodo reports whether e is a todo expression (possibly parenthesized).
func (check *Checker) isTodo(e syntax.Expr) bool {
	_, ok := check.todos[syntax.Unparen(e)]
	return ok
}

// A todoInfo describes a todo expression.
type todoInfo struct {
	typ Type        // nil if used as a statement
	msg syntax.Expr // or nil
}

// todoExpr type-checks the todo expression e with message msg (or nil).
// Its type is the expected type hint; as a statement (stmt), it has no
// type.
func (check *Checker) todoExpr(x *operand, e, msg syntax.Expr, hint Type, stmt bool) {
	if msg != nil {
		var m operand
		check.expr(nil, &m, msg)
		if m.isValid() && isUntyped(m.typ()) {
			check.assignment(&m, Typ[String], "todo message")
		}
		if m.isValid() && !allString(m.typ()) {
			check.errorf(&m, InvalidConversion, "cannot use %s as todo message: not a string", &m)
		}
	}
	if check.todos == nil {
		check.todos = make(map[syntax.Expr]todoInfo)
	}
	x.expr = e
	if stmt {
		check.todos[e] = todoInfo{nil, msg}
		x.mode_ = novalue
		check.glossWarn(e, "todo: this code is incomplete and will panic if it is run")
		return
	}
	if hint == nil || check.isUnknown(hint) {
		check.error(e, UntypedNilUse, "cannot infer type of todo (no type expected by context)")
		x.invalidate()
		return
	}
	if isUntyped(hint) {
		hint = Default(hint)
	}
	check.todos[e] = todoInfo{hint, msg}
	x.mode_ = value
	x.typ_ = hint
	check.glossWarn(e, "todo: this code is incomplete and will panic if it is run")
}

// echoExpr type-checks echo x, where e is the echo expression.
func (check *Checker) echoExpr(x *operand, e, arg syntax.Expr, hint Type) {
	if _, ok := e.(*syntax.EchoExpr); ok {
		if obj := check.lookup("echo"); obj != nil {
			check.errorf(e, InvalidCall, "cannot use echo x: echo is shadowed by %s declared at %v", obj.Name(), obj.Pos())
			check.use(arg)
			x.invalidate()
			x.expr = e
			return
		}
	}
	check.rawExpr(nil, x, arg, hint, false)
	check.exclude(x, 1<<novalue|1<<builtin|1<<typexpr)
	check.singleValue(x)
	if !x.isValid() {
		x.expr = e
		return
	}
	if isUntyped(x.typ()) {
		check.assignment(x, nil, "echo")
		if !x.isValid() {
			x.expr = e
			return
		}
	}
	if check.echos == nil {
		check.echos = make(map[syntax.Expr]syntax.Expr)
	}
	check.echos[e] = arg
	x.mode_ = value
	x.val = nil
	x.expr = e
	check.glossWarn(e, "echo: this is debugging output; remove it before publishing")
}

// templateLit type-checks the template literal e. Without expressions,
// it is an untyped string constant like a raw string; otherwise it is a
// string value.
func (check *Checker) templateLit(x *operand, e *syntax.TemplateLit) {
	if len(e.Exprs) == 0 {
		x.mode_ = constant_
		x.typ_ = Typ[UntypedString]
		x.val = constant.MakeString(e.Parts[0])
		x.expr = e
		return
	}
	valid := true
	for _, arg := range e.Exprs {
		var y operand
		check.expr(nil, &y, arg)
		if y.isValid() && isUntyped(y.typ()) {
			check.assignment(&y, nil, "template literal")
		}
		if !y.isValid() {
			valid = false
		}
	}
	x.expr = e
	if !valid {
		x.invalidate()
		return
	}
	x.mode_ = value
	x.typ_ = Typ[String]
}

// lowerTemplates replaces the template literals in files by
// concatenations: `a${x}b` becomes "a" + x + "b" for a string x, and
// "a" + Gloss_str(x) + "b" otherwise.
func (check *Checker) lowerTemplates(files []*syntax.File) {
	if !check.hasTemplates {
		return
	}
	replaceSome(files, func(e syntax.Expr) bool {
		_, ok := e.(*syntax.TemplateLit)
		return ok
	}, func(e syntax.Expr) syntax.Expr {
		t := e.(*syntax.TemplateLit)
		l := &lowerer{check, t.Pos()}
		if len(t.Exprs) == 0 {
			typ := check.exprType(t)
			if typ == nil {
				typ = Typ[String]
			}
			return l.stringConst(typ, t.Parts[0])
		}
		var sum syntax.Expr
		add := func(x syntax.Expr) {
			if sum == nil {
				sum = x
			} else {
				sum = l.binary(syntax.Add, sum, x, Typ[String])
			}
		}
		for i, part := range t.Parts {
			if part != "" || i == 0 && len(t.Exprs) == 0 {
				add(l.stringConst(Typ[String], part))
			}
			if i < len(t.Exprs) {
				x := t.Exprs[i]
				l.pos = x.Pos()
				add(l.templateString(x))
				l.pos = t.Pos()
			}
		}
		return sum
	})
}

// stringConst returns the string constant s of type typ.
func (l *lowerer) stringConst(typ Type, s string) *syntax.BasicLit {
	lit := new(syntax.BasicLit)
	lit.SetPos(l.pos)
	lit.Value = strconv.Quote(s)
	lit.Kind = syntax.StringLit
	l.check.recordTypeAndValue(lit, constant_, typ, constant.MakeString(s))
	return lit
}

// location returns the file:line of pos, as echo prints it.
func location(pos syntax.Pos) string {
	return fmt.Sprintf("%s:%d", filepath.Base(pos.RelFilename()), pos.Line())
}

// todo flattens the todo expression e: it emits a call of Gloss_todo,
// which panics, and returns the zero value of e's type (or nil for a
// todo statement).
func (f *flattener) todo(e syntax.Expr) syntax.Expr {
	l := f.l
	check := l.check
	info := check.todos[e]
	var msg syntax.Expr
	if info.msg != nil {
		msg = f.expr(info.msg)
		if typ := check.exprType(msg); typ != nil && !Identical(typ, Typ[String]) {
			// A named string type: pass it as a string.
			msg = l.call(check.preludeFunc("Gloss_str"), msg)
		}
	} else {
		msg = l.stringConst(Typ[String], "")
	}
	l.pos = e.Pos()
	call := l.call(check.preludeFunc("Gloss_todo"), msg)
	stmt := new(syntax.ExprStmt)
	stmt.SetPos(e.Pos())
	stmt.X = call
	f.out = append(f.out, stmt)
	if info.typ == nil {
		return nil
	}
	zv, zn := l.newVar(".todo", info.typ)
	decl := new(syntax.VarDecl)
	decl.SetPos(e.Pos())
	decl.NameList = []*syntax.Name{zn}
	ds := new(syntax.DeclStmt)
	ds.SetPos(e.Pos())
	ds.DeclList = []syntax.Decl{decl}
	f.out = append(f.out, ds)
	return l.use(zv)
}

// echo flattens echo x: it evaluates x into a temporary, prints it with
// Gloss_echo and returns the temporary.
func (f *flattener) echo(e, arg syntax.Expr) syntax.Expr {
	l := f.l
	check := l.check
	typ := check.exprType(e)
	x := f.expr(arg)
	l.pos = e.Pos()
	tv, tn := l.newVar(".echo", typ)
	f.out = append(f.out, l.define(tn, x))
	call := l.call(check.preludeFunc("Gloss_echo"), l.stringConst(Typ[String], location(e.Pos())), l.use(tv))
	stmt := new(syntax.ExprStmt)
	stmt.SetPos(e.Pos())
	stmt.X = call
	f.out = append(f.out, stmt)
	return l.use(tv)
}

// templateString returns an expression formatting x for a template
// literal. Values of basic types without methods are formatted with
// strconv through small prelude helpers (as fmt.Sprint would format them,
// without boxing them in an interface); other values with Gloss_str,
// which uses fmt.Sprint.
func (l *lowerer) templateString(x syntax.Expr) syntax.Expr {
	check := l.check
	typ := check.exprType(x)
	if typ == nil {
		return l.call(check.preludeFunc("Gloss_str"), x)
	}
	if Identical(typ, Typ[String]) {
		return x
	}
	b, _ := typ.Underlying().(*Basic)
	if b == nil || hasFormatMethod(typ) {
		return l.call(check.preludeFunc("Gloss_str"), x)
	}
	info := b.Info()
	switch {
	case info&IsString != 0:
		return l.convert(Typ[String], x)
	case info&IsBoolean != 0:
		return l.call(check.preludeFunc("Gloss_strBool"), l.convert(Typ[Bool], x))
	case info&IsInteger != 0 && info&IsUnsigned != 0:
		return l.call(check.preludeFunc("Gloss_strUint"), l.convert(Typ[Uint64], x))
	case info&IsInteger != 0:
		return l.call(check.preludeFunc("Gloss_strInt"), l.convert(Typ[Int64], x))
	case b.kind == Float32:
		return l.call(check.preludeFunc("Gloss_strFloat32"), l.convert(Typ[Float32], x))
	case info&IsFloat != 0:
		return l.call(check.preludeFunc("Gloss_strFloat64"), l.convert(Typ[Float64], x))
	}
	return l.call(check.preludeFunc("Gloss_str"), x)
}

// hasFormatMethod reports whether values of type t have a String or Error
// method, which fmt.Sprint would use.
func hasFormatMethod(t Type) bool {
	for _, name := range []string{"String", "Error"} {
		if obj, _, _ := LookupFieldOrMethod(t, true, nil, name); obj != nil {
			return true
		}
	}
	return false
}

// convert returns the conversion to(x), or x if it already has type to.
func (l *lowerer) convert(to *Basic, x syntax.Expr) syntax.Expr {
	if typ := l.check.exprType(x); typ != nil && Identical(typ, to) {
		return x
	}
	fun := syntax.NewName(l.pos, to.name)
	l.check.recordUse(fun, Universe.Lookup(to.name))
	l.check.recordTypeAndValue(fun, typexpr, to, nil)
	c := new(syntax.CallExpr)
	c.SetPos(l.pos)
	c.Fun = fun
	c.ArgList = []syntax.Expr{x}
	l.check.recordTypeAndValue(c, value, to, nil)
	return c
}
