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

// expandGoto rewrites the goto statements of the Go source with labeled
// break and continue (Gloss has no goto). A label after its gotos labels
// a switch around the statements from the first goto up to it, which the
// gotos break out of; a label before them labels a loop around the
// statements from it to the last goto, which they continue:
//
//	if a {                 L: switch {
//		goto L             default:
//	}                          if a {
//	b()                            break L
//	L:                         }
//	c()                        b()
//	                       }
//	                       c()
//
//	L:                     L: for {
//	a()                        a()
//	if b {                     if b {
//		goto L                     continue L
//	}                          }
//	c()                        break
//	                       }
//	                       c()
//
// It leaves the gotos it can't rewrite this way (a label with gotos on
// both sides, or an unlabeled break or continue that the new statement
// would capture), for port to report. Like expandFallthrough, it works on
// the Go source before type-checking.
func expandGoto(name string, src []byte) ([]byte, error) {
	skip := map[string]bool{} // labels left alone, by "func.label"
	changed := false
	for range 256 {
		f, err := syntax.Parse(syntax.NewFileBase(name), bytes.NewReader(src), nil, nil, 0)
		if err != nil {
			if os.Getenv("GLOSSPORTDEBUG") != "" {
				fmt.Fprintf(os.Stderr, "---- %s in expandGoto:\n%s", name, src)
			}
			return nil, err
		}
		x := newFixer(src)
		done := false
		for _, d := range f.DeclList {
			fd, ok := d.(*syntax.FuncDecl)
			if !ok || fd.Body == nil || done {
				continue
			}
			gotos := map[string][]*syntax.BranchStmt{}
			branches := map[string]bool{} // labels of break and continue
			syntax.Inspect(fd.Body, func(n syntax.Node) bool {
				if b, ok := n.(*syntax.BranchStmt); ok && b.Label != nil {
					if b.Tok == syntax.Goto {
						gotos[b.Label.Value] = append(gotos[b.Label.Value], b)
					} else {
						branches[b.Label.Value] = true
					}
				}
				return true
			})
			if len(gotos) == 0 {
				continue
			}
			forEachStmtList(fd.Body, func(list []syntax.Stmt) bool {
				for k, s := range list {
					ls, ok := s.(*syntax.LabeledStmt)
					if !ok {
						continue
					}
					label := ls.Label.Value
					key := fd.Name.Value + "." + label
					if len(gotos[label]) == 0 || branches[label] || skip[key] {
						continue
					}
					if rewriteGoto(x, fd.Body, list, k, ls, gotos[label]) {
						done = true
						return false
					}
					skip[key] = true
				}
				return true
			})
		}
		if !done {
			if changed {
				// Indent the new blocks.
				if out, err := format.Source(src); err == nil {
					src = out
				}
				if os.Getenv("GLOSSPORTDEBUG") != "" {
					fmt.Fprintf(os.Stderr, "---- %s after expandGoto:\n%s", name, src)
				}
			}
			return src, nil
		}
		out, err := x.apply()
		if err != nil {
			return nil, err
		}
		src, changed = out, true
	}
	return nil, fmt.Errorf("%s: too many goto statements", name)
}

// rewriteGoto rewrites the gotos to the label of list[k], reporting
// whether it could.
func rewriteGoto(x *fixer, body *syntax.BlockStmt, list []syntax.Stmt, k int, ls *syntax.LabeledStmt, gotos []*syntax.BranchStmt) bool {
	lo, hi := len(list), -1
	for _, g := range gotos {
		o := x.off(g.Pos())
		for i, s := range list {
			if x.off(stmtStart(s)) <= o && o < x.end(s) {
				lo, hi = min(lo, i), max(hi, i)
			}
		}
	}
	label := ls.Label.Value
	switch {
	case hi < k:
		// Forward: the gotos break out of a switch ending before the
		// label. (Go forbids declarations between a goto and its label,
		// so none goes out of scope.)
		if !retarget(x, body, list, capturedBranches(list[lo:k], false)) {
			return false
		}
		x.replace(x.off(stmtStart(list[lo])), x.off(stmtStart(list[lo])), label+": switch {\ndefault:\n")
		x.replace(x.end(list[k-1]), x.end(list[k-1]), "\n}")
		x.replace(x.off(ls.Label.Pos()), x.off(stmtStart(ls.Stmt)), "")
		for _, g := range gotos {
			o := x.off(g.Pos())
			x.replace(o, o+len("goto"), "break")
		}
		return true
	case lo >= k:
		// Backward: the gotos continue a loop starting at the label.
		if declaredLater(list, k, hi) {
			hi = len(list) - 1
		}
		if !retarget(x, body, list, capturedBranches(list[k:hi+1], true)) {
			return false
		}
		colon := x.off(ls.Label.Pos()) + len(label) + 1
		x.replace(colon, colon, " for {")
		tail := "\nbreak\n}"
		if terminating(list[hi]) {
			tail = "\n}"
		}
		x.replace(x.end(list[hi]), x.end(list[hi]), tail)
		for _, g := range gotos {
			o := x.off(g.Pos())
			x.replace(o, o+len("goto"), "continue")
		}
		return true
	}
	return false
}

// forEachStmtList calls f for each statement list in body, innermost
// first, until f returns false.
func forEachStmtList(body *syntax.BlockStmt, f func([]syntax.Stmt) bool) {
	more := true
	syntax.Inspect(body, func(n syntax.Node) bool {
		if !more {
			return false
		}
		switch n := n.(type) {
		case *syntax.BlockStmt:
			more = f(n.List)
		case *syntax.CaseClause:
			more = f(n.Body)
		case *syntax.CommClause:
			more = f(n.Body)
		}
		return more
	})
}

