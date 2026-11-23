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

// spawnFunc picks the prelude function that the spawn expression call,
// Gloss_spawn(f, args...), calls: Gloss_spawnN for a function f of N
// parameters with a result, Gloss_spawnVoidN for one without. It reports
// whether it found one.
func (check *Checker) spawnFunc(call *syntax.CallExpr) bool {
	if len(call.ArgList) == 0 || check.prelude == nil {
		return false
	}
	var f operand
	check.genericExpr(&f, call.ArgList[0], nil)
	if !f.isValid() {
		return false
	}
	sig, _ := f.typ().Underlying().(*Signature)
	switch n := len(call.ArgList) - 1; {
	case sig == nil:
		check.errorf(call.ArgList[0], InvalidCall, "cannot spawn %s: not a function", &f)
	case n > 4:
		check.error(call, InvalidCall, "spawn takes a call of at most 4 arguments: spawn a block for more")
	case sig.variadic:
		check.error(call, InvalidCall, "cannot spawn a variadic function's call: spawn a block")
	case sig.results.Len() > 1:
		check.error(call, InvalidCall, "cannot spawn a call with several results: spawn a block, or return a tuple")
	default:
		name := "Gloss_spawn"
		if sig.results.Len() == 0 {
			name = "Gloss_spawnVoid"
		}
		call.Fun.(*syntax.Name).Value = name + string(rune('0'+n))
		return true
	}
	return false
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
