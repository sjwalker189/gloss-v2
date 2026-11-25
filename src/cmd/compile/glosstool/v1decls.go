// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

// A v1Type is a type declaration being rewritten by v1Decls.
type v1Type struct {
	file    *idiomFile
	decl    *syntax.TypeDecl
	methods []string // the methods moving into its braces, as text
	local   bool     // declared in a function
}

// v1Decls rewrites the type declarations of p to keyword declarations
// and moves the methods into their types' braces.
func v1Decls(p *idiomPkg) {
	types := map[string]*v1Type{}
	var order []*v1Type
	for _, f := range p.files {
		for _, d := range f.ast.DeclList {
			if td, ok := d.(*syntax.TypeDecl); ok && !td.Keyword {
				t := &v1Type{file: f, decl: td}
				types[td.Name.Value] = t
				order = append(order, t)
			}
		}
		syntax.Inspect(f.ast, func(n syntax.Node) bool {
			if ds, ok := n.(*syntax.DeclStmt); ok {
				for _, d := range ds.DeclList {
					if td, ok := d.(*syntax.TypeDecl); ok && !td.Keyword {
						order = append(order, &v1Type{file: f, decl: td, local: true})
					}
				}
			}
			return true
		})
	}
	// The methods, in file order.
	extends := map[v1ExtendKey]*v1Extend{}
	var keys []v1ExtendKey // in order
	for _, f := range p.files {
		for _, d := range f.ast.DeclList {
			fd, ok := d.(*syntax.FuncDecl)
			if !ok || fd.Recv == nil || fd.Method {
				continue
			}
			base, tparams, ptr := v1RecvBase(fd.Recv.Type)
			t := types[base]
			if t == nil {
				fmt.Fprintf(os.Stderr, "%s:%d: method %s: no declaration of %s in the package\n", f.name, fd.Pos().Line(), fd.Name.Value, base)
				continue
			}
			if t.file != f && (portBase || v1Constrained(f) && !v1Constrained(t.file)) {
				// The base layer keeps a method in its own file (which
				// may be for one system or architecture only), in an
				// extend block there.
				text, ok := v1MethodText(p, f, fd, t, tparams, ptr)
				if !ok {
					continue
				}
				key := v1ExtendKey{f, base}
				if extends[key] == nil {
					// The block replaces the first method.
					start, end := v1MethodRange(f, fd)
					extends[key] = &v1Extend{decl: t.decl, start: start, end: end}
					keys = append(keys, key)
				} else {
					v1RemoveMethod(f, fd)
				}
				extends[key].methods = append(extends[key].methods, text)
				continue
			}
			if t.file.test != f.test {
				fmt.Fprintf(os.Stderr, "%s:%d: method %s of %s is in a test file but %s isn't: move it by hand\n", f.name, fd.Pos().Line(), fd.Name.Value, base, base)
				continue
			}
			if t.decl.Alias {
				// A method of an alias of a type of the package
				// (type token = Token) is the type's.
				if n, ok := t.decl.Type.(*syntax.Name); ok && types[n.Value] != nil && !types[n.Value].decl.Alias {
					t = types[n.Value]
				}
			}
			if t.decl.Alias {
				fmt.Fprintf(os.Stderr, "%s:%d: method %s of alias %s: move it by hand\n", f.name, fd.Pos().Line(), fd.Name.Value, base)
				continue
			}
			text, ok := v1MethodText(p, f, fd, t, tparams, ptr)
			if !ok {
				continue
			}
			t.methods = append(t.methods, text)
			v1RemoveMethod(f, fd)
		}
	}
	for _, t := range order {
		v1RewriteType(p, t)
	}
	for _, key := range keys {
		e := extends[key]
		head := key.base
		var params []string
		for _, tp := range e.decl.TParamList {
			if tp.Name != nil {
				params = append(params, tp.Name.Value)
			}
		}
		if len(params) > 0 {
			head += "<" + strings.Join(params, ", ") + ">"
		}
		key.file.x.replace(e.start, e.end, "extend "+head+" {\n"+v1Indent(e.methods, "\t")+"}\n\n")
	}
}

// A v1ExtendKey names the extend block of a file for a type.
type v1ExtendKey struct {
	file *idiomFile
	base string
}

