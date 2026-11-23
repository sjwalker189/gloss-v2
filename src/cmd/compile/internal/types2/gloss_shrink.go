// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements the parts of the smaller Gloss language (the shrink
// branch): if let, and the rules that remove Go features from Gloss code.

package types2

import (
	"cmd/compile/internal/syntax"
	. "internal/types/errors"
	"strings"
)

// ----------------------------------------------------------------------------
// if let

// An ifLetStmt is a checked if let statement.
type ifLetStmt struct {
	stmt    *syntax.IfStmt
	pat     *pattern
	subject Type
}

// ifLet checks the statement
//
//	if let pattern = x { ... } else { ... }
//
// The variables bound by the pattern are in scope in the first block.
// Unlike a switch, the pattern doesn't have to match every value.
func (check *Checker) ifLet(inner stmtContext, s *syntax.IfStmt) {
	var x operand
	check.expr(nil, &x, s.Cond)
	if x.isValid() && !isPatternSubject(x.typ()) {
		check.errorf(s.Cond, InvalidCond, "if pattern := value needs a value of an enum, tuple or union type, not %s", &x)
		x.invalidate()
	}
	check.openScope(s.Then, "block")
	var p *pattern
	if x.isValid() {
		var binds []*Var
		p = check.pattern(s.Let, x.typ(), true, &binds)
		seen := make(map[string]bool)
		for _, v := range binds {
			if seen[v.name] {
				check.errorf(v, DuplicateDecl, "%s bound more than once in pattern", v.name)
				continue
			}
			seen[v.name] = true
			check.declare(check.scope, nil, v, s.Then.Pos())
			check.usedVars[v] = true
		}
	} else {
		// Declare the names the pattern would bind, to avoid
		// follow-on errors.
		syntax.Inspect(s.Let, func(n syntax.Node) bool {
			if n, ok := n.(*syntax.Name); ok && n.Value != "_" && check.lookup(n.Value) == nil {
				v := NewVar(n.Pos(), check.pkg, n.Value, Typ[Invalid])
				check.declare(check.scope, n, v, s.Then.Pos())
				check.usedVars[v] = true
			}
			return true
		})
	}
	check.stmtList(inner, s.Then.List)
	check.closeScope()
	if p != nil {
		check.ifLets = append(check.ifLets, ifLetStmt{s, p, x.typ()})
	}
}

// lowerIfLet lowers
//
//	if let p = x { body } else ...
//
// to
//
//	if tmp := x; test(p, tmp) { bindings(p, tmp); body } else ...
func (check *Checker) lowerIfLet(il ifLetStmt) {
	s := il.stmt
	l := &lowerer{check, s.Pos()}
	tmp, tmpName := l.newVar(".subject", il.subject)
	s.Init = l.define(tmpName, s.Cond)
	s.Cond = l.patternTest(il.pat, path{v: tmp})
	if s.Cond == nil {
		s.Cond = l.boolConst(true) // an irrefutable pattern
	}
	s.Then.List = append(l.patternBinds(il.pat, path{v: tmp}), s.Then.List...)
	s.Let = nil
}

// ----------------------------------------------------------------------------
// Removed features

// shrunk reports whether the Go features that Gloss removes are errors in
// the package being checked: they are in Gloss packages, except in the
// prelude (gloss/core) and gloss/sys, which are the layer between Gloss
// and Go. The Gloss standard library (gloss/std/...) is written without
// them.
func (check *Checker) shrunk() bool {
	if !check.gloss() {
		return false
	}
	p := check.pkg.path
	return p != "gloss/core" && p != "gloss/sys" && !strings.HasPrefix(p, "gloss/sys/")
}

// removedUniverse returns why the predeclared name is not available in
// Gloss, or "".
func removedUniverse(name string) string {
	switch name {
	case "iota":
		return "Gloss has no iota: use an enum"
	case "complex64", "complex128", "complex", "real", "imag":
		return "Gloss has no complex numbers"
	case "uintptr":
		return "Gloss has no uintptr"
	case "new":
		return "Gloss has no new: use &T(...) for a pointer to a new value"
	}
	return ""
}

