// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements type checking of Gloss-only constructs:
// expected types, arrow functions, inferred and spread composite
// literals, overload sets, and casts.

package types2

import (
	"cmd/compile/internal/syntax"
	. "internal/types/errors"
	"strings"
)

// gloss reports whether the package being checked is a Gloss package.
func (check *Checker) gloss() bool { return check.conf.Gloss }

// ----------------------------------------------------------------------------
// Expected types

// exprExpected is like expr but, in a Gloss package, passes the type
// expected by the context (which may be nil) to the expression. Arrow
// functions, composite literals without a type and auto_cast
// expressions take their types from it.
func (check *Checker) exprExpected(T *target, x *operand, e syntax.Expr, expected Type) {
	var hint Type
	if check.gloss() {
		hint = expected
	}
	check.rawExpr(T, x, e, hint, false)
	check.exclude(x, 1<<novalue|1<<builtin|1<<typexpr)
	check.singleValue(x)
}

// needsExpectedType reports whether e is a Gloss expression that can only
// be type-checked well once the type expected by its context is known.
// Such call arguments are checked after the callee's parameter types are
// known (see checkDeferredArgs).
func needsExpectedType(e syntax.Expr) bool {
	switch e := syntax.Unparen(e).(type) {
	case *syntax.ImplicitSelector:
		return true
	case *syntax.CallExpr:
		_, ok := e.Fun.(*syntax.ImplicitSelector)
		return ok
	case *syntax.CompositeLit:
		if _, ok := e.Type.(*syntax.ImplicitSelector); ok {
			return true
		}
		return e.Type == nil
	case *syntax.FuncLit:
		return e.Arrow
	case *syntax.AutoCastExpr, *syntax.TupleExpr:
		return true
	}
	return false
}

// needsExpected is like needsExpectedType but also reports an
// undeclared name, which may denote a unit variant of the expected enum
// type (such as None).
func (check *Checker) needsExpected(e syntax.Expr) bool {
	if needsExpectedType(e) {
		return true
	}
	if o, ok := syntax.Unparen(e).(*syntax.Operation); ok && o.Op == syntax.And && o.Y == nil {
		// &v passes the expected type's base on to v.
		return check.needsExpected(o.X)
	}
	if n, ok := syntax.Unparen(e).(*syntax.Name); ok && n.Value != "_" {
		_, obj := check.lookupScope(n.Value)
		return obj == nil
	}
	if c, ok := syntax.Unparen(e).(*syntax.CallExpr); ok {
		// A variant written without a dot, such as Rect(w: 2, h: 3).
		if n, ok := c.Fun.(*syntax.Name); ok && n.Value != "" && 'A' <= n.Value[0] && n.Value[0] <= 'Z' {
			_, obj := check.lookupScope(n.Value)
			if obj == nil {
				return true
			}
			// The call of a generic function such as Some, whose type
			// arguments may come from the expected type: Some(None).
			if f, ok := obj.(*Func); ok && f.Signature().TypeParams().Len() > 0 {
				for _, a := range c.ArgList {
					if check.needsExpected(a) {
						return true
					}
				}
			}
		}
	}
	return false
}

// isUnknown reports whether t mentions a type parameter whose type
// argument has not been inferred yet (see checkDeferredArgs).
func (check *Checker) isUnknown(t Type) bool {
	return len(check.unknownTParams) > 0 && isParameterized(check.unknownTParams, t)
}

// checkDeferredArgs type-checks the call arguments that were deferred by
// genericExprList because they need an expected type. The expected type
// of such an argument is the type of its parameter, after substituting
// the type arguments inferred from the other arguments. tparams and targs
// are the (renamed) type parameters of the callee and the explicitly
// provided type arguments, if any.
func (check *Checker) checkDeferredArgs(pos syntax.Pos, sig *Signature, n int, params *Tuple, tparams []*TypeParam, targs []Type, args []*operand, resultHint Type) {
	known := targs
	if len(tparams) > 0 {
		// List and map literals whose elements have types are checked
		// first, so that they take part in inference: f([1, 2], x => x)
		// infers the element type of f's list parameter.
		for i, a := range args {
			if a.mode() != deferred || !selfTypedLit(check, a.expr) {
				continue
			}
			saved := check.unknownTParams
			check.unknownTParams = tparams
			check.rawExpr(nil, a, a.expr, params.vars[i].typ, false)
			check.exclude(a, 1<<novalue|1<<builtin|1<<typexpr)
			check.singleValue(a)
			check.unknownTParams = saved
		}

		// Infer what we can from the arguments that are not deferred,
		// and from the expected result type.
		var ps []*Var
		var as []*operand
		for i, a := range args {
			if a.mode() != deferred {
				ps = append(ps, params.vars[i])
				as = append(as, a)
			}
		}
		check.inferPartial = true
		var inferred []Type
		if resultHint != nil {
			inferred = check.inferFromResult(pos, sig, tparams, n, targs, NewTuple(ps...), as, resultHint)
		}
		if inferred == nil {
			inferred = check.infer(pos, tparams, targs, NewTuple(ps...), as, false, check.newError(CannotInferTypeArgs))
		}
		if inferred != nil {
			known = inferred
		}
		check.inferPartial = false
	}

	var unknown []*TypeParam
	var kp []*TypeParam
	var kt []Type
	for i, tpar := range tparams {
		if i < len(known) && known[i] != nil {
			kp = append(kp, tpar)
			kt = append(kt, known[i])
		} else {
			unknown = append(unknown, tpar)
		}
	}
	var smap substMap
	if len(kp) > 0 {
		smap = makeSubstMap(kp, kt)
	}

	saved := check.unknownTParams
	defer func() { check.unknownTParams = saved }()
	for i, a := range args {
		if a.mode() != deferred {
			continue
		}
		expected := params.vars[i].typ
		if smap != nil {
			expected = check.subst(pos, expected, smap, nil, check.context())
		}
		check.unknownTParams = unknown
		e := a.expr
		check.rawExpr(nil, a, e, expected, false)
		check.exclude(a, 1<<novalue|1<<builtin|1<<typexpr)
		check.singleValue(a)
	}
}

