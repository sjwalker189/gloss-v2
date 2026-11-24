// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements typechecking of call and selector expressions.

package types2

import (
	"cmd/compile/internal/syntax"
	"go/constant"
	. "internal/types/errors"
	"strings"
)

// funcInst type-checks a function instantiation.
// The incoming x must be a generic function.
// If inst != nil, it provides some or all of the type arguments (inst.Index).
// If target != nil, it may be used to infer missing type arguments of x, if any.
// At least one of T or inst must be provided.
//
// There are two modes of operation:
//
//  1. If infer == true, funcInst infers missing type arguments as needed and
//     instantiates the function x. The returned results are nil.
//
//  2. If infer == false and inst provides all type arguments, funcInst
//     instantiates the function x. The returned results are nil.
//     If inst doesn't provide enough type arguments, funcInst returns the
//     available arguments; x remains unchanged.
//
// If an error (other than a version error) occurs in any case, it is reported
// and x.mode is set to invalid.
func (check *Checker) funcInst(T *target, pos syntax.Pos, x *operand, inst *syntax.IndexExpr, infer bool) []Type {
	assert(T != nil || inst != nil)

	var instErrPos poser
	if inst != nil {
		instErrPos = inst.Pos()
		x.expr = inst // if we don't have an index expression, keep the existing expression of x
	} else {
		instErrPos = pos
	}
	versionErr := !check.verifyVersionf(instErrPos, go1_18, "function instantiation")

	// targs and xlist are the type arguments and corresponding type expressions, or nil.
	var targs []Type
	var xlist []syntax.Expr
	if inst != nil {
		xlist = syntax.UnpackListExpr(inst.Index)
		targs = check.typeList(xlist)
		if targs == nil {
			x.invalidate()
			return nil
		}
		assert(len(targs) == len(xlist))
	}

	// Check the number of type arguments (got) vs number of type parameters (want).
	// Note that x is a function value, not a type expression, so we don't need to
	// call Underlying below.
	sig := x.typ().(*Signature)
	got, want := len(targs), sig.TypeParams().Len()
	if got > want {
		// Providing too many type arguments is always an error.
		check.errorf(xlist[got-1], WrongTypeArgCount, "got %d type arguments but want %d", got, want)
		x.invalidate()
		return nil
	}

	if got < want {
		if !infer {
			return targs
		}

		// If the uninstantiated or partially instantiated function x is used in
		// an assignment (tsig != nil), infer missing type arguments by treating
		// the assignment
		//
		//    var tvar tsig = x
		//
		// like a call g(tvar) of the synthetic generic function g
		//
		//    func g[type_parameters_of_x](func_type_of_x)
		//
		var args []*operand
		var params []*Var
		var reverse bool
		if T != nil && sig.tparams != nil {
			if !versionErr && !check.allowVersion(go1_21) {
				if inst != nil {
					check.versionErrorf(instErrPos, go1_21, "partially instantiated function in assignment")
				} else {
					check.versionErrorf(instErrPos, go1_21, "implicitly instantiated function in assignment")
				}
			}
			gsig := NewSignatureType(nil, nil, nil, sig.params, sig.results, sig.variadic)
			params = []*Var{NewParam(x.Pos(), check.pkg, "", gsig)}
			// The type of the argument operand is tsig, which is the type of the LHS in an assignment
			// or the result type in a return statement. Create a pseudo-expression for that operand
			// that makes sense when reported in error messages from infer, below.
			expr := syntax.NewName(x.Pos(), T.desc)
			args = []*operand{{mode_: value, expr: expr, typ_: T.sig}}
			reverse = true
		}

		// Rename type parameters to avoid problems with recursive instantiations.
		// Note that NewTuple(params...) below is (*Tuple)(nil) if len(params) == 0, as desired.
		tparams, params2 := check.renameTParams(pos, sig.TypeParams().list(), NewTuple(params...))

		err := check.newError(CannotInferTypeArgs)
		targs = check.infer(pos, tparams, targs, params2.(*Tuple), args, reverse, err)
		if targs == nil {
			if !err.empty() {
				err.report()
			}
			x.invalidate()
			return nil
		}
		got = len(targs)
	}
	assert(got == want)

	// instantiate function signature
	sig = check.instantiateSignature(x.Pos(), x.expr, sig, targs, xlist)

	x.typ_ = sig
	x.mode_ = value
	return nil
}

func (check *Checker) instantiateSignature(pos syntax.Pos, expr syntax.Expr, typ *Signature, targs []Type, xlist []syntax.Expr) (res *Signature) {
	assert(check != nil)
	assert(len(targs) == typ.TypeParams().Len())

	if check.conf.Trace {
		check.trace(pos, "-- instantiating signature %s with %s", typ, targs)
		check.indent++
		defer func() {
			check.indent--
			check.trace(pos, "=> %s (under = %s)", res, res.Underlying())
		}()
	}

	// For signatures, Checker.instance will always succeed because the type argument
	// count is correct at this point (see assertion above); hence the type assertion
	// to *Signature will always succeed.
	inst := check.instance(pos, typ, targs, nil, check.context()).(*Signature)
	assert(inst.TypeParams().Len() == 0) // signature is not generic anymore
	check.recordInstance(expr, targs, inst)
	assert(len(xlist) <= len(targs))

	// verify instantiation lazily (was go.dev/issue/50450)
	check.later(func() {
		tparams := typ.TypeParams().list()
		// check type constraints
		if i, err := check.verify(pos, tparams, targs, check.context()); err != nil {
			// best position for error reporting
			pos := pos
			if i < len(xlist) {
				pos = syntax.StartPos(xlist[i])
			}
			check.softErrorf(pos, InvalidTypeArg, "%s", err)
		} else {
			check.mono.recordInstance(check.pkg, pos, tparams, targs, xlist)
		}
	}).describef(pos, "verify instantiation")

	return inst
}