// checkUniverse reports an error if obj, the object of e, is a predeclared
// name that Gloss removes. It reports whether the name is allowed.
func (check *Checker) checkUniverse(e *syntax.Name, obj Object) bool {
	if obj.Parent() != Universe || !check.shrunk() {
		return true
	}
	if msg := removedUniverse(obj.Name()); msg != "" {
		check.errorf(e, UnsupportedFeature, "%s", msg)
		return false
	}
	return true
}

// ----------------------------------------------------------------------------
// Ref
//
// Gloss has no pointers. Shared, mutable state is a Ref[T], declared in
// the prelude as an alias for *T, so a Ref costs what a pointer costs:
//
//	c := Ref(Counter{})  // new(Counter{}): a new shared Counter
//	c.n += 1             // fields are selected through the Ref
//	n := c.Get()         // *c: a copy of the Counter
//	c.Set(Counter{})     // *c = Counter{}
//	func (c Ref[Counter]) Inc() { c.n++ }  // a method of Ref[Counter]

// refTypeName returns the prelude's type name Ref, or nil.
func (check *Checker) refTypeName() *TypeName {
	if check.prelude == nil {
		return nil
	}
	tn, _ := check.prelude.scope.Lookup("Ref").(*TypeName)
	return tn
}

// refFun reports whether fun, the function of a call, is Ref or Ref[T]
// (the prelude's Ref). It returns the type argument T, if any.
func (check *Checker) refFun(fun syntax.Expr) (ok bool, targ syntax.Expr) {
	tn := check.refTypeName()
	if tn == nil {
		return false, nil
	}
	if ix, _ := fun.(*syntax.IndexExpr); ix != nil {
		fun, targ = ix.X, ix.Index
	}
	n, _ := fun.(*syntax.Name)
	if n == nil || n.Value != "Ref" {
		return false, nil
	}
	return check.lookup(n.Value) == tn, targ
}

// refCall checks the call Ref(v) or Ref[T](v), which makes a new Ref
// holding a copy of v. hint is the type expected by the context.
func (check *Checker) refCall(x *operand, call *syntax.CallExpr, targ syntax.Expr, hint Type) exprKind {
	if len(call.ArgList) != 1 || call.HasDots {
		check.error(call, WrongArgCount, "Ref expects one argument")
		check.use(call.ArgList...)
		x.invalidate()
		x.expr = call
		return statement
	}
	var T Type
	if targ != nil {
		T = check.varType(targ)
	} else if hint != nil {
		if p, _ := Unalias(hint).(*Pointer); p != nil {
			T = p.base
		}
	}
	check.exprExpected(nil, x, call.ArgList[0], T)
	if x.isValid() {
		check.assignment(x, T, "argument to Ref")
	}
	if !x.isValid() {
		x.expr = call
		return statement
	}
	if T == nil {
		T = x.typ()
	}
	if n, ok := syntax.Unparen(call.ArgList[0]).(*syntax.Name); ok && check.refArg[call] {
		// f(Ref(x)) of a local x passes a copy: remember it, to warn if
		// x is used afterwards (refCopyWarnings).
		if _, obj := check.lookupScope(n.Value); obj != nil {
			if v, ok := obj.(*Var); ok && v.parent != nil && v.parent != check.pkg.scope && v.parent != Universe {
				check.refCopies = append(check.refCopies, refCopy{call, v})
			}
		}
	}
	if check.refs == nil {
		check.refs = make(map[*syntax.CallExpr]Type)
	}
	check.refs[call] = T
	x.mode_ = value
	x.typ_ = NewPointer(T)
	x.expr = call
	return expression
}

