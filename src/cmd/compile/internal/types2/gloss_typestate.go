// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements Gloss typestate: methods of specific
// instantiations of generic types, and move types.
//
// A method whose receiver type has type arguments that are types (rather
// than type parameters) belongs to that instantiation only:
//
//	type File[S any] move struct{ fd int }
//	func (f File[Closed]) Open(path string) Result[File[Open], error]
//	func (f *File[Open]) Read(b []byte) Result[int, error]
//
// Such a method is checked as the function Gloss__File__Open__N, whose
// first parameter is the receiver; a call f.Open(p) calls it as
// Gloss__File__Open__N(f, p) (or (&f, p) for a pointer receiver).
//
// Values of move types (move struct types, and types containing them by
// value) are moved rather than copied: after a variable is used as a value
// (assigned, passed, returned, or used as a value receiver), it may not be
// used again until it is assigned a new value. Taking its address, calling
// a method with a pointer receiver, and reading a field that is not of a
// move type borrow it instead.

package types2

import (
	"cmd/compile/internal/syntax"
	"strconv"
	"strings"

	. "internal/types/errors"
)

// ----------------------------------------------------------------------------
// Methods of instantiations

// specializeMethods rewrites the methods of files whose receiver type is
// an instantiation with type arguments into functions (see above).
func (check *Checker) specializeMethods(files []*syntax.File) {
	typeNames := make(map[string]bool)
	for _, f := range files {
		for _, d := range f.DeclList {
			if td, ok := d.(*syntax.TypeDecl); ok {
				typeNames[td.Name.Value] = true
			}
		}
	}
	isTypeArg := func(e syntax.Expr) bool {
		n, ok := e.(*syntax.Name)
		if !ok {
			return true // e.g., *T, []T, pkg.T: a type
		}
		if typeNames[n.Value] {
			return true
		}
		_, isType := Universe.Lookup(n.Value).(*TypeName)
		return isType
	}
	count := make(map[string]int)
	for _, f := range files {
		for _, d := range f.DeclList {
			fd, ok := d.(*syntax.FuncDecl)
			if !ok || fd.Recv == nil || fd.TParamList != nil {
				continue
			}
			rtyp := syntax.Unparen(fd.Recv.Type)
			if op, ok := rtyp.(*syntax.Operation); ok && op.Op == syntax.Mul && op.Y == nil {
				rtyp = syntax.Unparen(op.X)
			}
			ix, ok := rtyp.(*syntax.IndexExpr)
			if !ok {
				continue
			}
			base, ok := ix.X.(*syntax.Name)
			if !ok {
				continue
			}
			args := syntax.UnpackListExpr(ix.Index)
			specialized := false
			for _, a := range args {
				if isTypeArg(a) {
					specialized = true
				}
			}
			if !specialized {
				continue
			}
			key := base.Value + "__" + fd.Name.Value
			count[key]++
			name := "Gloss__" + key + "__" + strconv.Itoa(count[key])
			recv := fd.Recv
			if recv.Name == nil {
				recv.Name = syntax.NewName(recv.Pos(), "_")
			}
			fd.Type.ParamList = append([]*syntax.Field{recv}, fd.Type.ParamList...)
			fd.Recv = nil
			fd.Name = syntax.NewName(fd.Name.Pos(), name)
		}
	}
}

// A specSelector describes the selector x.m of a method m of an
// instantiation (see specializeMethods).
type specSelector struct {
	fn   *Func
	addr bool // pass &x
	ptr  bool // pass *x
}