func (check *Checker) callExpr(x *operand, call *syntax.CallExpr) exprKind {
	if call.Spawn {
		check.error(call, InvalidCall, "Gloss has no spawn expression: call sync.spawn(() => f(x)), a Task")
		check.use(call.ArgList...)
		x.invalidate()
		x.expr = call
		return statement
	}
	if call.Cast && check.nonNil() {
		check.errorf(call.Pos(), InvalidConversion, "Gloss has no cast: write the conversion %s(x)", syntax.String(call.Fun))
	}
	hint := check.callHint
	check.callHint = nil
	if check.isEchoCall(call) {
		// Gloss: echo(x) is echo x.
		check.echoExpr(x, call, call.ArgList[0], hint)
		if !x.isValid() {
			return statement
		}
		return expression
	}
	if check.gloss() {
		check.spawnVoidCall(call)
		if ct, ok := call.Fun.(*syntax.ChanType); ok && !hasDots(call) {
			// Gloss: chan T() and chan T(n) make a channel, like
			// make(chan T) and make(chan T, n).
			mk := syntax.NewName(call.Fun.Pos(), "make")
			call.ArgList = append([]syntax.Expr{ct}, call.ArgList...)
			call.Fun = mk
		}
		if ref, handled, ok := check.variantOf(call.Fun, hint); handled {
			if !ok {
				check.use(call.ArgList...)
				x.invalidate()
				x.expr = call
				return statement
			}
			return check.variantCall(x, call, ref, hint)
		}
		if set := check.overloadSetOf(call.Fun); set != nil {
			return check.overloadCall(x, call, set)
		}
	}

	var inst *syntax.IndexExpr // function instantiation, if any
	if iexpr, _ := call.Fun.(*syntax.IndexExpr); iexpr != nil {
		if check.indexExpr(x, iexpr) {
			// Delay function instantiation to argument checking,
			// where we combine type and value arguments for type
			// inference.
			assert(x.mode() == value)
			inst = iexpr
		}
		x.expr = iexpr
		check.record(x)
	} else {
		outer := check.calling
		check.calling = call
		check.exprOrType(x, call.Fun, true)
		check.calling = outer
	}
	// x.typ may be generic

	switch x.mode() {
	case invalid:
		check.use(call.ArgList...)
		x.expr = call
		return statement

	case typexpr:
		// conversion
		if check.gloss() && len(call.ArgList) == 1 && !hasDots(call) && isGeneric(x.typ()) {
			// Gloss: List(xs) infers the type arguments of List from xs.
			return check.inferredConversion(x, call)
		}
		check.nonGeneric(nil, x)
		if !x.isValid() {
			return conversion
		}
		T := x.typ()
		x.invalidate()
		// We cannot convert a value to an incomplete type; make sure it's complete.
		if !check.isComplete(T) {
			x.expr = call
			return conversion
		}
		if check.gloss() && !call.Cast && AsEnumType(T) != nil && (len(call.ArgList) != 1 || hasLabels(call.ArgList)) {
			check.errorf(call, InvalidCall, "cannot construct enum %s: construct one of its variants", T)
			check.useElems(call.ArgList, false)
			x.expr = call
			return statement
		}
		if _, isArray := T.Underlying().(*Array); check.gloss() && !call.Cast && (isConstructible(T) || isArray && len(call.ArgList) == 0 && !isTypeParam(T)) {
			// Gloss: T(f: v, ...) constructs a struct value, and T() is
			// the zero value of a struct or array type.
			check.construction(x, call, T)
			x.expr = call
			if !x.isValid() {
				return statement
			}
			return expression
		}
		if _, isChan := T.Underlying().(*Chan); isChan && asNamed(T) != nil && check.gloss() && !call.Cast && !hasDots(call) && len(call.ArgList) <= 1 {
			// Gloss: Channel[T]() and Channel[T](n) (or (buffer: n)) make a
			// channel of a named channel type, like make(Channel[T], n).
			args := call.ArgList
			if len(args) == 1 {
				if kv, ok := args[0].(*syntax.KeyValueExpr); ok {
					if n, ok := kv.Key.(*syntax.Name); ok && n.Value == "buffer" {
						args = []syntax.Expr{kv.Value}
					}
				}
			}
			call.ArgList = append([]syntax.Expr{call.Fun}, args...)
			call.Fun = syntax.NewName(call.Fun.Pos(), "make")
			return check.callExpr(x, call)
		}
		if len(call.ArgList) == 0 && check.gloss() && !call.Cast && isTypeParam(T) {
			// Gloss: T() is the zero value of the type parameter T,
			// lowered to T(*new(T)).
			if check.zeros == nil {
				check.zeros = make(map[*syntax.CallExpr]Type)
			}
			check.zeros[call] = T
			x.mode_ = value
			x.typ_ = T
			x.expr = call
			check.recordTypeAndValue(call, value, T, nil)
			return conversion
		}
		if len(call.ArgList) == 0 && check.gloss() && !call.Cast {
			switch T.Underlying().(type) {
			case *Slice, *Map, *Pointer, *Chan, *Signature, *Interface:
				// Gloss: T() is the zero value of T: T(nil).
				call.ArgList = []syntax.Expr{syntax.NewName(call.Pos(), "nil")}
			}
		}
		switch n := len(call.ArgList); n {
		case 0:
			if b, ok := T.Underlying().(*Basic); ok && check.gloss() && !call.Cast && b.info&IsConstType != 0 {
				// Gloss: T() is the zero value of T, a constant for a
				// basic type.
				var zero constant.Value
				switch {
				case b.info&IsBoolean != 0:
					zero = constant.MakeBool(false)
				case b.info&IsString != 0:
					zero = constant.MakeString("")
				case b.info&IsInteger != 0:
					zero = constant.MakeInt64(0)
				default:
					zero = constant.MakeFloat64(0)
				}
				x.mode_ = constant_
				x.val = zero
				x.typ_ = T
				x.expr = call
				check.recordTypeAndValue(call, constant_, T, zero)
				return conversion
			}
			check.errorf(call, WrongArgCount, "missing argument in conversion to %s", T)
		case 1:
			if lit, ok := syntax.Unparen(call.ArgList[0]).(*syntax.CompositeLit); ok && check.gloss() && lit.Type == nil {
				// Gloss: List[int64]([1, 2]) converts the literal of the type.
				check.exprExpected(nil, x, call.ArgList[0], T)
			} else {
				check.expr(newTarget(T, "conversion"), x, call.ArgList[0])
			}
			if x.isValid() {
				if t, _ := T.Underlying().(*Interface); t != nil && !isTypeParam(T) {
					if !t.IsMethodSet() {
						check.errorf(call, MisplacedConstraintIface, "cannot use interface %s in conversion (contains specific type constraints or is comparable)", T)
						break
					}
				}
				if hasDots(call) {
					check.errorf(call.ArgList[0], BadDotDotDotSyntax, "invalid use of ... in conversion to %s", T)
					break
				}
				check.conversion(x, T)
			}
		default:
			check.use(call.ArgList...)
			check.errorf(call.ArgList[n-1], WrongArgCount, "too many arguments in conversion to %s", T)
		}
		x.expr = call
		return conversion

	case builtin:
		// no need to check for non-genericity here
		id := x.id
		if !check.builtin(x, call, id) {
			x.invalidate()
		}
		x.expr = call
		// a non-constant result implies a function call
		if x.isValid() && x.mode() != constant_ {
			check.hasCallOrRecv = true
		}
		return predeclaredFuncs[id].kind
	}

	// ordinary function/method call
	// signature may be generic
	cgocall := x.mode() == cgofunc

	// If the operand type is a type parameter, all types in its type set
	// must have a common underlying type, which must be a signature.
	u, err := commonUnder(x.typ(), func(t, u Type) *typeError {
		if _, ok := u.(*Signature); u != nil && !ok {
			return typeErrorf("%s is not a function", t)
		}
		return nil
	})
	if err != nil {
		check.errorf(x, InvalidCall, invalidOp+"cannot call %s: %s", x, err.format(check))
		x.invalidate()
		x.expr = call
		return statement
	}
	sig := u.(*Signature) // u must be a signature per the commonUnder condition

	// Capture wasGeneric before sig is potentially instantiated below.
	wasGeneric := sig.TypeParams().Len() > 0

	// evaluate type arguments, if any
	var xlist []syntax.Expr
	var targs []Type
	if inst != nil {
		xlist = syntax.UnpackListExpr(inst.Index)
		targs = check.typeList(xlist)
		if targs == nil {
			check.use(call.ArgList...)
			x.invalidate()
			x.expr = call
			return statement
		}
		assert(len(targs) == len(xlist))

		// check number of type arguments (got) vs number of type parameters (want)
		got, want := len(targs), sig.TypeParams().Len()
		if got > want {
			check.errorf(xlist[want], WrongTypeArgCount, "got %d type arguments but want %d", got, want)
			check.use(call.ArgList...)
			x.invalidate()
			x.expr = call
			return statement
		}

		// If sig is generic and all type arguments are provided, preempt function
		// argument type inference by explicitly instantiating the signature. This
		// ensures that we record accurate type information for sig, even if there
		// is an error checking its arguments (for example, if an incorrect number
		// of arguments is supplied).
		if got == want && want > 0 {
			check.verifyVersionf(inst, go1_18, "function instantiation")
			sig = check.instantiateSignature(inst.Pos(), inst, sig, targs, xlist)
			// targs have been consumed; proceed with checking arguments of the
			// non-generic signature.
			targs = nil
			xlist = nil
		}
	}

	if check.gloss() && hasLabels(call.ArgList) && !check.labeledArgs(call, sig, check.callee(call.Fun)) {
		check.useElems(call.ArgList, false)
		x.invalidate()
		x.expr = call
		return statement
	}

	// evaluate arguments
	if check.gloss() && len(call.ArgList) == 0 {
		check.voidArg(call, sig, hint)
	}
	args, atargs := check.genericExprList(call.ArgList)
	if check.gloss() && !hasLabels(call.ArgList) {
		args = check.fillDefaults(call, sig, args)
	}
	check.applySliceSpread(call, args)
	check.resultHint = hint
	sig = check.arguments(call, sig, targs, xlist, args, atargs)

	if wasGeneric && sig.TypeParams().Len() == 0 {
		// update the recorded type of call.Fun to its instantiated type
		check.recordTypeAndValue(call.Fun, value, sig, nil)
	}

	// determine result
	switch sig.results.Len() {
	case 0:
		x.mode_ = novalue
	case 1:
		if cgocall {
			x.mode_ = commaerr
		} else {
			x.mode_ = value
		}
		typ := sig.results.vars[0].typ // unpack tuple
		// We cannot return a value of an incomplete type; make sure it's complete.
		if !check.isComplete(typ) {
			x.invalidate()
			x.expr = call
			return statement
		}
		x.typ_ = typ
	default:
		x.mode_ = value
		x.typ_ = sig.results
	}
	x.expr = call
	check.hasCallOrRecv = true
	if check.gloss() && x.mode() == value {
		check.preludeConstructor(call, x.typ())
	}

	// if type inference failed, a parameterized result must be invalidated
	// (operands cannot have a parameterized type)
	if x.mode() == value && sig.TypeParams().Len() > 0 && isParameterized(sig.TypeParams().list(), x.typ()) {
		x.invalidate()
	}

	return statement
}

