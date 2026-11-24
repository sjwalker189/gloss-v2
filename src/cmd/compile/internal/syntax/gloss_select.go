// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

// Gloss has no select statement: select is a function of package sync,
// whose cases are values made by Channel's onReceive and onSend and by
// otherwise. A call whose cases are all written in it,
//
//	ev := sync.select(
//		ch.onReceive(v => Got(v)),
//		out.onSend(x, () => Sent),
//		sync.otherwise(() => Idle),
//	)
//
// compiles to Go's select statement, in a function literal that is called
// at once (and inlined), with each case's arrow function inlined into its
// clause:
//
//	ev := (() => {
//		select {
//		case gloss_select_v, gloss_select_ok := <-ch:
//			v := Gloss_received(gloss_select_v, gloss_select_ok)
//			return Got(v)
//		case out <- x:
//			return Sent
//		default:
//			return Idle
//		}
//	})()
//
// A return in an arrow function's block returns the case's value, as it
// would from the arrow function. Other calls of select (cases in
// variables, a spread list) run the library function, which selects by
// reflection.

// noteSyncImport records the names under which the import d makes sync's
// package or its select and otherwise functions available.
func (p *parser) noteSyncImport(d *ImportDecl) {
	if !p.gloss || d.Path == nil || d.Path.Bad || d.Path.Value != `"sync"` {
		return
	}
	if d.All {
		// import "sync" as *
		p.syncNames = map[string]bool{"select": true, "otherwise": true}
		return
	}
	if d.Names != nil {
		for _, n := range d.Names {
			if n.Value == "select" || n.Value == "otherwise" {
				if p.syncNames == nil {
					p.syncNames = make(map[string]bool)
				}
				p.syncNames[n.Value] = true
			}
		}
		return
	}
	name := "sync"
	if d.LocalPkgName != nil {
		name = d.LocalPkgName.Value
	}
	if p.syncPkgs == nil {
		p.syncPkgs = make(map[string]bool)
	}
	p.syncPkgs[name] = true
}

// syncFunc reports whether fun names the function name of package sync.
func (p *parser) syncFunc(fun Expr, name string) bool {
	switch f := fun.(type) {
	case *Name:
		return f.Value == name && p.syncNames[name]
	case *SelectorExpr:
		x, ok := f.X.(*Name)
		return ok && f.Sel.Value == name && p.syncPkgs[x.Value]
	}
	return false
}

// A selectCase is a case of a select call being lowered.
type selectCase struct {
	kind    string // onReceive, onSend or otherwise
	pos     Pos    // the case's position (its argument of select)
	ch, val Expr
	handler Expr
}

