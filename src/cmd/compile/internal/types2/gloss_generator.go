// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types2

import (
	"cmd/compile/internal/syntax"
	"fmt"
	. "internal/types/errors"
)

// Gloss generators.
//
// A function whose body contains yield statements and whose result is
// an iterator, iter.Seq[T] or iter.Seq2[K, V] (or a type such as the
// prelude's Seq[T]), is a generator:
//
//	fn naturals() iter.Seq[int] {
//		for i := 0; ; i++ {
//			yield i
//		}
//	}
//
// lowerGenerator rewrites its body, before it is type-checked, into the
// range-over-func iterator it stands for:
//
//	fn naturals() iter.Seq[int] {
//		return func(yield func(int) bool) {
//			for i := 0; ; i++ {
//				if !yield(i) {
//					return
//				}
//			}
//		}
//	}

// lowerGenerator rewrites the body of the function with type ftype into
// an iterator if it contains yield statements.
func (check *Checker) lowerGenerator(ftype *syntax.FuncType, body *syntax.BlockStmt) {
	var first *syntax.YieldStmt
	walkYields(body.List, func(y *syntax.YieldStmt) {
		if first == nil {
			first = y
		}
	})
	if first == nil {
		return
	}
	var elems []syntax.Expr
	if len(ftype.ResultList) == 1 {
		if ix, ok := syntax.Unparen(ftype.ResultList[0].Type).(*syntax.IndexExpr); ok {
			elems = syntax.UnpackListExpr(ix.Index)
		}
	}
	if elems == nil {
		check.error(first, UnsupportedFeature, "yield in a function that does not return an iterator such as iter.Seq[T]")
		return
	}
	pos := body.Pos()
	yield := func() *syntax.Name { return syntax.NewName(pos, "yield") }
	replaceYields(body.List, func(y *syntax.YieldStmt) syntax.Stmt {
		call := new(syntax.CallExpr)
		call.SetPos(y.Pos())
		call.Fun = syntax.NewName(y.Pos(), "yield")
		call.ArgList = syntax.UnpackListExpr(y.Results)
		not := new(syntax.Operation)
		not.SetPos(y.Pos())
		not.Op = syntax.Not
		not.X = call
		ret := new(syntax.ReturnStmt)
		ret.SetPos(y.Pos())
		then := new(syntax.BlockStmt)
		then.SetPos(y.Pos())
		then.List = []syntax.Stmt{ret}
		then.Rbrace = y.Pos()
		s := new(syntax.IfStmt)
		s.SetPos(y.Pos())
		s.Cond = not
		s.Then = then
		return s
	})

	// func(yield func(elems...) bool) { body }
	yt := new(syntax.FuncType)
	yt.SetPos(pos)
	for _, e := range elems {
		f := new(syntax.Field)
		f.SetPos(e.Pos())
		f.Type = e
		yt.ParamList = append(yt.ParamList, f)
	}
	rf := new(syntax.Field)
	rf.SetPos(pos)
	rf.Type = syntax.NewName(pos, "bool")
	yt.ResultList = []*syntax.Field{rf}
	pf := new(syntax.Field)
	pf.SetPos(pos)
	pf.Name = yield()
	pf.Type = yt
	ft := new(syntax.FuncType)
	ft.SetPos(pos)
	ft.ParamList = []*syntax.Field{pf}
	inner := new(syntax.BlockStmt)
	inner.SetPos(pos)
	inner.List = body.List
	inner.Rbrace = body.Rbrace
	lit := new(syntax.FuncLit)
	lit.SetPos(pos)
	lit.Type = ft
	lit.Body = inner
	ret := new(syntax.ReturnStmt)
	ret.SetPos(pos)
	ret.Results = lit
	body.List = []syntax.Stmt{ret}
}

// walkYields calls f for each yield statement in list, not counting
// those in nested function literals.
func walkYields(list []syntax.Stmt, f func(*syntax.YieldStmt)) {
	replaceYields(list, func(y *syntax.YieldStmt) syntax.Stmt {
		f(y)
		return y
	})
}

// replaceYields replaces each yield statement y in list, outside nested
// function literals, by f(y).
func replaceYields(list []syntax.Stmt, f func(*syntax.YieldStmt) syntax.Stmt) {
	for i, s := range list {
		list[i] = replaceYield(s, f)
	}
}

func replaceYield(s syntax.Stmt, f func(*syntax.YieldStmt) syntax.Stmt) syntax.Stmt {
	switch s := s.(type) {
	case *syntax.YieldStmt:
		return f(s)
	case *syntax.BlockStmt:
		replaceYields(s.List, f)
	case *syntax.LabeledStmt:
		s.Stmt = replaceYield(s.Stmt, f)
	case *syntax.IfStmt:
		replaceYields(s.Then.List, f)
		if s.Else != nil {
			s.Else = replaceYield(s.Else, f)
		}
	case *syntax.ForStmt:
		replaceYields(s.Body.List, f)
	case *syntax.SwitchStmt:
		for _, c := range s.Body {
			replaceYields(c.Body, f)
		}
	case *syntax.SelectStmt:
		for _, c := range s.Body {
			replaceYields(c.Body, f)
		}
	}
	return s
}

