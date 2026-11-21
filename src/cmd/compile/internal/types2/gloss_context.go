// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements the Gloss implicit context: in a Gloss package, the
// name context (unless declared otherwise) denotes the gloss/core.Context
// of the current goroutine, a variable.
//
// Reading context reads the goroutine's context. Assigning to context (or
// to one of its fields) changes the goroutine's context until the
// function returns:
//
//	func f() {
//		context.Deadline = d
//		g()
//	}
//
// is lowered to
//
//	func f() {
//		saved := current()
//		defer setContext(saved)
//		{
//			c := *current()
//			c.Deadline = d
//			setContext(&c)
//		}
//		g()
//	}
//
// where current and setContext are (unexported) functions of the prelude.
// Contexts are never modified once set, so they can be shared.

package types2

import (
	"cmd/compile/internal/syntax"
	"reflect"

	. "internal/types/errors"
)

// isContextName reports whether the name e denotes the implicit context.
func (check *Checker) isContextName(e *syntax.Name) bool {
	return e.Value == "context" && check.gloss() && check.prelude != nil && check.lookup("context") == nil && check.contextType() != nil
}

// contextType returns the type gloss/core.Context, or nil.
func (check *Checker) contextType() Type {
	if check.prelude == nil {
		return nil
	}
	tname, _ := check.prelude.scope.Lookup("Context").(*TypeName)
	if tname == nil {
		return nil
	}
	return tname.typ
}

// contextExpr type-checks the name e denoting the implicit context.
func (check *Checker) contextExpr(x *operand, e *syntax.Name) {
	if check.sig == nil {
		check.error(e, InvalidCall, "the implicit context can only be used in functions")
		x.invalidate()
		return
	}
	if check.contextRefs == nil {
		check.contextRefs = make(map[*syntax.Name]bool)
	}
	check.contextRefs[e] = true
	x.mode_ = variable
	x.typ_ = check.contextType()
	x.expr = e
}

// preludeFunc returns the (possibly unexported) function name of the
// prelude.
func (check *Checker) preludeFunc(name string) *Func {
	fn, _ := check.prelude.scope.Lookup(name).(*Func)
	return fn
}

// call returns the call of the prelude function fn with the arguments.
func (l *lowerer) call(fn *Func, args ...syntax.Expr) *syntax.CallExpr {
	sig := fn.Type().(*Signature)
	f := syntax.NewName(l.pos, fn.name)
	l.check.recordUse(f, fn)
	l.check.recordTypeAndValue(f, value, sig, nil)
	c := new(syntax.CallExpr)
	c.SetPos(l.pos)
	c.Fun = f
	c.ArgList = args
	switch sig.results.Len() {
	case 0:
		l.check.recordTypeAndValue(c, novalue, &Tuple{}, nil)
	default:
		l.check.recordTypeAndValue(c, value, sig.results.At(0).typ, nil)
	}
	return c
}

// currentContext returns the expression *current().
func (l *lowerer) currentContext() syntax.Expr {
	deref := new(syntax.Operation)
	deref.SetPos(l.pos)
	deref.Op = syntax.Mul
	deref.X = l.call(l.check.preludeFunc("Gloss_current"))
	l.check.recordTypeAndValue(deref, variable, l.check.contextType(), nil)
	return deref
}

// lowerContext lowers the uses of the implicit context in files.
func (check *Checker) lowerContext(files []*syntax.File) {
	if len(check.contextRefs) == 0 {
		return
	}
	// Assignments to the context, per function body.
	for _, file := range files {
		syntax.Inspect(file, func(n syntax.Node) bool {
			var body *syntax.BlockStmt
			switch n := n.(type) {
			case *syntax.FuncDecl:
				body = n.Body
			case *syntax.FuncLit:
				body = n.Body
			}
			if body != nil {
				modified := false
				body.List = check.lowerContextStmts(body.List, &modified)
				if modified {
					check.saveContext(body)
				}
			}
			return true
		})
	}
	// Reads of the context.
	for _, file := range files {
		replaceNames(reflect.ValueOf(file), check.contextRefs, func(n *syntax.Name) syntax.Expr {
			return (&lowerer{check, n.Pos()}).currentContext()
		}, make(map[any]bool))
	}
	check.contextRefs = nil
}

