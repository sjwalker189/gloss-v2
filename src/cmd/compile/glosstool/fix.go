// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// gloss fix rewrites Gloss source from the Go-style construction syntax to
// the Gleam-style one:
//
//	User{Name: "a"}            User(Name: "a")
//	Shape.Rect{w: 2, h: 3}     Shape.Rect(w: 2, h: 3)
//	{Name: "a"}                (Name: "a")
//	[]int{1, 2}                [1, 2]           (or List[T]([...]) where needed)
//	map[string]int{"a": 1}     ["a": 1]         (or Map[K, V]([...]))
//	[]T, map[K]V (types)       List[T], Map[K, V]
//	Circle{ r float }          Circle(r float)  (enum variants)
//	case .Rect{w, h}:          case .Rect(w, h):
//
// The rewrite is syntactic. Where the type of a list or map literal cannot
// be inferred from its elements, the literal is written with its type,
// List[T]([...]); a later pass by hand can drop the type where the context
// provides it.

import (
	"bytes"
	"cmd/compile/internal/syntax"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func runFix(args []string) int {
	fs := flag.NewFlagSet("fix", flag.ExitOnError)
	write := fs.Bool("w", false, "write the result to the files")
	tour := fs.Bool("tour", false, "rewrite to the syntax of the tour: fn, const, if P := v, {f: v} and {k: v}")
	fs.Parse(args)
	syntax.GlossOldDecls = true
	syntax.GlossOldGenerics = true
	status := 0
	dirs := make(map[string]bool)
	for _, file := range fs.Args() {
		src, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 1
			continue
		}
		var out []byte
		if *tour {
			out, err = fixTourSource(file, src)
		} else {
			out, err = fixSource(file, src, packageVariants(file))
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", file, err)
			status = 1
			continue
		}
		if *write {
			if !bytes.Equal(src, out) {
				if err := os.WriteFile(file, out, 0o666); err != nil {
					fmt.Fprintln(os.Stderr, err)
					status = 1
				}
				dirs[filepath.Dir(file)] = true
			}
		} else {
			os.Stdout.Write(out)
		}
	}
	// The rewrite produces the syntax of Gloss before v1 (generics in
	// [], type T struct): bring what it wrote up to date, as port does.
	var sorted []string
	for d := range dirs {
		sorted = append(sorted, d)
	}
	sort.Strings(sorted)
	for _, d := range sorted {
		if s := portV1(d); s != 0 {
			status = s
		}
	}
	return status
}

func parseGloss(name string, src []byte) (*syntax.File, error) {
	var first error
	f, _ := syntax.Parse(syntax.NewFileBase(name), bytes.NewReader(src), func(err error) {
		if first == nil && !oldSyntaxError(err) {
			first = err
		}
	}, nil, glossMode())
	if f == nil && first == nil {
		first = fmt.Errorf("%s: cannot parse", name)
	}
	return f, first
}

// oldSyntaxError reports whether err is the parser's complaint about
// syntax that Gloss replaced ([k: v] maps, func, ...), which the fixers
// rewrite.
func oldSyntaxError(err error) bool {
	e, ok := err.(syntax.Error)
	return ok && (strings.HasPrefix(e.Msg, "Gloss writes ") || strings.HasPrefix(e.Msg, "Gloss declares functions with fn"))
	// "Gloss writes a type switch as switch typeof(x)" is old syntax that
	// glosstool typeof rewrites.
}

// packageInfo is what fix knows about the declarations of a package.
type packageInfo struct {
	variants map[string][]string // struct variant name -> field names (nil if ambiguous)
	types    map[string]syntax.Expr
}

