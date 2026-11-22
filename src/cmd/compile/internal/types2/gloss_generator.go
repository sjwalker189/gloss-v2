// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types2

import (
	"cmd/compile/internal/syntax"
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