// selfTypedLit reports whether e is a list or map literal whose type can be
// inferred from its elements.
func selfTypedLit(check *Checker, e syntax.Expr) bool {
	lit, ok := syntax.Unparen(e).(*syntax.CompositeLit)
	if ok && lit.Type == nil && lit.Form == syntax.ObjLit && mapShaped(lit) {
		return !check.needsExpected(lit.ElemList[0].(*syntax.KeyValueExpr).Key)
	}
	if !ok || lit.Type != nil || lit.Form != syntax.ListLit && lit.Form != syntax.MapLit {
		return false
	}
	for _, el := range lit.ElemList {
		if kv, ok := el.(*syntax.KeyValueExpr); ok {
			if !check.needsExpected(kv.Key) && !check.needsExpected(kv.Value) {
				return true
			}
		} else if !check.needsExpected(el) {
			return true
		}
	}
	return false
}

// ----------------------------------------------------------------------------
// Arrow functions

// arrowFunc type-checks the arrow function e. Parameters without a type
// take their types from the expected function type hint. If the expected
// type does not determine the results, they are inferred from the
// function's return statements: the first return statement determines
// them.
func (check *Checker) arrowFunc(x *operand, e *syntax.FuncLit, hint Type) {
	var expected *Signature
	if hint != nil {
		if u, _ := commonUnder(hint, nil); u != nil {
			expected, _ = u.(*Signature)
		}
	}
	if expected != nil && expected.TypeParams().Len() > 0 {
		expected = nil // cannot use a generic function type
	}

	params := e.Type.ParamList
	mismatch := false // parameter count mismatch (reported)
	if expected != nil && len(params) > expected.params.Len() {
		check.errorf(e, WrongArgCount, "arrow function has %d parameters, but %s has %d", len(params), hint, expected.params.Len())
		expected = nil
		mismatch = true
	}

	check.openScope(e.Type, "function")
	check.scope.isFunc = true
	check.recordScope(e.Type, check.scope)
	sig := new(Signature)
	sig.scope = check.scope
	sig.scope.pos = e.Pos()
	sig.scope.end = endPos(e)

	// parameters
	scopePos := e.Pos()
	vars := make([]*Var, 0, len(params))
	for i, f := range params {
		var typ Type
		switch {
		case f.Type != nil:
			if _, ok := f.Type.(*syntax.DotsType); ok {
				check.error(f.Type, InvalidDotDotDot, "arrow functions cannot be variadic")
				typ = Typ[Invalid]
				break
			}
			typ = check.varType(f.Type)
		case expected != nil && !check.isUnknown(expected.params.At(i).typ):
			typ = expected.params.At(i).typ
		case mismatch:
			typ = Typ[Invalid]
		default:
			if f.Name != nil {
				check.errorf(f, CannotInferTypeArgs, "cannot infer type of arrow function parameter %s", f.Name.Value)
			}
			typ = Typ[Invalid]
		}
		if f.Name == nil {
			// (k . int) => ...: the parser reported the unnamed parameter;
			// the language server checks on.
			vars = append(vars, newVar(ParamVar, f.Pos(), check.pkg, "_", typ))
			continue
		}
		par := newVar(ParamVar, f.Name.Pos(), check.pkg, f.Name.Value, typ)
		check.declare(check.scope, f.Name, par, scopePos)
		vars = append(vars, par)
	}
	if expected != nil {
		// Like in JavaScript, an arrow function may ignore trailing
		// parameters of the expected function type.
		for i := len(params); i < expected.params.Len(); i++ {
			vars = append(vars, newVar(ParamVar, e.Pos(), check.pkg, "_", expected.params.At(i).typ))
		}
		if len(params) == expected.params.Len() && len(params) > 0 && params[len(params)-1].Type == nil {
			sig.variadic = expected.variadic
		}
	}
	sig.params = NewTuple(vars...)
	check.closeScope()

	// results
	inferResults := expected == nil || check.isUnknown(expected.results)
	if !inferResults {
		rvars := make([]*Var, expected.results.Len())
		for i := range rvars {
			rvars[i] = newVar(ResultVar, e.Pos(), check.pkg, "", expected.results.At(i).typ)
		}
		sig.results = NewTuple(rvars...)
		if e.ArrowExpr && sig.results.Len() == 0 {
			arrowExprToStmt(e)
		}
	}

	x.mode_ = value
	x.typ_ = sig

	if check.conf.IgnoreFuncBodies {
		if inferResults {
			sig.results = NewTuple()
		}
		return
	}

	decl := check.decl
	iota := check.iota
	if !inferResults {
		check.later(func() {
			check.funcBody(decl, "<arrow function>", sig, e.Body, iota)
		}).describef(e, "arrow function")
		return
	}

	// The result types depend on the body: check it now.
	if check.inferring == nil {
		check.inferring = make(map[*Signature]*syntax.ReturnStmt)
	}
	var ret *syntax.ReturnStmt
	if e.ArrowExpr {
		ret = e.Body.List[0].(*syntax.ReturnStmt)
	}
	check.inferring[sig] = ret
	saved := check.unknownTParams
	check.unknownTParams = nil
	check.funcBody(decl, "<arrow function>", sig, e.Body, iota)
	check.unknownTParams = saved
	if _, ok := check.inferring[sig]; ok {
		// no return statement
		delete(check.inferring, sig)
		sig.results = NewTuple()
	}
	if e.ArrowExpr && sig.results.Len() == 0 {
		arrowExprToStmt(e)
	}
}

