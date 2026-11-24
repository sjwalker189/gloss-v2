// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"strings"

	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

// A variantItem is a completion of an enum variant in a pattern.
type variantItem struct {
	name, detail string
}

// patternVariants returns the variants that can complete the pattern
// being written at p, where before is the text of the line up to p: in
// match r { Err(| the variants of r's error type, the payload of Err. It
// returns nil if p is not in a pattern, or no enum type is expected
// there.
func (ps *pkgState) patternVariants(path string, p position, before string, qual types2.Qualifier) []variantItem {
	f := ps.asts[path]
	lines := ps.lines[path]
	if f == nil || ps.info == nil || p.Line >= len(lines) {
		return nil
	}

	// The innermost match or switch with a tag whose braces hold p.
	var tag syntax.Expr
	var match bool
	syntax.Inspect(f, func(n syntax.Node) bool {
		var t syntax.Expr
		var rbrace syntax.Pos
		var m bool
		switch n := n.(type) {
		case *syntax.SwitchStmt:
			t, rbrace, m = n.Tag, n.Rbrace, n.Match
		case *syntax.SwitchExpr:
			t, rbrace, m = n.Tag, n.Rbrace, n.Match
		default:
			return true
		}
		if t == nil || !before0(syntax.EndPos(t), p) || rbrace.IsKnown() && before0(rbrace, p) {
			return true
		}
		if _, guard := t.(*syntax.TypeSwitchGuard); !guard {
			tag, match = t, m
		}
		return true
	})
	if tag == nil {
		return nil
	}
	tv, ok := ps.info.Types[tag]
	if !ok || tv.Type == nil {
		return nil
	}

	// p must be directly in the braces (not in an arm's block), and in
	// the arm's pattern: before => in a match, after case in a switch.
	end := syntax.EndPos(tag)
	depth := 0
	for l := int(end.Line()) - 1; l <= p.Line; l++ {
		text := lines[l]
		if l == p.Line {
			text = before
		}
		if l == int(end.Line())-1 {
			if c := int(end.Col()) - 1; c <= len(text) {
				text = text[c:]
			}
		}
		depth += strings.Count(text, "{") - strings.Count(text, "}")
	}
	if depth != 1 {
		return nil
	}
	pat := strings.TrimSpace(before)
	if match {
		if strings.Contains(pat, "=>") {
			return nil
		}
	} else {
		var ok bool
		if pat, ok = strings.CutPrefix(pat, "case "); !ok || strings.Contains(pat, ":") {
			return nil
		}
	}

	// Follow the variants whose parentheses are open at p: in Err(Wrap(|
	// the payload of Wrap in the payload of Err.
	typ := tv.Type
	for _, open := range openVariants(pat) {
		s := types2.AsEnumType(typ)
		if s == nil {
			return nil
		}
		typ = nil
		for i := range types2.NumEnumVariants(s) {
			name, payload := types2.EnumVariant(s, i)
			if name != open.name {
				continue
			}
			if st, ok := payload.Underlying().(*types2.Struct); ok && open.arg < st.NumFields() {
				typ = st.Field(open.arg).Type()
			}
		}
		if typ == nil {
			return nil
		}
	}
	s := types2.AsEnumType(typ)
	if s == nil {
		return nil
	}
	enum := types2.TypeString(typ, qual)
	var items []variantItem
	for i := range types2.NumEnumVariants(s) {
		name, payload := types2.EnumVariant(s, i)
		detail := enum + "." + name
		if st, ok := payload.Underlying().(*types2.Struct); ok && st.NumFields() > 0 {
			detail += strings.TrimPrefix(types2.TypeString(payload, qual), "struct")
		}
		items = append(items, variantItem{name, detail})
	}
	return items
}

// An openVariant is a variant pattern whose parenthesis is open: the
// cursor is in its element arg.
type openVariant struct {
	name string
	arg  int
}

// openVariants returns the variant patterns open at the end of the
// pattern text pat, outermost first: [Err 0] for "Err(", [Ok 0, Pair 1]
// for "Ok(Pair(a, ".
func openVariants(pat string) []openVariant {
	var stack []openVariant
	name := ""
	for _, r := range pat {
		switch {
		case isIdentRune(r) || r == '.':
			name += string(r)
			continue
		case r == '(':
			if i := strings.LastIndexByte(name, '.'); i >= 0 {
				name = name[i+1:] // Error.Wrap( is Wrap(
			}
			stack = append(stack, openVariant{name, 0})
		case r == ')':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case r == ',' || r == '|':
			if len(stack) > 0 && r == ',' {
				stack[len(stack)-1].arg++
			}
		}
		name = ""
	}
	return stack
}

// before0 reports whether the position a comes before or at the
// zero-based position p.
func before0(a syntax.Pos, p position) bool {
	l, c := int(a.Line())-1, int(a.Col())-1
	return l < p.Line || l == p.Line && c <= p.Character
}