// packageVariants collects the struct variants and type declarations of
// the Gloss files in the directory of file.
func packageVariants(file string) *packageInfo {
	info := &packageInfo{variants: map[string][]string{}, types: map[string]syntax.Expr{}}
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(file), "*.gl"))
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		f, err := parseGloss(name, src)
		if err != nil {
			continue
		}
		for _, d := range f.DeclList {
			td, ok := d.(*syntax.TypeDecl)
			if !ok {
				continue
			}
			info.types[td.Name.Value] = td.Type
			et, ok := td.Type.(*syntax.EnumType)
			if !ok {
				continue
			}
			for _, v := range et.VariantList {
				if !v.Struct {
					continue
				}
				var names []string
				for _, f := range v.FieldList {
					names = append(names, f.Name.Value)
				}
				if _, dup := info.variants[v.Name.Value]; dup {
					info.variants[v.Name.Value] = nil
				} else {
					info.variants[v.Name.Value] = names
				}
			}
		}
	}
	return info
}

type edit struct {
	start, end int
	text       string
}

type fixer struct {
	src     []byte
	lines   []int       // offsets of line starts
	match   map[int]int // bracket offset -> matching bracket offset
	edits   []edit
	done    map[syntax.Node]bool
	info    *packageInfo
	pattern map[syntax.Node]bool // pattern expressions

	groups    map[*syntax.Group]bool
	groupEnds []int // offsets of the ) of const groups

	kvOwner     map[*syntax.KeyValueExpr]*syntax.CompositeLit
	elidedTypes map[*syntax.CompositeLit]syntax.Expr

	literalsOnly bool // rewrite composite literals only (for glosstool port)

	seen map[edit]bool // edits made, to drop repeats
}

func fixSource(name string, src []byte, info *packageInfo) ([]byte, error) {
	return fixSourceMode(name, src, info, false)
}

// fixSourceMode is fixSource, rewriting only composite literals if
// literalsOnly is set.
func fixSourceMode(name string, src []byte, info *packageInfo, literalsOnly bool) ([]byte, error) {
	f, err := parseGloss(name, src)
	if err != nil {
		return nil, err
	}
	x := &fixer{src: src, done: map[syntax.Node]bool{}, info: info, pattern: map[syntax.Node]bool{},
		kvOwner: map[*syntax.KeyValueExpr]*syntax.CompositeLit{}, groups: map[*syntax.Group]bool{}, elidedTypes: map[*syntax.CompositeLit]syntax.Expr{},
		literalsOnly: literalsOnly}
	x.lines = []int{0}
	for i, c := range src {
		if c == '\n' {
			x.lines = append(x.lines, i+1)
		}
	}
	x.match = matchBrackets(src)

	// Mark patterns.
	syntax.Inspect(f, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.CaseClause:
			if n.Cases != nil {
				x.markPattern(n.Cases)
			}
		case *syntax.IfStmt:
			if n.Let != nil {
				x.markPattern(n.Let)
			}
		}
		return true
	})

	var stack []syntax.Node
	syntax.Inspect(f, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		var parent syntax.Node
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		x.visit(n, parent)
		stack = append(stack, n)
		return true
	})
	for _, o := range x.groupEnds {
		x.replace(o, o+1, "")
	}
	return x.apply()
}

func (x *fixer) markPattern(e syntax.Expr) {
	syntax.Inspect(e, func(n syntax.Node) bool {
		if n != nil {
			x.pattern[n] = true
		}
		return true
	})
}

// off returns the byte offset of pos.
func (x *fixer) off(pos syntax.Pos) int {
	return x.lines[pos.Line()-1] + int(pos.Col()) - 1
}