// arrowExprToStmt turns the body "return expr" of the expression-bodied
// arrow function e into the expression statement "expr".
func arrowExprToStmt(e *syntax.FuncLit) {
	ret, ok := e.Body.List[0].(*syntax.ReturnStmt)
	if !ok {
		return
	}
	s := new(syntax.ExprStmt)
	s.SetPos(ret.Pos())
	s.X = ret.Results
	e.Body.List[0] = s
}

// inferReturn checks the return statement s of a function whose results
// are being inferred (an arrow function), and sets the results.
func (check *Checker) inferReturn(s *syntax.ReturnStmt) {
	sig := check.sig
	arrowExpr := check.inferring[sig]
	// The arrow function is still inferring its results while its first
	// return statement is checked (see tryExpr).
	defer delete(check.inferring, sig)
	results := syntax.UnpackListExpr(s.Results)
	pos := s.Pos()

	var types []Type
	switch len(results) {
	case 0:
		// no results
	case 1:
		var x operand
		check.rawExpr(nil, &x, results[0], nil, false)
		if x.mode() == novalue && s == arrowExpr {
			// x => f() where f has no results: the arrow function has
			// no results either.
			break
		}
		if t, ok := x.typ().(*Tuple); ok && x.isValid() {
			// return f() where f has several results
			for _, v := range t.vars {
				types = append(types, v.typ)
			}
			break
		}
		check.exclude(&x, 1<<novalue|1<<builtin|1<<typexpr)
		check.singleValue(&x)
		types = append(types, check.resultType(&x))
	default:
		for _, e := range results {
			var x operand
			check.expr(nil, &x, e)
			types = append(types, check.resultType(&x))
		}
	}

	vars := make([]*Var, len(types))
	for i, t := range types {
		vars[i] = newVar(ResultVar, pos, check.pkg, "", t)
	}
	sig.results = NewTuple(vars...)
}

// resultType returns the inferred result type for the returned value x.
func (check *Checker) resultType(x *operand) Type {
	if !x.isValid() {
		return Typ[Invalid]
	}
	t := x.typ()
	if isUntyped(t) {
		if t == Typ[UntypedNil] {
			check.error(x, UntypedNilUse, "cannot infer result type from untyped nil")
			return Typ[Invalid]
		}
		t = Default(t)
		check.assignment(x, t, "return statement")
	}
	return t
}

// ----------------------------------------------------------------------------
// Struct literals with spread elements

// A SpreadField describes how one field of a Gloss struct literal with
// spread elements is initialized.
type SpreadField struct {
	Index  int  // index of the field in the struct type
	Elem   int  // index of the element of the composite literal providing the value
	Source *Var // for a spread element: the field of the spread source providing the value
}

// hasSpread reports whether the composite literal e has spread elements.
func hasSpread(e *syntax.CompositeLit) bool {
	for _, el := range e.ElemList {
		if _, ok := el.(*syntax.SpreadExpr); ok {
			return true
		}
	}
	return false
}

