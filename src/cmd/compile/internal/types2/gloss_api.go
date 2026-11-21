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
	for _, f := range s.fields[:len(s.fields)-1] {
		variants = append(variants, f.name)
	}
	return variants, true
}