// capturedBranches returns the unlabeled breaks (and, if loop, continues)
// of the statements that a switch (or loop) around them would capture.
func capturedBranches(list []syntax.Stmt, loop bool) []*syntax.BranchStmt {
	var found []*syntax.BranchStmt
	var visit func(n syntax.Node, inSwitch, inLoop bool)
	visit = func(n syntax.Node, inSwitch, inLoop bool) {
		syntax.Inspect(n, func(m syntax.Node) bool {
			if m == n {
				return true
			}
			switch m := m.(type) {
			case *syntax.FuncLit:
				return false
			case *syntax.ForStmt:
				visit(m, true, true)
				return false
			case *syntax.SwitchStmt, *syntax.SelectStmt:
				visit(m, true, inLoop)
				return false
			case *syntax.BranchStmt:
				if m.Label == nil && (m.Tok == syntax.Break && !inSwitch || m.Tok == syntax.Continue && loop && !inLoop) {
					found = append(found, m)
				}
			}
			return true
		})
	}
	for _, s := range list {
		// The statement itself may be a loop or switch.
		visit(&syntax.BlockStmt{List: []syntax.Stmt{s}}, false, false)
	}
	return found
}

// retarget labels the branches with the label of the statement they
// leave (the innermost loop, switch or select around list), labeling it
// if need be. It reports false if there is none.
func retarget(x *fixer, body *syntax.BlockStmt, list []syntax.Stmt, branches []*syntax.BranchStmt) bool {
	if len(branches) == 0 {
		return true
	}
	o := x.off(stmtStart(list[0]))
	var brk, cont syntax.Stmt // innermost breakable and loop around list
	labels := map[syntax.Stmt]string{}
	used := map[string]bool{}
	syntax.Inspect(body, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.FuncLit:
			return false
		case *syntax.LabeledStmt:
			labels[n.Stmt] = n.Label.Value
			used[n.Label.Value] = true
		case *syntax.ForStmt, *syntax.SwitchStmt, *syntax.SelectStmt:
			s := n.(syntax.Stmt)
			if x.off(stmtStart(s)) < o && o < x.end(s) {
				brk = s
				if _, ok := s.(*syntax.ForStmt); ok {
					cont = s
				}
			}
		}
		return true
	})
	name := func(s syntax.Stmt) string {
		if l, ok := labels[s]; ok {
			return l
		}
		l := "outer"
		for i := 2; used[l]; i++ {
			l = fmt.Sprintf("outer%d", i)
		}
		used[l], labels[s] = true, l
		so := x.off(stmtStart(s))
		x.replace(so, so, l+":\n")
		return l
	}
	for _, b := range branches {
		if brk == nil || b.Tok == syntax.Continue && cont == nil {
			return false // before any edit
		}
	}
	for _, b := range branches {
		target := brk
		if b.Tok == syntax.Continue {
			target = cont
		}
		bo := x.off(b.Pos())
		x.replace(bo, bo+len(branchWord(b.Tok)), branchWord(b.Tok)+" "+name(target))
	}
	return true
}

// declaredLater reports whether a name declared by list[k:hi+1] is
// mentioned after it (where a loop around them would hide it).
func declaredLater(list []syntax.Stmt, k, hi int) bool {
	names := map[string]bool{}
	for _, s := range list[k : hi+1] {
		if ls, ok := s.(*syntax.LabeledStmt); ok {
			s = ls.Stmt
		}
		switch s := s.(type) {
		case *syntax.AssignStmt:
			if s.Op == syntax.Def {
				for _, n := range syntax.UnpackListExpr(s.Lhs) {
					if n, ok := n.(*syntax.Name); ok {
						names[n.Value] = true
					}
				}
			}
		case *syntax.DeclStmt:
			for _, d := range s.DeclList {
				switch d := d.(type) {
				case *syntax.VarDecl:
					for _, n := range d.NameList {
						names[n.Value] = true
					}
				case *syntax.ConstDecl:
					for _, n := range d.NameList {
						names[n.Value] = true
					}
				case *syntax.TypeDecl:
					names[d.Name.Value] = true
				}
			}
		}
	}
	found := false
	for _, s := range list[hi+1:] {
		syntax.Inspect(s, func(n syntax.Node) bool {
			if n, ok := n.(*syntax.Name); ok && names[n.Value] {
				found = true
			}
			return !found
		})
	}
	return found
}

// terminating reports whether the statement s ends its block for good, so
// that no break may follow it.
func terminating(s syntax.Stmt) bool {
	switch s := s.(type) {
	case *syntax.ReturnStmt:
		return true
	case *syntax.BranchStmt:
		return s.Tok == syntax.Goto || s.Label != nil
	case *syntax.ExprStmt:
		if c, ok := s.X.(*syntax.CallExpr); ok {
			if n, ok := c.Fun.(*syntax.Name); ok && n.Value == "panic" {
				return true
			}
		}
	}
	return false
}

// branchWord returns the keyword of the branch statement token tok.
func branchWord(tok syntax.Token) string {
	switch tok {
	case syntax.Break:
		return "break"
	case syntax.Continue:
		return "continue"
	case syntax.Goto:
		return "goto"
	}
	return "fallthrough"
}
