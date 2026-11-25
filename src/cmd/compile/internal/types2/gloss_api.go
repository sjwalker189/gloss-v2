// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file provides API used by Gloss tools (the language server).

package types2

import (
	"cmd/compile/internal/syntax"
	"sort"
)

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
// or library that is called statically only: every method of the
// collection types List, Map and Seq, every method of Option and Result
// (fmt prints them without String, as it prints every enum), and every
// method of sync's Channel and Task. Like generic
// methods, these methods are not in their types' run-time method sets
// and do not satisfy interfaces; the compiler instantiates each one only
// where it is called, so that a program using Option[T] or a Channel[T]
// doesn't compile every method of the type for every element type.
func IsGlossStaticMethod(f *Func) bool {
	if f == nil || f.pkg == nil || f.pkg.path != "gloss/core" && f.pkg.path != "gloss/std/sync" {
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
	if f.pkg.path == "gloss/std/sync" {
		switch named.Origin().obj.name {
		case "Channel", "Task":
			return true
		}
		return false
	}
	switch named.Origin().obj.name {
	case "List", "Map", "Seq":
		return true
	case "Option", "Result":
		return true
	}
	return false
}

// preludeConstructor records the call of the prelude function Some, Ok or
// Err, whose result has type typ, as the construction of the variant it
// returns, so that the call compiles to a composite literal instead of an
// instantiation of the function.
func (check *Checker) preludeConstructor(call *syntax.CallExpr, typ Type) {
	fun := syntax.Unparen(call.Fun)
	if ix, ok := fun.(*syntax.IndexExpr); ok {
		fun = syntax.Unparen(ix.X)
	}
	var n *syntax.Name
	switch fun := fun.(type) {
	case *syntax.Name:
		n = fun
	case *syntax.SelectorExpr:
		n = fun.Sel
	default:
		return
	}
	switch n.Value {
	case "Some", "Ok", "Err":
	default:
		return
	}
	if check.Uses == nil || check.Variants == nil {
		return // an optimization of the compiler only
	}
	f, _ := check.Uses[n].(*Func)
	if f == nil || f.pkg == nil || f.pkg.path != "gloss/core" || len(call.ArgList) != 1 || call.HasDots {
		return
	}
	enum := AsEnumType(typ)
	if enum == nil {
		return
	}
	if index := enumVariantIndex(enum, n.Value); index >= 0 {
		check.recordVariant(call, index)
	}
}

// GlossOptionElem returns T if t is an Option<T> (an enum with variants
// Some(T) and None).
func GlossOptionElem(t Type) (Type, bool) {
	_, elem, ok := optionSome(t)
	return elem, ok
}

// GlossLongType returns Gloss's name of the sized numeric type Go names
// name (i32 for int32), or "" if name isn't one.
func GlossLongType(name string) string { return glossLongTypes[name] }

// GlossPredeclared returns the names predeclared in Gloss code that are
// not in the universe scope: void and the sized numeric types (i32).
func GlossPredeclared() []string {
	names := []string{"void"}
	for name := range glossShortTypes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