// glossSelect returns the lowering of call if it is a call of sync's
// select whose cases are written in it (see above), and call otherwise.
func (p *parser) glossSelect(call *CallExpr) Expr {
	if call.HasDots || len(call.ArgList) == 0 || !p.syncFunc(call.Fun, "select") {
		return call
	}
	var cases []selectCase
	deflt := false
	for _, a := range call.ArgList {
		c, ok := a.(*CallExpr)
		if !ok || c.HasDots {
			return call
		}
		sel, isSel := c.Fun.(*SelectorExpr)
		switch {
		case isSel && sel.Sel.Value == "onReceive" && len(c.ArgList) == 1:
			cases = append(cases, selectCase{kind: "onReceive", pos: c.Pos(), ch: sel.X, handler: c.ArgList[0]})
		case isSel && sel.Sel.Value == "onSend" && len(c.ArgList) == 2:
			cases = append(cases, selectCase{kind: "onSend", pos: c.Pos(), ch: sel.X, val: c.ArgList[0], handler: c.ArgList[1]})
		case p.syncFunc(c.Fun, "otherwise") && len(c.ArgList) == 1 && !deflt:
			deflt = true
			cases = append(cases, selectCase{kind: "otherwise", pos: c.Pos(), handler: c.ArgList[0]})
		default:
			return call
		}
	}

	pos := call.pos
	var pre []Stmt // the function values of the cases that aren't arrows
	sel := new(SelectStmt)
	sel.pos = pos
	sel.Gloss = true
	sel.Fun = call.Fun
	sel.Rbrace = p.pos()
	for i, c := range cases {
		pos := c.pos
		name := func(s string) *Name { return NewName(pos, s) }
		cc := new(CommClause)
		cc.pos = c.pos
		cc.Colon = c.pos
		var arg Expr // the value the handler takes, if any
		lit, _ := c.handler.(*FuncLit)
		needValue := lit == nil || !lit.Arrow || len(lit.Type.ParamList) == 1 && lit.Type.ParamList[0].Name != nil && lit.Type.ParamList[0].Name.Value != "_"
		switch {
		case c.kind == "onReceive" && !needValue:
			recv := new(Operation)
			recv.pos = pos
			recv.Op = Recv
			recv.X = c.ch
			recv.Method = true
			es := new(ExprStmt)
			es.pos = pos
			es.X = recv
			cc.Comm = es
			arg = name("_") // (not used)
		case c.kind == "onReceive":
			v, ok := name("gloss_select_v"), name("gloss_select_ok")
			list := new(ListExpr)
			list.pos = pos
			list.ElemList = []Expr{v, ok}
			recv := new(Operation)
			recv.pos = pos
			recv.Op = Recv
			recv.X = c.ch
			recv.Method = true
			as := new(AssignStmt)
			as.pos = pos
			as.Op = Def
			as.Lhs = list
			as.Rhs = recv
			cc.Comm = as
			conv := new(CallExpr)
			conv.pos = pos
			conv.Fun = name("Gloss_received")
			conv.ArgList = []Expr{name("gloss_select_v"), name("gloss_select_ok")}
			arg = conv
		case c.kind == "onSend":
			send := new(SendStmt)
			send.pos = pos
			send.Chan = c.ch
			send.Value = c.val
			send.Method = true
			cc.Comm = send
		}
		// The handler: an arrow function's body inlined, with its
		// parameter bound to the received value; or a call of the
		// handler.
		if lit, ok := c.handler.(*FuncLit); ok && lit.Arrow && len(lit.Type.ParamList) <= 1 && (arg != nil || len(lit.Type.ParamList) == 0) {
			if len(lit.Type.ParamList) == 1 {
				par := lit.Type.ParamList[0]
				if par.Name != nil && par.Name.Value != "_" {
					var bind Stmt
					if par.Type != nil {
						d := new(VarDecl)
						d.pos = pos
						d.NameList = []*Name{par.Name}
						d.Type = par.Type
						d.Values = arg
						ds := new(DeclStmt)
						ds.pos = pos
						ds.DeclList = []Decl{d}
						bind = ds
					} else {
						as := new(AssignStmt)
						as.pos = pos
						as.Op = Def
						as.Lhs = par.Name
						as.Rhs = arg
						bind = as
					}
					use := new(AssignStmt)
					use.pos = pos
					use.Lhs = name("_")
					use.Rhs = name(par.Name.Value)
					cc.Body = append(cc.Body, bind, use)
				}
			}
			cc.Body = append(cc.Body, lit.Body.List...)
		} else {
			h := name("gloss_select_h" + itoa(i))
			as := new(AssignStmt)
			as.pos = pos
			as.Op = Def
			as.Lhs = h
			as.Rhs = c.handler
			pre = append(pre, as)
			hc := new(CallExpr)
			hc.pos = pos
			hc.Fun = name(h.Value)
			if arg != nil {
				hc.ArgList = []Expr{arg}
			}
			ret := new(ReturnStmt)
			ret.pos = pos
			ret.Results = hc
			cc.Body = append(cc.Body, ret)
		}
		sel.Body = append(sel.Body, cc)
	}

	body := new(BlockStmt)
	body.pos = pos
	body.Rbrace = p.pos()
	body.List = append(pre, sel)
	lit := new(FuncLit)
	lit.pos = pos
	lit.Arrow = true
	lit.Type = new(FuncType)
	lit.Type.pos = pos
	lit.Body = body
	iife := new(CallExpr)
	iife.pos = pos
	iife.Fun = lit
	return iife
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}