// specializedSelector resolves the selector e = x.sel as a method of the
// instantiation that is the type of x, if any, and sets x to the method
// value.
func (check *Checker) specializedSelector(x *operand, e *syntax.SelectorExpr, sel string) bool {
	typ := x.typ()
	isPtr := false
	if p, _ := typ.Underlying().(*Pointer); p != nil {
		typ = p.base
		isPtr = true
	}
	named, _ := Unalias(typ).(*Named)
	if named == nil || named.TypeArgs().Len() == 0 {
		return false
	}
	origin := named.Origin()
	pkg := origin.obj.pkg
	if pkg == nil || pkg != check.pkg && !isExported(sel) {
		return false
	}
	prefix := "Gloss__" + origin.obj.name + "__" + sel + "__"
	for _, name := range pkg.scope.Names() {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		fn, _ := pkg.scope.Lookup(name).(*Func)
		if fn == nil {
			continue
		}
		if fn.typ == nil {
			check.objDecl(fn)
		}
		sig, _ := fn.typ.(*Signature)
		if sig == nil || sig.params.Len() == 0 {
			continue
		}
		recv := sig.params.At(0).typ
		spec := &specSelector{fn: fn}
		switch {
		case Identical(recv, x.typ()):
			// x matches the receiver
		case !isPtr && Identical(recv, NewPointer(typ)):
			if x.mode() != variable {
				check.errorf(e, InvalidMethodExpr, "cannot call pointer method %s on %s (not addressable)", sel, typ)
				x.invalidate()
				return true
			}
			spec.addr = true
		case isPtr && Identical(recv, typ):
			spec.ptr = true
		default:
			continue
		}
		vars := make([]*Var, sig.params.Len()-1)
		for i := range vars {
			vars[i] = sig.params.At(i + 1)
		}
		if check.specSelectors == nil {
			check.specSelectors = make(map[*syntax.SelectorExpr]*specSelector)
		}
		check.specSelectors[e] = spec
		x.mode_ = value
		x.typ_ = &Signature{params: NewTuple(vars...), results: sig.results, variadic: sig.variadic}
		x.expr = e
		return true
	}
	return false
}

// lowerSpecializedCalls lowers the calls of methods of instantiations:
// x.m(args) becomes fn(x, args), fn(&x, args), or fn(*x, args).
func (check *Checker) lowerSpecializedCalls(files []*syntax.File) {
	if len(check.specSelectors) == 0 {
		return
	}
	called := make(map[*syntax.SelectorExpr]bool)
	for _, file := range files {
		syntax.Inspect(file, func(n syntax.Node) bool {
			c, ok := n.(*syntax.CallExpr)
			if !ok {
				return true
			}
			sel, _ := syntax.Unparen(c.Fun).(*syntax.SelectorExpr)
			spec := check.specSelectors[sel]
			if spec == nil {
				return true
			}
			called[sel] = true
			l := &lowerer{check, c.Pos()}
			f := syntax.NewName(sel.Sel.Pos(), spec.fn.name)
			check.recordUse(f, spec.fn)
			check.recordTypeAndValue(f, value, spec.fn.typ, nil)
			recv := sel.X
			recvType := spec.fn.typ.(*Signature).params.At(0).typ
			switch {
			case spec.addr:
				op := new(syntax.Operation)
				op.SetPos(l.pos)
				op.Op = syntax.And
				op.X = recv
				check.recordTypeAndValue(op, value, recvType, nil)
				recv = op
			case spec.ptr:
				op := new(syntax.Operation)
				op.SetPos(l.pos)
				op.Op = syntax.Mul
				op.X = recv
				check.recordTypeAndValue(op, variable, recvType, nil)
				recv = op
			}
			c.Fun = f
			c.ArgList = append([]syntax.Expr{recv}, c.ArgList...)
			return true
		})
	}
	for sel := range check.specSelectors {
		if !called[sel] {
			check.errorf(sel, InvalidMethodExpr, "cannot use method %s of an instantiation as a value (call it)", sel.Sel.Value)
		}
	}
	check.specSelectors = nil
}

// ----------------------------------------------------------------------------
// Move types

const moveTag = `gloss:"move"`

// isMoveType reports whether values of type t are moved rather than
// copied: t is a move struct type, or contains one by value.
func isMoveType(t Type) bool {
	return isMoveType1(t, make(map[Type]bool))
}

func isMoveType1(t Type, seen map[Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *Struct:
		if len(u.fields) > 0 && len(u.tags) > 0 && u.tags[0] == moveTag {
			return true
		}
		for _, f := range u.fields {
			if isMoveType1(f.typ, seen) {
				return true
			}
		}
	case *Array:
		return u.len > 0 && isMoveType1(u.elem, seen)
	}
	return false
}

// A moveState holds the tracked variables that may have been moved, with
// the position of a move. A nil moveState is the state of unreachable
// code.
type moveState map[*Var]syntax.Pos