// end returns the offset just past the node n.
func (x *fixer) end(n syntax.Node) int {
	start := x.off(syntax.StartPos(n))
	e := 0
	syntax.Inspect(n, func(m syntax.Node) bool {
		if m != nil {
			if o := x.off(syntax.EndPos(m)); o > e {
				e = o
			}
			if c, ok := m.(*syntax.CompositeLit); ok {
				if o := x.off(c.Rbrace) + 1; o > e {
					e = o
				}
			}
			if c, ok := m.(*syntax.CallExpr); ok && len(c.ArgList) == 0 {
				// f() ends at f (syntax.EndPos): include the ().
				lp := x.end(c.Fun)
				for lp < len(x.src) && (x.src[lp] == ' ' || x.src[lp] == '\t') {
					lp++
				}
				if lp < len(x.src) && x.src[lp] == '(' {
					if rp, ok := x.match[lp]; ok && rp+1 > e {
						e = rp + 1
					}
				}
			}
		}
		return true
	})
	// An empty struct{} or interface{} ends at its keyword (syntax.EndPos):
	// include its braces.
	for _, kw := range []string{"struct", "interface"} {
		if bytes.HasPrefix(x.src[e:], []byte(kw)) {
			b := e + len(kw)
			for b < len(x.src) && (x.src[b] == ' ' || x.src[b] == '\t') {
				b++
			}
			if b < len(x.src) && x.src[b] == '{' {
				if m, ok := x.match[b]; ok {
					e = m + 1
				}
			}
		}
	}
	// A statement that is only a keyword (return, break) ends where it
	// starts (syntax.EndPos): include the keyword.
	if e == start {
		for e < len(x.src) && (x.src[e] == '_' || 'a' <= x.src[e] && x.src[e] <= 'z' || 'A' <= x.src[e] && x.src[e] <= 'Z') {
			e++
		}
	}
	// Include the closing brackets of brackets opened inside n.
	for changed := true; changed; {
		changed = false
		for o, c := range x.match {
			if o >= start && o < e && c >= e && isOpen(x.src[o]) {
				e = c + 1
				changed = true
			}
		}
	}
	return e
}

func isOpen(c byte) bool { return c == '(' || c == '[' || c == '{' }

func (x *fixer) text(n syntax.Node) string {
	return string(x.src[x.off(syntax.StartPos(n)):x.end(n)])
}

func (x *fixer) replace(start, end int, text string) {
	e := edit{start, end, text}
	if x.seen == nil {
		x.seen = map[edit]bool{}
	}
	if x.seen[e] {
		return // a node shared by several fields, visited once per field
	}
	x.seen[e] = true
	x.edits = append(x.edits, e)
}

func (x *fixer) apply() ([]byte, error) {
	sort.SliceStable(x.edits, func(i, j int) bool {
		a, b := x.edits[i], x.edits[j]
		if a.start != b.start {
			return a.start < b.start
		}
		// insertions first, then larger ranges, so contained edits are
		// dropped
		if (a.start == a.end) != (b.start == b.end) {
			return a.start == a.end
		}
		return a.end > b.end
	})
	var b bytes.Buffer
	pos := 0
	for _, e := range x.edits {
		if e.start < pos || e.start == pos && e.end > e.start && pos > 0 && e.end <= pos {
			if e.end <= pos {
				continue // inside an earlier replacement
			}
			return nil, fmt.Errorf("overlapping edits at offset %d", e.start)
		}
		b.Write(x.src[pos:e.start])
		b.WriteString(e.text)
		pos = e.end
	}
	b.Write(x.src[pos:])
	return b.Bytes(), nil
}

// matchBrackets returns the offsets of matching brackets in src, outside
// comments, strings and runes.
func matchBrackets(src []byte) map[int]int {
	m := map[int]int{}
	var stack []int
	for i := 0; i < len(src); i++ {
		switch c := src[i]; c {
		case '/':
			if i+1 < len(src) && src[i+1] == '/' {
				for i < len(src) && src[i] != '\n' {
					i++
				}
			} else if i+1 < len(src) && src[i+1] == '*' {
				i += 2
				for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
					i++
				}
				i++
			}
		case '"', '\'':
			for i++; i < len(src) && src[i] != c && src[i] != '\n'; i++ {
				if src[i] == '\\' {
					i++
				}
			}
		case '`':
			// (A raw string has no escapes.)
			for i++; i < len(src) && src[i] != '`'; i++ {
			}
		case '(', '[', '{':
			stack = append(stack, i)
		case ')', ']', '}':
			if len(stack) > 0 {
				o := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				m[o] = i
				m[i] = o
			}
		}
	}
	return m
}

// nextTok returns the offset of the next non-space byte at or after o.
func (x *fixer) nextTok(o int) int {
	for o < len(x.src) && (x.src[o] == ' ' || x.src[o] == '\t' || x.src[o] == '\n' || x.src[o] == '\r') {
		o++
	}
	return o
}

