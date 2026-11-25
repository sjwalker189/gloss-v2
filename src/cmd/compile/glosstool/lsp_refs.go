// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

// This file implements references, document highlights, rename and
// signature help, and the conversion of positions between the protocol's
// UTF-16 columns and the byte columns of the checker.

// A refLoc is an occurrence of an object's name in the package's source.
type refLoc struct {
	path string
	pos  position // 0-based, byte column
	len  int      // bytes of the name in the source
	def  bool     // the declaration
}

// refs returns the occurrences of the object named at p in path, in the
// package's files, and the object.
func (ps *pkgState) refs(path string, p position) ([]refLoc, types2.Object) {
	n := ps.nameAt(path, p)
	if n == nil || ps.info == nil {
		return nil, nil
	}
	obj := origin(ps.objectOf(n))
	if obj == nil {
		return nil, nil
	}
	var out []refLoc
	seen := make(map[refLoc]bool)
	add := func(name *syntax.Name, def bool) {
		file := name.Pos().Base().Filename()
		if _, ok := ps.files[file]; !ok {
			return
		}
		line, col := int(name.Pos().Line())-1, int(name.Pos().Col())-1
		if !ps.isSourceText(file, line, col, name.Value) {
			return // a name the checker added
		}
		r := refLoc{file, position{line, col}, len(name.Value), def}
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	for name, o := range ps.info.Defs {
		if o != nil && origin(o) == obj {
			add(name, true)
		}
	}
	for name, o := range ps.info.Uses {
		if origin(o) == obj {
			add(name, false)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.path != b.path {
			return a.path < b.path
		}
		if a.pos.Line != b.pos.Line {
			return a.pos.Line < b.pos.Line
		}
		return a.pos.Character < b.pos.Character
	})
	return out, obj
}

// origin returns the generic object an instantiated function, method or
// field comes from, so that all of their uses are found.
func origin(obj types2.Object) types2.Object {
	switch o := obj.(type) {
	case *types2.Func:
		return o.Origin()
	case *types2.Var:
		return o.Origin()
	}
	return obj
}

// importerRefs returns the uses of obj, declared in the package ps, in
// the packages of the module that import it. Their objects come from
// export data, so they are matched by the position of the declaration.
func (s *server) importerRefs(ps *pkgState, obj types2.Object) []refLoc {
	if obj == nil || obj.Pkg() == nil || obj.Pkg() != ps.pkg || !obj.Pos().IsKnown() {
		return nil
	}
	if v, ok := obj.(*types2.Var); ok && !v.IsField() && obj.Parent() != ps.pkg.Scope() {
		return nil // a local variable or parameter
	}
	if _, ok := obj.(*types2.Func); !ok && obj.Parent() != nil && obj.Parent() != ps.pkg.Scope() {
		if _, isVar := obj.(*types2.Var); !isVar {
			return nil // a local type or constant
		}
	}
	decl := obj.Pos()
	same := func(o types2.Object) bool {
		if o == nil || !o.Pos().IsKnown() {
			return false
		}
		p := o.Pos()
		return p.Line() == decl.Line() && p.Col() == decl.Col() && filepath.Base(p.Base().Filename()) == filepath.Base(decl.Base().Filename()) && o.Name() == obj.Name()
	}
	pkgPath := obj.Pkg().Path()
	quoted := []byte(strconv.Quote(pkgPath))
	var out []refLoc
	root := moduleRoot(ps.dir)
	s.mu.Lock()
	if r := uriToPath(s.root); s.root != "" && (ps.dir == r || strings.HasPrefix(ps.dir, r+string(filepath.Separator))) {
		root = r
	}
	s.mu.Unlock()
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if name := d.Name(); strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" {
				return filepath.SkipDir
			}
			if path == ps.dir {
				return nil
			}
			files, _ := filepath.Glob(filepath.Join(path, "*.gl"))
			quoted := quoted
			if dir, ok := strings.CutPrefix(pkgPath, "_"); ok {
				// A package in a local directory, imported relatively:
				// import "./syntax", or "../syntax".
				from := path
				if real, err := filepath.EvalSymlinks(from); err == nil {
					from = real // as the gloss command names dir
				}
				rel, err := filepath.Rel(from, filepath.FromSlash(dir))
				if err != nil {
					return nil
				}
				rel = filepath.ToSlash(rel)
				if !strings.HasPrefix(rel, "..") {
					rel = "./" + rel
				}
				quoted = []byte(strconv.Quote(rel))
			}
			imports := false
			for _, f := range files {
				if b, err := os.ReadFile(f); err == nil && bytes.Contains(b, quoted) {
					imports = true
					break
				}
			}
			if !imports {
				return nil
			}
			other := s.checkPackage(path)
			if other.info == nil {
				return nil
			}
			for name, o := range other.info.Uses {
				if !same(origin(o)) {
					continue
				}
				file := name.Pos().Base().Filename()
				line, col := int(name.Pos().Line())-1, int(name.Pos().Col())-1
				if _, ok := other.files[file]; ok && other.isSourceText(file, line, col, name.Value) {
					out = append(out, refLoc{file, position{line, col}, len(name.Value), false})
				}
			}
			for f, ls := range other.lines {
				if ps.lines[f] == nil {
					ps.lines[f] = ls // for converting their positions
				}
			}
		}
		return nil
	})
	return out
}