func (s moveState) clone() moveState {
	if s == nil {
		return nil
	}
	c := make(moveState, len(s))
	for v, p := range s {
		c[v] = p
	}
	return c
}

func joinMoves(a, b moveState) moveState {
	switch {
	case a == nil:
		return b.clone()
	case b == nil:
		return a.clone()
	}
	c := a.clone()
	for v, p := range b {
		if _, ok := c[v]; !ok {
			c[v] = p
		}
	}
	return c
}

func sameMoves(a, b moveState) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for v := range a {
		if _, ok := b[v]; !ok {
			return false
		}
	}
	return true
}

// A moveTarget is a statement that break or continue statements leave.
type moveTarget struct {
	stmt      syntax.Stmt
	breaks    moveState
	continues moveState
}

// A mover checks the moves of move-typed variables in a function body.
type mover struct {
	check   *Checker
	report  bool
	targets []*moveTarget
	tracked map[*Var]bool
	aliases map[*Var]*Var // a union switch's variable narrowed in a case -> the variable switched on
}

// moveCheck reports uses of moved values in the function bodies of files.
func (check *Checker) moveCheck(files []*syntax.File) {
	if check.Uses == nil {
		return
	}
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
				m := &mover{check: check, report: true, tracked: make(map[*Var]bool), aliases: check.narrowedAliases()}
				hasGoto := false
				syntax.Inspect(body, func(n syntax.Node) bool {
					switch n := n.(type) {
					case *syntax.BranchStmt:
						if n.Tok == syntax.Goto {
							hasGoto = true
						}
					case *syntax.Name:
						if v, _ := check.Uses[n].(*Var); v != nil && m.trackable(v) {
							m.tracked[v] = true
						}
					}
					return true
				})
				if len(m.tracked) > 0 && !hasGoto {
					m.stmtList(body.List, moveState{})
				}
			}
			return true
		})
	}
}

func (m *mover) trackable(v *Var) bool {
	return v.pkg == m.check.pkg && v.Kind() != PackageVar && v.Kind() != FieldVar && isMoveType(v.typ)
}

// varOf returns the tracked variable denoted by the name e, if any.
func (m *mover) varOf(e syntax.Expr) *Var {
	n, ok := syntax.Unparen(e).(*syntax.Name)
	if !ok {
		return nil
	}
	v, _ := m.check.Uses[n].(*Var)
	if v == nil || !m.tracked[v] {
		return nil
	}
	return v
}

func (m *mover) stmtList(list []syntax.Stmt, s moveState) moveState {
	for _, st := range list {
		s = m.stmt(st, s)
	}
	return s
}

