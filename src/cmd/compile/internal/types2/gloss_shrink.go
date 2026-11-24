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
// Zero values of type parameters

// lowerZeros lowers, in place, the zero values T() of type parameters T
// to T(*new(T)).
func (check *Checker) lowerZeros() {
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
			if !check.isStructValue(e.X) {
				return nil // a field selected through a pointer, or a qualified name
			}
			x = e.X
		case *syntax.IndexExpr:
			t := check.recordedType(e.X)
			if t == nil {
				return nil
			}
			if _, ok := t.Underlying().(*Array); !ok {
				return nil // an element of a slice or map, or of an array through a pointer
			}
			x = e.X
		default:
			return nil
		}
	}
}

// isStructValue reports whether x, the operand of a field selector, is a
// struct value (rather than a pointer to a struct, or a package).
func (check *Checker) isStructValue(x syntax.Expr) bool {
	t := check.recordedType(x)
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*Struct)
	return ok
}

// recordedType returns the type recorded for the checked expression e, or
// nil. The compiler stores types in the syntax (StoreTypesInSyntax); other
// clients, such as glosstool's language server, get them in Info.Types.
func (check *Checker) recordedType(e syntax.Expr) Type {
	if check.Types != nil {
		if tv, ok := check.Types[e]; ok && tv.Type != nil {
			return tv.Type
		}
	}
	if t, ok := e.GetTypeInfo().Type.(Type); ok {
		return t
	}
	return nil
}

// checkMutable reports an error if changing x would change a parameter,
// and reports whether x may be changed. what describes the change.
func (check *Checker) checkMutable(x syntax.Expr, what string) bool {
	if !check.shrunk() {
		return true
	}
	if v := check.immutableParam(x); v != nil {
		if v.kind == RecvVar {
			check.errorf(x, UnassignableOperand, "cannot %s %s: receiver %s is immutable (declare the method mut fn to change it)", what, ExprString(x), v.name)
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

// pubValueName returns the name of the object a package-level Gloss
// function, variable or constant declares: as pubName, but if that is
// the name of a type of the package (pub fn lexer beside struct Lexer),
// with _ after it, as Gloss tells them apart by their case and Go can't.
// glossGoNames tries that name first.
func (check *Checker) pubValueName(pub bool, name string) string {
	n := pubName(pub, name)
	if n == name {
		return n
	}
	if check.glossTypeNames == nil {
		check.glossTypeNames = make(map[string]bool)
		for _, f := range check.files {
			for _, d := range f.DeclList {
				if t, ok := d.(*syntax.TypeDecl); ok {
					check.glossTypeNames[t.Name.Value] = true
				}
			}
		}
	}
	if check.glossTypeNames[n] {
		n += "_"
	}
	return n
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
					names := append([]string{e.Sel.Value}, glossValueNames(e.Sel.Value)...)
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
		for _, c := range append([]string{n.Value}, glossValueNames(n.Value)...) {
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
		if imp.path == syncPath && obj.Name() == "Spawn" {
			// spawn(() => { ... }) calls spawnVoid (see spawnVoidCall).
			if v := imp.scope.Lookup("SpawnVoid"); v != nil && fileScope.Lookup("SpawnVoid") == nil {
				fileScope.insert("SpawnVoid", v)
				check.dotImportMap[dotImportKey{fileScope, "SpawnVoid"}] = pkgName
			}
		}
	}
}

// glossBrackets reports type arguments written in square brackets in an
// expression of a Gloss file, List[int](), which the parser cannot tell
// from an index expression.
func (check *Checker) glossBrackets(e *syntax.IndexExpr) {
	if !check.gloss() || e.Angle || syntax.GlossOldGenerics || !strings.HasSuffix(e.Pos().Base().Filename(), ".gl") {
		return
	}
	check.errorf(e, UnsupportedFeature, "Gloss writes type arguments in <>: %s<%s> (glosstool v1 -generics rewrites them)", syntax.String(e.X), syntax.String(e.Index))
}
