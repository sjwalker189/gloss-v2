// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements the language server's code actions:
//
//   - quick fixes: add the missing cases of a switch, remove an unused
//     import, import a standard package for an undefined name;
//   - source.organizeImports: drop unused imports and sort the rest.

package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

type textEdit struct {
	Range   lspRange `json:"range"`
	NewText string   `json:"newText"`
}

type codeAction struct {
	Title       string           `json:"title"`
	Kind        string           `json:"kind"`
	Diagnostics []map[string]any `json:"diagnostics,omitempty"`
	IsPreferred bool             `json:"isPreferred,omitempty"`
	Edit        map[string]any   `json:"edit"`
}

func (s *server) codeAction(params json.RawMessage) any {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Range   lspRange `json:"range"`
		Context struct {
			Only []string `json:"only"`
		} `json:"context"`
	}
	json.Unmarshal(params, &p)
	path := uriToPath(p.TextDocument.URI)
	want := func(kind string) bool {
		if len(p.Context.Only) == 0 {
			return true
		}
		for _, k := range p.Context.Only {
			if kind == k || strings.HasPrefix(kind, k+".") {
				return true
			}
		}
		return false
	}

	ps := s.state(path)
	text, ok := s.text(path)
	if ps == nil || !ok {
		return []any{}
	}
	a := &actions{ps: ps, path: path, uri: p.TextDocument.URI, lines: strings.Split(text, "\n")}
	actions := []codeAction{}
	if want("quickfix") {
		for _, d := range ps.diags {
			if d.file != path || d.line < p.Range.Start.Line || d.line > p.Range.End.Line {
				continue
			}
			actions = append(actions, a.quickFixes(d)...)
		}
	}
	if want("source.organizeImports") {
		if ca, ok := a.organizeImports(); ok {
			actions = append(actions, ca)
		}
	}
	return actions
}

type actions struct {
	ps    *pkgState
	path  string
	uri   string
	lines []string
}

func (a *actions) action(title, kind string, d *diag, edits ...textEdit) codeAction {
	ca := codeAction{
		Title: title,
		Kind:  kind,
		Edit:  map[string]any{"changes": map[string][]textEdit{a.uri: edits}},
	}
	if d != nil {
		ca.Diagnostics = []map[string]any{{
			"range":    lspRange{position{d.line, d.col}, position{d.line, d.col + 1}},
			"severity": 1,
			"source":   "gloss",
			"message":  d.msg,
		}}
	}
	return ca
}

func (a *actions) quickFixes(d diag) []codeAction {
	switch {
	case strings.Contains(d.msg, " is not exhaustive: missing case "):
		if ca, ok := a.addMissingCases(d); ok {
			return []codeAction{ca}
		}
	case strings.HasSuffix(d.msg, " and not used") && strings.Contains(d.msg, " imported "):
		if ca, ok := a.removeImport(d); ok {
			return []codeAction{ca}
		}
	case strings.HasPrefix(d.msg, "undefined: ") && !strings.Contains(d.msg, "."):
		return a.addImport(d, strings.TrimPrefix(d.msg, "undefined: "))
	}
	return nil
}

// ---- Missing switch cases ----

