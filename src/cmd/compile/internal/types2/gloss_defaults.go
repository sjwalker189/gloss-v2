// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements the default values of parameters:
//
//	fn connect(host string, port int = 80, tls bool = false)
//
// A default is a constant. Only the parameters of a declared function or
// method have them, and only trailing ones (not a variadic one). A call
// may leave out the trailing parameters that have defaults, or, with
// labeled arguments, any of them. A function value's type has no
// defaults: f := connect is a fn(string, int, bool).
//
// The parser declares each default as a package-level constant (see
// syntax.DefaultConstName), so that callers in other packages find it in
// the export data. A call that leaves a parameter out gets an argument
// naming that constant (defaultArg), which the checker gives the
// constant's value.

package types2

import (
	"cmd/compile/internal/syntax"

	. "internal/types/errors"
)

// checkDefaults checks the default values of the parameters of the
// function declaration fdecl of obj.
func (check *Checker) checkDefaults(obj *Func, fdecl *syntax.FuncDecl) {
	sig, _ := obj.typ.(*Signature)
	if sig == nil {
		return
	}
	seen := false
	for i, f := range fdecl.Type.ParamList {
		if f.Default == nil {
			if seen && !(sig.variadic && i == len(fdecl.Type.ParamList)-1) {
				check.errorf(f, BadDecl, "parameter %s needs a default value: it follows a parameter with one", paramName(f))
			}
			continue
		}
		seen = true
		if _, dots := f.Type.(*syntax.DotsType); dots {
			check.error(f.Default, BadDecl, "a variadic parameter can't have a default value")
			continue
		}
		c := check.defaultConst(obj, i)
		if c == nil || c.typ == nil || !isValid(c.typ) {
			continue
		}
		if i >= sig.params.Len() {
			continue
		}
		x := &operand{mode_: constant_, expr: f.Default, typ_: c.typ, val: c.val}
		check.assignment(x, sig.params.At(i).typ, "default value")
	}
}

func paramName(f *syntax.Field) string {
	if f.Name != nil {
		return f.Name.Value
	}
	return "_"
}

// defaultConst returns the constant holding the default value of the
// i'th parameter of the function or method f, or nil if it has none.
func (check *Checker) defaultConst(f *Func, i int) *Const {
	if f == nil || f.pkg == nil {
		return nil
	}
	f = f.Origin()
	sig, _ := f.typ.(*Signature)
	if sig == nil || i >= sig.params.Len() {
		return nil
	}
	recv := ""
	if sig.recv != nil {
		t := sig.recv.typ
		if p, ok := Unalias(t).(*Pointer); ok {
			t = p.base
		}
		if n := asNamed(t); n != nil {
			recv = n.obj.name
		}
	}
	name := syntax.DefaultConstName(recv, f.name, sig.params.At(i).name)
	obj := f.pkg.scope.Lookup(name)
	c, _ := obj.(*Const)
	if c == nil {
		return nil
	}
	if c.typ == nil && c.pkg == check.pkg {
		check.objDecl(c)
	}
	return c
}

// callee returns the function or method that the call's function
// expression fun names, or nil.
func (check *Checker) callee(fun syntax.Expr) *Func {
	switch f := syntax.Unparen(fun).(type) {
	case *syntax.IndexExpr:
		return check.callee(f.X)
	case *syntax.Name:
		if check.Uses != nil {
			fn, _ := check.Uses[f].(*Func)
			return fn
		}
	case *syntax.SelectorExpr:
		if check.Selections != nil {
			if sel, ok := check.Selections[f]; ok {
				fn, _ := sel.obj.(*Func)
				return fn
			}
		}
		if check.Uses != nil {
			fn, _ := check.Uses[f.Sel].(*Func)
			return fn
		}
	}
	return nil
}

// defaultArg returns an argument expression for the default value c of
// a parameter left out of the call, at pos.
func (check *Checker) defaultArg(pos syntax.Pos, c *Const) syntax.Expr {
	n := syntax.NewName(pos, c.name)
	if check.defaultArgs == nil {
		check.defaultArgs = make(map[*syntax.Name]*Const)
	}
	check.defaultArgs[n] = c
	return n
}

// defaultIdent gives x the value of e if e is an argument made by
// defaultArg, and reports whether it was.
func (check *Checker) defaultIdent(x *operand, e *syntax.Name) bool {
	c, ok := check.defaultArgs[e]
	if !ok {
		return false
	}
	x.mode_ = constant_
	x.typ_ = c.typ
	x.val = c.val
	x.expr = e
	return true
}

// fillDefaults appends to the positional arguments of call (whose
// arguments have been evaluated to args, one per expression) the
// default values of the trailing parameters of sig that it leaves out.
// It returns the new arguments.
func (check *Checker) fillDefaults(call *syntax.CallExpr, sig *Signature, args []*operand) []*operand {
	n := sig.params.Len()
	if sig.variadic {
		n--
	}
	if len(args) >= n || len(args) != len(call.ArgList) {
		return args // complete, or f(g()) of a function with several results
	}
	fn := check.callee(call.Fun)
	if fn == nil {
		return args
	}
	consts := make([]*Const, 0, n-len(args))
	for i := len(args); i < n; i++ {
		c := check.defaultConst(fn, i)
		if c == nil {
			return args // the call is missing an argument: arguments reports it
		}
		consts = append(consts, c)
	}
	for _, c := range consts {
		e := check.defaultArg(syntax.EndPos(call), c)
		var x operand
		check.expr(nil, &x, e)
		call.ArgList = append(call.ArgList, e)
		args = append(args, &x)
	}
	return args
}