// exprList evaluates a list of expressions and returns the corresponding operands.
// A single-element expression list may evaluate to multiple operands.
func (check *Checker) exprList(elist []syntax.Expr) (xlist []*operand) {
	if n := len(elist); n == 1 {
		xlist, _ = check.multiExpr(elist[0], false)
	} else if n > 1 {
		// multiple (possibly invalid) values
		xlist = make([]*operand, n)
		for i, e := range elist {
			var x operand
			check.expr(nil, &x, e)
			xlist[i] = &x
		}
	}
	return
}

// genericExprList is like exprList but result operands may be uninstantiated or partially
// instantiated generic functions (where constraint information is insufficient to infer
// the missing type arguments) for Go 1.21 and later.
// For each non-generic or uninstantiated generic operand, the corresponding targsList and
// elements do not exist (targsList is nil) or the elements are nil.
// For each partially instantiated generic function operand, the corresponding
// targsList elements are the operand's partial type arguments.
func (check *Checker) genericExprList(elist []syntax.Expr) (resList []*operand, targsList [][]Type) {
	if debug {
		defer func() {
			// type arguments must only exist for partially instantiated functions
			for i, x := range resList {
				if i < len(targsList) {
					if n := len(targsList[i]); n > 0 {
						// x must be a partially instantiated function
						assert(n < x.typ().(*Signature).TypeParams().Len())
					}
				}
			}
		}()
	}

	// Before Go 1.21, uninstantiated or partially instantiated argument functions are
	// not permitted. Checker.funcInst must infer missing type arguments in that case.
	infer := true // for -lang < go1.21
	n := len(elist)
	if n > 0 && check.allowVersion(go1_21) {
		infer = false
	}

	if check.gloss() && hasArgSpread(elist) {
		return check.glossArgList(elist), nil
	}

	if n == 1 {
		// single value (possibly a partially instantiated function), or a multi-valued expression
		e := elist[0]
		var x operand
		if check.gloss() && check.needsExpected(e) {
			// Gloss: checked once the parameter type is known.
			resList = []*operand{{mode_: deferred, expr: e}}
			return
		}
		if inst, _ := e.(*syntax.IndexExpr); inst != nil && check.indexExpr(&x, inst) {
			// x is a generic function.
			targs := check.funcInst(nil, x.Pos(), &x, inst, infer)
			if targs != nil {
				// x was not instantiated: collect the (partial) type arguments.
				targsList = [][]Type{targs}
				// Update x.expr so that we can record the partially instantiated function.
				x.expr = inst
			} else {
				// x was instantiated: we must record it here because we didn't
				// use the usual expression evaluators.
				check.record(&x)
			}
			resList = []*operand{&x}
		} else {
			// x is not a function instantiation (it may still be a generic function).
			check.rawExpr(nil, &x, e, nil, true)
			check.exclude(&x, 1<<novalue|1<<builtin|1<<typexpr)
			if t, ok := x.typ().(*Tuple); ok && x.isValid() {
				// x is a function call returning multiple values; it cannot be generic.
				resList = make([]*operand, t.Len())
				for i, v := range t.vars {
					resList[i] = &operand{mode_: value, expr: e, typ_: v.typ}
				}
			} else {
				// x is exactly one value (possibly invalid or uninstantiated generic function).
				resList = []*operand{&x}
			}
		}
	} else if n > 1 {
		// multiple values
		resList = make([]*operand, n)
		targsList = make([][]Type, n)
		for i, e := range elist {
			var x operand
			if check.gloss() && check.needsExpected(e) {
				// Gloss: checked once the parameter type is known.
				resList[i] = &operand{mode_: deferred, expr: e}
				continue
			}
			if inst, _ := e.(*syntax.IndexExpr); inst != nil && check.indexExpr(&x, inst) {
				// x is a generic function.
				targs := check.funcInst(nil, x.Pos(), &x, inst, infer)
				if targs != nil {
					// x was not instantiated: collect the (partial) type arguments.
					targsList[i] = targs
					// Update x.expr so that we can record the partially instantiated function.
					x.expr = inst
				} else {
					// x was instantiated: we must record it here because we didn't
					// use the usual expression evaluators.
					check.record(&x)
				}
			} else {
				// x is exactly one value (possibly invalid or uninstantiated generic function).
				check.genericExpr(&x, e, nil)
			}
			resList[i] = &x
		}
	}

	return
}

