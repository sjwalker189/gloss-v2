// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

// refVars makes a Ref of each local variable of body whose address is
// taken (and that refLocals left alone): its declaration makes a Ref, &x
// is x, reads are x.get() and assignments x.set(v):
//
//	var n int          n := Ref[int](0)
//	f(&n)              f(n)
//	n++                n.set(n.get() + 1)
//	return n           return n.get()
//
// It leaves a variable alone (for port to report) if it can't rewrite
// one of its uses or its declaration.
func (p *porter) refVars(x *fixer, body *syntax.BlockStmt) {
	type use struct {
		name   *syntax.Name
		parent syntax.Node
	}
	type local struct {
		addrs []*syntax.Operation
		uses  []use
		decl  syntax.Node // *syntax.VarDecl or *syntax.AssignStmt
	}
	locals := map[*types2.Var]*local{}
	syntax.Inspect(body, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Operation); ok && a.Op == syntax.And && a.Y == nil && !p.handled[a] {
			if name, ok := syntax.Unparen(a.X).(*syntax.Name); ok {
				if v, ok := p.info.Uses[name].(*types2.Var); ok && !v.IsField() && v.Parent() != nil && v.Parent() != p.pkg.Scope() {
					l := locals[v]
					if l == nil {
						l = &local{}
						locals[v] = l
					}
					l.addrs = append(l.addrs, a)
				}
			}
		}
		return true
	})
	if len(locals) == 0 {
		return
	}
	// Find the declarations and uses.
	bad := map[*types2.Var]bool{}
	var stack []syntax.Node
	syntax.Inspect(body, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		switch n := n.(type) {
		case *syntax.VarDecl:
			for _, nm := range n.NameList {
				if v, ok := p.info.Defs[nm].(*types2.Var); ok && locals[v] != nil {
					if len(n.NameList) != 1 || len(stack) < 2 || declGroup(n) != nil {
						bad[v] = true
					}
					locals[v].decl = n
				}
			}
		case *syntax.AssignStmt:
			if n.Op == syntax.Def {
				for _, e := range syntax.UnpackListExpr(n.Lhs) {
					if nm, ok := e.(*syntax.Name); ok {
						if v, ok := p.info.Defs[nm].(*types2.Var); ok && locals[v] != nil {
							if _, list := n.Lhs.(*syntax.ListExpr); list {
								bad[v] = true
							}
							if len(stack) > 0 {
								if _, ok := stack[len(stack)-1].(*syntax.BlockStmt); !ok {
									if _, ok := stack[len(stack)-1].(*syntax.CaseClause); !ok {
										bad[v] = true // if x := ...; or for x := ...
									}
								}
							}
							locals[v].decl = n
						}
					}
				}
			}
		case *syntax.Name:
			if v, ok := p.info.Uses[n].(*types2.Var); ok && locals[v] != nil && len(stack) > 0 {
				locals[v].uses = append(locals[v].uses, use{n, stack[len(stack)-1]})
			}
		}
		stack = append(stack, n)
		return true
	})
	for v, l := range locals {
		if l.decl == nil {
			// A parameter, result or range variable. If &x is its only
			// use, Ref(x) is the same.
			if len(l.addrs) == 1 && len(l.uses) == 1 {
				a := l.addrs[0]
				p.handled[a] = true
				o := x.off(a.Pos())
				x.replace(o, o+1, "Ref(")
				e := x.end(a.X)
				x.replace(e, e, ")")
			}
			bad[v] = true
			continue
		}
		for _, u := range l.uses {
			if as, ok := u.parent.(*syntax.AssignStmt); ok && as.Lhs != syntax.Expr(u.name) {
				if _, list := as.Lhs.(*syntax.ListExpr); list {
					for _, e := range syntax.UnpackListExpr(as.Lhs) {
						if e == syntax.Expr(u.name) {
							bad[v] = true // x, y = ...
						}
					}
				}
			}
			if r, ok := u.parent.(*syntax.RangeClause); ok && r.Lhs != nil {
				for _, e := range syntax.UnpackListExpr(r.Lhs) {
					if e == syntax.Expr(u.name) {
						bad[v] = true
					}
				}
			}
		}
	}
	for v, l := range locals {
		if bad[v] {
			continue
		}
		T := p.typeText(v.Type())
		// The declaration.
		switch d := l.decl.(type) {
		case *syntax.VarDecl:
			name := d.NameList[0]
			start := x.off(name.Pos())
			// The var keyword precedes the name on its line.
			ls := x.lineStart(start)
			for ls < start && (x.src[ls] == ' ' || x.src[ls] == '\t') {
				ls++
			}
			if d.Values == nil {
				x.replace(ls, x.end(d), name.Value+" := Ref["+T+"]("+p.zeroText(v.Type())+")")
			} else {
				x.replace(ls, x.off(syntax.StartPos(d.Values)), name.Value+" := Ref["+T+"](")
				e := x.end(d.Values)
				p.late = append(p.late, edit{e, e, ")"})
			}
		case *syntax.AssignStmt:
			o := x.off(syntax.StartPos(d.Rhs))
			x.replace(o, o, "Ref["+T+"](")
			e := x.end(d.Rhs)
			p.late = append(p.late, edit{e, e, ")"})
		}
		for _, a := range l.addrs {
			p.handled[a] = true
			o := x.off(a.Pos())
			x.replace(o, o+1, "")
		}
		_, isStruct := v.Type().Underlying().(*types2.Struct)
		for _, u := range l.uses {
			e := x.off(u.name.Pos()) + len(u.name.Value)
			switch parent := u.parent.(type) {
			case *syntax.Operation:
				if parent.Op == syntax.And && parent.Y == nil {
					continue // &x is x
				}
			case *syntax.SelectorExpr:
				if isStruct && parent.X == syntax.Expr(u.name) {
					continue // x.f goes through the Ref
				}
			case *syntax.AssignStmt:
				if parent.Lhs == syntax.Expr(u.name) && parent.Op != syntax.Def {
					switch {
					case parent.Rhs == nil: // x++, x--
						op := "+"
						if parent.Op == syntax.Sub {
							op = "-"
						}
						x.replace(e, x.end(parent), ".set("+u.name.Value+".get() "+op+" 1)")
					case parent.Op == 0:
						x.replace(e, x.off(syntax.StartPos(parent.Rhs)), ".set(")
						re := x.end(parent.Rhs)
						p.late = append(p.late, edit{re, re, ")"})
					default:
						x.replace(e, x.off(syntax.StartPos(parent.Rhs)), ".set("+u.name.Value+".get() "+parent.Op.String()+" (")
						re := x.end(parent.Rhs)
						p.late = append(p.late, edit{re, re, "))"})
					}
					continue
				}
			}
			x.replace(e, e, ".get()")
		}
	}
}