func (s *server) references(path string, p position, includeDecl bool) any {
	ps := s.state(path)
	refs, obj := ps.refs(path, p)
	refs = append(refs, s.importerRefs(ps, obj)...)
	locs := []location{}
	for _, r := range refs {
		if r.def && !includeDecl {
			continue
		}
		locs = append(locs, location{URI: pathToURI(r.path), Range: ps.toProtocol(r.path, r.pos, r.len)})
	}
	return locs
}

func (s *server) highlights(path string, p position) any {
	ps := s.state(path)
	refs, _ := ps.refs(path, p)
	out := []map[string]any{}
	for _, r := range refs {
		if r.path != path {
			continue
		}
		kind := 2 // Read
		if r.def {
			kind = 3 // Write
		}
		out = append(out, map[string]any{"range": ps.toProtocol(r.path, r.pos, r.len), "kind": kind})
	}
	return out
}

// rename returns the edits renaming the object named at p to newName in
// the package, or an error: objects of other packages, and names that
// aren't identifiers, can't be renamed. Uses in packages importing this
// one are not renamed.
func (s *server) rename(path string, p position, newName string) (any, error) {
	ps := s.state(path)
	refs, obj := ps.refs(path, p)
	if obj == nil {
		return nil, fmt.Errorf("no name to rename here")
	}
	if obj.Pkg() == nil || obj.Pkg() != ps.pkg {
		return nil, fmt.Errorf("%s is declared in another package: rename it there", obj.Name())
	}
	refs = append(refs, s.importerRefs(ps, obj)...)
	if !isIdent(newName) {
		return nil, fmt.Errorf("%q is not a name", newName)
	}
	if sc := obj.Parent(); sc != nil && sc.Lookup(newName) != nil {
		return nil, fmt.Errorf("%s is already declared in that scope", newName)
	}
	changes := make(map[string][]map[string]any)
	for _, r := range refs {
		uri := pathToURI(r.path)
		changes[uri] = append(changes[uri], map[string]any{"range": ps.toProtocol(r.path, r.pos, r.len), "newText": newName})
	}
	return map[string]any{"changes": changes}, nil
}

