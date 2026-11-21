// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file provides API used by Gloss tools (the language server).

package types2

import "cmd/compile/internal/syntax"

// Contains reports whether pos is within the scope's extent.
func (s *Scope) Contains(pos syntax.Pos) bool {
	return s.pos.Base() != nil && s.pos.Cmp(pos) <= 0 && pos.Cmp(s.end) < 0
}

// Innermost returns the innermost (child) scope of s containing pos, or
// nil. For a package scope, the file scopes are searched.
func (s *Scope) Innermost(pos syntax.Pos) *Scope {
	if s.pos.Base() == nil { // package scope: search the file scopes
		for _, c := range s.children {
			if inner := c.Innermost(pos); inner != nil {
				return inner
			}
		}
		return nil
	}
	if !s.Contains(pos) {
		return nil
	}
	for _, c := range s.children {
		if c.Contains(pos) {
			return c.Innermost(pos)
		}
	}
	return s
}

// IsGlossEnum reports whether t is a Gloss enum type and returns the
// names of its variants.
func IsGlossEnum(t Type) (variants []string, ok bool) {
	s := AsEnumType(t)
	if s == nil {
		return nil, false
	}
	for _, f := range enumVariants(s).fields {
		variants = append(variants, f.name)
	}
	return variants, true
}

// IsGlossStaticMethod reports whether f is a method of the Gloss prelude
// that is called statically only: every method of the collection types
// Slice, Map and Seq, and every method but String of Option and Result.
// Like generic methods, these methods are not in their types' run-time
// method sets and do not satisfy interfaces; the compiler instantiates
// each one only where it is called, so that a program using Option[T]
// or calling a slice method doesn't compile every prelude method for
// every element type.
func IsGlossStaticMethod(f *Func) bool {
	if f == nil || f.pkg == nil || f.pkg.path != "gloss/core" {
		return false
	}
	sig, _ := f.typ.(*Signature)
	if sig == nil || sig.recv == nil {
		return false
	}
	rt, _ := deref(sig.recv.typ)
	named, _ := Unalias(rt).(*Named)
	if named == nil {
		return false
	}
	switch named.Origin().obj.name {
	case "ListMethods", "MapMethods", "Seq":
		return true
	case "Option", "Result":
		return f.name != "String"
	}
	return false
}