// arguments type-checks arguments passed to a function call with the given signature.
// The function and its arguments may be generic, and possibly partially instantiated.
// targs and xlist are the function's type arguments (and corresponding expressions).
// args are the function arguments. If an argument args[i] is a partially instantiated
// generic function, atargs[i] are the corresponding type arguments.
// If the callee is variadic, arguments adjusts its signature to match the provided
// arguments. The type parameters and arguments of the callee and all its arguments
// are used together to infer any missing type arguments, and the callee and argument
// functions are instantiated as necessary.
// The result signature is the (possibly adjusted and instantiated) function signature.
// If an error occurred, the result signature is the incoming sig.
func (check *Checker) arguments(call *syntax.CallExpr, sig *Signature, targs []Type, xlist []syntax.Expr, args []*operand, atargs [][]Type) (rsig *Signature) {
	rsig = sig

	resultHint := check.resultHint
	check.resultHint = nil

	if check.gloss() {
		var ok bool
		if args, ok = check.adjustTupleArgs(call, sig, args); !ok {
			return
		}
	}

	// Function call argument/parameter count requirements
	//
	//               | standard call    | dotdotdot call |
	// --------------+------------------+----------------+
	// standard func | nargs == npars   | invalid        |
	// --------------+------------------+----------------+
	// variadic func | nargs >= npars-1 | nargs == npars |
	// --------------+------------------+----------------+

	nargs := len(args)
	npars := sig.params.Len()
	ddd := hasDots(call)

	// set up parameters
	sigParams := sig.params // adjusted for variadic functions (may be nil for empty parameter lists!)
	adjusted := false       // indicates if sigParams is different from sig.params
	if sig.variadic {
		if ddd {
			// variadic_func(a, b, c...)
			if len(call.ArgList) == 1 && nargs > 1 {
				// f()... is not permitted if f() is multi-valued
				//check.errorf(call.Ellipsis, "cannot use ... with %d-valued %s", nargs, call.ArgList[0])
				check.errorf(call, InvalidDotDotDot, "cannot use ... with %d-valued %s", nargs, call.ArgList[0])
				return
			}
		} else {
			// variadic_func(a, b, c)
			if nargs >= npars-1 {
				// Create custom parameters for arguments: keep
				// the first npars-1 parameters and add one for
				// each argument mapping to the ... parameter.
				vars := make([]*Var, npars-1) // npars > 0 for variadic functions
				copy(vars, sig.params.vars)
				last := sig.params.vars[npars-1]
				typ := last.typ.(*Slice).elem
				for len(vars) < nargs {
					vars = append(vars, NewParam(last.pos, last.pkg, last.name, typ))
				}
				sigParams = NewTuple(vars...) // possibly nil!
				adjusted = true
				npars = nargs
			} else {
				// nargs < npars-1
				npars-- // for correct error message below
			}
		}
	} else {
		if ddd {
			// standard_func(a, b, c...)
			//check.errorf(call.Ellipsis, "cannot use ... in call to non-variadic %s", call.Fun)
			check.errorf(call, NonVariadicDotDotDot, "cannot use ... in call to non-variadic %s", call.Fun)
			return
		}
		// standard_func(a, b, c)
	}

	// check argument count
	if nargs != npars {
		var at poser = call
		qualifier := "not enough"
		if nargs > npars {
			at = args[npars].expr // report at first extra argument
			qualifier = "too many"
		} else if nargs > 0 {
			at = args[nargs-1].expr // report at last argument
		}
		// take care of empty parameter lists represented by nil tuples
		var params []*Var
		if sig.params != nil {
			params = sig.params.vars
		}
		err := check.newError(WrongArgCount)
		err.addf(at, "%s arguments in call to %s", qualifier, call.Fun)
		err.addf(nopos, "have %s", check.typesSummary(operandTypes(args), false, ddd))
		err.addf(nopos, "want %s", check.typesSummary(varTypes(params), sig.variadic, false))
		err.report()
		return
	}

	// collect type parameters of callee and generic function arguments
	var tparams []*TypeParam

	// collect type parameters of callee
	n := sig.TypeParams().Len()
	if n > 0 {
		if !check.allowVersion(go1_18) {
			if iexpr, _ := call.Fun.(*syntax.IndexExpr); iexpr != nil {
				check.versionErrorf(iexpr, go1_18, "function instantiation")
			} else {
				check.versionErrorf(call, go1_18, "implicit function instantiation")
			}
		}
		// rename type parameters to avoid problems with recursive calls
		var tmp Type
		tparams, tmp = check.renameTParams(call.Pos(), sig.TypeParams().list(), sigParams)
		sigParams = tmp.(*Tuple)
		// make sure targs and tparams have the same length
		for len(targs) < len(tparams) {
			targs = append(targs, nil)
		}
	}
	assert(len(tparams) == len(targs))

	// Gloss: check the arguments that need their parameter type.
	if check.gloss() {
		for _, a := range args {
			if a.mode() == deferred {
				check.checkDeferredArgs(call.Pos(), sig, n, sigParams, tparams, targs, args, resultHint)
				break
			}
		}
	}

	// collect type parameters from generic function arguments
	var genericArgs []int // indices of generic function arguments
	if enableReverseTypeInference {
		for i, arg := range args {
			// generic arguments cannot have a defined (*Named) type - no need for underlying type below
			if asig, _ := arg.typ().(*Signature); asig != nil && asig.TypeParams().Len() > 0 {
				// The argument type is a generic function signature. This type is
				// pointer-identical with (it's copied from) the type of the generic
				// function argument and thus the function object.
				// Before we change the type (type parameter renaming, below), make
				// a clone of it as otherwise we implicitly modify the object's type
				// (go.dev/issues/63260).
				asig = clone(asig)
				// Rename type parameters for cases like f(g, g); this gives each
				// generic function argument a unique type identity (go.dev/issues/59956).
				// TODO(gri) Consider only doing this if a function argument appears
				//           multiple times, which is rare (possible optimization).
				atparams, tmp := check.renameTParams(call.Pos(), asig.TypeParams().list(), asig)
				asig = tmp.(*Signature)
				asig.tparams = &TypeParamList{atparams} // renameTParams doesn't touch associated type parameters
				arg.typ_ = asig                         // new type identity for the function argument
				tparams = append(tparams, atparams...)
				// add partial list of type arguments, if any
				if i < len(atargs) {
					targs = append(targs, atargs[i]...)
				}
				// make sure targs and tparams have the same length
				for len(targs) < len(tparams) {
					targs = append(targs, nil)
				}
				genericArgs = append(genericArgs, i)
			}
		}
	}
	assert(len(tparams) == len(targs))

	// at the moment we only support implicit instantiations of argument functions
	_ = len(genericArgs) > 0 && check.verifyVersionf(args[genericArgs[0]], go1_21, "implicitly instantiated function as argument")

	// tparams holds the type parameters of the callee and generic function arguments, if any:
	// the first n type parameters belong to the callee, followed by mi type parameters for each
	// of the generic function arguments, where mi = args[i].typ.(*Signature).TypeParams().Len().

	// infer missing type arguments of callee and function arguments
	if len(tparams) > 0 {
		err := check.newError(CannotInferTypeArgs)
		var inferred []Type
		if check.gloss() && resultHint != nil {
			// Gloss: also infer type arguments from the result type
			// expected by the context, if that succeeds.
			inferred = check.inferFromResult(call.Pos(), sig, tparams, n, targs, sigParams, args, resultHint)
		}
		if inferred != nil {
			targs = inferred
		} else {
			targs = check.infer(call.Pos(), tparams, targs, sigParams, args, false, err)
		}
		if targs == nil {
			// TODO(gri) If infer inferred the first targs[:n], consider instantiating
			//           the call signature for better error messages/gopls behavior.
			//           Perhaps instantiate as much as we can, also for arguments.
			//           This will require changes to how infer returns its results.
			if !err.empty() {
				check.errorf(err.pos(), CannotInferTypeArgs, "in call to %s, %s", call.Fun, err.msg())
			}
			return
		}

		// update result signature: instantiate if needed
		if n > 0 {
			rsig = check.instantiateSignature(call.Pos(), call.Fun, sig, targs[:n], xlist)
			// If the callee's parameter list was adjusted we need to update (instantiate)
			// it separately. Otherwise we can simply use the result signature's parameter
			// list.
			if adjusted {
				sigParams = check.subst(call.Pos(), sigParams, makeSubstMap(tparams[:n], targs[:n]), nil, check.context()).(*Tuple)
			} else {
				sigParams = rsig.params
			}
		}

		// compute argument signatures: instantiate if needed
		j := n
		for _, i := range genericArgs {
			arg := args[i]
			asig := arg.typ().(*Signature)
			k := j + asig.TypeParams().Len()
			// targs[j:k] are the inferred type arguments for asig
			arg.typ_ = check.instantiateSignature(call.Pos(), arg.expr, asig, targs[j:k], nil) // TODO(gri) provide xlist if possible (partial instantiations)
			check.record(arg)                                                                  // record here because we didn't use the usual expr evaluators
			j = k
		}
	}

	// check arguments
	if len(args) > 0 {
		context := check.sprintf("argument to %s", call.Fun)
		for i, a := range args {
			check.assignment(a, sigParams.vars[i].typ, context)
		}
	}

	return
}