// lowerContextStmts lowers the assignments to the context in list, and in
// the blocks it contains (but not in function literals). It sets
// *modified if there are any.
func (check *Checker) lowerContextStmts(list []syntax.Stmt, modified *bool) []syntax.Stmt {
	for i, s := range list {
		switch s := s.(type) {
		case *syntax.AssignStmt:
			if root := check.contextRoot(s.Lhs); root != nil {
				list[i] = check.lowerContextAssign(s, root)
				*modified = true
			}
		case *syntax.BlockStmt:
			s.List = check.lowerContextStmts(s.List, modified)
		case *syntax.LabeledStmt:
			l := check.lowerContextStmts([]syntax.Stmt{s.Stmt}, modified)
			s.Stmt = l[0]
		case *syntax.IfStmt:
			s.Then.List = check.lowerContextStmts(s.Then.List, modified)
			if s.Else != nil {
				l := check.lowerContextStmts([]syntax.Stmt{s.Else}, modified)
				s.Else = l[0]
			}
		case *syntax.ForStmt:
			s.Body.List = check.lowerContextStmts(s.Body.List, modified)
		case *syntax.SwitchStmt:
			for _, c := range s.Body {
				c.Body = check.lowerContextStmts(c.Body, modified)
			}
		case *syntax.SelectStmt:
			for _, c := range s.Body {
				c.Body = check.lowerContextStmts(c.Body, modified)
			}
		}
	}
	return list
}

// contextRoot returns the name of the implicit context if the assigned
// expression lhs is the context or a part of it, and nil otherwise.
func (check *Checker) contextRoot(lhs syntax.Expr) *syntax.Name {
	for {
		switch x := lhs.(type) {
		case *syntax.Name:
			if check.contextRefs[x] {
				return x
			}
			return nil
		case *syntax.ParenExpr:
			lhs = x.X
		case *syntax.SelectorExpr:
			lhs = x.X
		case *syntax.IndexExpr:
			if _, isMap := check.exprType(x.X).Underlying().(*Map); isMap {
				return nil // a map element is not part of the context
			}
			lhs = x.X
		default:
			return nil
		}
	}
}

// lowerContextAssign lowers the assignment s to the context or a part of
// it, whose root is the context name root, to
//
//	{ c := *current(); s with c for context; setContext(&c) }
//
// or, if s assigns the whole context, to
//
//	{ c := rhs; setContext(&c) }
func (check *Checker) lowerContextAssign(s *syntax.AssignStmt, root *syntax.Name) syntax.Stmt {
	l := &lowerer{check, s.Pos()}
	delete(check.contextRefs, root)
	cv, cn := l.newVar(".ctx", check.contextType())
	var list []syntax.Stmt
	if syntax.Unparen(s.Lhs) == root && s.Op == 0 {
		list = append(list, l.define(cn, s.Rhs))
	} else {
		list = append(list, l.define(cn, l.currentContext()))
		replaceNames(reflect.ValueOf(s), map[*syntax.Name]bool{root: true}, func(*syntax.Name) syntax.Expr {
			return l.use(cv)
		}, make(map[any]bool))
		list = append(list, s)
	}
	addr := new(syntax.Operation)
	addr.SetPos(l.pos)
	addr.Op = syntax.And
	addr.X = l.use(cv)
	check.recordTypeAndValue(addr, value, NewPointer(check.contextType()), nil)
	set := new(syntax.ExprStmt)
	set.SetPos(l.pos)
	set.X = l.call(check.preludeFunc("Gloss_setContext"), addr)
	list = append(list, set)
	return l.block(list)
}

// saveContext prepends to the function body body the statements
//
//	saved := current()
//	defer setContext(saved)
func (check *Checker) saveContext(body *syntax.BlockStmt) {
	l := &lowerer{check, body.Pos()}
	sv, sn := l.newVar(".savedctx", NewPointer(check.contextType()))
	def := l.define(sn, l.call(check.preludeFunc("Gloss_current")))
	d := new(syntax.CallStmt)
	d.SetPos(l.pos)
	d.Tok = syntax.Defer
	d.Call = l.call(check.preludeFunc("Gloss_setContext"), l.use(sv))
	body.List = append([]syntax.Stmt{def, d}, body.List...)
}