func (x *fixer) visit(n syntax.Node, parent syntax.Node) {
	if _, lit := n.(*syntax.CompositeLit); x.literalsOnly && !lit {
		return
	}
	switch n := n.(type) {
	case *syntax.SliceType:
		if x.done[n] {
			return
		}
		x.done[n] = true // a type shared by several fields is visited once per field
		// []T -> List[T]
		o := x.off(n.Pos())
		x.replace(o, x.match[o]+1, "List[")
		e := x.end(n.Elem)
		x.replace(e, e, "]")

	case *syntax.MapType:
		if x.done[n] {
			return
		}
		x.done[n] = true
		// map[K]V -> Map[K, V]
		o := x.off(n.Pos())
		lb := x.nextTok(o + len("map"))
		rb := x.match[lb]
		x.replace(o, lb+1, "Map[")
		x.replace(rb, x.nextTok(rb+1), ", ")
		e := x.end(n.Value)
		x.replace(e, e, "]")

	case *syntax.ConstDecl:
		if !n.Odin && n.Values != nil {
			x.constDecl(n)
		}

	case *syntax.EnumType:
		if x.done[n] {
			return
		}
		x.done[n] = true
		for _, v := range n.VariantList {
			if !v.Struct || v.Paren {
				continue
			}
			x.variantDecl(v)
		}

	case *syntax.CompositeLit:
		for _, e := range n.ElemList {
			if kv, ok := e.(*syntax.KeyValueExpr); ok {
				x.kvOwner[kv] = n
			}
		}
		if n.Form != syntax.BraceLit || portBase {
			return // (the base layer keeps Go's composite literals)
		}
		x.compositeLit(n, parent)
	}
}

// constDecl rewrites const N = v to N :: v and const N T = v to
// N : T : v. In a group const ( ... ), the const ( and ) are removed for
// the first and last declaration of the group.
func (x *fixer) constDecl(d *syntax.ConstDecl) {
	start := x.off(d.NameList[0].Pos())
	if d.Group == nil || !x.groups[d.Group] {
		// remove "const" or "const (" before the first name
		k := start - 1
		for k >= 0 && x.src[k] != 't' {
			k--
		}
		k -= len("cons")
		if d.Group != nil {
			x.groups[d.Group] = true
			lp := x.nextTok(k + len("const"))
			x.groupEnds = append(x.groupEnds, x.match[lp])
			x.replace(k, start, "")
		} else {
			x.replace(k, start, "")
		}
	}
	last := d.NameList[len(d.NameList)-1]
	ne := x.end(last)
	vs := x.off(syntax.StartPos(d.Values))
	if d.Type != nil {
		x.replace(ne, x.off(syntax.StartPos(d.Type)), " : ")
		x.replace(x.end(d.Type), vs, " : ")
	} else {
		x.replace(ne, vs, " :: ")
	}
}

// variantDecl rewrites the struct variant Name{ f T; g U } to Name(f T, g U).
func (x *fixer) variantDecl(v *syntax.Variant) {
	lb := x.nextTok(x.end(v.Name))
	rb := x.match[lb]
	if x.src[lb] != '{' || rb == 0 {
		return
	}
	if len(v.FieldList) == 0 {
		x.replace(lb, rb+1, "()")
		return
	}
	x.replace(lb, x.off(v.FieldList[0].Name.Pos()), "(")
	for i := 1; i < len(v.FieldList); i++ {
		prev, f := v.FieldList[i-1], v.FieldList[i]
		if f.Type == prev.Type {
			continue // f, g T
		}
		x.replace(x.end(prev.Type), x.off(f.Name.Pos()), ", ")
	}
	x.replace(x.end(v.FieldList[len(v.FieldList)-1].Type), rb+1, ")")
}

// isDefaultElem reports whether the type t is the type inferred for the
// elements elems of a list (or the keys or values of a map): the default
// type of untyped constants of its kind. A float type is inferred only if
// an element is a floating-point literal.
func isDefaultElem(t syntax.Expr, elems []syntax.Expr) bool {
	n, ok := t.(*syntax.Name)
	if !ok {
		return false
	}
	switch n.Value {
	case "int", "string", "bool":
		return true
	case "float64", "float":
		for _, e := range elems {
			if b, ok := syntax.Unparen(e).(*syntax.BasicLit); ok && b.Kind == syntax.FloatLit {
				return true
			}
		}
	}
	return false
}