// refMethod checks the selector r.Get or r.Set of a Ref r (or of a pointer
// returned by Go code), and reports whether e is one.
func (check *Checker) refMethod(x *operand, e *syntax.SelectorExpr) bool {
	if x.mode() == typexpr {
		return false
	}
	p, _ := Unalias(x.typ()).(*Pointer)
	if p == nil {
		return false
	}
	var sig *Signature
	switch e.Sel.Value {
	case "Get":
		sig = NewSignatureType(nil, nil, nil, nil, NewTuple(NewParam(nopos, nil, "", p.base)), false)
	case "Set":
		sig = NewSignatureType(nil, nil, nil, NewTuple(NewParam(nopos, nil, "v", p.base)), nil, false)
	default:
		return false
	}
	call := check.calling
	if call == nil || call.Fun != e {
		check.errorf(e, InvalidCall, "%s must be called", ExprString(e))
		x.invalidate()
		return true
	}
	if check.refCalls == nil {
		check.refCalls = make(map[*syntax.CallExpr]Type)
	}
	check.refCalls[call] = p.base
	x.mode_ = value
	x.typ_ = sig
	x.expr = e
	return true
}

// refReceivers rewrites the receiver types Ref[T] of the methods in files
// to *T, before the methods are collected, so that they are methods of
// *T (and Ref[T]) like methods with pointer receivers in Go.
func (check *Checker) refReceivers(files []*syntax.File) {
	for _, file := range files {
		for _, d := range file.DeclList {
			f, _ := d.(*syntax.FuncDecl)
			if f == nil || f.Recv == nil {
				continue
			}
			if op, _ := syntax.Unparen(f.Recv.Type).(*syntax.Operation); op != nil && op.Op == syntax.Mul && op.Y == nil {
				continue // a pointer receiver, as in Go
			}
			ix, _ := syntax.Unparen(f.Recv.Type).(*syntax.IndexExpr)
			if ix == nil {
				continue
			}
			if n, _ := ix.X.(*syntax.Name); n == nil || n.Value != "Ref" || check.conf.GlossPrelude == "" || check.pkg.path == check.conf.GlossPrelude {
				continue
			}
			star := new(syntax.Operation)
			star.SetPos(f.Recv.Type.Pos())
			star.Op = syntax.Mul
			star.X = ix.Index
			if check.refStars == nil {
				check.refStars = make(map[*syntax.Operation]bool)
			}
			check.refStars[star] = true
			f.Recv.Type = star
		}
	}
}

// lowerRefs lowers, in place (other lowerings may hold the calls),
// Ref(v) to new(v), r.Get() to T(*r) (a conversion that changes nothing)
// and r.Set(v) to Gloss_refSet(r, v).
func (check *Checker) lowerRefs() {
	for c, T := range check.refs {
		l := &lowerer{check, c.Pos()}
		arg := c.ArgList[0]
		if t := arg.GetTypeInfo().Type; t != nil && !Identical(t, T) && isTyped(t) {
			// Ref[T](v) of a v of another type assignable to T: new(T(v))
			conv := &syntax.CallExpr{Fun: l.typeExpr(T), ArgList: []syntax.Expr{arg}}
			conv.SetPos(arg.Pos())
			check.recordTypeAndValue(conv, value, T, nil)
			arg = conv
		}
		n := l.builtinCall("new", makeSig(NewPointer(T), T), NewPointer(T), false, arg)
		c.Fun = n.Fun
		c.ArgList[0] = arg
	}
	for c, T := range check.refCalls {
		l := &lowerer{check, c.Pos()}
		sel := c.Fun.(*syntax.SelectorExpr)
		if sel.Sel.Value == "Get" {
			deref := new(syntax.Operation)
			deref.SetPos(c.Pos())
			deref.Op = syntax.Mul
			deref.X = sel.X
			check.recordTypeAndValue(deref, variable, T, nil)
			c.Fun = l.typeExpr(T)
			c.ArgList = []syntax.Expr{deref}
			continue
		}
		fn := check.preludeFunc("Gloss_refSet")
		name := syntax.NewName(c.Pos(), fn.name)
		check.recordUse(name, fn)
		inst := check.instance(c.Pos(), fn.typ.(*Signature), []Type{T}, nil, check.context()).(*Signature)
		check.recordInstance(name, []Type{T}, inst)
		check.recordTypeAndValue(name, value, inst, nil)
		c.Fun = name
		c.ArgList = []syntax.Expr{sel.X, c.ArgList[0]}
	}
	for c, T := range check.zeros {
		l := &lowerer{check, c.Pos()}
		nw := l.builtinCall("new", makeSig(NewPointer(T), T), NewPointer(T), false, l.typeExpr(T))
		deref := new(syntax.Operation)
		deref.SetPos(c.Pos())
		deref.Op = syntax.Mul
		deref.X = nw
		check.recordTypeAndValue(deref, variable, T, nil)
		c.Fun = l.typeExpr(T)
		c.ArgList = []syntax.Expr{deref}
	}
	check.refs = nil
	check.refCalls = nil
	check.zeros = nil
}

