// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// gloss fix -tour rewrites Gloss source to the syntax of the tour
// (Gloss by Example):
//
//	func f() {}                fn f() {}
//	N :: v, N : T : v          const N = v, const N T = v
//	if let P = v { ... }       if P := v { ... }
//	(f: v, ...s)               {f: v, ...s}   (a struct value of inferred type)
//	["a": 1], [:]              {"a": 1}, {}   (map literals)
//	x.UnwrapOr(d)              x.unwrap(d)
//
// The rewrite is syntactic, and keeps everything else, including
// comments and formatting, as it is.

import (
	"bytes"
	"cmd/compile/internal/syntax"
	"strings"
)

func fixTourSource(name string, src []byte) ([]byte, error) {
	f, err := parseGloss(name, src)
	if err != nil {
		return nil, err
	}
	x := &fixer{src: src}
	x.lines = []int{0}
	for i, c := range src {
		if c == '\n' {
			x.lines = append(x.lines, i+1)
		}
	}
	x.match = matchBrackets(src)
	syntax.Inspect(f, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.ConstDecl:
			if n.Odin {
				x.tourConst(n)
			}
		case *syntax.IfStmt:
			if n.Let != nil {
				x.tourIfLet(n)
			}
		case *syntax.CompositeLit:
			if n.Type == nil {
				x.tourLit(n)
			}
		}
		return true
	})
	out, err := x.apply()
	if err != nil {
		return nil, err
	}
	return replaceWords(out, map[string]string{"func": "fn", "UnwrapOr": "Unwrap"}), nil
}

// tourConst rewrites N :: v to const N = v, and N : T : v to const N T = v.
func (x *fixer) tourConst(d *syntax.ConstDecl) {
	var names []string
	for _, n := range d.NameList {
		names = append(names, n.Value)
	}
	head := "const " + strings.Join(names, ", ")
	if d.Type != nil {
		head += " " + x.text(d.Type)
	}
	x.replace(x.off(d.NameList[0].Pos()), x.off(syntax.StartPos(d.Values)), head+" = ")
}

// tourIfLet rewrites if let P = v to if P := v.
func (x *fixer) tourIfLet(s *syntax.IfStmt) {
	start := x.off(syntax.StartPos(s.Let))
	i := bytes.LastIndex(x.src[:start], []byte("let"))
	if i < 0 || strings.TrimSpace(string(x.src[i+len("let"):start])) != "" {
		return // already if P := v
	}
	x.replace(i, start, "")
	x.replace(x.end(s.Let), x.off(syntax.StartPos(s.Cond)), " := ")
}

// tourLit rewrites the brackets of a struct value (f: v) and of a map
// literal [k: v] or [:] to braces.
func (x *fixer) tourLit(lit *syntax.CompositeLit) {
	open, close := x.off(lit.Pos()), x.off(lit.Rbrace)
	switch {
	case lit.Form == syntax.ParenLit && x.src[open] == '(' && x.src[close] == ')':
	case lit.Form == syntax.MapLit && x.src[open] == '[' && x.src[close] == ']':
		if len(lit.ElemList) == 0 {
			x.replace(open, close+1, "{}") // [:]
			return
		}
	default:
		return
	}
	x.replace(open, open+1, "{")
	x.replace(close, close+1, "}")
}

// replaceWords replaces the identifiers in src that are keys of words,
// outside comments, strings and runes.
func replaceWords(src []byte, words map[string]string) []byte {
	var b bytes.Buffer
	isWord := func(c byte) bool {
		return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c >= 0x80
	}
	for i := 0; i < len(src); {
		c := src[i]
		start := i
		switch {
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i += 2
		case c == '"' || c == '\'':
			for i++; i < len(src) && src[i] != c && src[i] != '\n'; i++ {
				if src[i] == '\\' {
					i++
				}
			}
			i++
		case c == '`':
			for i++; i < len(src) && src[i] != '`'; i++ {
			}
			i++
		case isWord(c):
			for i < len(src) && isWord(src[i]) {
				i++
			}
			if r, ok := words[string(src[start:i])]; ok && (start == 0 || src[start-1] != '.' || r != "fn") {
				b.WriteString(r)
				continue
			}
		default:
			i++
		}
		if i > len(src) {
			i = len(src)
		}
		b.Write(src[start:i])
	}
	return b.Bytes()
}