// spreadStructLit type-checks the elements of the struct literal e of type
// base (with underlying struct type utyp), which has spread elements.
// Elements are applied in order: an element sets the fields it names,
// replacing the values set by earlier elements. A spread element ...s
// sets each field of the literal's type that s has a field of the same
// name for.
//
// A spread field whose type isn't assignable to the literal's field is an
// error only if its value is used: not if a later element sets the field,
// and not if the field's type has size zero, such as a typestate marker
// (Server[Connected](...s) for an s of type Server[Pending] with a field
// of type S), whose only value is its zero value.
func (check *Checker) spreadStructLit(e *syntax.CompositeLit, base Type, utyp *Struct) {
	var x operand
	byIndex := make(map[int]SpreadField)
	explicit := make(map[int]bool)
	mismatch := make(map[int]func()) // fields set by a spread of the wrong type

	for i, el := range e.ElemList {
		switch el := el.(type) {
		case *syntax.KeyValueExpr:
			key, _ := el.Key.(*syntax.Name)
			if key == nil {
				check.use(el.Value)
				check.errorf(el, InvalidLitField, "invalid field name %s in struct literal", el.Key)
				continue
			}
			index := structFieldIndex(utyp, check.pkg, key.Value)
			if index < 0 {
				check.use(el.Value)
				check.errorf(el.Key, MissingLitField, "unknown field %s in struct literal of type %s", key.Value, base)
				continue
			}
			fld := utyp.fields[index]
			check.recordUse(key, fld)
			check.exprExpected(nil, &x, el.Value, fld.typ)
			check.assignment(&x, fld.typ, "struct literal")
			if explicit[index] {
				check.errorf(el, DuplicateLitField, "duplicate field name %s in struct literal", fld.name)
			}
			explicit[index] = true
			delete(mismatch, index)
			byIndex[index] = SpreadField{Index: index, Elem: i}

		case *syntax.SpreadExpr:
			check.expr(nil, &x, el.X)
			if !x.isValid() {
				continue
			}
			src := x.typ()
			stype, _ := commonUnder(src, nil)
			if p, ok := stype.(*Pointer); ok {
				stype = p.base.Underlying()
			}
			if _, ok := stype.(*Struct); !ok {
				check.errorf(el.X, InvalidLitField, "cannot spread %s: not a struct or pointer to struct", &x)
				continue
			}
			n := 0
			for index, fld := range utyp.fields {
				obj, _, _ := lookupFieldOrMethod(src, false, check.pkg, fld.name, false)
				sfld, _ := obj.(*Var)
				if sfld == nil || !sfld.IsField() {
					continue
				}
				n++
				y := operand{mode_: variable, expr: el.X, typ_: sfld.typ}
				if ok, _ := y.assignableTo(check, fld.typ, nil); !ok {
					src, fld, sfld := el.X, fld, sfld
					mismatch[index] = func() {
						check.errorf(src, IncompatibleAssign, "cannot spread %s into struct literal of type %s: field %s has type %s, want %s (set it after the spread: %s: ...)", src, base, fld.name, sfld.typ, fld.typ, fld.name)
					}
					delete(byIndex, index) // its old value is replaced
					continue
				}
				delete(mismatch, index)
				byIndex[index] = SpreadField{Index: index, Elem: i, Source: sfld}
			}
			if n == 0 {
				check.errorf(el.X, InvalidLitField, "cannot spread %s into struct literal of type %s: no fields in common", el.X, base)
			}

		default:
			check.use(el)
			check.error(el, MixedStructLit, "struct literal with spread elements must use field:value elements")
		}
	}

	for index := range utyp.fields {
		if report := mismatch[index]; report != nil && !isZeroSize(check, utyp.fields[index].typ) {
			report()
		}
	}

	fields := make([]SpreadField, 0, len(byIndex))
	for index := range utyp.fields {
		if f, ok := byIndex[index]; ok {
			fields = append(fields, f)
		}
	}
	if m := check.Spreads; m != nil {
		m[e] = fields
	}
}

// isZeroSize reports whether values of type t have size zero, so that
// the zero value is the only one. A type that mentions a type parameter
// has no known size.
func isZeroSize(check *Checker, t Type) bool {
	return !mentionsTypeParam(t, 0) && check.conf.sizeof(t) == 0
}

func mentionsTypeParam(t Type, depth int) bool {
	if depth > 16 {
		return true // be conservative with deep or recursive types
	}
	switch t := Unalias(t).(type) {
	case *TypeParam:
		return true
	case *Named:
		for i := range t.TypeArgs().Len() {
			if mentionsTypeParam(t.TypeArgs().At(i), depth+1) {
				return true
			}
		}
		return mentionsTypeParam(t.Underlying(), depth+1)
	case *Pointer:
		return mentionsTypeParam(t.base, depth+1)
	case *Slice:
		return mentionsTypeParam(t.elem, depth+1)
	case *Array:
		return mentionsTypeParam(t.elem, depth+1)
	case *Map:
		return mentionsTypeParam(t.key, depth+1) || mentionsTypeParam(t.elem, depth+1)
	case *Chan:
		return mentionsTypeParam(t.elem, depth+1)
	case *Struct:
		for _, f := range t.fields {
			if mentionsTypeParam(f.typ, depth+1) {
				return true
			}
		}
	}
	return false
}

// structFieldIndex returns the index of the field of s with the given
// name (as seen from package pkg), or -1.
func structFieldIndex(s *Struct, pkg *Package, name string) int {
	for i, f := range s.fields {
		if f.sameId(pkg, name, false) {
			return i
		}
	}
	for _, c := range glossGoNames(name) {
		// the field name of a pub type, declared capitalized, or of a Go
		// type
		if i := structFieldIndex(s, pkg, c); i >= 0 {
			return i
		}
	}
	return -1
}

// ----------------------------------------------------------------------------
// Overload sets

// An OverloadSet is a Gloss explicit overload set: a named group of
// functions. A call of an overload set calls the function of the group
// whose parameters match the arguments of the call.
type OverloadSet struct {
	object
	decl  *syntax.OverloadDecl // nil for imported overload sets
	funcs []*Func              // nil until resolved
	lazy  func() []*Func       // for imported overload sets
}