var cgoPrefixes = [...]string{
	"_Ciconst_",
	"_Cfconst_",
	"_Csconst_",
	"_Ctype_",
	"_Cvar_", // actually a pointer to the var
	"_Cfpvar_fp_",
	"_Cfunc_",
	"_Cmacro_", // function to evaluate the expanded expression
}

func (check *Checker) selector(x *operand, e *syntax.SelectorExpr, wantType bool) {
	// these must be declared before the "goto Error" statements
	var (
		obj      Object
		index    []int
		indirect bool
	)

	sel := e.Sel.Value
	var written string // Gloss: the name as written (see below)
	// If the identifier refers to a package, handle everything here
	// so we don't need a "package" mode for operands: package names
	// can only appear in qualified identifiers which are mapped to
	// selector expressions.
	if ident, ok := e.X.(*syntax.Name); ok {
		obj := check.lookup(ident.Value)
		if pname, _ := obj.(*PkgName); pname != nil {
			assert(pname.pkg == check.pkg)
			check.recordUse(ident, pname)
			check.usedPkgNames[pname] = true
			pkg := pname.imported

			var exp Object
			funcMode := value
			if pkg.cgo {
				// cgo special cases C.malloc: it's
				// rewritten to _CMalloc and does not
				// support two-result calls.
				if sel == "malloc" {
					sel = "_CMalloc"
				} else {
					funcMode = cgofunc
				}
				for _, prefix := range cgoPrefixes {
					// cgo objects are part of the current package (in file
					// _cgo_gotypes.go). Use regular lookup.
					exp = check.lookup(prefix + sel)
					if exp != nil {
						break
					}
				}
				if exp == nil {
					if isValidName(sel) {
						check.errorf(e.Sel, UndeclaredImportedName, "undefined: %s", syntax.Expr(e)) // cast to syntax.Expr to silence vet
					}
					goto Error
				}
				check.objDecl(exp)
			} else {
				exp = pkg.scope.Lookup(sel)
				if (exp == nil || !exp.Exported()) && check.gloss() {
					// Gloss: fmt.println is Go's fmt.Println (even though
					// fmt has an unexported println of its own).
					for _, c := range glossValueNames(sel) {
						if alt := pkg.scope.Lookup(c); alt != nil {
							exp = alt
							sel = c
							check.rename(e.Sel, c)
							break
						}
					}
				}
				if exp == nil {
					if !pkg.fake && isValidName(sel) {
						// Try to give a better error message when selector matches an object name ignoring case.
						exps := pkg.scope.lookupIgnoringCase(sel, true)
						if len(exps) >= 1 {
							// report just the first one
							check.errorf(e.Sel, UndeclaredImportedName, "undefined: %s (but have %s)", syntax.Expr(e), exps[0].Name())
						} else {
							check.errorf(e.Sel, UndeclaredImportedName, "undefined: %s", syntax.Expr(e))
						}
					}
					goto Error
				}
				if !exp.Exported() {
					check.errorf(e.Sel, UnexportedName, "name %s not exported by package %s", sel, pkg.name)
					// ok to continue
				}
			}
			check.recordUse(e.Sel, exp)

			// Simplified version of the code for *syntax.Names:
			// - imported objects are always fully initialized
			switch exp := exp.(type) {
			case *Const:
				assert(exp.Val() != nil)
				x.mode_ = constant_
				x.typ_ = exp.typ
				x.val = exp.val
			case *TypeName:
				x.mode_ = typexpr
				x.typ_ = exp.typ
			case *Var:
				x.mode_ = variable
				x.typ_ = exp.typ
				if pkg.cgo && strings.HasPrefix(exp.name, "_Cvar_") {
					x.typ_ = x.typ().(*Pointer).base
				}
			case *Func:
				x.mode_ = funcMode
				x.typ_ = exp.typ
				if pkg.cgo && strings.HasPrefix(exp.name, "_Cmacro_") {
					x.mode_ = value
					x.typ_ = x.typ().(*Signature).results.vars[0].typ
				}
			case *Builtin:
				x.mode_ = builtin
				x.typ_ = exp.typ
				x.id = exp.id
			case *OverloadSet:
				check.errorf(e.Sel, InvalidCall, "cannot use overload set %s as value (it can only be called)", ExprString(e))
				goto Error
			default:
				check.dump("%v: unexpected object %v", atPos(e.Sel), exp)
				panic("unreachable")
			}
			x.expr = e
			return
		}
	}

	check.exprOrType(x, e.X, false)
	switch x.mode() {
	case builtin:
		check.errorf(e.Pos(), UncalledBuiltin, "invalid use of %s in selector expression", x)
		goto Error
	case invalid:
		goto Error
	}

	if check.gloss() {
		if i, ok := tupleIndex(sel); ok {
			check.tupleSelector(x, e, i)
			return
		}
	}

	// We cannot select on an incomplete type; make sure it's complete.
	if !check.isComplete(x.typ()) {
		goto Error
	}

	// Avoid crashing when checking an invalid selector in a method declaration.
	//
	//   type S[T any] struct{}
	//   type V = S[any]
	//   func (fs *S[T]) M(x V.M) {}
	//
	// All codepaths below return a non-type expression. If we get here while
	// expecting a type expression, it is an error.
	//
	// See go.dev/issue/57522 for more details.
	if wantType {
		check.errorf(e.Sel, NotAType, "%s is not a type", syntax.Expr(e))
		goto Error
	}

	// Additionally, if x.typ is a pointer type, selecting implicitly dereferences the value, meaning
	// its base type must also be complete.
	if p, ok := x.typ().Underlying().(*Pointer); ok && !check.isComplete(p.base) {
		goto Error
	}

	if es := AsEnumType(x.typ()); es != nil && check.gloss() && x.mode() != typexpr && enumVariantIndex(es, sel) >= 0 {
		check.errorf(e.Sel, MissingFieldOrMethod, "cannot select %s of enum %s: use a switch to examine its variant", sel, x.typ())
		goto Error
	}
	if check.gloss() && check.calling != nil && check.calling.Fun == e {
		// Gloss: in x.next(), next is the pub method Next even if x has a
		// private field next (which Go would spell differently).
		// (x.next)() calls a function held by the field.
		if obj, _, _ := lookupFieldOrMethod(x.typ(), x.mode() == variable, check.pkg, sel, false); obj != nil {
			if v, isVar := obj.(*Var); isVar && v.IsField() {
				for _, n := range glossGoNames(sel) {
					if m, _, _ := lookupFieldOrMethod(x.typ(), x.mode() == variable, check.pkg, n, false); m != nil {
						if _, isMethod := m.(*Func); isMethod {
							sel = n
							check.rename(e.Sel, n)
							break
						}
					}
				}
			}
		}
	}
	written = sel // the name as written, for errors
	if check.gloss() {
		// Gloss: method names are lowerCamelCase; x.string() is the
		// method String, and Go's methods are called the same way.
		if names := glossGoNames(sel); names != nil {
			if obj, _, _ := lookupFieldOrMethod(x.typ(), x.mode() == variable, check.pkg, sel, false); obj == nil {
				// Use a capitalized name if it names something: a field or
				// method, or a prelude method of a slice, map or Ref.
				c := names[0]
				for _, n := range names {
					if obj, _, _ := lookupFieldOrMethod(x.typ(), x.mode() == variable, check.pkg, n, false); obj != nil {
						c = n
						break
					}
				}
				switch x.typ().Underlying().(type) {
				case *Slice, *Map, *Pointer:
					sel = c
					check.rename(e.Sel, c)
				default:
					if obj, _, _ := lookupFieldOrMethod(x.typ(), x.mode() == variable, check.pkg, c, false); obj != nil || x.mode() == typexpr {
						sel = c
						check.rename(e.Sel, c)
					}
				}
			}
		}
	}
	obj, index, indirect = lookupFieldOrMethod(x.typ(), x.mode() == variable, check.pkg, sel, false)
	if obj == nil && check.gloss() && x.mode() != typexpr && check.extensionReceiver(x, e) {
		// Gloss: a method of the prelude type for slices or maps
		obj, index, indirect = lookupFieldOrMethod(x.typ(), false, check.pkg, sel, false)
	}
	if obj == nil && check.gloss() && check.chanMethod(x, e) {
		// Gloss: ch.send, ch.receive or ch.close of a channel
		return
	}
	if obj == nil && indirect && check.gloss() && x.mode() == value && check.calling != nil && check.calling.Fun == e {
		// Gloss: a mut fn with a result can be called on a value that
		// isn't a variable, a copy of it: new().set("a").set("b").
		// One without a result would change only the copy.
		if m, i, ind := lookupFieldOrMethod(x.typ(), true, check.pkg, sel, false); m != nil {
			if f, ok := m.(*Func); ok && f.Signature().Results().Len() > 0 {
				obj, index, indirect = m, i, ind
			}
		}
	}
	if obj == nil {
		// Don't report another error if the underlying type was invalid (go.dev/issue/49541).
		if !isValid(x.typ().Underlying()) {
			goto Error
		}
		// Gloss: report the name as written, not as capitalized to
		// look for Go's or the prelude's methods.
		if check.gloss() && x.mode() != typexpr && check.extensionMutFn(x.typ(), sel) {
			check.errorf(e.Sel, InvalidMethodExpr, "cannot call mut fn %s on %s: it isn't a variable, so the change would be lost (assign it to a variable first)", written, ExprString(x.expr))
			e.Sel.Value = written
			goto Error
		}
		sel, e.Sel.Value = written, written

		if index != nil {
			// TODO(gri) should provide actual type where the conflict happens
			check.errorf(e.Sel, AmbiguousSelector, "ambiguous selector %s.%s", x.expr, sel)
			goto Error
		}

		if indirect {
			if x.mode() == typexpr {
				check.errorf(e.Sel, InvalidMethodExpr, "invalid method expression %s.%s (needs pointer receiver (*%s).%s)", x.typ(), sel, x.typ(), sel)
			} else {
				if check.gloss() && check.calling != nil && check.calling.Fun == e {
					check.errorf(e.Sel, InvalidMethodExpr, "cannot call mut fn %s on a temporary %s: it has no result, so its change would be lost (assign the value to a variable first)", sel, x.typ())
				} else if check.gloss() {
					check.errorf(e.Sel, InvalidMethodExpr, "cannot use mut fn %s of a temporary %s without calling it (assign the value to a variable first)", sel, x.typ())
				} else {
					check.errorf(e.Sel, InvalidMethodExpr, "cannot call pointer method %s on %s", sel, x.typ())
				}
			}
			goto Error
		}

		var why string
		if isInterfacePtr(x.typ()) {
			why = check.interfacePtrError(x.typ())
		} else {
			alt, _, _ := lookupFieldOrMethod(x.typ(), x.mode() == variable, check.pkg, sel, true)
			why = check.lookupError(x.typ(), sel, alt, false)
		}
		check.errorf(e.Sel, MissingFieldOrMethod, "%s.%s undefined (%s)", x.expr, sel, why)
		goto Error
	}
	// obj != nil

	switch obj := obj.(type) {
	case *Var:
		if x.mode() == typexpr {
			check.errorf(e.X, MissingFieldOrMethod, "operand for field selector %s must be value of type %s", sel, x.typ())
			goto Error
		}
		if check.gloss() && isEnumValue(x.typ()) {
			check.errorf(e.Sel, MissingFieldOrMethod, "cannot select %s of enum %s: use a switch to examine its variant", sel, x.typ())
			goto Error
		}

		// field value
		check.recordSelection(e, FieldVal, x.typ(), obj, index, indirect)
		if x.mode() == variable || indirect {
			x.mode_ = variable
		} else {
			x.mode_ = value
		}
		x.typ_ = obj.typ

	case *Func:
		check.objDecl(obj) // ensure fully set-up signature
		check.addDeclDep(obj)
		// TODO(mark): Assert that sig.rparams is nil here?

		if x.mode() == typexpr {
			// method expression
			check.recordSelection(e, MethodExpr, x.typ(), obj, index, indirect)

			sig := obj.typ.(*Signature)
			if sig.recv == nil {
				check.error(e, InvalidDeclCycle, "illegal cycle in method declaration")
				goto Error
			}

			// The receiver type becomes the type of the first function
			// argument of the method expression's function type.
			var params []*Var
			if sig.params != nil {
				params = sig.params.vars
			}
			// Be consistent about named/unnamed parameters. This is not needed
			// for type-checking, but the newly constructed signature may appear
			// in an error message and then have mixed named/unnamed parameters.
			// (An alternative would be to not print parameter names in errors,
			// but it's useful to see them; this is cheap and method expressions
			// are rare.)
			name := ""
			if len(params) > 0 && params[0].name != "" {
				// name needed
				name = sig.recv.name
				if name == "" {
					name = "_"
				}
			}
			params = append([]*Var{NewParam(sig.recv.pos, sig.recv.pkg, name, x.typ())}, params...)
			x.mode_ = value
			x.typ_ = &Signature{
				tparams:  sig.tparams,
				recvold:  methodExprSentinel,
				params:   NewTuple(params...),
				results:  sig.results,
				variadic: sig.variadic,
			}
		} else {
			// method value

			// TODO(gri) If we needed to take into account the receiver's
			// addressability, should we report the type &(x.typ) instead?
			check.recordSelection(e, MethodVal, x.typ(), obj, index, indirect)
			if check.shrunk() && !indirect {
				// Gloss: calling a method with a Ref receiver on a
				// variable changes it.
				if _, ok := obj.typ.(*Signature).recv.typ.(*Pointer); ok {
					if _, ok := x.typ().Underlying().(*Pointer); !ok {
						check.checkMutable(e.X, "call "+sel+" (it has a Ref receiver) on")
					}
				}
			}

			x.mode_ = value

			// remove/stash receiver
			sig := *obj.typ.(*Signature)
			sig.recvold = sig.recv
			sig.recv = nil
			x.typ_ = &sig
		}

	default:
		panic("unreachable")
	}

	// everything went well
	x.expr = e
	return

Error:
	x.invalidate()
	x.typ_ = Typ[Invalid]
	x.expr = e
}

