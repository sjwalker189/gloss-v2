// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"strings"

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
func (p *porter) refVars(x *fixer, fd *syntax.FuncDecl) {
	p.refVarsIn(x, fd.Recv, fd.Type, fd.Body)
}

// refVarsIn is refVars for the function with the receiver recv (or nil),
// type ftype and body body.
func (p *porter) refVarsIn(x *fixer, recv *syntax.Field, ftype *syntax.FuncType, body *syntax.BlockStmt) {
	// The variables declared without a statement of their own: the
	// parameters of the function and of its function literals, range
	// variables and type switch variables, and where their bodies start.
	params := map[*types2.Var]int{}
	addParams := func(fields []*syntax.Field, b *syntax.BlockStmt) {
		for _, f := range fields {
			if f != nil && f.Name != nil {
				if v, ok := p.info.Defs[f.Name].(*types2.Var); ok {
					params[v] = x.off(b.Pos()) + 1 // after {
				}
			}
		}
	}
	addParams(append([]*syntax.Field{recv}, ftype.ParamList...), body)
	syntax.Inspect(body, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.FuncLit:
			addParams(n.Type.ParamList, n.Body)
		case *syntax.ForStmt:
			if r, ok := n.Init.(*syntax.RangeClause); ok && r.Def && r.Lhs != nil {
				for _, e := range syntax.UnpackListExpr(r.Lhs) {
					if nm, ok := e.(*syntax.Name); ok {
						if v, ok := p.info.Defs[nm].(*types2.Var); ok {
							params[v] = x.off(n.Body.Pos()) + 1
						}
					}
				}
			}
		case *syntax.SwitchStmt:
			if g, ok := n.Tag.(*syntax.TypeSwitchGuard); ok && g.Lhs != nil {
				for _, c := range n.Body {
					if v, ok := p.info.Implicits[c].(*types2.Var); ok {
						params[v] = x.off(c.Colon) + 1 // after case ...:
					}
				}
			}
		}
		return true
	})
	type use struct {
		name   *syntax.Name
		parent syntax.Node
	}
	type local struct {
		places []*syntax.Operation // &x[i], &x.f: places in x, shared once x is a Ref
		addrs  []*syntax.Operation
		uses   []use
		decl   syntax.Node // *syntax.VarDecl or *syntax.AssignStmt
	}
	locals := map[*types2.Var]*local{}
	localVar := func(name *syntax.Name) (*types2.Var, *local) {
		v, ok := p.info.Uses[name].(*types2.Var)
		if !ok || v.IsField() || v.Parent() == nil || v.Parent() == p.pkg.Scope() || p.reffed[v] {
			return nil, nil
		}
		l := locals[v]
		if l == nil {
			l = &local{}
			locals[v] = l
		}
		return v, l
	}
	syntax.Inspect(body, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Operation); ok && a.Op == syntax.And && a.Y == nil && !p.handled[a] {
			if name, ok := syntax.Unparen(a.X).(*syntax.Name); ok {
				if _, l := localVar(name); l != nil {
					l.addrs = append(l.addrs, a)
				}
				return true
			}
			// &x[i] and &x.f of a local array or struct x: a place in x,
			// which is shared once x is a Ref.
			e := syntax.Unparen(a.X)
			for {
				var inner syntax.Expr
				switch y := e.(type) {
				case *syntax.IndexExpr:
					if _, ok := p.info.Types[y.X].Type.Underlying().(*types2.Array); ok {
						inner = y.X
					}
				case *syntax.SelectorExpr:
					if tv, ok := p.info.Types[y.X]; ok && !tv.IsType() {
						if _, ok := tv.Type.Underlying().(*types2.Struct); ok {
							inner = y.X
						}
					}
				}
				if inner == nil {
					break
				}
				e = syntax.Unparen(inner)
				if name, ok := e.(*syntax.Name); ok {
					if _, l := localVar(name); l != nil {
						l.places = append(l.places, a)
					}
					break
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
					if n.Values != nil && len(n.NameList) != 1 {
						bad[v] = true // var a, b = f()
					}
					locals[v].decl = n
				}
			}
		case *syntax.AssignStmt:
			if n.Op == syntax.Def {
				for _, e := range syntax.UnpackListExpr(n.Lhs) {
					if nm, ok := e.(*syntax.Name); ok {
						if v, ok := p.info.Defs[nm].(*types2.Var); ok && locals[v] != nil {
							_, list := n.Lhs.(*syntax.ListExpr)
							var parent syntax.Node
							if len(stack) > 0 {
								parent = stack[len(stack)-1]
							}
							switch parent := parent.(type) {
							case *syntax.BlockStmt, *syntax.CaseClause, *syntax.CommClause:
								if !list {
									locals[v].decl = n
								} else {
									// a, b := f(): a Ref copy after it
									// stands for a.
									params[v] = x.end(n)
								}
							case *syntax.IfStmt:
								// if a, ok := f(); ok { ... &a ... }: a
								// Ref copy in the then block (not the
								// else, where a would be the original).
								if parent.Init == syntax.SimpleStmt(n) {
									params[v] = x.off(parent.Then.Pos()) + 1
									if parent.Else != nil {
										syntax.Inspect(parent.Else, func(m syntax.Node) bool {
											if mn, ok := m.(*syntax.Name); ok && p.info.Uses[mn] == v {
												bad[v] = true
											}
											return true
										})
									}
								} else {
									bad[v] = true
								}
							default:
								bad[v] = true // for x := ...; or switch x := ...
							}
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
		// A parameter used otherwise too: a Ref copy of it,
		// x_ := Ref[T](x), stands for it (as copyChangedParams's copies do).
		if l.decl == nil && !(params[v] != 0 && len(l.uses) > 1) {
			// A result or range variable, or a parameter whose only use is
			// &x, which is Ref(x). (A result's value is used by return.)
			if params[v] != 0 && len(l.addrs) == 1 && len(l.uses) == 1 {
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
	declsDone := map[*syntax.VarDecl]bool{}
	for v, l := range locals {
		if bad[v] || len(l.addrs) == 0 && len(l.places) == 0 {
			continue
		}
		for _, a := range l.places {
			p.handled[a] = true
		}
		T := p.typeText(v.Type())
		// The declaration.
		if l.decl == nil {
			c := v.Name() + "_"
			p.copies[v] = c
			o := params[v]
			x.replace(o, o, "\n\t"+c+" := Ref["+T+"]("+v.Name()+")")
		}
		switch d := l.decl.(type) {
		case *syntax.VarDecl:
			name := d.NameList[0]
			start := x.off(name.Pos())
			// The var keyword precedes the name on its line.
			ls := x.lineStart(start)
			for ls < start && (x.src[ls] == ' ' || x.src[ls] == '\t') {
				ls++
			}
			if d.Values == nil && (len(d.NameList) > 1 || declGroup(d) != nil) {
				// var a, b T or a spec of var ( ... ): each name its own
				// spec, a Ref one n = Ref[T](zero), in a group.
				if !declsDone[d] {
					declsDone[d] = true
					var specs []string
					for _, n := range d.NameList {
						if nv, ok := p.info.Defs[n].(*types2.Var); ok && locals[nv] != nil && !bad[nv] {
							zero := p.zeroText(nv.Type())
							if _, isArray := nv.Type().Underlying().(*types2.Array); isArray {
								zero = "[]"
							}
							specs = append(specs, p.localName(nv, n.Value)+" = Ref["+T+"]("+zero+")")
						} else {
							specs = append(specs, n.Value+" "+x.text(d.Type))
						}
					}
					text := strings.Join(specs, "\n\t")
					if declGroup(d) != nil {
						x.replace(start, x.end(d), text)
					} else {
						x.replace(ls, x.end(d), "var (\n\t"+text+"\n)")
					}
				}
			} else if d.Values == nil {
				zero := p.zeroText(v.Type())
				if _, isArray := v.Type().Underlying().(*types2.Array); isArray {
					zero = "[]"
				}
				x.replace(ls, x.end(d), p.localName(v, name.Value)+" := Ref["+T+"]("+zero+")")
			} else {
				x.replace(ls, x.off(syntax.StartPos(d.Values)), p.localName(v, name.Value)+" := Ref["+T+"](")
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
		_, isArray := v.Type().Underlying().(*types2.Array)
		for _, u := range l.uses {
			e := x.off(u.name.Pos()) + len(u.name.Value)
			switch parent := u.parent.(type) {
			case *syntax.Operation:
				if parent.Op == syntax.And && parent.Y == nil {
					continue // &x is x
				}
			case *syntax.SelectorExpr:
				if parent.X == syntax.Expr(u.name) {
					// x.f and x.m() go through the Ref (a method with a Ref
					// receiver must: x.get().m() would change a copy).
					if isStruct || p.isMethodSel(parent) {
						continue
					}
				}
			case *syntax.IndexExpr:
				if isArray && parent.X == syntax.Expr(u.name) {
					continue // x[i] goes through the Ref
				}
			case *syntax.SliceExpr:
				if isArray && parent.X == syntax.Expr(u.name) {
					continue // x[i:j] goes through the Ref
				}
			case *syntax.AssignStmt:
				if parent.Lhs == syntax.Expr(u.name) && parent.Op != syntax.Def {
					switch {
					case parent.Rhs == nil: // x++, x--
						op := "+"
						if parent.Op == syntax.Sub {
							op = "-"
						}
						x.replace(e, x.end(parent), ".set("+p.exprText(x, u.name)+".get() "+op+" 1)")
					case parent.Op == 0:
						x.replace(e, x.off(syntax.StartPos(parent.Rhs)), ".set(")
						re := x.end(parent.Rhs)
						p.late = append(p.late, edit{re, re, ")"})
					default:
						x.replace(e, x.off(syntax.StartPos(parent.Rhs)), ".set("+p.exprText(x, u.name)+".get() "+parent.Op.String()+" (")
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

// isMethodSel reports whether sel selects a method.
func (p *porter) isMethodSel(sel *syntax.SelectorExpr) bool {
	if p.info.Selections == nil {
		return false
	}
	if sl := p.info.Selections[sel]; sl != nil {
		return sl.Kind() == types2.MethodVal
	}
	return false
}

// localName returns the name of the local variable v in the Gloss source:
// a keyword (pub) is renamed (pub_).
func (p *porter) localName(v *types2.Var, name string) string {
	if c, ok := p.renamed[v]; ok {
		return c
	}
	return name
}