// NewOverloadSet returns a new overload set with the given functions.
func NewOverloadSet(pos syntax.Pos, pkg *Package, name string, funcs []*Func) *OverloadSet {
	return &OverloadSet{object: object{nil, pos, pkg, name, nil, 0, nopos}, funcs: funcs}
}

// NewOverloadSetLazy returns a new overload set whose functions are
// computed by resolve when they are first needed.
func NewOverloadSetLazy(pos syntax.Pos, pkg *Package, name string, resolve func() []*Func) *OverloadSet {
	return &OverloadSet{object: object{nil, pos, pkg, name, nil, 0, nopos}, lazy: resolve}
}

// Funcs returns the functions of the overload set.
func (s *OverloadSet) Funcs() []*Func {
	if s.funcs == nil && s.lazy != nil {
		s.funcs = s.lazy()
		s.lazy = nil
	}
	return s.funcs
}

// overloadDecl resolves the functions of the overload set obj.
func (check *Checker) overloadDecl(obj *OverloadSet) {
	obj.funcs = []*Func{} // mark resolved, also in case of errors
	seen := make(map[*Func]bool)
	for _, e := range obj.decl.List {
		var x operand
		check.rawExpr(nil, &x, e, nil, true)
		if !x.isValid() {
			continue
		}
		var fn *Func
		switch e := syntax.Unparen(e).(type) {
		case *syntax.Name:
			fn, _ = check.lookup(e.Value).(*Func)
		case *syntax.SelectorExpr:
			if ident, _ := e.X.(*syntax.Name); ident != nil {
				if pname, _ := check.lookup(ident.Value).(*PkgName); pname != nil {
					fn, _ = pname.imported.scope.Lookup(e.Sel.Value).(*Func)
				}
			}
		}
		if fn == nil || fn.Type().(*Signature).Recv() != nil {
			check.errorf(e, InvalidCall, "%s is not a function", e)
			continue
		}
		if fn.Type().(*Signature).TypeParams().Len() > 0 {
			check.errorf(e, InvalidCall, "generic function %s cannot be in an overload set", e)
			continue
		}
		if seen[fn] {
			check.errorf(e, InvalidCall, "duplicate function %s in overload set %s", e, obj.name)
			continue
		}
		seen[fn] = true
		obj.funcs = append(obj.funcs, fn)
	}
	if len(obj.funcs) == 0 && len(obj.decl.List) == 0 {
		check.errorf(obj.decl, InvalidCall, "empty overload set %s", obj.name)
	}
	// An overload set has no type of its own; mark it as checked.
	obj.typ = Typ[Invalid]
}

// overloadSetOf returns the overload set denoted by the function
// expression of a call, if any.
func (check *Checker) overloadSetOf(fun syntax.Expr) *OverloadSet {
	switch e := fun.(type) {
	case *syntax.Name:
		_, obj := check.lookupScope(e.Value)
		set, _ := obj.(*OverloadSet)
		return set
	case *syntax.SelectorExpr:
		ident, _ := e.X.(*syntax.Name)
		if ident == nil {
			return nil
		}
		_, obj := check.lookupScope(ident.Value)
		pname, _ := obj.(*PkgName)
		if pname == nil {
			return nil
		}
		set, _ := pname.imported.scope.Lookup(e.Sel.Value).(*OverloadSet)
		if set != nil && !set.Exported() {
			return nil
		}
		return set
	}
	return nil
}

// overloadCall type-checks the call of the overload set set.
func (check *Checker) overloadCall(x *operand, call *syntax.CallExpr, set *OverloadSet) exprKind {
	// record the use of the overload set's name (and package)
	var name *syntax.Name
	switch e := call.Fun.(type) {
	case *syntax.Name:
		name = e
	case *syntax.SelectorExpr:
		pkgName := e.X.(*syntax.Name)
		_, obj := check.lookupScope(pkgName.Value)
		check.recordUse(pkgName, obj)
		check.usedPkgNames[obj.(*PkgName)] = true
		name = e.Sel
	}
	if set.pkg == check.pkg {
		check.objDecl(set)
	}

	args, _ := check.genericExprList(call.ArgList)
	check.applySliceSpread(call, args)
	for _, a := range args {
		if a.mode() == invalid {
			check.use(call.ArgList...)
			x.invalidate()
			x.expr = call
			return statement
		}
	}

	best, ambiguous := check.chooseOverload(set.Funcs(), args, hasDots(call))
	if best == nil {
		var types []Type
		for _, a := range args {
			if a.mode() != deferred {
				types = append(types, a.typ())
			}
		}
		check.errorf(call, InvalidCall, "no function in overload set %s matches arguments %s", set.name, check.typesSummary(types, false, hasDots(call)))
		x.invalidate()
		x.expr = call
		return statement
	}
	if ambiguous != nil {
		check.errorf(call, InvalidCall, "ambiguous call of overload set %s: %s and %s both match", set.name, best.name, ambiguous.name)
		x.invalidate()
		x.expr = call
		return statement
	}

	// The call calls best: record it as the function denoted by name.
	check.recordUse(name, best)
	check.addDeclDep(best)
	sig := best.Type().(*Signature)
	x.mode_ = value
	x.typ_ = sig
	x.expr = call.Fun
	check.record(x)

	sig = check.arguments(call, sig, nil, nil, args, nil)
	x.expr = call
	check.hasCallOrRecv = true
	switch sig.results.Len() {
	case 0:
		x.mode_ = novalue
	case 1:
		x.mode_ = value
		x.typ_ = sig.results.vars[0].typ
	default:
		x.mode_ = value
		x.typ_ = sig.results
	}
	return statement
}