// use type-checks each argument.
// Useful to make sure expressions are evaluated
// (and variables are "used") in the presence of
// other errors. Arguments may be nil.
// Reports if all arguments evaluated without error.
func (check *Checker) use(args ...syntax.Expr) bool { return check.useN(args, false) }

// useLHS is like use, but doesn't "use" top-level identifiers.
// It should be called instead of use if the arguments are
// expressions on the lhs of an assignment.
func (check *Checker) useLHS(args ...syntax.Expr) bool { return check.useN(args, true) }

func (check *Checker) useN(args []syntax.Expr, lhs bool) bool {
	ok := true
	for _, e := range args {
		if !check.use1(e, lhs) {
			ok = false
		}
	}
	return ok
}

func (check *Checker) use1(e syntax.Expr, lhs bool) bool {
	var x operand
	x.mode_ = value // anything but invalid
	switch n := syntax.Unparen(e).(type) {
	case nil:
		// nothing to do
	case *syntax.SpreadExpr:
		// Gloss: an element of an invalid composite literal
		return check.use1(n.X, lhs)
	case *syntax.Name:
		// don't report an error evaluating blank
		if n.Value == "_" {
			break
		}
		// If the lhs is an identifier denoting a variable v, this assignment
		// is not a 'use' of v. Remember current value of v.used and restore
		// after evaluating the lhs via check.rawExpr.
		var v *Var
		var v_used bool
		if lhs {
			if obj := check.lookup(n.Value); obj != nil {
				// It's ok to mark non-local variables, but ignore variables
				// from other packages to avoid potential race conditions with
				// dot-imported variables.
				if w, _ := obj.(*Var); w != nil && w.pkg == check.pkg {
					v = w
					v_used = check.usedVars[v]
				}
			}
		}
		check.exprOrType(&x, n, true)
		if v != nil {
			check.usedVars[v] = v_used // restore v.used
		}
	case *syntax.ListExpr:
		return check.useN(n.ElemList, lhs)
	default:
		check.rawExpr(nil, &x, e, nil, true)
	}
	return x.isValid()
}
