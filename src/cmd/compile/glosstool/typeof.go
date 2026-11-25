// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// glosstool typeof rewrites Go's type switches to Gloss's switch typeof:
//
//	switch x.(type) {             switch typeof(x) {
//	switch x := x.(type) {        switch typeof(x) {
//	switch v := e.(type) {        switch v := e; typeof(v) {
//	switch x.(type) {             switch typeof(any(x)) {
//	  ... x = y ...                 (when a case assigns to x)
//
// Each keeps its meaning: in a case, the switched name has the case's
// type, except in the last form, where x is not narrowed because a case
// assigns to it. A type switch that already has an init statement is reported, to
// rewrite by hand.

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"cmd/compile/internal/syntax"
)

func runTypeof(args []string) int {
	fs := flag.NewFlagSet("typeof", flag.ExitOnError)
	write := fs.Bool("w", false, "write the result to the files instead of standard output")
	fs.Parse(args)
	status := 0
	for _, name := range fs.Args() {
		src, err := os.ReadFile(name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 1
			continue
		}
		out, todo, err := rewriteTypeSwitches(name, src)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 1
			continue
		}
		for _, t := range todo {
			fmt.Fprintf(os.Stderr, "%s: type switch with an init statement: rewrite by hand\n", t)
			status = 1
		}
		if *write {
			if !bytes.Equal(out, src) {
				if err := os.WriteFile(name, out, 0o666); err != nil {
					fmt.Fprintln(os.Stderr, err)
					status = 1
				}
			}
		} else {
			os.Stdout.Write(out)
		}
	}
	return status
}

// rewriteTypeSwitches rewrites the type switches of the Gloss file src.
// It returns the positions of those it left alone.
func rewriteTypeSwitches(name string, src []byte) ([]byte, []string, error) {
	f, err := parseGloss(name, src)
	if err != nil {
		return nil, nil, err
	}
	// Byte offsets of the starts of the lines.
	lines := []int{0}
	for i, c := range src {
		if c == '\n' {
			lines = append(lines, i+1)
		}
	}
	off := func(p syntax.Pos) int { return lines[p.Line()-1] + int(p.Col()) - 1 }

	type edit struct {
		start, end int
		text       string
	}
	var edits []edit
	var todo []string
	syntax.Inspect(f, func(n syntax.Node) bool {
		s, ok := n.(*syntax.SwitchStmt)
		if !ok {
			return true
		}
		g, ok := s.Tag.(*syntax.TypeSwitchGuard)
		if !ok {
			return true
		}
		if s.Init != nil {
			// switch init; v := x.(type) { ... } is
			// { init; switch v := x; typeof(v) { ... } }.
			is := off(syntax.StartPos(s.Init))
			gs := off(syntax.StartPos(g.X))
			if g.Lhs != nil {
				gs = off(g.Lhs.Pos())
			}
			semi := bytes.LastIndexByte(src[:gs], ';')
			ss := off(s.Pos())
			if semi < is || !s.Rbrace.IsKnown() {
				todo = append(todo, s.Pos().String())
				return true
			}
			rb := off(s.Rbrace)
			edits = append(edits,
				edit{ss, ss, "{\n" + string(src[is:semi]) + "\n"},
				edit{is, semi + 1, ""},
				edit{rb + 1, rb + 1, "\n}"})
		}
		xs := off(syntax.StartPos(g.X))
		end := bytes.Index(src[xs:], []byte(".(type)"))
		if end < 0 {
			todo = append(todo, s.Pos().String())
			return true
		}
		end += xs
		x := string(src[xs:end])
		start := xs
		var text string
		switch {
		case g.Lhs == nil && assignsName(s, x):
			text = "typeof(any(" + x + "))"
		case g.Lhs == nil:
			text = "typeof(" + x + ")"
		case isName(g.X, g.Lhs.Value):
			start = off(g.Lhs.Pos())
			text = "typeof(" + x + ")"
		default:
			start = off(g.Lhs.Pos())
			text = g.Lhs.Value + " := " + x + "; typeof(" + g.Lhs.Value + ")"
		}
		edits = append(edits, edit{start, end + len(".(type)"), text})
		return true
	})
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	out := append([]byte(nil), src...)
	for _, e := range edits {
		out = append(out[:e.start], append([]byte(e.text), out[e.end:]...)...)
	}
	return out, todo, nil
}

func isName(e syntax.Expr, name string) bool {
	n, ok := syntax.Unparen(e).(*syntax.Name)
	return ok && n.Value == name && !strings.Contains(name, ".")
}

// assignsName reports whether a case of s assigns to the name x (x = v).
func assignsName(s *syntax.SwitchStmt, x string) bool {
	found := false
	for _, c := range s.Body {
		syntax.Inspect(c, func(n syntax.Node) bool {
			if as, ok := n.(*syntax.AssignStmt); ok && as.Op != syntax.Def {
				for _, lhs := range syntax.UnpackListExpr(as.Lhs) {
					if isName(lhs, x) {
						found = true
					}
				}
			}
			return !found
		})
	}
	return found
}