// A v1Extend is an extend block being written: the methods of a type
// declared in another file of the package.
type v1Extend struct {
	decl       *syntax.TypeDecl
	start, end int      // where it goes: its first method's place
	methods    []string // as text
}

// v1RemoveMethod removes the method fd and its doc comment from f.
func v1RemoveMethod(f *idiomFile, fd *syntax.FuncDecl) {
	start, end := v1MethodRange(f, fd)
	f.x.replace(start, end, "")
}

// v1MethodRange returns the extent of the method fd in f, with its doc
// comment and the line end, and a blank line after it if one is before it.
func v1MethodRange(f *idiomFile, fd *syntax.FuncDecl) (int, int) {
	x := f.x
	start := v1DocStart(x, x.lineStartOf(x.off(fd.Pos())))
	end := v1FuncEnd(x, fd)
	for end < len(x.src) && x.src[end] != '\n' {
		end++
	}
	if end < len(x.src) {
		end++
	}
	// and a blank line after it, if one is before it too
	if end < len(x.src) && x.src[end] == '\n' && (start == 0 || start >= 2 && x.src[start-1] == '\n' && x.src[start-2] == '\n') {
		end++
	}
	return start, end
}

// v1RecvBase returns the name of the base type of the receiver type e,
// its type parameter names, and whether it is a pointer.
func v1RecvBase(e syntax.Expr) (base string, tparams []*syntax.Name, ptr bool) {
	e = syntax.Unparen(e)
	if op, ok := e.(*syntax.Operation); ok && op.Op == syntax.Mul && op.Y == nil {
		ptr = true
		e = syntax.Unparen(op.X)
	}
	if ix, ok := e.(*syntax.IndexExpr); ok {
		for _, a := range syntax.UnpackListExpr(ix.Index) {
			if n, ok := a.(*syntax.Name); ok {
				tparams = append(tparams, n)
			}
		}
		e = ix.X
	}
	if n, ok := e.(*syntax.Name); ok {
		base = n.Value
	}
	return
}

// lineStartOf returns the offset of the start of the line holding o.
func (x *fixer) lineStartOf(o int) int {
	for o > 0 && x.src[o-1] != '\n' {
		o--
	}
	return o
}

// v1DocStart returns the start of the comment lines just above the line
// starting at o (or o).
func v1DocStart(x *fixer, o int) int {
	o = v1CommentsAbove(x, o)
	// Directives apply across blank lines (//go:nocheckptr, a blank line,
	// then the doc comment): a block of comments with one goes too.
	for o > 0 {
		blank := x.lineStartOf(o - 1)
		if strings.TrimSpace(string(x.src[blank:o-1])) != "" || blank == 0 {
			break
		}
		start := v1CommentsAbove(x, blank)
		if start == blank || !strings.Contains(string(x.src[start:blank]), "//go:") {
			break
		}
		o = start
	}
	return o
}

// v1CommentsAbove returns the start of the comment lines just above the
// line starting at o (or o).
func v1CommentsAbove(x *fixer, o int) int {
	for o > 0 {
		prev := x.lineStartOf(o - 1)
		line := strings.TrimSpace(string(x.src[prev : o-1]))
		if !strings.HasPrefix(line, "//") {
			break
		}
		o = prev
	}
	return o
}

