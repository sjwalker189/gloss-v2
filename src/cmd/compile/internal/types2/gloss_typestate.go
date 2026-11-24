// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Gloss v1 has no typestate: a method belongs to its generic type, not to
// one of its instantiations. This file reports the methods that were
// written for an instantiation (fn (f File[Open]) read()).

package types2

import (
	"cmd/compile/internal/syntax"
	"strconv"

	. "internal/types/errors"
)

// ----------------------------------------------------------------------------
// Methods of instantiations

// specializeMethods reports the methods of files whose receiver type is
// an instantiation with type arguments, and drops their receivers (so the
// rest of the package can be checked).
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
			check.errorf(fd.Recv, InvalidRecv, "Gloss has no typestate: a method of %s belongs to every instantiation (declare it on %s<T>)", base.Value, base.Value)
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
