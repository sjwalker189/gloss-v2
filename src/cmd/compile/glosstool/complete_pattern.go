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

	return variantsIn(tv.Type, pat, qual)
}

// variantsIn returns the variants of the enum type expected at the end
// of the text pat, where typ is expected at its start: following the
// variants whose parentheses are open, in Err(Wrap(| the variants of the
// payload of Wrap in the payload of Err. The prelude's Some, Ok and Err
// are variants of Option and Result.
func variantsIn(typ types2.Type, pat string, qual types2.Qualifier) []variantItem {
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

// valueVariants returns the variants that can complete the value being
// written at p, where before is the text of the line up to p, if an enum
// type is expected there: in a return statement, or an arm of a match or
// switch that is returned (return match x { ... }), the function's result
// type, followed through open variants: Some(| in a function returning
// Option<Kind> expects a Kind.
func (ps *pkgState) valueVariants(path string, p position, before string, qual types2.Qualifier) []variantItem {
	lines := ps.lines[path]
	if ps.info == nil || p.Line >= len(lines) {
		return nil
	}
	if items := ps.argVariants(path, p, before, qual); items != nil {
		return items
	}
	if items := ps.assignVariants(path, p, before, qual); items != nil {
		return items
	}
	trimmed := strings.TrimSpace(before)
	var expr string
	if i := strings.LastIndex(before, "=>"); i >= 0 {
		// An arm's value: the match must be returned.
		expr = before[i+2:]
		depth := 0
		returned := false
		for l := p.Line - 1; l >= 0; l-- {
			depth += strings.Count(lines[l], "}") - strings.Count(lines[l], "{")
			if depth < 0 {
				t := strings.TrimSpace(lines[l])
				returned = strings.HasPrefix(t, "return match ") || strings.HasPrefix(t, "return switch ")
				break
			}
		}
		if !returned {
			return nil
		}
	} else if rest, ok := strings.CutPrefix(trimmed, "return "); ok {
		expr = rest
	} else {
		return nil
	}
	typ := ps.funcResult(path, p.Line)
	if typ == nil {
		return nil
	}
	return variantsIn(typ, expr, qual)
}

// funcResult returns the result type of the function declared in path
// whose body holds the zero-based line, if it has one result.
func (ps *pkgState) funcResult(path string, line int) types2.Type {
	f := ps.asts[path]
	if f == nil {
		return nil
	}
	for _, d := range f.DeclList {
		fd, ok := d.(*syntax.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		if int(fd.Body.Pos().Line())-1 > line || fd.Body.Rbrace.IsKnown() && int(fd.Body.Rbrace.Line())-1 < line {
			continue
		}
		fn, ok := ps.info.Defs[fd.Name].(*types2.Func)
		if !ok {
			return nil
		}
		if res := fn.Signature().Results(); res.Len() == 1 {
			return res.At(0).Type()
		}
		return nil
	}
	return nil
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

// argVariants returns the variants that can complete an argument of a
// call being written at p, if the parameter's type is an enum (or holds
// one through the variants open in the argument): in f(|, f(Some(| or
// f(x, Wrap(| . The innermost call whose function is known decides.
func (ps *pkgState) argVariants(path string, p position, before string, qual types2.Qualifier) []variantItem {
	// The unclosed ( before p on its line, innermost last.
	var opens []int
	for i := 0; i < len(before); i++ {
		switch before[i] {
		case '(', '[', '{':
			opens = append(opens, i)
		case ')', ']', '}':
			if len(opens) > 0 {
				opens = opens[:len(opens)-1]
			}
		case '"', '\'', '`':
			// skip a literal
			q := before[i]
			for i++; i < len(before) && before[i] != q; i++ {
				if before[i] == '\\' {
					i++
				}
			}
		}
	}
	for k := len(opens) - 1; k >= 0; k-- {
		o := opens[k]
		if before[o] != '(' || o == 0 {
			if before[o] != '(' {
				return nil // in a literal or block
			}
			continue
		}
		// The argument being written, and its index.
		arg, idx, depth := o+1, 0, 0
		for i := o + 1; i < len(before); i++ {
			switch before[i] {
			case '(', '[', '{':
				depth++
			case ')', ']', '}':
				depth--
			case ',':
				if depth == 0 {
					idx++
					arg = i + 1
				}
			}
		}
		pt := ps.paramType(path, position{p.Line, o - 1}, idx)
		if pt == nil {
			continue // Some(, a variant or an unknown function: try outside
		}
		return variantsIn(pt, before[arg:], qual)
	}
	return nil
}

// paramType returns the type of parameter idx of the function named at
// p, if it is known and mentions no type parameter.
func (ps *pkgState) paramType(path string, p position, idx int) types2.Type {
	n := ps.nameAt(path, p)
	if n == nil {
		return nil
	}
	var sig *types2.Signature
	switch o := ps.objectOf(n).(type) {
	case *types2.Func:
		sig = o.Signature()
	case *types2.Var:
		sig, _ = o.Type().Underlying().(*types2.Signature)
	}
	if sig == nil || sig.TypeParams().Len() > 0 || sig.Params().Len() == 0 {
		return nil
	}
	if idx >= sig.Params().Len() {
		if !sig.Variadic() {
			return nil
		}
		idx = sig.Params().Len() - 1
	}
	t := sig.Params().At(idx).Type()
	if sig.Variadic() && idx == sig.Params().Len()-1 {
		if sl, ok := t.(*types2.Slice); ok {
			t = sl.Elem()
		}
	}
	return t
}

// assignVariants returns the variants that can complete the value of an
// assignment or declaration of a variable of an enum type being written
// at p: var x T = |, x = |, x := T.| is left to the . completion.
func (ps *pkgState) assignVariants(path string, p position, before string, qual types2.Qualifier) []variantItem {
	t := strings.TrimSpace(before)
	i := strings.Index(t, "=")
	if i <= 0 || strings.ContainsAny(t[i-1:i], "!<>:=+-*/%&|^") || i+1 < len(t) && t[i+1] == '=' {
		return nil // not = (a comparison, :=, op=)
	}
	lhs := strings.TrimSpace(t[:i])
	rest := t[i+1:]
	var typ types2.Type
	if decl, ok := strings.CutPrefix(lhs, "var "); ok {
		// var x T = : the type of x, declared on this line
		name, _, _ := strings.Cut(strings.TrimSpace(decl), " ")
		col := strings.Index(before, name)
		if n := ps.nameAt(path, position{p.Line, col}); n != nil {
			if o := ps.objectOf(n); o != nil {
				typ = o.Type()
			}
		}
	} else if isIdent(lhs) {
		col := strings.Index(before, lhs)
		if n := ps.nameAt(path, position{p.Line, col}); n != nil {
			if o := ps.objectOf(n); o != nil {
				typ = o.Type()
			}
		}
	}
	if typ == nil {
		return nil
	}
	return variantsIn(typ, rest, qual)
}
