// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements Gloss's type match, switch typeof(x) { case T: ... },
// which replaces Go's x.(type):
//
//	switch typeof(x) {            // x a union, an interface or a type
//	case Failed: x.err             // parameter value; in each case x has
//	case Pending, Closed: "idle"   // the case's type (or x's, for several)
//	}
//
// x may be a variable or a field path rooted at one (s.state). The switch
// is checked as Go's type switch (on any(x) for a type parameter) or, for
// a union, as Gloss's union switch. A switch on a type parameter whose
// constraint is a finite set of types must cover the set (or have a
// default); it is then exhaustive, and in the Odin compiler each
// instantiation keeps only its case.
//
// A union type used as a constraint, [T State] for
// type State = Pending | Connected, is the set of its member types.

package types2

import (
	"reflect"

	"cmd/compile/internal/syntax"
	. "internal/types/errors"
)

// A typeofInfo describes a switch on typeof(x) rewritten to a type switch.
type typeofInfo struct {
	arg    syntax.Expr // x
	tparam *TypeParam  // x's type, if a type parameter
}

// typeofArg returns x if e is typeof(x) and typeof is not declared.
func (check *Checker) typeofArg(e syntax.Expr) syntax.Expr {
	if !check.gloss() {
		return nil
	}
	call, ok := e.(*syntax.CallExpr)
	if !ok || call.HasDots || len(call.ArgList) != 1 {
		return nil
	}
	if n, ok := call.Fun.(*syntax.Name); !ok || n.Value != "typeof" || check.lookup("typeof") != nil {
		return nil
	}
	return call.ArgList[0]
}

// rewriteTypeof rewrites the switch on typeof(x) with the given init
// statement, tag and clauses (of a switch statement or expression, after
// its init statement is checked): to a type switch, or to a union switch.
// It reports whether the tag was typeof(x) and the rewrite succeeded.
func (check *Checker) rewriteTypeof(pos syntax.Pos, init *syntax.SimpleStmt, tag *syntax.Expr, body []*syntax.CaseClause) bool {
	arg := check.typeofArg(*tag)
	if arg == nil {
		return false
	}
	var x operand
	check.expr(nil, &x, arg)
	if !x.isValid() {
		*tag = arg
		return false
	}
	t := x.typ()
	tparam, _ := Unalias(t).(*TypeParam)
	union := AsUnionType(t) != nil
	if tparam == nil && !union && !IsInterface(t) {
		check.errorf(arg, InvalidTypeSwitch, "typeof(%s): %s is not a union, interface or type parameter value", arg, t)
		*tag = arg
		return false
	}

	// The name the cases see x by, narrowed to their types.
	name := ""
	field := false // x is a field path, narrowed through a variable named after it
	switch a := syntax.Unparen(arg).(type) {
	case *syntax.Name:
		name = a.Value // a new variable in each case, as with Go's x := x.(type)
	case *syntax.SelectorExpr:
		if isPath(a) {
			// The variable is named after the path: no identifier can
			// clash with it, and tools show it as what it stands for.
			key := syntax.String(a)
			name, field = key, true
			for _, c := range body {
				if lhs := assignsPath(c, key, false); lhs != nil {
					check.errorf(lhs, UnassignableOperand, "cannot assign to %s in a case of switch typeof(%s): in the case, %s is a copy of the matched type", lhs, key, key)
				}
				cases := c.Cases
				c.Cases = nil // the case types are not x
				replaceExprs(reflect.ValueOf(c), func(e syntax.Expr) syntax.Expr {
					if s, ok := e.(*syntax.SelectorExpr); ok && syntax.String(s) == key {
						return syntax.NewName(syntax.StartPos(s), name)
					}
					return nil
				}, make(map[any]bool))
				c.Cases = cases
			}
		}
	}

	if union {
		// Gloss's union switch narrows a variable.
		switch {
		case !field:
			*tag = arg
		case *init != nil:
			check.errorf(arg, InvalidTypeSwitch, "switch typeof(%s) with an init statement: switch on a variable instead", arg)
			*tag = arg
		default:
			as := new(syntax.AssignStmt)
			as.SetPos(pos)
			as.Op = syntax.Def
			as.Lhs = syntax.NewName(syntax.StartPos(arg), name)
			as.Rhs = arg
			*init = as
			check.simpleStmt(as)
			*tag = syntax.NewName(syntax.StartPos(arg), name)
		}
		return true
	}

	guard := new(syntax.TypeSwitchGuard)
	guard.SetPos(arg.Pos())
	guard.X = arg
	if tparam != nil {
		conv := new(syntax.CallExpr)
		conv.SetPos(arg.Pos())
		conv.Fun = syntax.NewName(arg.Pos(), "any")
		conv.ArgList = []syntax.Expr{arg}
		guard.X = conv
	}
	if name != "" {
		guard.Lhs = syntax.NewName(syntax.StartPos(arg), name)
	}
	*tag = guard
	if check.typeofs == nil {
		check.typeofs = make(map[*syntax.TypeSwitchGuard]*typeofInfo)
	}
	check.typeofs[guard] = &typeofInfo{arg: arg, tparam: tparam}
	return true
}

// isPath reports whether e is a field path x.f.g rooted at a name.
func isPath(e syntax.Expr) bool {
	for {
		switch s := syntax.Unparen(e).(type) {
		case *syntax.Name:
			return true
		case *syntax.SelectorExpr:
			e = s.X
		default:
			return false
		}
	}
}