func (m *mover) stmt(st syntax.Stmt, s moveState) moveState {
	if s == nil {
		return nil // unreachable
	}
	switch st := st.(type) {
	case *syntax.EmptyStmt:
	case *syntax.ExprStmt:
		m.expr(st.X, s, true)
	case *syntax.SendStmt:
		m.expr(st.Chan, s, false)
		m.expr(st.Value, s, true)
	case *syntax.AssignStmt:
		if st.Rhs == nil { // x++ or x--
			m.expr(st.Lhs, s, false)
			break
		}
		for _, r := range syntax.UnpackListExpr(st.Rhs) {
			m.expr(r, s, true)
		}
		for _, l := range syntax.UnpackListExpr(st.Lhs) {
			if v := m.varOf(l); v != nil && (st.Op == 0 || st.Op == syntax.Def) {
				delete(s, v) // (re)initialized
				continue
			}
			m.expr(l, s, false)
		}
	case *syntax.DeclStmt:
		for _, d := range st.DeclList {
			if vd, ok := d.(*syntax.VarDecl); ok && vd.Values != nil {
				for _, v := range syntax.UnpackListExpr(vd.Values) {
					m.expr(v, s, true)
				}
			}
		}
	case *syntax.ReturnStmt:
		for _, r := range syntax.UnpackListExpr(st.Results) {
			m.expr(r, s, true)
		}
		return nil
	case *syntax.CallStmt:
		m.expr(st.Call, s, true)
	case *syntax.BlockStmt:
		return m.stmtList(st.List, s)
	case *syntax.LabeledStmt:
		return m.stmt(st.Stmt, s)
	case *syntax.BranchStmt:
		switch st.Tok {
		case syntax.Break:
			if t := m.target(st.Target); t != nil {
				t.breaks = joinMoves(t.breaks, s)
			}
			return nil
		case syntax.Continue:
			if t := m.target(st.Target); t != nil {
				t.continues = joinMoves(t.continues, s)
			}
			return nil
		}
	case *syntax.IfStmt:
		if st.Init != nil {
			s = m.stmt(st.Init, s)
		}
		m.expr(st.Cond, s, false)
		then := m.stmt(st.Then, s.clone())
		els := s
		if st.Else != nil {
			els = m.stmt(st.Else, s.clone())
		}
		return joinMoves(then, els)
	case *syntax.ForStmt:
		return m.forStmt(st, s)
	case *syntax.SwitchStmt:
		if st.Init != nil {
			s = m.stmt(st.Init, s)
		}
		if g, ok := st.Tag.(*syntax.TypeSwitchGuard); ok {
			m.expr(g.X, s, false)
		} else if st.Tag != nil {
			m.expr(st.Tag, s, !m.narrowsTag(st.Tag))
		}
		t := &moveTarget{stmt: st}
		m.targets = append(m.targets, t)
		var out moveState
		hasDefault := false
		for _, c := range st.Body {
			if c.Cases == nil {
				hasDefault = true
			}
			cs := s.clone()
			if c.Guard != nil {
				m.expr(c.Guard, cs, false)
			}
			out = joinMoves(out, m.stmtList(c.Body, cs))
		}
		m.targets = m.targets[:len(m.targets)-1]
		if !hasDefault {
			out = joinMoves(out, s)
		}
		return joinMoves(out, t.breaks)
	case *syntax.SelectStmt:
		t := &moveTarget{stmt: st}
		m.targets = append(m.targets, t)
		var out moveState
		for _, c := range st.Body {
			cs := s.clone()
			if c.Comm != nil {
				cs = m.stmt(c.Comm, cs)
			}
			out = joinMoves(out, m.stmtList(c.Body, cs))
		}
		m.targets = m.targets[:len(m.targets)-1]
		return joinMoves(out, t.breaks)
	}
	return s
}

func (m *mover) target(stmt syntax.Stmt) *moveTarget {
	for i := len(m.targets) - 1; i >= 0; i-- {
		if m.targets[i].stmt == stmt {
			return m.targets[i]
		}
	}
	return nil
}

// forStmt checks the loop st: its body may run any number of times, so
// the state at the start of an iteration is computed as a fixpoint before
// the body is checked (and errors are reported).
func (m *mover) forStmt(st *syntax.ForStmt, s moveState) moveState {
	if r, ok := st.Init.(*syntax.RangeClause); ok {
		m.expr(r.X, s, false)
	} else if st.Init != nil {
		s = m.stmt(st.Init, s)
	}
	iterate := func(head moveState) (end moveState, t *moveTarget) {
		t = &moveTarget{stmt: st}
		m.targets = append(m.targets, t)
		b := head.clone()
		if st.Cond != nil {
			m.expr(st.Cond, b, false)
		}
		end = m.stmtList(st.Body.List, b)
		end = joinMoves(end, t.continues)
		if st.Post != nil && end != nil {
			end = m.stmt(st.Post, end)
		}
		m.targets = m.targets[:len(m.targets)-1]
		return end, t
	}
	report := m.report
	m.report = false
	head := s
	for range 4 {
		end, _ := iterate(head)
		next := joinMoves(head, end)
		if sameMoves(next, head) {
			break
		}
		head = next
	}
	m.report = report
	_, t := iterate(head)
	exit := t.breaks
	if st.Cond != nil || isRange(st) {
		exit = joinMoves(exit, head)
	}
	return exit
}

func isRange(st *syntax.ForStmt) bool {
	_, ok := st.Init.(*syntax.RangeClause)
	return ok
}

