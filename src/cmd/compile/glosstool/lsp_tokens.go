// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"path/filepath"
	"sort"
	"strings"

	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

// Semantic tokens: what each name in a file denotes, from the checker,
// for editors to color on top of their syntax highlighting. They know
// what syntax can't: that strings in strings.toUpper is a package, that
// NotFound is a variant, which names are parameters.

var tokenTypes = []string{"namespace", "type", "typeParameter", "parameter", "variable", "property", "enumMember", "function", "method", "enum", "struct", "interface"}

var tokenModifiers = []string{"declaration", "readonly", "defaultLibrary"}

// semanticOnly holds the token types sent: those syntax highlighting
// can't tell, a package (strings in strings.toUpper), a parameter where
// it is used, a type parameter. Sending the rest, which tree-sitter
// colors already, recolored them with the editor's semantic groups as
// the tokens arrived (a variant as a constant, not a constructor).
var semanticOnly = map[string]bool{"namespace": true, "parameter": true, "typeParameter": true}

func tokenType(name string) int {
	for i, t := range tokenTypes {
		if t == name {
			return i
		}
	}
	return 0
}

const (
	modDeclaration = 1 << iota
	modReadonly
	modDefaultLibrary
)

// semanticTokens returns the semantic tokens of path, encoded as the
// protocol has them.
func (s *server) semanticTokens(path string) any {
	ps := s.state(path)
	if text, ok := s.text(path); ok && strings.Join(ps.lines[path], "\n") != text {
		// Tokens of older text would land in the wrong places, as the
		// editor asks for them while typing: check the text now.
		s.check(filepath.Dir(path))
		ps = s.state(path)
	}
	f := ps.asts[path]
	data := []int{}
	if f == nil || ps.info == nil {
		return map[string]any{"data": data}
	}
	variants := ps.variantFields()
	type tok struct {
		line, col, len, typ, mods int
	}
	var toks []tok
	seen := make(map[[2]int]bool)
	called := make(map[*syntax.Name]bool) // the f of f(x)
	syntax.Inspect(f, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if fn, ok := syntax.Unparen(c.Fun).(*syntax.Name); ok {
				called[fn] = true
			}
		}
		name, ok := n.(*syntax.Name)
		if !ok || name.Value == "_" || name.Value == "?" { // ?: x's value in x?.f
			return true
		}
		obj := ps.objectOf(name)
		if obj == nil {
			return true
		}
		line, col := int(name.Pos().Line())-1, int(name.Pos().Col())-1
		if line < 0 || seen[[2]int{line, col}] || !ps.isSourceText(path, line, col, name.Value) {
			return true
		}
		typ, mods, ok := classify(obj, variants)
		if !ok || !semanticOnly[tokenTypes[typ]] {
			return true
		}
		if called[name] && tokenTypes[typ] == "parameter" {
			return true // cond(x) keeps the editor's color of a call
		}
		if v, isVar := obj.(*types2.Var); isVar && v.Kind() == types2.RecvVar && v.Name() == "self" {
			return true // self keeps the editor's builtin color
		}
		if ps.info.Defs[name] != nil {
			mods |= modDeclaration
		}
		seen[[2]int{line, col}] = true
		r := ps.toProtocol(path, position{line, col}, len(name.Value))
		toks = append(toks, tok{r.Start.Line, r.Start.Character, r.End.Character - r.Start.Character, typ, mods})
		return true
	})
	sort.Slice(toks, func(i, j int) bool {
		if toks[i].line != toks[j].line {
			return toks[i].line < toks[j].line
		}
		return toks[i].col < toks[j].col
	})
	pl, pc := 0, 0
	for _, t := range toks {
		dl := t.line - pl
		dc := t.col
		if dl == 0 {
			dc = t.col - pc
		}
		data = append(data, dl, dc, t.len, t.typ, t.mods)
		pl, pc = t.line, t.col
	}
	return map[string]any{"data": data}
}

// classify returns the token type and modifiers of a name denoting obj.
func classify(obj types2.Object, variants map[*types2.Var]bool) (typ, mods int, ok bool) {
	lib := obj.Pkg() == nil || obj.Pkg().Path() == preludePath
	if lib {
		mods |= modDefaultLibrary
	}
	switch o := obj.(type) {
	case *types2.PkgName:
		return tokenType("namespace"), mods, true
	case *types2.TypeName:
		if _, isTP := o.Type().(*types2.TypeParam); isTP {
			return tokenType("typeParameter"), mods, true
		}
		if _, isEnum := types2.IsGlossEnum(o.Type()); isEnum {
			return tokenType("enum"), mods, true
		}
		switch o.Type().Underlying().(type) {
		case *types2.Interface:
			return tokenType("interface"), mods, true
		case *types2.Struct:
			if types2.AsUnionType(o.Type()) == nil && types2.AsTupleType(o.Type()) == nil {
				return tokenType("struct"), mods, true
			}
		}
		return tokenType("type"), mods, true
	case *types2.Func:
		if lib && obj.Pkg() != nil && (o.Name() == "Some" || o.Name() == "Ok" || o.Name() == "Err") {
			return tokenType("enumMember"), mods, true
		}
		if o.Signature().Recv() != nil {
			return tokenType("method"), mods, true
		}
		return tokenType("function"), mods, true
	case *types2.Builtin:
		return tokenType("function"), mods, true
	case *types2.Const:
		return tokenType("variable"), mods | modReadonly, true
	case *types2.Var:
		switch {
		case variants[o] || variants[o.Origin()]:
			return tokenType("enumMember"), mods, true
		case o.IsField():
			return tokenType("property"), mods, true
		case o.Kind() == types2.ParamVar || o.Kind() == types2.RecvVar || o.Kind() == types2.ResultVar:
			return tokenType("parameter"), mods, true
		}
		return tokenType("variable"), mods, true
	case *types2.Nil:
		return tokenType("variable"), mods | modReadonly, true
	}
	return 0, 0, false
}

// variantFields returns the objects of the variants of the enums of the
// package and the prelude, which uses of a variant name refer to.
func (ps *pkgState) variantFields() map[*types2.Var]bool {
	m := make(map[*types2.Var]bool)
	add := func(t types2.Type) {
		s := types2.AsEnumType(t)
		if s == nil || s.NumFields() == 0 {
			return
		}
		arr, ok := s.Field(0).Type().(*types2.Array)
		if !ok {
			return
		}
		if vs, ok := arr.Elem().(*types2.Struct); ok {
			for i := range vs.NumFields() {
				m[vs.Field(i)] = true
			}
		}
	}
	for _, tv := range ps.info.Types {
		if tv.Type != nil {
			add(tv.Type)
		}
	}
	if ps.pkg != nil {
		for _, name := range ps.pkg.Scope().Names() {
			if tn, ok := ps.pkg.Scope().Lookup(name).(*types2.TypeName); ok {
				add(tn.Type())
			}
		}
	}
	return m
}