// addMissingCases adds a case with a todo body for each variant of the
// switched enum, or member of the switched union, that no case names. If
// every one is named (but some only partly matched), it adds the case the
// checker reported.
func (a *actions) addMissingCases(d diag) (codeAction, bool) {
	f := a.ps.asts[a.path]
	if f == nil {
		return codeAction{}, false
	}
	var tag syntax.Expr
	var body []*syntax.CaseClause
	var rbrace syntax.Pos
	var isExpr, isMatch bool
	syntax.Inspect(f, func(n syntax.Node) bool {
		if n == nil || tag != nil {
			return tag == nil
		}
		pos := n.Pos()
		if int(pos.Line())-1 != d.line || int(pos.Col())-1 != d.col {
			return true
		}
		switch s := n.(type) {
		case *syntax.SwitchStmt:
			tag, body, rbrace, isMatch = s.Tag, s.Body, s.Rbrace, s.Match
		case *syntax.SwitchExpr:
			tag, body, rbrace, isExpr, isMatch = s.Tag, s.Body, s.Rbrace, true, s.Match
		}
		return true
	})
	if tag == nil {
		return codeAction{}, false
	}

	var missing []string
	if tv, ok := a.ps.info.Types[tag]; ok && tv.Type != nil {
		missing = a.uncovered(tv.Type, body)
	}
	if len(missing) == 0 {
		// Every variant is named; add the case the checker found missing.
		_, w, _ := strings.Cut(d.msg, " is not exhaustive: missing case ")
		missing = []string{w}
	}

	// Insert before the closing brace, which must start its line.
	line := int(rbrace.Line()) - 1
	if line < 0 || line >= len(a.lines) || strings.TrimSpace(a.lines[line][:int(rbrace.Col())-1]) != "" {
		return codeAction{}, false
	}
	indent := a.lines[line][:int(rbrace.Col())-1]
	var b strings.Builder
	for _, c := range missing {
		if isMatch {
			b.WriteString(indent + "\t" + c + " => todo,\n")
			continue
		}
		if isExpr {
			b.WriteString(indent + "case " + c + ": todo\n")
		} else {
			b.WriteString(indent + "case " + c + ":\n" + indent + "\ttodo\n")
		}
	}
	title := "Add missing case " + missing[0]
	if len(missing) > 1 {
		title = "Add " + strconv.Itoa(len(missing)) + " missing cases"
	}
	at := position{line, 0}
	ca := a.action(title, "quickfix", &d, textEdit{lspRange{at, at}, b.String()})
	ca.IsPreferred = true
	return ca, true
}

// uncovered returns the patterns for the variants (or union members) of
// the subject type t that no case of body names at its top level.
func (a *actions) uncovered(t types2.Type, body []*syntax.CaseClause) []string {
	if p, ok := types2.Unalias(t).(*types2.Pointer); ok {
		t = p.Elem() // a switch on a Ref matches its value
	}
	var patterns []syntax.Expr
	for _, c := range body {
		if c.Cases == nil {
			return nil // a default covers the rest
		}
		patterns = append(patterns, syntax.UnpackListExpr(c.Cases)...)
	}
	qual := types2.RelativeTo(a.ps.pkg)

	if e := types2.AsEnumType(t); e != nil {
		named := make(map[string]bool)
		for _, p := range patterns {
			if name := variantName(p); name != "" {
				named[name] = true
			}
		}
		var out []string
		for i := range types2.NumEnumVariants(e) {
			name, _ := types2.EnumVariant(e, i)
			if !named[name] {
				out = append(out, name)
			}
		}
		return out
	}

	if u := types2.AsUnionType(t); u != nil {
		var out []string
		for i := 1; i < u.NumFields(); i++ {
			fld := u.Field(i)
			if fld.Name() == "Nil" {
				if !slices.ContainsFunc(patterns, isNil) {
					out = append(out, "nil")
				}
				continue
			}
			mt := fld.Type()
			if !slices.ContainsFunc(patterns, func(p syntax.Expr) bool {
				tv, ok := a.ps.info.Types[p]
				return ok && tv.IsType() && types2.Identical(tv.Type, mt)
			}) {
				out = append(out, types2.TypeString(mt, qual))
			}
		}
		return out
	}
	return nil
}

// variantName returns the variant a pattern names at its top level: V,
// .V, T.V, or any of them with a payload pattern, or "".
func variantName(p syntax.Expr) string {
	if c, ok := p.(*syntax.CallExpr); ok {
		p = c.Fun
	}
	switch p := syntax.Unparen(p).(type) {
	case *syntax.Name:
		return p.Value
	case *syntax.ImplicitSelector:
		return p.Sel.Value
	case *syntax.SelectorExpr:
		return p.Sel.Value
	}
	return ""
}