// expr checks the expression e; move reports whether its value is moved.
func (m *mover) expr(e syntax.Expr, s moveState, move bool) {
	if e == nil || s == nil {
		return
	}
	switch e := e.(type) {
	case *syntax.Name:
		v := m.varOf(e)
		if v == nil {
			return
		}
		if p, moved := s[v]; moved {
			if m.report {
				m.check.errorf(e, InvalidCall, "use of moved value %s (moved at %s)", v.name, p)
			}
			return
		}
		if move {
			s[v] = e.Pos()
			if orig := m.aliases[v]; orig != nil {
				s[orig] = e.Pos() // moving a narrowed variable moves what it narrows
			}
		}
	case *syntax.ParenExpr:
		m.expr(e.X, s, move)
	case *syntax.Operation:
		if e.Op == syntax.And && e.Y == nil {
			m.expr(e.X, s, false) // &x borrows x
			return
		}
		m.expr(e.X, s, false)
		m.expr(e.Y, s, false)
	case *syntax.SelectorExpr:
		if spec := m.check.specSelectors[e]; spec != nil {
			m.expr(e.X, s, !spec.addr && !spec.ptr)
			return
		}
		if sel := m.check.Selections[e]; sel != nil {
			switch sel.kind {
			case FieldVal:
				m.expr(e.X, s, move && isMoveType(sel.obj.Type()))
				return
			case MethodVal:
				sig, _ := sel.obj.Type().(*Signature)
				byValue := sig != nil && sig.recv != nil && !isPointer(sig.recv.typ) && !sel.indirect
				m.expr(e.X, s, byValue)
				return
			}
		}
		m.expr(e.X, s, false)
	case *syntax.CallExpr:
		m.expr(e.Fun, s, false)
		for _, a := range e.ArgList {
			m.expr(a, s, true)
		}
	case *syntax.CompositeLit:
		for _, el := range e.ElemList {
			m.expr(el, s, true)
		}
	case *syntax.KeyValueExpr:
		m.expr(e.Key, s, false)
		m.expr(e.Value, s, true)
	case *syntax.TupleExpr:
		for _, el := range e.ElemList {
			m.expr(el, s, true)
		}
	case *syntax.TryExpr:
		m.expr(e.X, s, true)
	case *syntax.SwitchExpr:
		if e.Tag != nil {
			m.expr(e.Tag, s, !m.narrowsTag(e.Tag))
		}
		var out moveState
		for _, c := range e.Body {
			cs := s.clone()
			m.expr(c.Value, cs, true)
			out = joinMoves(out, cs)
		}
		for v, p := range out {
			s[v] = p
		}
	case *syntax.FuncLit:
		// A closure captures (and moves) the variables it uses.
		syntax.Inspect(e.Body, func(n syntax.Node) bool {
			if n, ok := n.(*syntax.Name); ok {
				m.expr(n, s, true)
			}
			return true
		})
	case *syntax.IndexExpr:
		m.expr(e.X, s, false)
		m.expr(e.Index, s, false)
	case *syntax.SliceExpr:
		m.expr(e.X, s, false)
		for _, x := range e.Index {
			m.expr(x, s, false)
		}
	case *syntax.AssertExpr:
		m.expr(e.X, s, move)
	case *syntax.ListExpr:
		for _, x := range e.ElemList {
			m.expr(x, s, move)
		}
	case *syntax.SpreadExpr:
		m.expr(e.X, s, true)
	case *syntax.IsExpr:
		m.expr(e.X, s, false)
	}
}

// narrowsTag reports whether the switch tag e is a variable of union type,
// which the switch narrows in its cases rather than moves: a case moves
// the variable only if it moves the narrowed one (see aliases), as in
// Rust's match on a reference.
func (m *mover) narrowsTag(e syntax.Expr) bool {
	v := m.varOf(e)
	return v != nil && AsUnionType(v.typ) != nil
}

// narrowedAliases maps the variables that union switches and is tests
// narrow to the variables they narrow.
func (check *Checker) narrowedAliases() map[*Var]*Var {
	m := make(map[*Var]*Var, len(check.narrowings)+len(check.narrowedFrom))
	for _, n := range check.narrowings {
		m[n.v] = n.orig
	}
	for v, orig := range check.narrowedFrom {
		m[v] = orig
	}
	return m
}