// assignsPath returns an assignment target in the clause c that is the
// path key, or with !exact a field of it (key.f = v), if any. Elements of
// slices and maps are shared with the narrowed copy, so they may be
// assigned.
func assignsPath(c *syntax.CaseClause, key string, exact bool) syntax.Expr {
	var found syntax.Expr
	syntax.Inspect(c, func(n syntax.Node) bool {
		if found != nil {
			return false
		}
		if as, ok := n.(*syntax.AssignStmt); ok && as.Op != syntax.Def {
			for _, lhs := range syntax.UnpackListExpr(as.Lhs) {
				for e := lhs; e != nil; {
					if syntax.String(e) == key {
						found = lhs
						break
					}
					s, ok := e.(*syntax.SelectorExpr)
					if exact || !ok {
						break
					}
					e = s.X
				}
			}
		}
		return true
	})
	return found
}

// typeofCases checks the types of the cases of a switch on typeof(x) with x
// of type parameter type: each must be in the type set of x's constraint,
// and, without a default, the cases must cover it. It reports whether the
// switch is exhaustive.
func (check *Checker) typeofCases(info *typeofInfo, seen map[Type]syntax.Expr, hasDefault bool, pos poser) bool {
	terms := info.tparam.iface().typeSet().terms
	finite := !terms.isAll()
	for _, t := range terms {
		if t.tilde {
			finite = false
		}
	}
	for T, e := range seen {
		if T == nil || !finite {
			continue
		}
		in := false
		for _, t := range terms {
			if Identical(t.typ, T) {
				in = true
			}
		}
		if !in {
			check.errorf(e, InvalidTypeSwitch, "%s is not one of the types of %s (%s)", T, info.tparam, info.tparam.Constraint())
		}
	}
	if !finite {
		if !hasDefault {
			check.errorf(pos, InvalidTypeSwitch, "%s typeof(%s) needs a default case: %s is not limited to a list of types", switchWord(pos), info.arg, info.tparam)
		}
		return false
	}
	for _, t := range terms {
		covered := false
		for T := range seen {
			if T != nil && Identical(t.typ, T) {
				covered = true
			}
		}
		if !covered {
			if !hasDefault {
				check.errorf(pos, InvalidTypeSwitch, "%s typeof(%s) is not exhaustive: missing case %s", switchWord(pos), info.arg, t.typ)
			}
			return false
		}
	}
	return true
}

// unionConstraint returns, for a union type t used as a constraint, the
// implicit interface whose type set is t's members, or nil.
func (check *Checker) unionConstraint(t Type) Type {
	if !check.gloss() || IsInterface(t) {
		return nil
	}
	u := AsUnionType(t)
	if u == nil {
		return nil
	}
	var terms []*Term
	for i := range len(u.fields) - 1 {
		m := unionMember(u, i)
		if m == nil {
			continue // nil is not a type argument
		}
		terms = append(terms, NewTerm(false, m))
	}
	ityp := NewInterfaceType(nil, []Type{NewUnion(terms)})
	ityp.implicit = true
	return ityp
}

// typeSwitchExpr checks the switch expression e on typeof(x), rewritten to
// the type switch guard: like a type switch statement, with each clause's
// value checked by armValue.
func (check *Checker) typeSwitchExpr(e *syntax.SwitchExpr, guard *syntax.TypeSwitchGuard, armValue func(*syntax.CaseClause)) {
	lhs := guard.Lhs
	if lhs != nil {
		check.recordDef(lhs, nil)
	}
	var sx *operand
	var x operand
	check.expr(nil, &x, guard.X)
	if x.isValid() {
		if IsInterface(x.typ()) {
			sx = &x
		} else {
			check.errorf(&x, InvalidTypeSwitch, "%s is not an interface", &x)
		}
	}
	check.multipleSwitchDefaults(e.Body)
	seen := make(map[Type]syntax.Expr)
	hasDefault := false
	for _, c := range e.Body {
		if c.Cases == nil {
			hasDefault = true
		}
		if c.Guard != nil {
			check.error(c.Guard, InvalidCall, "case guards are only allowed when switching on an enum or tuple")
		}
		T := check.caseTypes(sx, syntax.UnpackListExpr(c.Cases), seen)
		check.openScope(c, "case")
		if lhs != nil {
			obj := newVar(LocalVar, lhs.Pos(), check.pkg, lhs.Value, T)
			check.declare(check.scope, nil, obj, c.Colon)
			check.recordImplicit(c, obj)
			check.usedVars[obj] = true
		}
		armValue(c)
		check.closeScope()
	}
	info := check.typeofs[guard]
	switch {
	case info != nil && info.tparam != nil:
		check.typeofCases(info, seen, hasDefault, e)
	case !hasDefault:
		check.error(e, InvalidExprSwitch, "switch expression must have a default clause (or switch exhaustively on an enum, tuple, union or type parameter's types)")
	}
}

// typeofTrap adds to the exhaustive switch s on typeof(x) a default clause
// that panics, so that the backend sees that no value leaves the switch.
func (check *Checker) typeofTrap(s *syntax.SwitchStmt, guard *syntax.TypeSwitchGuard, xtyp Type) {
	l := &lowerer{check, s.Rbrace}
	c := new(syntax.CaseClause)
	c.SetPos(s.Rbrace)
	c.Colon = s.Rbrace
	c.Body = []syntax.Stmt{l.unreachable(s.Rbrace)}
	if guard.Lhs != nil {
		obj := newVar(LocalVar, guard.Lhs.Pos(), check.pkg, guard.Lhs.Value, xtyp)
		check.recordImplicit(c, obj)
		check.usedVars[obj] = true
	}
	s.Body = append(s.Body, c)
}