func isNil(p syntax.Expr) bool {
	n, ok := syntax.Unparen(p).(*syntax.Name)
	return ok && n.Value == "nil"
}

// ---- Imports ----

// importLines returns the import declarations of the file.
func (a *actions) imports() []*syntax.ImportDecl {
	f := a.ps.asts[a.path]
	if f == nil {
		return nil
	}
	var out []*syntax.ImportDecl
	for _, d := range f.DeclList {
		if imp, ok := d.(*syntax.ImportDecl); ok && imp.Path != nil {
			out = append(out, imp)
		}
	}
	return out
}

// unusedImport returns the import that the "imported and not used"
// diagnostic d is about.
func (a *actions) unusedImport(d diag) *syntax.ImportDecl {
	for _, imp := range a.imports() {
		if int(imp.Pos().Line())-1 == d.line {
			return imp
		}
	}
	return nil
}

// deleteLine is the edit deleting line n.
func deleteLine(n int) textEdit {
	return textEdit{lspRange{position{n, 0}, position{n + 1, 0}}, ""}
}

func (a *actions) removeImport(d diag) (codeAction, bool) {
	imp := a.unusedImport(d)
	if imp == nil {
		return codeAction{}, false
	}
	line := int(imp.Pos().Line()) - 1
	if imp.Group == nil {
		// import "x" on a line of its own
		if !strings.HasPrefix(strings.TrimSpace(a.lines[line]), "import") {
			return codeAction{}, false
		}
	}
	ca := a.action("Remove unused import "+imp.Path.Value, "quickfix", &d, deleteLine(line))
	ca.IsPreferred = true
	return ca, true
}

// addImport offers to import each standard package whose name is name.
func (a *actions) addImport(d diag, name string) []codeAction {
	var out []codeAction
	for _, path := range stdPackagesNamed(name) {
		if edit, ok := a.importEdit(path); ok {
			out = append(out, a.action(`Add import "`+path+`"`, "quickfix", &d, edit))
		}
	}
	if len(out) == 1 {
		out[0].IsPreferred = true
	}
	return out
}

// importEdit returns the edit adding import path to the file: into its
// import group in sorted position, after its last import, or after the
// package clause.
func (a *actions) importEdit(path string) (textEdit, bool) {
	quoted := strconv.Quote(path)
	imps := a.imports()
	for _, imp := range imps {
		if imp.Path.Value == quoted {
			return textEdit{}, false
		}
	}
	if len(imps) == 0 {
		f := a.ps.asts[a.path]
		if f == nil {
			return textEdit{}, false
		}
		at := position{int(f.Pos().Line()), 0} // the line after "package p"
		return textEdit{lspRange{at, at}, "\nimport " + quoted + "\n"}, true
	}
	var group []*syntax.ImportDecl
	for _, imp := range imps {
		if imp.Group != nil {
			group = append(group, imp)
		}
	}
	if len(group) > 0 {
		// Before the first spec whose path sorts after path, else after the
		// last one.
		indent := leadingSpace(a.lines[int(group[0].Pos().Line())-1])
		for _, imp := range group {
			if imp.Path.Value > quoted {
				at := position{int(imp.Pos().Line()) - 1, 0}
				return textEdit{lspRange{at, at}, indent + quoted + "\n"}, true
			}
		}
		at := position{int(group[len(group)-1].Pos().Line()), 0}
		return textEdit{lspRange{at, at}, indent + quoted + "\n"}, true
	}
	at := position{int(imps[len(imps)-1].Pos().Line()), 0}
	return textEdit{lspRange{at, at}, "import " + quoted + "\n"}, true
}

func leadingSpace(s string) string {
	return s[:len(s)-len(strings.TrimLeft(s, " \t"))]
}