// expectsType reports whether the context of the literal lit (with parent
// parent) provides an expected type for it.
func expectsType(lit syntax.Expr, parent syntax.Node) bool {
	switch p := parent.(type) {
	case *syntax.ReturnStmt:
		return true
	case *syntax.CallExpr:
		if n, ok := p.Fun.(*syntax.Name); ok {
			switch n.Value {
			case "append", "len", "cap", "copy", "make", "delete", "print", "println", "echo", "Ref", "string":
				return false
			}
		}
		return p.Fun != lit
	case *syntax.KeyValueExpr:
		return p.Value == lit
	case *syntax.CompositeLit:
		return true
	case *syntax.AssignStmt:
		return p.Op == 0 && p.Rhs == lit
	case *syntax.VarDecl:
		return p.Type != nil
	}
	return false
}

func (x *fixer) compositeLit(lit *syntax.CompositeLit, parent syntax.Node) {
	lb, rb := x.off(lit.Pos()), x.off(lit.Rbrace)
	typ := lit.Type
	if typ == nil {
		typ = x.elidedType(lit, parent)
	}
	under := typ
	if n, ok := typ.(*syntax.Name); ok {
		if t, ok := x.info.types[n.Value]; ok {
			switch t.(type) {
			case *syntax.SliceType, *syntax.MapType, *syntax.ArrayType:
				under = t
			}
		}
	}

	switch t := under.(type) {
	case *syntax.SliceType, *syntax.ArrayType, *syntax.MapType:
		isMap := false
		inferred := false
		switch t := t.(type) {
		case *syntax.SliceType:
			inferred = isDefaultElem(t.Elem, lit.ElemList)
		case *syntax.MapType:
			isMap = true
			var keys, vals []syntax.Expr
			for _, e := range lit.ElemList {
				if kv, ok := e.(*syntax.KeyValueExpr); ok {
					keys = append(keys, kv.Key)
					vals = append(vals, kv.Value)
				}
			}
			inferred = isDefaultElem(t.Key, keys) && isDefaultElem(t.Value, vals)
			for _, k := range keys {
				if _, ok := k.(*syntax.Name); ok {
					// {name: v} would be a struct value: keep the type.
					inferred = false
				}
			}
		}
		body := ""
		if isMap && len(lit.ElemList) == 0 {
			body = ":"
		}
		// A call argument of constants of a type other than theirs
		// ([]byte{'a'} to a generic slices.Contains) keeps its type: the
		// parameter may give none.
		constArg := false
		if _, isCall := parent.(*syntax.CallExpr); isCall && !inferred {
			for _, e := range lit.ElemList {
				if _, ok := syntax.Unparen(e).(*syntax.BasicLit); ok {
					constArg = true
				}
			}
		}
		short := lit.Type == nil ||
			!portKeepLitTypes && typ == under && !constArg && (expectsType(lit, parent) || len(lit.ElemList) > 0 && inferred)
		if short {
			if lit.Type != nil {
				x.replace(x.off(syntax.StartPos(lit.Type)), lb+1, "["+body)
			} else {
				x.replace(lb, lb+1, "["+body)
			}
			x.replace(rb, rb+1, "]")
			return
		}
		// T([...])
		if a, ok := typ.(*syntax.ArrayType); ok && a.Len == nil {
			// [...]T{...} -> [n]T([...])
			o := x.off(a.Pos())
			elem := x.off(syntax.StartPos(a.Elem))
			if _, isFunc := a.Elem.(*syntax.FuncType); isFunc {
				// A function type's position is its (: keep its fn.
				for _, kw := range []string{"fn", "func"} {
					k := elem
					for k > 0 && (x.src[k-1] == ' ' || x.src[k-1] == '\t') {
						k--
					}
					if k >= len(kw) && string(x.src[k-len(kw):k]) == kw {
						elem = k - len(kw)
						break
					}
				}
			}
			x.replace(o, elem, fmt.Sprintf("[%d]", len(lit.ElemList)))
		}
		x.replace(x.end(lit.Type), lb+1, "(["+body)
		x.replace(rb, rb+1, "])")
		return
	}

	if lit.Type == nil {
		if len(lit.ElemList) == 0 {
			return // {}: the zero value (() would be the empty tuple)
		}
		// {k: v} -> (k: v); {a, b} -> (a, b); {a} -> (a,)
		if len(lit.ElemList) == 1 && lit.NKeys == 0 {
			if _, ok := lit.ElemList[0].(*syntax.SpreadExpr); !ok {
				x.replace(lb, lb+1, "(")
				e := x.end(lit.ElemList[0])
				x.replace(e, rb+1, ",)")
				return
			}
		}
		x.replace(lb, lb+1, "(")
		x.replace(rb, rb+1, ")")
		return
	}

	// T{...} -> T(...)
	te := x.end(lit.Type)
	if x.pattern[lit] && len(lit.ElemList) == 0 {
		// .V{} -> .V
		x.replace(te, rb+1, "")
		return
	}
	if x.pattern[lit] {
		x.replace(te, lb+1, "(")
		x.patternElems(lit)
		x.replace(rb, rb+1, ")")
		return
	}
	x.replace(te, lb+1, "(")
	x.replace(rb, rb+1, ")")
}