// ----------------------------------------------------------------------------
// Immutable parameters
//
// Parameters and receivers are immutable: a function can't assign to
// them or to their parts. It can change what they refer to: the value of
// a Ref, and the elements of slices and maps.

// immutableParam returns the parameter (or receiver) of which the
// assignment to x would change a part, or nil.
func (check *Checker) immutableParam(x syntax.Expr) *Var {
	for {
		switch e := x.(type) {
		case *syntax.ParenExpr:
			x = e.X
		case *syntax.Name:
			if v, _ := check.lookup(e.Value).(*Var); v != nil && (v.kind == ParamVar || v.kind == RecvVar) {
				return v
			}
			return nil
		case *syntax.SelectorExpr:
			if !isStructValue(e.X) {
				return nil // a field selected through a Ref, or a qualified name
			}
			x = e.X
		case *syntax.IndexExpr:
			t := e.X.GetTypeInfo().Type
			if t == nil {
				return nil
			}
			if _, ok := t.Underlying().(*Array); !ok {
				return nil // an element of a slice, map or array through a Ref
			}
			x = e.X
		default:
			return nil
		}
	}
}

// isStructValue reports whether x, the operand of a field selector, is a
// struct value (rather than a Ref to a struct, or a package).
func isStructValue(x syntax.Expr) bool {
	t := x.GetTypeInfo().Type
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*Struct)
	return ok
}

// checkMutable reports an error if changing x would change a parameter,
// and reports whether x may be changed. what describes the change.
func (check *Checker) checkMutable(x syntax.Expr, what string) bool {
	if !check.shrunk() {
		return true
	}
	if v := check.immutableParam(x); v != nil {
		if v.kind == RecvVar {
			check.errorf(x, UnassignableOperand, "cannot %s %s: receiver %s is immutable (declare the method with a *%s receiver to change it)", what, ExprString(x), v.name, TypeString(v.typ, check.qualifier))
		} else {
			check.errorf(x, UnassignableOperand, "cannot %s %s: parameter %s is immutable (copy it to a local variable, or pass a pointer)", what, ExprString(x), v.name)
		}
		return false
	}
	return true
}

// odinConstCheck reports an Odin-style constant declaration, N :: v, in
// Gloss code: Gloss declares constants with const.
func (check *Checker) odinConstCheck(d *syntax.ConstDecl) {
	if !check.shrunk() || !d.Odin || !glossStrict {
		return
	}
	check.error(d, UnsupportedFeature, "Gloss declares constants with const, not ::")
}

// glossStrict enables the errors for the syntax that tour-syntax replaces
// (func, ::, if let, (f: v) values, [k: v] maps, ...). It is off while
// the tests and examples are migrated.
const glossStrict = true

// pubName returns the name of the object a Gloss declaration declares for
// name: capitalized if the declaration is pub, so that Go exports it.
func pubName(pub bool, name string) string {
	if pub {
		return syntax.ExportedName(name)
	}
	return name
}