// organizeImports replaces the file's imports by one sorted group without
// the unused ones. It declines a file whose import lines hold comments.
func (a *actions) organizeImports() (codeAction, bool) {
	imps := a.imports()
	if len(imps) == 0 {
		return codeAction{}, false
	}
	first := int(imps[0].Pos().Line()) - 1
	last := int(imps[len(imps)-1].Pos().Line()) - 1
	if imps[len(imps)-1].Group != nil {
		// Through the group's closing parenthesis.
		for last < len(a.lines) && strings.TrimSpace(a.lines[last]) != ")" {
			last++
		}
	}
	for first > 0 && strings.HasPrefix(strings.TrimSpace(a.lines[first]), "\"") {
		first-- // back to the "import (" line
	}
	if first >= len(a.lines) || last >= len(a.lines) || !strings.HasPrefix(strings.TrimSpace(a.lines[first]), "import") {
		return codeAction{}, false
	}
	for _, l := range a.lines[first : last+1] {
		if strings.Contains(l, "//") || strings.Contains(l, "/*") {
			return codeAction{}, false
		}
	}

	unused := make(map[*syntax.ImportDecl]bool)
	for _, d := range a.ps.diags {
		if d.file == a.path && strings.HasSuffix(d.msg, " and not used") && strings.Contains(d.msg, " imported ") {
			if imp := a.unusedImport(d); imp != nil {
				unused[imp] = true
			}
		}
	}
	var specs []string
	for _, imp := range imps {
		if unused[imp] {
			continue
		}
		spec := imp.Path.Value
		if imp.LocalPkgName != nil {
			spec = imp.LocalPkgName.Value + " " + spec
		}
		specs = append(specs, spec)
	}
	sort.SliceStable(specs, func(i, j int) bool { return specPath(specs[i]) < specPath(specs[j]) })
	specs = slices.Compact(specs)

	var b strings.Builder
	switch len(specs) {
	case 0:
	case 1:
		b.WriteString("import " + specs[0] + "\n")
	default:
		b.WriteString("import (\n")
		for _, s := range specs {
			b.WriteString("\t" + s + "\n")
		}
		b.WriteString(")\n")
	}
	old := strings.Join(a.lines[first:last+1], "\n") + "\n"
	if b.String() == old {
		return codeAction{}, false
	}
	edit := textEdit{lspRange{position{first, 0}, position{last + 1, 0}}, b.String()}
	return a.action("Organize imports", "source.organizeImports", nil, edit), true
}

func specPath(spec string) string {
	if i := strings.LastIndexByte(spec, ' '); i >= 0 {
		return spec[i+1:]
	}
	return spec
}

// ---- The standard library's packages ----

var (
	stdOnce  sync.Once
	stdByEnd map[string][]string // last path element -> import paths
)

// stdPackagesNamed returns the import paths of the standard packages whose
// last element is name, shortest first, leaving out internal and vendored
// packages.
func stdPackagesNamed(name string) []string {
	stdOnce.Do(func() {
		stdByEnd = make(map[string][]string)
		root := filepath.Join(goroot(), "src", "gloss", "std")
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return nil
			}
			switch d.Name() {
			case "internal", "testdata", "vendor":
				return filepath.SkipDir
			}
			rel, err := filepath.Rel(root, p)
			if err != nil || rel == "." || strings.HasPrefix(rel, "golang.org") || strings.HasPrefix(rel, "cmd") {
				return nil
			}
			if !hasGlossFile(p) {
				return nil
			}
			path := filepath.ToSlash(rel)
			stdByEnd[d.Name()] = append(stdByEnd[d.Name()], path)
			return nil
		})
		for _, paths := range stdByEnd {
			sort.Slice(paths, func(i, j int) bool {
				if len(paths[i]) != len(paths[j]) {
					return len(paths[i]) < len(paths[j])
				}
				return paths[i] < paths[j]
			})
		}
	})
	return stdByEnd[name]
}

func hasGlossFile(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if n := e.Name(); strings.HasSuffix(n, ".gl") && !strings.HasSuffix(n, "_test.gl") {
			return true
		}
	}
	return false
}
