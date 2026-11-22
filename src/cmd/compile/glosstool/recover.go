// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"

	"cmd/compile/internal/syntax"
)

// expandRecover rewrites Go's recover handlers that set a named result
// through a pointer, which Gloss can't make, into handlers that return
// the result's new value:
//
//	func errRecover(errp *error) {        func errRecover(e any, errp error) error {
//		e := recover()                         if e != nil {
//		if e != nil {                              errp = e.(error)
//			*errp = e.(error)                  }
//		}                                      return errp
//	}                                      }
//
//	defer errRecover(&err)                 defer func() { err = errRecover(recover(), err) }()
//
// (recover still runs in the deferred function, as it must.) A handler is
// rewritten only if all its uses are such deferred calls. Like
// expandFallthrough, it works on the Go source before type-checking.
func expandRecover(name string, src []byte) ([]byte, error) {
	f, err := syntax.Parse(syntax.NewFileBase(name), bytes.NewReader(src), nil, nil, 0)
	if err != nil {
		return nil, err
	}
	// The handlers: functions and methods with one pointer parameter
	// whose body starts with v := recover().
	type handler struct {
		decl  *syntax.FuncDecl
		param *syntax.Field
		elem  syntax.Expr
	}
	handlers := map[string]*handler{}
	for _, d := range f.DeclList {
		fd, ok := d.(*syntax.FuncDecl)
		if !ok || fd.Body == nil || len(fd.Type.ParamList) != 1 || fd.Type.ResultList != nil || len(fd.Body.List) == 0 {
			continue
		}
		star, ok := fd.Type.ParamList[0].Type.(*syntax.Operation)
		if !ok || star.Op != syntax.Mul || star.Y != nil || fd.Type.ParamList[0].Name == nil {
			continue
		}
		as, ok := fd.Body.List[0].(*syntax.AssignStmt)
		if !ok || as.Op != syntax.Def {
			continue
		}
		call, ok := as.Rhs.(*syntax.CallExpr)
		if fn, isName := call.Fun.(*syntax.Name); !ok || !isName || fn.Value != "recover" || len(call.ArgList) != 0 {
			continue
		}
		if _, ok := as.Lhs.(*syntax.Name); !ok {
			continue
		}
		handlers[fd.Name.Value] = &handler{fd, fd.Type.ParamList[0], star.X}
	}
	if len(handlers) == 0 {
		return src, nil
	}
	// The deferred calls, and the handlers used otherwise.
	type site struct {
		stmt *syntax.CallStmt
		h    *handler
		arg  syntax.Expr // the x of &x
	}
	var sites []site
	bad := map[string]bool{}
	handlerName := func(fun syntax.Expr) string {
		switch fun := fun.(type) {
		case *syntax.Name:
			return fun.Value
		case *syntax.SelectorExpr:
			return fun.Sel.Value
		}
		return ""
	}
	inDefer := map[syntax.Node]bool{} // the handler names that are fine
	for _, h := range handlers {
		inDefer[h.decl.Name] = true
	}
	syntax.Inspect(f, func(n syntax.Node) bool {
		if cs, ok := n.(*syntax.CallStmt); ok && cs.Tok == syntax.Defer {
			call, _ := cs.Call.(*syntax.CallExpr)
			if call == nil {
				return true
			}
			if h := handlers[handlerName(call.Fun)]; h != nil && len(call.ArgList) == 1 {
				if a, ok := call.ArgList[0].(*syntax.Operation); ok && a.Op == syntax.And && a.Y == nil {
					if _, ok := a.X.(*syntax.Name); ok {
						sites = append(sites, site{cs, h, a.X})
						inDefer[call.Fun] = true
						if sel, ok := call.Fun.(*syntax.SelectorExpr); ok {
							inDefer[sel.Sel] = true
						}
						return true
					}
				}
			}
		}
		switch n := n.(type) {
		case *syntax.Name:
			// (A method handler is used through a selector: a name
			// recover is the builtin.)
			if h := handlers[n.Value]; h != nil && h.decl.Recv == nil && !inDefer[n] {
				bad[n.Value] = true
			}
		case *syntax.SelectorExpr:
			if h := handlers[n.Sel.Value]; h != nil && h.decl.Recv != nil && !inDefer[n] {
				bad[n.Sel.Value] = true
			}
			if inDefer[n] {
				return false
			}
		}
		return true
	})
	x := newFixer(src)
	done := map[*handler]bool{}
	for _, s := range sites {
		if bad[s.h.decl.Name.Value] {
			continue
		}
		v := x.text(s.arg)
		o, e := x.off(syntax.StartPos(s.stmt.Call)), x.end(s.stmt.Call)
		x.replace(o, e, fmt.Sprintf("func() { %s = %s(recover(), %s) }()", v, x.text(s.stmt.Call.(*syntax.CallExpr).Fun), v))
		if done[s.h] {
			continue
		}
		done[s.h] = true
		fd, param := s.h.decl, s.h.param
		pname := param.Name.Value
		// The parameters and the result.
		po, pe := x.off(syntax.StartPos(param.Name)), x.end(param.Type)
		recv := fd.Body.List[0].(*syntax.AssignStmt)
		ev := recv.Lhs.(*syntax.Name).Value
		elem := x.text(s.h.elem)
		x.replace(po, pe, ev+" any, "+pname+" "+elem)
		rp := pe + bytes.IndexByte(src[pe:], ')')
		x.replace(rp+1, rp+1, " "+elem)
		// Drop v := recover().
		ro := x.off(syntax.StartPos(recv.Lhs))
		x.replace(ro, x.lineEnd(ro), "")
		// *p is p; return is return p.
		syntax.Inspect(fd.Body, func(n syntax.Node) bool {
			switch n := n.(type) {
			case *syntax.FuncLit:
				return false
			case *syntax.Operation:
				if n.Op == syntax.Mul && n.Y == nil {
					if nm, ok := n.X.(*syntax.Name); ok && nm.Value == pname {
						o := x.off(n.Pos())
						x.replace(o, o+1, "")
					}
				}
			case *syntax.ReturnStmt:
				if n.Results == nil {
					o := x.off(n.Pos())
					x.replace(o, o+len("return"), "return "+pname)
				}
			}
			return true
		})
		rb := x.off(fd.Body.Rbrace)
		x.replace(rb, rb, "\treturn "+pname+"\n")
	}
	out, err := x.apply()
	if err != nil {
		return nil, err
	}
	if formatted, err := format.Source(out); err == nil {
		out = formatted
	} else if os.Getenv("GLOSSPORTDEBUG") != "" {
		fmt.Fprintf(os.Stderr, "---- %s after expandRecover (%v):\n%s", name, err, out)
	}
	return out, nil
}