// chooseOverload returns the function of funcs whose parameters best
// match args. A function matches if every argument is assignable to its
// parameter; it matches an argument better if the argument's type (or
// default type, for untyped constants) is identical to the parameter's
// type. If several functions match equally well, the second one is
// returned as ambiguous.
func (check *Checker) chooseOverload(funcs []*Func, args []*operand, ddd bool) (best, ambiguous *Func) {
	bestScore := -1
	for _, fn := range funcs {
		score, ok := check.overloadScore(fn.Type().(*Signature), args, ddd)
		if !ok {
			continue
		}
		switch {
		case score > bestScore:
			best, ambiguous, bestScore = fn, nil, score
		case score == bestScore:
			ambiguous = fn
		}
	}
	return
}

func (check *Checker) overloadScore(sig *Signature, args []*operand, ddd bool) (score int, ok bool) {
	n := sig.params.Len()
	if ddd && !sig.variadic {
		return 0, false
	}
	if sig.variadic && !ddd {
		if len(args) < n-1 {
			return 0, false
		}
	} else if len(args) != n {
		return 0, false
	}
	for i, a := range args {
		var ptyp Type
		if sig.variadic && !ddd && i >= n-1 {
			ptyp = sig.params.vars[n-1].typ.(*Slice).elem
		} else {
			ptyp = sig.params.vars[i].typ
		}
		if a.mode() == deferred {
			continue // checked once the function is chosen
		}
		atyp := a.typ()
		if isUntyped(atyp) && atyp != Typ[UntypedNil] {
			atyp = Default(atyp)
		}
		if Identical(atyp, ptyp) {
			score += 2
			continue
		}
		if ok, _ := a.assignableTo(check, ptyp, nil); !ok {
			return 0, false
		}
		score++
	}
	return score, true
}

// ----------------------------------------------------------------------------
// Casts

// autoCast type-checks auto_cast e.X: the conversion of e.X to the
// expected type hint.
func (check *Checker) autoCast(x *operand, e *syntax.AutoCastExpr, hint Type) {
	if check.nonNil() {
		// The standard library, ported from Go, still uses it.
		check.error(e, InvalidConversion, "Gloss has no auto_cast: convert with T(x)")
	}
	check.expr(nil, x, e.X)
	if !x.isValid() {
		return
	}
	if hint == nil {
		check.error(e, InvalidConversion, "auto_cast needs a type from context (an assignment, argument, or return)")
		x.invalidate()
		return
	}
	check.conversion(x, hint)
}

// transmute type-checks transmute(T) e.X: the bits of e.X reinterpreted
// as a value of type T. T and the type of e.X must have the same size
// and must not contain pointers.
func (check *Checker) transmute(x *operand, e *syntax.TransmuteExpr) {
	T := check.varType(e.Type)
	check.expr(nil, x, e.X)
	if !x.isValid() || !isValid(T) {
		x.invalidate()
		return
	}
	if isUntyped(x.typ()) {
		check.errorf(x, InvalidConversion, "cannot transmute untyped value %s (convert it to a sized type first)", x)
		x.invalidate()
		return
	}
	for _, t := range []Type{x.typ(), T} {
		if isTypeParam(t) {
			check.errorf(e, InvalidConversion, "cannot transmute type parameter type %s", t)
			x.invalidate()
			return
		}
		if hasPointers(t) {
			check.errorf(e, InvalidConversion, "cannot transmute %s: type %s contains pointers", x.expr, t)
			x.invalidate()
			return
		}
	}
	if s1, s2 := check.conf.sizeof(x.typ()), check.conf.sizeof(T); s1 != s2 {
		check.errorf(e, InvalidConversion, "cannot transmute %s (%d bytes) to %s (%d bytes): sizes differ", x.typ(), s1, T, s2)
		x.invalidate()
		return
	}
	x.mode_ = value
	x.typ_ = T
}

// hasPointers reports whether values of type t contain pointers.
func hasPointers(t Type) bool {
	switch u := t.Underlying().(type) {
	case *Basic:
		return u.kind == String || u.kind == UnsafePointer
	case *Array:
		return u.len > 0 && hasPointers(u.elem)
	case *Struct:
		for _, f := range u.fields {
			if hasPointers(f.typ) {
				return true
			}
		}
		return false
	}
	return true // pointers, slices, maps, channels, functions, interfaces
}

// ----------------------------------------------------------------------------
// Prelude

// collectionAliases returns the generic aliases List[T any] = []T and
// Map[K comparable, V any] = map[K]V, as declared by the prelude.
func collectionAliases() []*Alias {
	tparam := func(name string, constraint Type) *TypeParam {
		return NewTypeParam(NewTypeName(nopos, nil, name, nil), constraint)
	}
	anyT := Universe.Lookup("any").Type()
	t := tparam("T", anyT)
	list := NewAlias(NewTypeName(nopos, nil, "List", nil), NewSlice(t))
	list.SetTypeParams([]*TypeParam{t})
	k, v := tparam("K", universeComparable.Type()), tparam("V", anyT)
	m := NewAlias(NewTypeName(nopos, nil, "Map", nil), NewMap(k, v))
	m.SetTypeParams([]*TypeParam{k, v})
	return []*Alias{list, m}
}