// v1MethodText returns the text of the method fd as it is written in its
// type's braces (unindented).
func v1MethodText(p *idiomPkg, f *idiomFile, fd *syntax.FuncDecl, t *v1Type, tparams []*syntax.Name, ptr bool) (string, bool) {
	x := f.x
	declStart := x.lineStartOf(x.off(fd.Pos()))
	docStart := v1DocStart(x, declStart)
	end := v1FuncEnd(x, fd)
	src := x.src[declStart:end]
	// Renames inside the method: the receiver to self, and the receiver's
	// type parameters to the type's.
	renames := map[types2.Object]string{}
	recvName := ""
	if fd.Recv.Name != nil && fd.Recv.Name.Value != "_" && fd.Recv.Name.Value != "self" {
		recvName = fd.Recv.Name.Value
		if obj := p.info.Defs[fd.Recv.Name]; obj != nil {
			renames[obj] = "self"
		}
	}
	var declParams []string
	for _, tp := range t.decl.TParamList {
		if tp.Name != nil {
			declParams = append(declParams, tp.Name.Value)
		}
	}
	for i, n := range tparams {
		if i < len(declParams) && n.Value != declParams[i] && n.Value != "_" {
			if obj := p.info.Defs[n]; obj != nil {
				renames[obj] = declParams[i]
			}
		}
	}
	type rename struct {
		start, end int
		text       string
	}
	var edits []rename
	// Locals of the method named like the receiver keep their names.
	shadows := map[types2.Object]bool{}
	// A value receiver that the method changes (r.f = v, &r) is copied
	// first, as Gloss's receivers are immutable: r := self.
	copyRecv := false
	var recvObj types2.Object
	if recvName != "" && fd.Body != nil {
		recvObj = p.info.Defs[fd.Recv.Name]
		var root func(e syntax.Expr) types2.Object
		root = func(e syntax.Expr) types2.Object {
			switch e := syntax.Unparen(e).(type) {
			case *syntax.Name:
				return p.info.Uses[e]
			case *syntax.SelectorExpr:
				if t := p.info.Types[e.X].Type; t != nil {
					if _, isPtr := t.Underlying().(*types2.Pointer); isPtr {
						return nil
					}
				}
				return root(e.X)
			case *syntax.IndexExpr:
				if t := p.info.Types[e.X].Type; t != nil {
					if _, isArray := t.Underlying().(*types2.Array); !isArray {
						return nil
					}
				}
				return root(e.X)
			}
			return nil
		}
		syntax.Inspect(fd.Body, func(n syntax.Node) bool {
			switch n := n.(type) {
			case *syntax.Name:
				if obj := p.info.Defs[n]; obj != nil && n.Value == recvName {
					shadows[obj] = true
				}
			case *syntax.AssignStmt:
				for _, l := range syntax.UnpackListExpr(n.Lhs) {
					if n.Op != syntax.Def && recvObj != nil && root(l) == recvObj {
						copyRecv = !ptr
					}
				}
			case *syntax.Operation:
				if n.Op == syntax.And && n.Y == nil && recvObj != nil && root(n.X) == recvObj {
					copyRecv = !ptr
				}
			}
			return true
		})
		if portBase {
			copyRecv = false // (the base layer's receivers are Go's, variables)
		}
		if copyRecv {
			delete(renames, recvObj)
			o := x.off(fd.Body.Pos()) + 1 // past {
			edits = append(edits, rename{o - declStart, o - declStart, "\n\t" + recvName + " := self"})
		}
	}
	ok := true
	if fd.Body != nil {
		syntax.Inspect(fd, func(n syntax.Node) bool {
			nm, isName := n.(*syntax.Name)
			if !isName {
				return true
			}
			if obj := p.info.Defs[nm]; obj != nil && nm.Value == "self" && fd.Recv.Name != nil && nm != fd.Recv.Name {
				// The method's own self (noder's pkgInit) is self_.
				renames[obj] = "self_"
				o := x.off(nm.Pos())
				if o >= declStart && o+len("self") <= end {
					edits = append(edits, rename{o - declStart, o + len("self") - declStart, "self_"})
				}
				return true
			}
			if obj := p.info.Defs[nm]; obj != nil && recvName != "" && nm.Value == recvName && nm != fd.Recv.Name {
				fmt.Fprintf(os.Stderr, "%s:%d: method %s declares another %s: check the renames by hand\n", f.name, nm.Pos().Line(), fd.Name.Value, recvName)
			}
			obj := p.info.Uses[nm]
			to, doRename := renames[obj]
			if !doRename && !copyRecv && recvName != "" && nm != fd.Recv.Name && p.info.Defs[nm] == nil && !shadows[obj] {
				// The receiver by name: narrowing (typeof, is) makes
				// new variables of it and its field paths.
				o := x.off(nm.Pos())
				if o+len(recvName) <= len(x.src) && string(x.src[o:o+len(recvName)]) == recvName && (o+len(recvName) == len(x.src) || !isIdentByte(x.src[o+len(recvName)])) && (o == 0 || x.src[o-1] != '.') {
					if v, isVar := obj.(*types2.Var); obj == nil || isVar && !v.IsField() {
						to, doRename = "self", true
					}
				}
			}
			if obj != nil || doRename {
				if doRename {
					o := x.off(nm.Pos())
					// (the checker may have changed nm.Value: use the source)
					e := o
					for e < len(x.src) && isIdentByte(x.src[e]) {
						e++
					}
					if o >= declStart && e <= end {
						edits = append(edits, rename{o - declStart, e - declStart, to})
					}
				}
			}
			return true
		})
	}
	if !ok {
		return "", false
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var b strings.Builder
	// The doc comment, as it is.
	b.Write(x.src[docStart:declStart])
	// [pub ][mut ]fn name...: drop "fn (r T) " and the "pub " stays.
	head := string(src)
	nameOff := x.off(fd.Name.Pos()) - declStart
	fnOff := strings.Index(head, "fn")
	if fnOff < 0 || fnOff > nameOff {
		fmt.Fprintf(os.Stderr, "%s:%d: method %s: can't find fn\n", f.name, fd.Pos().Line(), fd.Name.Value)
		return "", false
	}
	b.WriteString(head[:fnOff])
	if ptr {
		b.WriteString("mut ")
	}
	b.WriteString("fn ")
	pos := nameOff
	for _, e := range edits {
		if e.start < pos {
			continue // (in the receiver)
		}
		b.WriteString(head[pos:e.start])
		b.WriteString(e.text)
		pos = e.end
	}
	b.WriteString(head[pos:])
	return b.String(), true
}

func isIdentByte(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c >= 0x80
}

// v1RewriteType rewrites the declaration of t, with the methods moving
// into it.
func v1RewriteType(p *idiomPkg, t *v1Type) {
	x := t.file.x
	d := t.decl
	if d.Group != nil {
		fmt.Fprintf(os.Stderr, "%s:%d: type %s is in a group: rewrite by hand\n", t.file.name, d.Pos().Line(), d.Name.Value)
		return
	}
	nameOff := x.off(d.Name.Pos())
	// the type keyword before the name
	kwOff := nameOff - 1
	for kwOff > 0 && (x.src[kwOff] == ' ' || x.src[kwOff] == '\t') {
		kwOff--
	}
	kwOff -= len("type") - 1
	if kwOff < 0 || string(x.src[kwOff:kwOff+4]) != "type" {
		fmt.Fprintf(os.Stderr, "%s:%d: type %s: can't find the type keyword\n", t.file.name, d.Pos().Line(), d.Name.Value)
		return
	}
	var kw string
	switch d.Type.(type) {
	case *syntax.StructType:
		kw = "struct"
	case *syntax.EnumType:
		kw = "enum"
	case *syntax.InterfaceType:
		kw = "interface"
	}
	indent := ""
	if t.local {
		ls := x.lineStartOf(kwOff)
		indent = string(x.src[ls:kwOff])
	}
	methods := v1Indent(t.methods, indent+"\t")
	if kw == "" || d.Alias {
		// type T U { methods }
		if len(t.methods) == 0 {
			return
		}
		end := typeEnd(x, d.Type)
		x.replace(end, end, " {\n"+methods+indent+"}")
		return
	}
	typOff := x.off(d.Type.Pos())
	if string(x.src[typOff:typOff+len(kw)]) != kw {
		fmt.Fprintf(os.Stderr, "%s:%d: type %s: can't find %s\n", t.file.name, d.Pos().Line(), d.Name.Value, kw)
		return
	}
	lb := typOff + len(kw)
	for lb < len(x.src) && (x.src[lb] == ' ' || x.src[lb] == '\t') {
		lb++
	}
	if lb >= len(x.src) || x.src[lb] != '{' {
		fmt.Fprintf(os.Stderr, "%s:%d: type %s: can't find {\n", t.file.name, d.Pos().Line(), d.Name.Value)
		return
	}
	rb, ok := x.match[lb]
	if !ok {
		return
	}
	// type Name[P] kw { -> kw Name[P] {
	x.replace(kwOff, lb, kw+" "+strings.TrimSpace(string(x.src[nameOff:typOff]))+" ")
	if len(t.methods) == 0 {
		return
	}
	body := string(x.src[lb+1 : rb])
	if !strings.Contains(body, "\n") {
		// a one-line body: one member per line
		var members []string
		for _, m := range strings.Split(body, ";") {
			if m = strings.TrimSpace(m); m != "" {
				members = append(members, indent+"\t"+m+"\n")
			}
		}
		text := "{\n" + strings.Join(members, "")
		if len(members) > 0 {
			text += "\n"
		}
		x.replace(lb, rb+1, text+methods+indent+"}")
		return
	}
	// before the closing brace's line
	ls := x.lineStartOf(rb)
	if strings.TrimSpace(string(x.src[ls:rb])) != "" {
		x.replace(rb, rb, "\n"+methods+indent)
		return
	}
	sep := "\n"
	if strings.TrimSpace(body) == "" {
		sep = ""
	}
	x.replace(ls, ls, sep+methods)
}

// v1Indent joins the methods, separated by blank lines, with each line
// indented by indent (except the lines of multi-line raw strings).
func v1Indent(methods []string, indent string) string {
	var b strings.Builder
	for i, m := range methods {
		if i > 0 {
			b.WriteString("\n")
		}
		inRaw := false
		for _, line := range strings.SplitAfter(strings.TrimRight(m, "\n")+"\n", "\n") {
			if line == "" {
				continue
			}
			if !inRaw && strings.TrimSpace(line) != "" {
				b.WriteString(indent)
			}
			b.WriteString(line)
			if strings.Count(v1StripStrings(line), "`")%2 == 1 {
				inRaw = !inRaw
			}
		}
	}
	return b.String()
}

// v1StripStrings removes the "..." and '...' literals and the // comment
// of line, leaving its backquotes.
func v1StripStrings(line string) string {
	var b strings.Builder
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '/' && i+1 < len(line) && line[i+1] == '/':
			return b.String()
		case c == '"' || c == '\'':
			for i++; i < len(line) && line[i] != c; i++ {
				if line[i] == '\\' {
					i++
				}
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// v1FuncEnd returns the offset just past the function declaration fd.
func v1FuncEnd(x *fixer, fd *syntax.FuncDecl) int {
	if fd.Body != nil {
		return x.off(fd.Body.Rbrace) + 1
	}
	return x.end(fd)
}

// typeEnd returns the offset just past the type expression t, including
// the closing brackets that syntax.EndPos misses (the } of struct{} in
// map<K, struct{}>): past every bracket opened within t.
func typeEnd(x *fixer, t syntax.Expr) int {
	start, end := x.off(syntax.StartPos(t)), x.end(t)
	// Brackets left on the line ({}> of struct{}>): a type declaration
	// has nothing else after its type.
	for o := end; o < len(x.src); o++ {
		c := x.src[o]
		if c == ' ' || c == '\t' {
			continue
		}
		if strings.IndexByte("{}<>[]()", c) < 0 {
			break
		}
		end = o + 1
	}
	for changed := true; changed; {
		changed = false
		for o := start; o < end; o++ {
			if c, ok := x.match[o]; ok && c >= end {
				end = c + 1
				changed = true
			}
		}
	}
	return end
}

// v1Constrained reports whether the file is for some systems or
// architectures only: it has a //go:build line or a _GOOS or _GOARCH
// suffix.
func v1Constrained(f *idiomFile) bool {
	src := string(f.src)
	if strings.HasPrefix(src, "//go:build ") || strings.Contains(src, "\n//go:build ") {
		return true
	}
	name := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(f.name), ".gl"), "_test")
	for _, part := range strings.Split(name, "_")[1:] {
		if v1Systems[part] {
			return true
		}
	}
	return false
}

// v1Systems are the GOOS and GOARCH values (file name suffixes).
var v1Systems = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true,
	"hurd": true, "illumos": true, "ios": true, "js": true, "linux": true, "nacl": true,
	"netbsd": true, "openbsd": true, "plan9": true, "solaris": true, "wasip1": true,
	"windows": true, "zos": true,
	"386": true, "amd64": true, "arm": true, "arm64": true, "loong64": true, "mips": true,
	"mipsle": true, "mips64": true, "mips64le": true, "ppc64": true, "ppc64le": true,
	"riscv64": true, "s390x": true, "wasm": true,
}