// ----------------------------------------------------------------------------
// Goroutine handles

// lowerGoExprs rewrites the statements t := go f(x) and t = go f(x) in
// body, outside nested function literals, into
//
//	f1, x1 := f, x
//	t := Spawn(func() { f1(x1) })
//
// so that, as in a go statement, the function value and its arguments
// are evaluated before the goroutine starts. Function names, package
// functions, constants and literals are not copied. A go expression
// elsewhere is reported when it is type-checked.
func (check *Checker) lowerGoExprs(body *syntax.BlockStmt) {
	n := 0
	var lowerList func(list []syntax.Stmt) []syntax.Stmt
	var lowerStmt func(s syntax.Stmt)
	lowerStmt = func(s syntax.Stmt) {
		switch s := s.(type) {
		case *syntax.BlockStmt:
			s.List = lowerList(s.List)
		case *syntax.LabeledStmt:
			lowerStmt(s.Stmt)
		case *syntax.IfStmt:
			lowerStmt(s.Then)
			if s.Else != nil {
				lowerStmt(s.Else)
			}
		case *syntax.ForStmt:
			lowerStmt(s.Body)
		case *syntax.SwitchStmt:
			for _, c := range s.Body {
				c.Body = lowerList(c.Body)
			}
		case *syntax.SelectStmt:
			for _, c := range s.Body {
				c.Body = lowerList(c.Body)
			}
		}
	}
	lowerList = func(list []syntax.Stmt) []syntax.Stmt {
		var out []syntax.Stmt
		for _, s := range list {
			lowerStmt(s)
			a, ok := s.(*syntax.AssignStmt)
			if !ok || (a.Op != 0 && a.Op != syntax.Def) {
				out = append(out, s)
				continue
			}
			g, ok := a.Rhs.(*syntax.GoExpr)
			if !ok {
				out = append(out, s)
				continue
			}
			call, ok := syntax.Unparen(g.Call).(*syntax.CallExpr)
			if !ok {
				check.error(g.Call, InvalidCall, "expression in go must be function call")
				out = append(out, s)
				continue
			}
			pos := g.Pos()
			var names, vals []syntax.Expr
			temp := func(e syntax.Expr) syntax.Expr {
				n++
				name := syntax.NewName(e.Pos(), fmt.Sprintf("gloss_go%d", n))
				names = append(names, name)
				vals = append(vals, e)
				return syntax.NewName(e.Pos(), name.Value)
			}
			if sel, ok := call.Fun.(*syntax.SelectorExpr); ok && !check.isPackageName(sel.X) {
				call.Fun = temp(call.Fun) // a method value: evaluate its receiver now
			}
			for i, arg := range call.ArgList {
				if !isConstantSyntax(arg) && !needsExpectedType(arg) {
					call.ArgList[i] = temp(arg)
				}
			}
			if len(names) > 0 {
				d := new(syntax.AssignStmt)
				d.SetPos(pos)
				d.Op = syntax.Def
				d.Lhs = listExpr(names)
				d.Rhs = listExpr(vals)
				out = append(out, d)
			}
			// Spawn(func() { call })
			es := new(syntax.ExprStmt)
			es.SetPos(call.Pos())
			es.X = call
			fbody := new(syntax.BlockStmt)
			fbody.SetPos(pos)
			fbody.List = []syntax.Stmt{es}
			fbody.Rbrace = pos
			ft := new(syntax.FuncType)
			ft.SetPos(pos)
			lit := new(syntax.FuncLit)
			lit.SetPos(pos)
			lit.Type = ft
			lit.Body = fbody
			spawn := new(syntax.CallExpr)
			spawn.SetPos(pos)
			spawn.Fun = syntax.NewName(pos, "Spawn")
			spawn.ArgList = []syntax.Expr{lit}
			a.Rhs = spawn
			out = append(out, a)
		}
		return out
	}
	body.List = lowerList(body.List)
}

// isPackageName reports whether e is the name of an imported package.
func (check *Checker) isPackageName(e syntax.Expr) bool {
	n, ok := e.(*syntax.Name)
	if !ok {
		return false
	}
	_, isPkg := check.lookup(n.Value).(*PkgName)
	return isPkg
}

// isConstantSyntax reports whether e is a literal, or an operation on
// literals: an argument that needs no temporary.
func isConstantSyntax(e syntax.Expr) bool {
	switch e := syntax.Unparen(e).(type) {
	case *syntax.BasicLit:
		return true
	case *syntax.Name:
		return e.Value == "nil" || e.Value == "true" || e.Value == "false"
	case *syntax.Operation:
		return isConstantSyntax(e.X) && (e.Y == nil || isConstantSyntax(e.Y))
	}
	return false
}

// listExpr returns the single expression of list, or a ListExpr of them.
func listExpr(list []syntax.Expr) syntax.Expr {
	if len(list) == 1 {
		return list[0]
	}
	l := new(syntax.ListExpr)
	l.SetPos(list[0].Pos())
	l.ElemList = list
	return l
}
