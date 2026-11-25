// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements Gloss's rule that a pointer is never nil (spec
// D24). nil is not a pointer value, and a type that holds a pointer by
// value has no zero value, so every place where Go would make one is an
// error: a variable declared without a value, a struct literal that leaves
// out a pointer field, make([]T, n), reading m[k], and named results.
//
// The rules apply to Gloss packages outside gloss/...: the standard
// library, the prelude and gloss/sys were ported from Go and still rely on
// nil pointers. A pointer that comes back from them may be nil.

package types2

import (
	"cmd/compile/internal/syntax"
	"strings"

	. "internal/types/errors"
)

// nonNil reports whether the package being checked follows the no-nil
// rules.
func (check *Checker) nonNil() bool {
	if !check.gloss() || check.pkg == nil {
		return false
	}
	return !isLegacyPkg(check.pkg.path)
}

// isLegacyPkg reports whether the package path is one the no-nil rules
// don't apply to: the standard library, the prelude and gloss/sys, and
// the self-hosted compiler's packages translated from Go's compiler
// (cmd/glossc/goport/..., cmd/glossc/internal/...). All were ported from Go and still use nil
// pointers, until they are rewritten with ?*T.
// isToolchainPort reports whether the package path is one of the
// toolchain's packages translated from Go (glossc, glossasm, glosslink,
// gloss), which keep Go's struct embedding too: the go command's
// templates read fields promoted through it ({{.ImportPath}}).
func isToolchainPort(path string) bool {
	return IsGlossBasePath(path) || strings.HasPrefix(path, "cmd/glossc/goport/") || strings.HasPrefix(path, "cmd/glossc/internal/")
}

func isLegacyPkg(path string) bool {
	return IsGlossBasePath(path) || path == "gloss" || strings.HasPrefix(path, "gloss/") || strings.HasPrefix(path, "cmd/glossc/goport/") || strings.HasPrefix(path, "cmd/glossc/internal/")
}

// isPointerType reports whether t is a pointer type (*T, or Ref[T]).
func isPointerType(t Type) bool {
	_, ok := t.Underlying().(*Pointer)
	return ok
}

// hasNoZero reports whether values of type t hold a pointer by value, so
// that t has no zero value.
func hasNoZero(t Type) bool {
	return hasNoZero1(t, make(map[Type]bool))
}