// declarePrelude imports the Gloss prelude and declares its exported
// names in a scope between the universe and the package scope, so that
// they are visible in all files but shadowed by package declarations.
func (check *Checker) declarePrelude() {
	var imp *Package
	if check.conf.GlossPrelude != "" && !GlossBelowPrelude(check.pkg.path) {
		imp = check.importPackage(nopos, check.conf.GlossPrelude, "")
	}
	if imp == nil || imp.fake {
		// Without a prelude (as in tests), float, List and Map are
		// still available.
		scope := NewScope(Universe, nopos, nopos, "prelude")
		scope.insert("float", NewTypeName(nopos, nil, "float", Typ[Float64]))
		for _, a := range collectionAliases() {
			scope.insert(a.obj.name, a.obj)
		}
		check.pkg.scope.parent = scope
		return
	}
	check.prelude = imp
	scope := NewScope(Universe, nopos, nopos, "prelude")
	// Gloss's library may use the prelude's hooks for the compiler (fmt
	// sets Gloss_sprint); other packages don't see them.
	library := strings.HasPrefix(check.pkg.path, "gloss/")
	for _, name := range imp.scope.Names() {
		if !isExported(name) || strings.Contains(name, ".") || strings.HasPrefix(name, "Gloss_") && !library {
			continue // not an exported identifier (e.g., a generic method T.m), or for the compiler
		}
		if obj := imp.scope.Lookup(name); obj != nil {
			scope.insert(name, obj)
		}
	}
	// Gloss: float is float64.
	scope.insert("float", NewTypeName(nopos, nil, "float", Typ[Float64]))
	check.pkg.scope.parent = scope
}

// preludeResult returns the instantiated prelude type Result[T, E], or
// nil if there is no prelude.
func (check *Checker) preludeResult(pos syntax.Pos, T, E Type) Type {
	if check.prelude == nil {
		return nil
	}
	tname, _ := check.prelude.scope.Lookup("Result").(*TypeName)
	if tname == nil {
		return nil
	}
	return check.instance(pos, tname.typ.(*Named), []Type{T, E}, nil, check.context())
}

// asGoResult reports whether the multi-valued call x, with results t,
// is used as a Result: its last result is an error and a Result type is
// available. If so, it sets x to the Result value.
func (check *Checker) asGoResult(x *operand, t *Tuple) bool {
	n := t.Len()
	if n < 2 || !Identical(t.At(n-1).typ, universeError) {
		return false
	}
	call, _ := syntax.Unparen(x.expr).(*syntax.CallExpr)
	if call == nil || check.sig == nil {
		return false
	}
	var T Type
	if n == 2 {
		T = t.At(0).typ
	} else {
		elems := make([]Type, n-1)
		for i := range elems {
			elems[i] = t.At(i).typ
		}
		T = NewTupleType(check.pkg, elems...)
	}
	res := check.preludeResult(call.Pos(), T, universeError)
	if res == nil {
		return false
	}
	if check.goResults == nil {
		check.goResults = make(map[*syntax.CallExpr]Type)
	}
	check.goResults[call] = res
	x.mode_ = value
	x.typ_ = res
	return true
}

// ----------------------------------------------------------------------------
// Extension methods

// extensionReceiver reports whether x, the operand of the selector e, is
// a slice or map that has the methods of the corresponding prelude type
// (List or Map). If so, it converts x, and e.X, to that type: xs.Map(f)
// becomes List[T](xs).Map(f).
func (check *Checker) extensionReceiver(x *operand, e *syntax.SelectorExpr) bool {
	if check.prelude == nil || !isValid(x.typ()) {
		return false
	}
	var name string
	var targs []Type
	switch u := x.typ().Underlying().(type) {
	case *Slice:
		name, targs = "List", []Type{u.elem}
	case *Map:
		name, targs = "Map", []Type{u.key, u.elem}
	default:
		return false
	}
	tname, _ := check.prelude.scope.Lookup(name).(*TypeName)
	if tname == nil {
		return false
	}
	T := check.instance(e.Pos(), tname.typ.(*Named), targs, nil, check.context())

	// Only convert if T has the method. A mut fn, xs.push(v), changes
	// the variable itself, through a pointer: (*T)(&xs).
	obj, _, indirect := lookupFieldOrMethod(T, false, check.pkg, e.Sel.Value, false)
	if obj == nil {
		if !indirect || x.mode() != variable {
			return false
		}
		if obj, _, _ = lookupFieldOrMethod(T, true, check.pkg, e.Sel.Value, false); obj == nil {
			return false
		}
		if check.shrunk() {
			check.checkMutable(e.X, "call mut fn "+strings.ToLower(e.Sel.Value[:1])+e.Sel.Value[1:]+" on")
		}
		addr := new(syntax.Operation)
		addr.SetPos(e.X.Pos())
		addr.Op = syntax.And
		addr.X = e.X
		check.recordTypeAndValue(addr, value, NewPointer(x.typ()), nil)
		T = NewPointer(T)
		e.X = addr
	}

	// Replace e.X by the conversion T(e.X).
	fun := syntax.NewName(e.X.Pos(), name)
	check.recordTypeAndValue(fun, typexpr, T, nil)
	conv := new(syntax.CallExpr)
	conv.SetPos(e.X.Pos())
	conv.Fun = fun
	conv.ArgList = []syntax.Expr{e.X}
	check.recordTypeAndValue(conv, value, T, nil)
	e.X = conv
	x.mode_ = value
	x.typ_ = T
	x.expr = conv
	return true
}