func isIdent(s string) bool {
	if s == "" || s == "_" {
		return false
	}
	for i, r := range s {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r > 127 || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	switch s {
	case "break", "case", "chan", "const", "continue", "default", "defer", "else", "enum", "fallthrough", "for", "fn", "func", "go", "goto", "if", "import", "interface", "map", "match", "package", "range", "return", "select", "struct", "switch", "type", "var":
		return false
	}
	return true
}

// signatureHelp shows the signature of the function being called at p,
// with the parameter being written highlighted.
func (s *server) signatureHelp(path string, p position) any {
	ps := s.state(path)
	lines := ps.lines[path]
	if p.Line >= len(lines) {
		return nil
	}
	// Find the unclosed ( before p, on this line or the few before, and
	// count the commas between it and p.
	depth, commas := 0, 0
	open := position{-1, -1}
scan:
	for l := p.Line; l >= 0 && l > p.Line-12; l-- {
		text := lines[l]
		end := len(text)
		if l == p.Line {
			end = min(p.Character, len(text))
		}
		for i := end - 1; i >= 0; i-- {
			switch text[i] {
			case ')', ']', '}':
				depth++
			case '[', '{':
				if depth == 0 {
					return nil // inside a literal or block, not a call
				}
				depth--
			case '(':
				if depth == 0 {
					open = position{l, i}
					break scan
				}
				depth--
			case ',':
				if depth == 0 {
					commas++
				}
			}
		}
	}
	if open.Line < 0 || open.Character == 0 {
		return nil
	}
	fn := position{open.Line, open.Character - 1}
	label, params, doc := ps.signatureAt(path, fn)
	if label == "" {
		return nil
	}
	active := commas
	if len(params) > 0 && active >= len(params) && strings.HasPrefix(params[len(params)-1], "...") {
		active = len(params) - 1
	}
	var ps2 []map[string]any
	for _, p := range params {
		ps2 = append(ps2, map[string]any{"label": p})
	}
	sig := map[string]any{"label": label, "parameters": ps2, "activeParameter": active}
	if doc != "" {
		sig["documentation"] = map[string]any{"kind": "markdown", "value": doc}
	}
	return map[string]any{"signatures": []any{sig}, "activeSignature": 0, "activeParameter": active}
}

// signatureAt returns the signature of the function named at p, written
// in Gloss, its parameters, and its documentation.
func (ps *pkgState) signatureAt(path string, p position) (label string, params []string, doc string) {
	word := wordAt(ps.lines[path], p)
	n := ps.nameAt(path, p)
	var obj types2.Object
	if n != nil {
		obj = ps.objectOf(n)
	}
	if obj == nil || obj.Pkg() == nil {
		if d, ok := builtinDocs[word]; ok && strings.HasPrefix(d.sig, "fn ") {
			label = strings.TrimPrefix(d.sig, "fn ")
			if i, j := strings.Index(label, "("), strings.LastIndex(label, ")"); i >= 0 && j > i {
				params = splitParams(label[i+1 : j])
			}
			return label, params, d.doc
		}
		if obj == nil {
			return "", nil, ""
		}
	}
	var sig *types2.Signature
	switch o := obj.(type) {
	case *types2.Func:
		sig = o.Signature()
	case *types2.Var:
		sig, _ = o.Type().Underlying().(*types2.Signature)
	}
	if sig == nil {
		return "", nil, ""
	}
	qual := glossQualifier(ps.pkg)
	for i := range sig.Params().Len() {
		v := sig.Params().At(i)
		t := types2.TypeString(v.Type(), qual)
		if sig.Variadic() && i == sig.Params().Len()-1 {
			t = "..." + strings.TrimPrefix(t, "[]")
		}
		if v.Name() != "" && v.Name() != "_" {
			t = v.Name() + " " + t
		}
		params = append(params, t)
	}
	label = word + "(" + strings.Join(params, ", ") + ")"
	switch r := sig.Results(); r.Len() {
	case 0:
	case 1:
		label += " " + types2.TypeString(r.At(0).Type(), qual)
	default:
		var rs []string
		for i := range r.Len() {
			rs = append(rs, types2.TypeString(r.At(i).Type(), qual))
		}
		label += " (" + strings.Join(rs, ", ") + ")"
	}
	return label, params, docComment(obj)
}

// splitParams splits a parameter list at its top-level commas.
func splitParams(s string) []string {
	var out []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(', '[', '<', '{':
			depth++
		case ')', ']', '>', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	if t := strings.TrimSpace(s[start:]); t != "" {
		out = append(out, t)
	}
	return out
}

// Positions: the protocol counts columns in UTF-16 code units, and the
// checker in bytes.

// fromProtocol converts the protocol position p in path to a byte column.
func (s *server) fromProtocol(path string, p position) position {
	text, ok := s.text(path)
	if !ok {
		return p
	}
	lines := strings.Split(text, "\n")
	if p.Line < 0 || p.Line >= len(lines) {
		return p
	}
	p.Character = utf16ToByte(lines[p.Line], p.Character)
	return p
}

// toProtocol returns the protocol range of the n bytes at p in path.
func (ps *pkgState) toProtocol(path string, p position, n int) lspRange {
	line := ""
	if lines, ok := ps.lines[path]; ok && p.Line < len(lines) {
		line = lines[p.Line]
	} else if b, err := os.ReadFile(path); err == nil {
		if ls := strings.Split(string(b), "\n"); p.Line < len(ls) {
			line = ls[p.Line]
		}
	}
	start := position{p.Line, byteToUTF16(line, p.Character)}
	end := position{p.Line, byteToUTF16(line, p.Character+n)}
	return lspRange{start, end}
}

// utf16ToByte returns the byte column of the UTF-16 column c of line.
func utf16ToByte(line string, c int) int {
	u := 0
	for i, r := range line {
		if u >= c {
			return i
		}
		u += utf16.RuneLen(r)
		if r == utf8.RuneError {
			u = u - utf16.RuneLen(r) + 1
		}
	}
	return len(line) + max(0, c-u)
}

// byteToUTF16 returns the UTF-16 column of the byte column b of line.
func byteToUTF16(line string, b int) int {
	if b > len(line) {
		return utf16Len(line) + b - len(line)
	}
	return utf16Len(line[:b])
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if k := utf16.RuneLen(r); k > 0 {
			n += k
		} else {
			n++
		}
	}
	return n
}

// tokenLen returns the length in bytes of the name or number at line, col
// of path, which a diagnostic there underlines, or 1.
func (ps *pkgState) tokenLen(path string, line, col int) int {
	lines := ps.lines[path]
	if line >= len(lines) || col >= len(lines[line]) {
		return 1
	}
	l := lines[line]
	end := col
	for end < len(l) {
		r, size := utf8.DecodeRuneInString(l[end:])
		if !isIdentRune(r) {
			break
		}
		end += size
	}
	return max(end-col, 1)
}

// workspaceSymbols returns the declarations in the workspace's Gloss
// files whose names contain query, ignoring case: the workspace root
// from initialize, or else the modules of the open documents.
func (s *server) workspaceSymbols(query string) any {
	s.mu.Lock()
	roots := []string{}
	if s.root != "" {
		roots = append(roots, uriToPath(s.root))
	} else {
		for path := range s.docs {
			roots = append(roots, moduleRoot(filepath.Dir(path)))
		}
	}
	s.mu.Unlock()
	sort.Strings(roots)
	q := strings.ToLower(query)
	out := []map[string]any{}
	seen := make(map[string]bool)
	for _, root := range roots {
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || len(out) >= 500 {
				return filepath.SkipDir
			}
			if d.IsDir() {
				if name := d.Name(); path != root && (strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" || name == "node_modules") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".gl") || seen[path] {
				return nil
			}
			seen[path] = true
			syms, _ := s.symbols(path).([]map[string]any)
			for _, sym := range syms {
				name, _ := sym["name"].(string)
				if q != "" && !strings.Contains(strings.ToLower(name), q) {
					continue
				}
				out = append(out, map[string]any{
					"name":          name,
					"kind":          sym["kind"],
					"location":      location{URI: pathToURI(path), Range: sym["selectionRange"].(lspRange)},
					"containerName": filepath.Base(filepath.Dir(path)),
				})
			}
			return nil
		})
	}
	return out
}

// moduleRoot returns the directory of the program dir is in: the
// directory above it with a .git, gloss.mod or go.mod, or else dir.
func moduleRoot(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		for _, f := range []string{".git", "gloss.mod", "go.mod"} {
			if _, err := os.Stat(filepath.Join(d, f)); err == nil {
				return d
			}
		}
		if filepath.Dir(d) == d {
			return dir
		}
	}
}

// inlayHints returns the types of the variables declared with := or in a
// range clause in path, between lines from and to, shown after their
// names.
func (s *server) inlayHints(path string, from, to int) any {
	ps := s.state(path)
	f := ps.asts[path]
	out := []map[string]any{}
	if f == nil || ps.info == nil {
		return out
	}
	qual := glossQualifier(ps.pkg)
	hint := func(lhs syntax.Expr) {
		var names []syntax.Expr
		if l, ok := lhs.(*syntax.ListExpr); ok {
			names = l.ElemList
		} else {
			names = []syntax.Expr{lhs}
		}
		for _, e := range names {
			n, ok := e.(*syntax.Name)
			if !ok || n.Value == "_" {
				continue
			}
			v, ok := ps.info.Defs[n].(*types2.Var)
			if !ok || v.Type() == nil || !v.Pos().IsKnown() {
				continue
			}
			line, col := int(n.Pos().Line())-1, int(n.Pos().Col())-1
			if line < from || line > to || !ps.isSourceText(path, line, col, n.Value) {
				continue
			}
			typ := types2.TypeString(v.Type(), qual)
			if typ == "invalid type" {
				continue
			}
			r := ps.toProtocol(path, position{line, col}, len(n.Value))
			out = append(out, map[string]any{"position": r.End, "label": " " + typ, "kind": 1})
		}
	}
	syntax.Inspect(f, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.AssignStmt:
			if n.Op == syntax.Def {
				hint(n.Lhs)
			}
		case *syntax.RangeClause:
			if n.Def && n.Lhs != nil {
				hint(n.Lhs)
			}
		}
		return true
	})
	return out
}