// sharedPlace reports whether e denotes a place in shared storage, of
// which Gloss's & makes a Ref: a package-level variable, an element of a
// slice, a field of a value that a Ref refers to, or an element or field
// of such a place. Locals and parameters are not shared places: Ref(v)
// copies them.
func (check *Checker) sharedPlace(e syntax.Expr) bool {
	switch e := syntax.Unparen(e).(type) {
	case *syntax.IndexExpr:
		t := check.exprType(e.X)
		if t == nil {
			return false
		}
		switch u := t.Underlying().(type) {
		case *Slice:
			return true
		case *Pointer:
			_, isArray := u.base.Underlying().(*Array)
			return isArray
		case *Array:
			return check.sharedPlace(e.X)
		}
	case *syntax.SelectorExpr:
		if n, ok := e.X.(*syntax.Name); ok {
			if _, obj := check.lookupScope(n.Value); obj != nil {
				if pn, isPkg := obj.(*PkgName); isPkg {
					// Another package's variable is shared storage.
					names := append([]string{e.Sel.Value}, glossGoNames(e.Sel.Value)...)
					for _, name := range names {
						if v, ok := pn.imported.scope.Lookup(name).(*Var); ok && v.Exported() {
							return true
						}
					}
					return false
				}
			}
		}
		t := check.exprType(e.X)
		if t == nil {
			return false
		}
		if _, ok := t.Underlying().(*Pointer); ok {
			return true
		}
		if _, ok := t.Underlying().(*Struct); ok {
			return check.sharedPlace(e.X)
		}
	case *syntax.Operation:
		return e.Op == syntax.Mul && e.Y == nil // *p
	case *syntax.Name:
		// A package-level variable is shared storage too.
		if _, obj := check.lookupScope(e.Value); obj != nil {
			if v, ok := obj.(*Var); ok && v.Parent() == check.pkg.scope {
				return true
			}
		}
	}
	return false
}

// A refCopy is a Ref(x) of a local variable x.
type refCopy struct {
	call *syntax.CallExpr
	v    *Var
}

// refCopyWarnings warns about each f(Ref(x)) of a local x that is used
// later in its function: the Ref holds a copy, so what f writes through
// it doesn't change x (as Go's f(&x) would). Make the Ref first (r :=
// Ref(T())), pass it, and use r instead of x.
func (check *Checker) refCopyWarnings() {
	if len(check.refCopies) == 0 || check.Uses == nil || check.conf.GlossWarn == nil {
		check.refCopies = nil
		return
	}
	vars := make(map[*Var][]syntax.Pos)
	for _, c := range check.refCopies {
		vars[c.v] = nil
	}
	for n, obj := range check.Uses {
		if v, ok := obj.(*Var); ok {
			if _, want := vars[v]; want {
				vars[v] = append(vars[v], n.Pos())
			}
		}
	}
	for _, c := range check.refCopies {
		end := syntax.EndPos(c.call)
		for _, pos := range vars[c.v] {
			if pos.Base() == end.Base() && (pos.Line() > end.Line() || pos.Line() == end.Line() && pos.Col() > end.Col()) {
				check.glossWarn(c.call, "Ref(%s) passes a copy of %s, which is used afterwards: what the call writes through the Ref won't change %s (make the Ref first, r := Ref(...), pass r, and use r instead of %s)", c.v.name, c.v.name, c.v.name, c.v.name)
				break
			}
		}
	}
	check.refCopies = nil
	check.refArg = nil
}

// glossImportNames declares the names of the destructured import s
// (import "fmt" as { printf, println }) in the file scope, as a dot import
// would declare all of the package's names. A name is looked up as
// written and then as Go spells it (printf is fmt's Printf); it is
// declared under the name it has in the package, and an identifier
// finds it the same way (printf in the file is Printf).
func (check *Checker) glossImportNames(s *syntax.ImportDecl, imp *Package, pkgName *PkgName, fileScope *Scope) {
	if check.dotImportMap == nil {
		check.dotImportMap = make(map[dotImportKey]*PkgName)
	}
	for _, n := range s.Names {
		var obj Object
		for _, c := range append([]string{n.Value}, glossGoNames(n.Value)...) {
			if o := imp.scope.Lookup(c); o != nil && isExported(c) {
				obj = o
				break
			}
		}
		if obj == nil {
			check.errorf(n, UndeclaredImportedName, "undefined: %s.%s", imp.name, n.Value)
			continue
		}
		if alt := fileScope.Lookup(obj.Name()); alt != nil {
			err := check.newError(DuplicateDecl)
			err.addf(n, "%s redeclared in this block", n.Value)
			err.addAltDecl(alt)
			err.report()
			continue
		}
		fileScope.insert(obj.Name(), obj)
		check.dotImportMap[dotImportKey{fileScope, obj.Name()}] = pkgName
		check.recordUse(n, obj)
	}
}