var (
	exprType       = reflect.TypeFor[syntax.Expr]()
	stmtType       = reflect.TypeFor[syntax.Stmt]()
	simpleStmtType = reflect.TypeFor[syntax.SimpleStmt]()
	declType       = reflect.TypeFor[syntax.Decl]()
	nodeType       = reflect.TypeFor[syntax.Node]()
)

// replaceNames replaces, in the syntax tree v, each expression that is a
// name in names by the result of replace.
func replaceNames(v reflect.Value, names map[*syntax.Name]bool, replace func(*syntax.Name) syntax.Expr, seen map[any]bool) {
	replaceExprs(v, func(e syntax.Expr) syntax.Expr {
		if n, ok := e.(*syntax.Name); ok && names[n] {
			return replace(n)
		}
		return nil
	}, seen)
}

// replaceExprs replaces, in the syntax tree v, each expression e for which
// replace returns a non-nil expression by that expression (and then
// continues inside the replacement).
func replaceExprs(v reflect.Value, replace func(syntax.Expr) syntax.Expr, seen map[any]bool) {
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return
	}
	if seen[v.Interface()] {
		return
	}
	seen[v.Interface()] = true
	s := v.Elem()
	for i := range s.NumField() {
		f := s.Field(i)
		if !f.CanSet() || s.Type().Field(i).Name == "Target" {
			continue
		}
		switch f.Kind() {
		case reflect.Interface:
			replaceInIface(f, replace, seen)
		case reflect.Pointer:
			if f.Type().Implements(nodeType) {
				replaceExprs(f, replace, seen)
			}
		case reflect.Slice:
			for j := range f.Len() {
				e := f.Index(j)
				switch e.Kind() {
				case reflect.Interface:
					replaceInIface(e, replace, seen)
				case reflect.Pointer:
					if e.Type().Implements(nodeType) {
						replaceExprs(e, replace, seen)
					}
				}
			}
		}
	}
}

func replaceInIface(f reflect.Value, replace func(syntax.Expr) syntax.Expr, seen map[any]bool) {
	t := f.Type()
	if f.IsNil() || t != exprType && t != stmtType && t != simpleStmtType && t != declType && t != nodeType {
		return
	}
	if e, ok := f.Interface().(syntax.Expr); ok && t == exprType {
		if r := replace(e); r != nil {
			f.Set(reflect.ValueOf(r))
		}
	}
	replaceExprs(f.Elem(), replace, seen)
}

// replaceSome replaces, in files, each expression e for which match
// returns true by replace(e). It finds the expressions with the syntax
// package's walker and only updates their immediate parents with
// reflection, which is much faster than replaceExprs on whole files.
// Nested matches are replaced first, so replace sees the replacements of
// the matches inside e.
func replaceSome(files []*syntax.File, match func(syntax.Expr) bool, replace func(syntax.Expr) syntax.Expr) {
	type hit struct {
		parent syntax.Node
		e      syntax.Expr
	}
	var hits []hit
	for _, file := range files {
		var stack []syntax.Node
		syntax.Inspect(file, func(n syntax.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return false
			}
			if e, ok := n.(syntax.Expr); ok && match(e) && len(stack) > 0 {
				hits = append(hits, hit{stack[len(stack)-1], e})
			}
			stack = append(stack, n)
			return true
		})
	}
	for i := len(hits) - 1; i >= 0; i-- {
		h := hits[i]
		replaceChild(reflect.ValueOf(h.parent), h.e, replace(h.e))
	}
}

// replaceChild replaces the child old of the node v (a pointer to a syntax
// node struct) by new.
func replaceChild(v reflect.Value, old, new syntax.Expr) {
	s := v.Elem()
	for i := range s.NumField() {
		f := s.Field(i)
		if !f.CanSet() {
			continue
		}
		switch f.Kind() {
		case reflect.Interface:
			if !f.IsNil() && f.Type() == exprType && f.Interface() == old {
				f.Set(reflect.ValueOf(new))
				return
			}
		case reflect.Slice:
			if f.Type().Elem() == exprType {
				for j := range f.Len() {
					if e := f.Index(j); !e.IsNil() && e.Interface() == old {
						e.Set(reflect.ValueOf(new))
						return
					}
				}
			}
		}
	}
	panic("replaceChild: child not found")
}