// extensionMutFn reports whether name is a mut fn of the prelude type
// (List or Map) that gives a value of type typ its methods.
func (check *Checker) extensionMutFn(typ Type, name string) bool {
	if check.prelude == nil || !isValid(typ) {
		return false
	}
	var tname string
	switch typ.Underlying().(type) {
	case *Slice:
		tname = "List"
	case *Map:
		tname = "Map"
	default:
		return false
	}
	obj, _ := check.prelude.scope.Lookup(tname).(*TypeName)
	if obj == nil {
		return false
	}
	named, _ := obj.typ.(*Named)
	if named == nil {
		return false
	}
	for i := range named.NumMethods() {
		if m := named.Method(i); m.name == name {
			_, ptr := m.Signature().Recv().Type().(*Pointer)
			return ptr
		}
	}
	return false
}

// glossGoNames returns the Go names that the lowerCamelCase name can stand
// for, most likely first: the name capitalized (println is Println), then
// with more of its leading lowercase letters capitalized, for Go names
// beginning with an initialism (eof is EOF, utfMax is UTFMax). It returns
// nil if name doesn't begin with a lowercase letter.
func glossGoNames(name string) []string {
	n := 0
	for n < len(name) && 'a' <= name[n] && name[n] <= 'z' {
		n++
	}
	if n == 0 {
		return nil
	}
	names := make([]string, 0, n)
	b := []byte(name)
	for i := range n {
		b[i] -= 'a' - 'A'
		names = append(names, string(b))
	}
	return names
}

// glossValueNames is glossGoNames for a name looked up in a package's
// scope: first the name of a pub value named like a type of its package
// (pub fn lexer beside struct Lexer is Lexer_, see pubValueName).
func glossValueNames(name string) []string {
	names := glossGoNames(name)
	if names == nil {
		return nil
	}
	return append([]string{names[0] + "_"}, names...)
}

// mapShaped reports whether the Gloss object literal e looks like a map
// literal: it has entries, all of them key: value, and no key is a bare
// name (a bare name is a struct field: {name: v}).
func mapShaped(e *syntax.CompositeLit) bool {
	if len(e.ElemList) == 0 {
		return false
	}
	for _, el := range e.ElemList {
		kv, ok := el.(*syntax.KeyValueExpr)
		if !ok {
			return false
		}
		if _, ok := kv.Key.(*syntax.Name); ok {
			return false
		}
	}
	return true
}

// objLitForm returns the form of the Gloss object literal {...} e with
// the expected type hint: a map literal if a map is expected, or if
// nothing is and e looks like a map; otherwise a struct value.
func objLitForm(e *syntax.CompositeLit, hint Type) syntax.LitForm {
	if hint != nil {
		if u := AsUnionType(hint); u != nil {
			for i := range len(u.fields) - 1 {
				if m := unionMember(u, i); m != nil {
					if _, ok := m.Underlying().(*Map); ok && (mapShaped(e) || len(e.ElemList) == 0) {
						return syntax.MapLit
					}
				}
			}
			return syntax.ParenLit
		}
		if u, _ := commonUnder(hint, nil); u != nil {
			switch u.(type) {
			case *Map:
				return syntax.MapLit
			case *Struct:
				return syntax.ParenLit
			}
			if mapShaped(e) {
				return syntax.MapLit
			}
			return syntax.ParenLit
		}
	}
	if mapShaped(e) || len(e.ElemList) == 0 {
		return syntax.MapLit
	}
	return syntax.ParenLit
}

// methodName returns the name of the method m as the code being checked
// writes it: in Gloss, Go's methods are lowerCamelCase (Write is write,
// Error error).
func (check *Checker) methodName(m *Func) string {
	if check == nil || !check.gloss() {
		return m.name
	}
	return glossFuncName(m.name)
}

// glossFuncName returns the Go name of a function or method as Gloss
// writes it, lowering its leading capitals: Println is println, URLPath
// urlPath. (It inverts glossGoNames.)
func glossFuncName(name string) string {
	r := 0
	for r < len(name) && 'A' <= name[r] && name[r] <= 'Z' {
		r++
	}
	switch {
	case r == 0:
		return name
	case r > 1 && r < len(name) && 'a' <= name[r] && name[r] <= 'z':
		r-- // URLPath: the last capital starts the next word
	}
	return strings.ToLower(name[:r]) + name[r:]
}

// GlossBelowPrelude reports whether the package path is gloss/sys or one
// of its subpackages, the layer between Go and Gloss that the prelude
// itself imports: they are Gloss packages without the prelude.
func GlossBelowPrelude(path string) bool {
	return IsGlossBasePath(path) || path == "gloss/sys" || strings.HasPrefix(path, "gloss/sys/")
}
