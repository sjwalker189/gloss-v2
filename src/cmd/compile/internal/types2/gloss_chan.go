// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements the methods of channels:
//
//	ch.send(v)    // ch <- v
//	ch.receive()  // an Option[T]: Some(<-ch), or None once ch is closed
//	ch.close()    // close(ch)
//
// They are lowered to calls of the prelude's Gloss_chanSend,
// Gloss_chanReceive and Gloss_chanClose, which inline to the channel
// operations.

package types2

import (
	"cmd/compile/internal/syntax"
	"strings"

	. "internal/types/errors"
)

// A chanCall is a call of a channel method.
type chanCall struct {
	method string // send, receive or close
	elem   Type   // the channel's element type
}

// chanMethod checks the selector ch.send, ch.receive or ch.close of a
// channel ch, and reports whether e is one.
func (check *Checker) chanMethod(x *operand, e *syntax.SelectorExpr) bool {
	if x.mode() == typexpr || check.prelude == nil {
		return false
	}
	ch, _ := x.typ().Underlying().(*Chan)
	if ch == nil {
		return false
	}
	name := e.Sel.Value
	if name != "" {
		name = strings.ToLower(name[:1]) + name[1:]
	}
	var sig *Signature
	switch name {
	case "send":
		if ch.dir == RecvOnly {
			check.errorf(e, InvalidSend, invalidOp+"cannot send to receive-only channel %s", x)
		}
		sig = NewSignatureType(nil, nil, nil, NewTuple(NewParam(nopos, nil, "v", ch.elem)), nil, false)
	case "receive":
		if ch.dir == SendOnly {
			check.errorf(e, InvalidReceive, invalidOp+"cannot receive from send-only channel %s", x)
		}
		opt := check.preludeOption(e.Pos(), ch.elem)
		if opt == nil {
			return false
		}
		sig = NewSignatureType(nil, nil, nil, nil, NewTuple(NewParam(nopos, nil, "", opt)), false)
	case "close":
		if ch.dir == RecvOnly {
			check.errorf(e, InvalidClose, invalidOp+"cannot close receive-only channel %s", x)
		}
		sig = NewSignatureType(nil, nil, nil, nil, nil, false)
	default:
		return false
	}
	call := check.calling
	if call == nil || call.Fun != e {
		check.errorf(e, InvalidCall, "%s must be called", ExprString(e))
		x.invalidate()
		return true
	}
	if check.chanCalls == nil {
		check.chanCalls = make(map[*syntax.CallExpr]chanCall)
	}
	check.chanCalls[call] = chanCall{name, ch.elem}
	x.mode_ = value
	x.typ_ = sig
	x.expr = e
	return true
}

// preludeOption returns the instantiated prelude type Option[T], or nil
// if there is no prelude.
func (check *Checker) preludeOption(pos syntax.Pos, T Type) Type {
	if check.prelude == nil {
		return nil
	}
	tname, _ := check.prelude.scope.Lookup("Option").(*TypeName)
	if tname == nil {
		return nil
	}
	return check.instance(pos, tname.typ.(*Named), []Type{T}, nil, check.context())
}

// lowerChanCalls lowers, in place, the calls of channel methods to calls
// of the prelude's functions: ch.send(v) to Gloss_chanSend(ch, v).
func (check *Checker) lowerChanCalls() {
	for c, cc := range check.chanCalls {
		sel := c.Fun.(*syntax.SelectorExpr)
		var fname string
		args := []syntax.Expr{sel.X}
		switch cc.method {
		case "send":
			fname = "Gloss_chanSend"
			args = append(args, c.ArgList...)
		case "receive":
			fname = "Gloss_chanReceive"
		case "close":
			fname = "Gloss_chanClose"
		}
		fn := check.preludeFunc(fname)
		name := syntax.NewName(c.Pos(), fn.name)
		check.recordUse(name, fn)
		inst := check.instance(c.Pos(), fn.typ.(*Signature), []Type{cc.elem}, nil, check.context()).(*Signature)
		check.recordInstance(name, []Type{cc.elem}, inst)
		check.recordTypeAndValue(name, value, inst, nil)
		c.Fun = name
		c.ArgList = args
	}
	check.chanCalls = nil
}

// syncPath is the import path of the package with Gloss's tasks and
// channels.
const syncPath = "gloss/std/sync"

// syncFunc returns the function of package sync that fun, the function of
// a call, denotes (sync.spawn, or spawn imported by name), or nil.
func (check *Checker) syncFunc(fun syntax.Expr) *Func {
	var obj Object
	switch f := syntax.Unparen(fun).(type) {
	case *syntax.Name:
		_, obj = check.lookupScope(f.Value)
		if obj == nil {
			for _, c := range glossValueNames(f.Value) {
				if _, obj = check.lookupScope(c); obj != nil {
					break
				}
			}
		}
	case *syntax.SelectorExpr:
		n, ok := f.X.(*syntax.Name)
		if !ok {
			return nil
		}
		_, pn := check.lookupScope(n.Value)
		pkgName, ok := pn.(*PkgName)
		if !ok || pkgName.imported.path != syncPath {
			return nil
		}
		for _, c := range append([]string{f.Sel.Value}, glossValueNames(f.Sel.Value)...) {
			if obj = pkgName.imported.scope.Lookup(c); obj != nil {
				break
			}
		}
	}
	fn, _ := obj.(*Func)
	if fn == nil || fn.pkg == nil || fn.pkg.path != syncPath {
		return nil
	}
	return fn
}

// spawnVoidCall rewrites call, sync.spawn(() => { ... }) of an arrow
// function whose block returns no value, to call sync.spawnVoid: spawn's
// generic version needs a result.
func (check *Checker) spawnVoidCall(call *syntax.CallExpr) {
	if len(call.ArgList) != 1 || hasDots(call) {
		return
	}
	lit, ok := syntax.Unparen(call.ArgList[0]).(*syntax.FuncLit)
	if !ok || !lit.Arrow || lit.ArrowExpr || lit.Type.ResultList != nil || returnsValue(lit.Body) {
		return
	}
	if fn := check.syncFunc(call.Fun); fn == nil || fn.name != "Spawn" {
		return
	}
	switch f := syntax.Unparen(call.Fun).(type) {
	case *syntax.Name:
		f.Value = "spawnVoid"
	case *syntax.SelectorExpr:
		f.Sel.Value = "spawnVoid"
	}
}

// returnsValue reports whether the function body b has a return
// statement with values (not counting nested function literals).
func returnsValue(b *syntax.BlockStmt) bool {
	found := false
	syntax.Inspect(b, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.FuncLit:
			return false
		case *syntax.ReturnStmt:
			if n.Results != nil {
				found = true
			}
		}
		return !found
	})
	return found
}

// useSyncFunc marks the import that provides fun, the function of a call
// of sync's select that the parser lowered to a select statement, as
// used.
func (check *Checker) useSyncFunc(fun syntax.Expr) {
	switch f := fun.(type) {
	case *syntax.SelectorExpr:
		if n, ok := f.X.(*syntax.Name); ok {
			if _, obj := check.lookupScope(n.Value); obj != nil {
				if pn, ok := obj.(*PkgName); ok {
					check.usedPkgNames[pn] = true
				}
			}
		}
	case *syntax.Name:
		for _, c := range glossValueNames(f.Value) {
			if scope, obj := check.lookupScope(c); obj != nil {
				if pn := check.dotImportMap[dotImportKey{scope, c}]; pn != nil {
					check.usedPkgNames[pn] = true
				}
				break
			}
		}
	}
}