// patternElems rewrites the punned fields of the variant pattern
// .V{a, b}: positionally if they are all the variant's fields in order,
// and otherwise as a: a.
func (x *fixer) patternElems(lit *syntax.CompositeLit) {
	var name string
	switch t := lit.Type.(type) {
	case *syntax.ImplicitSelector:
		name = t.Sel.Value
	case *syntax.SelectorExpr:
		name = t.Sel.Value
	case *syntax.Name:
		name = t.Value
	}
	var punned []*syntax.Name
	for _, e := range lit.ElemList {
		if n, ok := e.(*syntax.Name); ok {
			punned = append(punned, n)
		} else {
			punned = nil
			break
		}
	}
	fields := x.info.variants[name]
	if punned != nil && len(punned) == len(fields) {
		ok := true
		for i, n := range punned {
			if n.Value != fields[i] {
				ok = false
			}
		}
		if ok {
			return // positional
		}
	}
	for i, e := range lit.ElemList {
		n, ok := e.(*syntax.Name)
		if !ok {
			continue
		}
		o := x.off(n.Pos())
		if n.Value == "_" {
			// drop the placeholder and its comma
			end := x.end(n)
			if i+1 < len(lit.ElemList) {
				end = x.off(syntax.StartPos(lit.ElemList[i+1]))
			}
			x.replace(o, end, "")
			continue
		}
		x.replace(o, o, n.Value+": ")
	}
}

// elidedType returns the type of the elided composite literal lit from the
// literal type of its parent literal, or nil.
func (x *fixer) elidedType(lit *syntax.CompositeLit, parent syntax.Node) syntax.Expr {
	var outer *syntax.CompositeLit
	isKey := false
	switch p := parent.(type) {
	case *syntax.CompositeLit:
		outer = p
	case *syntax.KeyValueExpr:
		isKey = p.Key == lit
		outer = x.kvOwner[p]
	}
	if outer == nil {
		return nil
	}
	ot := outer.Type
	if ot == nil {
		ot = x.elidedTypes[outer]
	}
	if n, ok := ot.(*syntax.Name); ok {
		if t, ok := x.info.types[n.Value]; ok {
			ot = t
		}
	}
	var t syntax.Expr
	switch ot := ot.(type) {
	case *syntax.SliceType:
		t = ot.Elem
	case *syntax.ArrayType:
		t = ot.Elem
	case *syntax.MapType:
		if isKey {
			t = ot.Key
		} else {
			t = ot.Value
		}
	}
	if t != nil {
		x.elidedTypes[lit] = t
	}
	return t
}

// portKeepLitTypes keeps the types of composite literals that give one
// (glosstool port): []byte{c} passed as an any is []byte([c]), not the
// list [c], whose type would be []int.
var portKeepLitTypes bool
