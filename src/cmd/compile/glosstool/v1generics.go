// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"strings"
	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

// v1Generics writes the type parameters and arguments of f in angle
// brackets: fn f[T any] is fn f<T any>, List[int] is List<int>, and
// map[K, V] (or Go's map[K]V) is map<K, V>. In an expression, x[i] is an
// instantiation if the type checker says so.
func v1Generics(p *idiomPkg, f *idiomFile) {
	x := f.x
	angle := func(open int) {
		if open < 0 || open >= len(x.src) || x.src[open] != '[' {
			return
		}
		close, ok := x.match[open]
		if !ok {
			return
		}
		x.replace(open, open+1, "<")
		x.replace(close, close+1, ">")
	}
	// before returns the offset of the [ before the type parameter at
	// pos.
	before := func(pos syntax.Pos) int {
		o := x.off(pos) - 1
		for o >= 0 && (x.src[o] == ' ' || x.src[o] == '\t' || x.src[o] == '\n') {
			o--
		}
		return o
	}
	// The > of the map types, by offset: map<K, []map<K2, V>> ends two
	// maps at one offset, which take one edit (equal edits are one).
	closers := map[int]int{}
	seenMaps := map[*syntax.MapType]bool{} // (a type shared by several fields is visited once per field)
	syntax.Inspect(f.ast, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.FuncDecl:
			if len(n.TParamList) > 0 {
				angle(before(n.TParamList[0].Pos()))
			}
		case *syntax.TypeDecl:
			if len(n.TParamList) > 0 {
				angle(before(n.TParamList[0].Pos()))
			}
		case *syntax.MapType:
			if seenMaps[n] {
				break
			}
			seenMaps[n] = true
			open := x.nextTok(x.off(n.Pos()) + len("map"))
			if open >= len(x.src) || x.src[open] != '[' {
				break
			}
			close, ok := x.match[open]
			if !ok {
				break
			}
			x.replace(open, open+1, "<")
			if x.nextTok(close+1) == typeStart(x, n.Value) {
				// Go's map[K]V
				x.replace(close, close+1, ", ")
				end := x.end(n.Value)
				if ft, ok := n.Value.(*syntax.FuncType); ok {
					// (A func type ends after its parameters' ) at least.)
					paren := x.nextTok(typeStart(x, ft) + 2)
					if paren < len(x.src) && x.src[paren] == '(' {
						if c, ok := x.match[paren]; ok && c+1 > end {
							end = c + 1
						}
					}
				}
				if st, ok := n.Value.(*syntax.StructType); ok {
					// (The end of struct{ ... } is its closing brace,
					// which a type's method block may follow.)
					if o := x.nextTok(x.off(st.Pos()) + len("struct")); o < len(x.src) && x.src[o] == '{' {
						if c, ok := x.match[o]; ok {
							end = c + 1
						}
					}
				}
				closers[end]++
			} else {
				x.replace(close, close+1, ">")
			}
		case *syntax.IndexExpr:
			if !n.Angle && v1Instance(p, n) {
				angle(x.off(n.Pos()))
			}
		}
		return true
	})
	for end, n := range closers {
		x.replace(end, end, strings.Repeat(">", n))
	}
}

// v1Instance reports whether e, written x[...], instantiates a generic
// type or function.
func v1Instance(p *idiomPkg, e *syntax.IndexExpr) bool {
	if tv, ok := p.info.Types[e]; ok && tv.IsType() {
		return true
	}
	if tv, ok := p.info.Types[e.X]; ok {
		if tv.IsType() {
			return true
		}
		if sig, ok := tv.Type.(*types2.Signature); ok && sig.TypeParams().Len() > 0 {
			return true
		}
	}
	var name *syntax.Name
	switch x := e.X.(type) {
	case *syntax.Name:
		name = x
	case *syntax.SelectorExpr:
		name = x.Sel
	}
	if name != nil {
		if _, ok := p.info.Instances[name]; ok {
			return true
		}
		switch obj := p.info.Uses[name].(type) {
		case *types2.TypeName:
			return true
		case *types2.Func:
			if sig, ok := obj.Type().(*types2.Signature); ok && sig.TypeParams().Len() > 0 {
				return true
			}
		}
	}
	return false
}

// v1Types rewrites Go's names of the sized numeric types to Gloss's, as
// in Odin: int32 is i32, uint8 u8, float64 f64. Only names that denote
// the predeclared types are rewritten.
func v1Types(p *idiomPkg, f *idiomFile) {
	short := map[string]string{
		"int8": "i8", "int16": "i16", "int32": "i32", "int64": "i64",
		"uint8": "u8", "uint16": "u16", "uint32": "u32", "uint64": "u64",
		"float32": "f32", "float64": "f64",
	}
	if p.info == nil || f.ast == nil {
		return
	}
	syntax.Inspect(f.ast, func(n syntax.Node) bool {
		name, ok := n.(*syntax.Name)
		if !ok {
			return true
		}
		s, ok := short[name.Value]
		if !ok {
			return true
		}
		switch obj := p.info.Uses[name].(type) {
		case *types2.TypeName:
			if obj.Pkg() != nil {
				return true
			}
		case nil:
			// Unresolved, in code that didn't type-check: the
			// predeclared type, unless the name is declared here.
			if p.info.Defs[name] != nil {
				return true
			}
		default:
			return true
		}
		start := f.x.off(name.Pos())
		f.x.replace(start, start+len(name.Value), s)
		return true
	})
}

// typeStart returns the offset of the first token of the type t: a
// function type's position is its (, after its fn (or func).
func typeStart(x *fixer, t syntax.Expr) int {
	o := x.off(syntax.StartPos(t))
	if _, isFunc := t.(*syntax.FuncType); isFunc {
		k := o
		for k > 0 && (x.src[k-1] == ' ' || x.src[k-1] == '\t') {
			k--
		}
		for _, kw := range []string{"fn", "func"} {
			if k >= len(kw) && string(x.src[k-len(kw):k]) == kw {
				return k - len(kw)
			}
		}
	}
	return o
}