func hasNoZero1(t Type, seen map[Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	if n, ok := Unalias(t).(*Named); ok && n.obj != nil && n.obj.pkg != nil && isLegacyPkg(n.obj.pkg.path) && AsEnumType(t) == nil && AsUnionType(t) == nil {
		// A type of the standard library keeps Go's zero value: its own
		// code handles its nil pointers (strings.Builder's addr).
		return false
	}
	if e := AsEnumType(t); e != nil {
		// The zero value is the first variant with zero payloads.
		if NumEnumVariants(e) == 0 {
			return false
		}
		_, payload := EnumVariant(e, 0)
		return hasNoZero1(payload, seen)
	}
	if u := AsUnionType(t); u != nil {
		// The zero value is nil, or the first member's.
		if len(u.fields) < 2 || u.fields[1].name == "Nil" {
			return false
		}
		return hasNoZero1(u.fields[1].typ, seen)
	}
	switch u := t.Underlying().(type) {
	case *Pointer:
		return true
	case *Struct:
		for _, f := range u.fields {
			if hasNoZero1(f.typ, seen) {
				return true
			}
		}
	case *Array:
		return u.len > 0 && hasNoZero1(u.elem, seen)
	case *Tuple:
		for _, v := range u.vars {
			if hasNoZero1(v.typ, seen) {
				return true
			}
		}
	}
	return false
}

// nilPointer reports nil used as a value of the pointer type target, and
// reports whether it did.
func (check *Checker) nilPointer(x *operand, target Type) bool {
	if !check.nonNil() || !isPointerType(target) {
		return false
	}
	check.errorf(x, InvalidUntypedConversion, "nil is not a pointer: a pointer that may be absent is Option<%s>", check.sprintf("%s", target))
	return true
}

// noZeroVar reports the variable obj, declared without a value, if its
// type has no zero value.
func (check *Checker) noZeroVar(obj *Var) {
	if check.nonNil() && obj.typ != nil && hasNoZero(obj.typ) {
		check.errorf(obj, InvalidDeclCycle, "%s has no zero value (it holds a pointer): give %s a value", obj.typ, obj.name)
	}
}

// missingPointerFields reports the fields of the struct literal e of type
// base (struct utyp) that it leaves out although their type has no zero
// value.
func (check *Checker) missingPointerFields(e *syntax.CompositeLit, base Type, utyp *Struct) {
	if !check.nonNil() || AsEnumType(base) != nil || AsUnionType(base) != nil || AsTupleType(base) != nil || !hasNoZero(base) {
		return // also a type of the standard library, which keeps Go's zero value
	}
	given := make(map[int]bool)
	switch {
	case hasSpread(e):
		fields, ok := check.Spreads[e]
		if !ok {
			return // can't tell: don't report
		}
		for _, f := range fields {
			given[f.Index] = true
		}
	case len(e.ElemList) > 0:
		if _, ok := e.ElemList[0].(*syntax.KeyValueExpr); !ok {
			return // positional: every field is given
		}
		for _, el := range e.ElemList {
			if kv, ok := el.(*syntax.KeyValueExpr); ok {
				if n, ok := kv.Key.(*syntax.Name); ok {
					if i := structFieldIndex(utyp, check.pkg, n.Value); i >= 0 {
						given[i] = true
					}
				}
			}
		}
	}
	for i, f := range utyp.fields {
		if !given[i] && f.name != "_" && hasNoZero(f.typ) {
			if len(e.ElemList) == 0 {
				check.errorf(e, MissingLitField, "%s has no zero value (field %s holds a pointer): give every pointer field", base, f.name)
				return
			}
			check.errorf(e, MissingLitField, "missing field %s: %s has no zero value", f.name, f.typ)
		}
	}
}

// makeNoZero reports make([]T, n) with a length that may not be zero (a
// constant length is given, or -1), for an element type with no zero
// value.
func (check *Checker) makeNoZero(call *syntax.CallExpr, T Type, length int64) {
	if !check.nonNil() || length == 0 {
		return
	}
	s, ok := T.Underlying().(*Slice)
	if !ok || !hasNoZero(s.elem) {
		return
	}
	check.errorf(call, InvalidMake, "%s: %s has no zero value; make it empty, make(%s, 0, n), and append", syntax.Expr(call), s.elem, T)
}

// mapRead records the map index expression e reading a value of type
// elem, which has no zero value. It is reported unless it turns out to be
// assigned to (see forgetMapRead).
func (check *Checker) mapRead(e *syntax.IndexExpr, elem Type) {
	if !check.nonNil() || !hasNoZero(elem) {
		return
	}
	if check.mapReads == nil {
		check.mapReads = make(map[*syntax.IndexExpr]Type)
	}
	check.mapReads[e] = elem
}

// forgetMapRead drops e, an assignment target, from the map reads.
func (check *Checker) forgetMapRead(e syntax.Expr) {
	if ix, ok := syntax.Unparen(e).(*syntax.IndexExpr); ok {
		delete(check.mapReads, ix)
	}
}

// reportMapReads reports the recorded map reads.
func (check *Checker) reportMapReads() {
	for e, elem := range check.mapReads {
		get := "Map(" + ExprString(e.X) + ").get"
		if tv, ok := check.Types[e.X]; ok && tv.Type != nil && strings.HasPrefix(TypeString(tv.Type, nil), "gloss/core.Map[") {
			get = ExprString(e.X) + ".get"
		}
		check.errorf(e, InvalidIndex, "%s: %s has no zero value, so a missing key has no value; use %s(%s), which returns an Option", syntax.Expr(e), elem, get, e.Index)
	}
	check.mapReads = nil
}

// noZeroResults reports named results of the function type sig whose
// types have no zero value: a bare return would return the zero value.
func (check *Checker) noZeroResults(sig *Signature) {
	if !check.nonNil() || sig == nil || sig.results == nil {
		return
	}
	for _, v := range sig.results.vars {
		if v.name != "" && v.name != "_" && hasNoZero(v.typ) {
			check.errorf(v, InvalidDeclCycle, "named result %s: %s has no zero value; leave the result unnamed and return a value", v.name, v.typ)
		}
	}
}

// IsGlossBasePath reports whether the import path is that of a package of
// Gloss's base layer: the runtime and the packages that were Go's standard
// library (and its vendored golang.org/x packages), which the prelude and
// everything else are built on. Their Gloss files are Go's, translated
// with their names, so they are checked by Go's rules: no prelude, no
// shadowing by gloss/std, Go's names and exports, nil, embedding, goto
// and the other features Gloss leaves out (doc/gloss/selfhost.md, M6).
// (cmd/go's load.isGlossBasePath is the same.)
func IsGlossBasePath(path string) bool {
	if strings.HasPrefix(path, "cmd/vendor/") {
		return true
	}
	first, _, _ := strings.Cut(path, "/")
	return glossBaseRoots[first]
}

// glossBaseRoots are the first elements of the base layer's import paths.
var glossBaseRoots = map[string]bool{
	"archive": true, "arena": true, "bufio": true, "builtin": true, "bytes": true,
	"cmp": true, "compress": true, "container": true, "context": true, "crypto": true,
	"database": true, "debug": true, "embed": true, "encoding": true, "errors": true,
	"expvar": true, "flag": true, "fmt": true, "go": true, "hash": true, "html": true,
	"image": true, "index": true, "internal": true, "io": true, "iter": true, "log": true,
	"maps": true, "math": true, "mime": true, "net": true, "os": true, "path": true,
	"plugin": true, "reflect": true, "regexp": true, "runtime": true, "simd": true,
	"slices": true, "sort": true, "strconv": true, "strings": true, "structs": true,
	"sync": true, "syscall": true, "testing": true, "text": true, "time": true,
	"unicode": true, "unique": true, "unsafe": true, "uuid": true, "vendor": true, "weak": true,
}

// base reports whether the package being checked is of the base layer
// (IsGlossBasePath).
func (check *Checker) base() bool {
	return check.gloss() && check.pkg != nil && IsGlossBasePath(check.pkg.path)
}
