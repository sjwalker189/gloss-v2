// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file type-checks Gloss packages for the language server and
// answers queries about them.

package main

import (
	"bytes"
	"fmt"
	"go/build"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"cmd/compile/internal/importer"
	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

// A diag is a diagnostic: a 0-based position in a file and a message.
type diag struct {
	file      string
	line, col int
	msg       string
	warning   bool
}

// A pkgState is the result of checking a package.
type pkgState struct {
	dir   string
	files map[string]string // path -> path, for the package's files
	asts  map[string]*syntax.File
	lines map[string][]string // path -> source lines, as checked
	pkg   *types2.Package
	info  *types2.Info
	diags []diag
}

const preludePath = "gloss/core"

var (
	exportMu sync.Mutex
	exports  = make(map[string]exportEntry) // import path -> export data
	pkgPaths = make(map[string]string)      // directory -> import path
)

// An exportEntry is the export data file of a package, or "" if gloss
// list found none, and when it was looked up.
type exportEntry struct {
	file string
	when time.Time
}

// fresh reports whether the entry e for path can be used: the standard
// packages' don't change, while the export data of the module's own
// packages is looked up again after a few seconds, as they are edited,
// and so is an import that didn't resolve, as it is being written.
func (e exportEntry) fresh(path string) bool {
	if e.file != "" && !strings.HasPrefix(path, "_/") && (!strings.Contains(strings.SplitN(path, "/", 2)[0], ".") || strings.HasPrefix(e.file, goroot())) {
		return true // a standard package
	}
	return time.Since(e.when) < 3*time.Second
}

// goroot returns the GOROOT of the Gloss toolchain: the GOROOT variable
// if it names a Gloss tree (not Go's own, as version managers export
// it), and otherwise the tree the tool was built in.
func goroot() string {
	if r := os.Getenv("GOROOT"); r != "" {
		if fi, err := os.Stat(filepath.Join(r, "src", "gloss", "core")); err == nil && fi.IsDir() {
			return r
		}
	}
	return runtime.GOROOT()
}

// goList runs the gloss command's list subcommand in dir.
func goList(dir string, args ...string) (string, error) {
	// Run as gloss, so that modules are found by their gloss.mod.
	bin := filepath.Join(goroot(), "bin", "gloss")
	if _, err := os.Stat(bin); err != nil {
		bin = filepath.Join(goroot(), "bin", "go")
	}
	cmd := exec.Command(bin, append([]string{"list"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOROOT="+goroot())
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if err != nil && out.Len() == 0 {
		return "", fmt.Errorf("%v: %s", err, errb.String())
	}
	return out.String(), nil
}

// resolveExports finds the export data of the packages paths (and their
// dependencies), building them if needed.
func resolveExports(dir string, paths []string) {
	exportMu.Lock()
	var missing []string
	for _, p := range paths {
		if e, ok := exports[p]; (!ok || !e.fresh(p)) && p != "C" && p != "unsafe" {
			missing = append(missing, p)
		}
	}
	exportMu.Unlock()
	if len(missing) == 0 {
		return
	}
	out, _ := goList(dir, append([]string{"-e", "-deps", "-export", "-f", "{{.ImportPath}}\t{{.Export}}"}, missing...)...)
	// Vendored packages, which go list finds by their vendor paths only
	// (golang.org/x/mod in cmd is cmd/vendor/golang.org/x/mod).
	found := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		if path, file, ok := strings.Cut(line, "\t"); ok && file != "" {
			found[path] = true
		}
	}
	var vendored []string
	for _, p := range missing {
		if !found[p] {
			vendored = append(vendored, "cmd/vendor/"+p, "vendor/"+p)
		}
	}
	if len(vendored) > 0 {
		more, _ := goList(dir, append([]string{"-e", "-deps", "-export", "-f", "{{.ImportPath}}\t{{.Export}}"}, vendored...)...)
		out += "\n" + more
	}
	exportMu.Lock()
	defer exportMu.Unlock()
	now := time.Now()
	for _, p := range missing {
		exports[p] = exportEntry{"", now} // until found below
	}
	for _, line := range strings.Split(out, "\n") {
		path, file, ok := strings.Cut(line, "\t")
		if ok && file != "" {
			exports[path] = exportEntry{file, now}
			// A vendored package is imported by its own path
			// (cmd/vendor/golang.org/x/mod is golang.org/x/mod).
			if _, after, ok := strings.Cut(path, "vendor/"); ok && (strings.HasPrefix(path, "vendor/") || strings.Contains(path, "/vendor/")) {
				exports[after] = exportEntry{file, now}
			}
		}
	}
}

// packagePath returns the import path of the package in dir.
func packagePath(dir string) string {
	exportMu.Lock()
	p, ok := pkgPaths[dir]
	exportMu.Unlock()
	if ok {
		return p
	}
	out, err := goList(dir, "-e", "-f", "{{.ImportPath}}", ".")
	p = strings.TrimSpace(out)
	if err != nil || p == "" {
		p = filepath.Base(dir)
	}
	exportMu.Lock()
	pkgPaths[dir] = p
	exportMu.Unlock()
	return p
}

// exportImporter imports packages from their export data.
type exportImporter struct {
	dir      string
	packages map[string]*types2.Package
	gloss    bool // importing for a Gloss package: the Gloss standard packages shadow Go's
}

// glossStdPath returns the import path that a Gloss package's import of
// path refers to, as the go command resolves it: gloss/std/P for a standard
// package P that has a Gloss version, and P for golang/P.
func glossStdPath(path string) string {
	if after, ok := strings.CutPrefix(path, "golang/"); ok {
		return after
	}
	if portBase || strings.HasPrefix(path, "gloss/") || strings.Contains(strings.SplitN(path, "/", 2)[0], ".") && !strings.HasPrefix(path, "golang.org/x/") {
		// (The base layer's imports are its own packages.)
		return path
	}
	if gl, _ := filepath.Glob(filepath.Join(goroot(), "src", "gloss", "std", filepath.FromSlash(path), "*.gl")); len(gl) > 0 {
		return "gloss/std/" + path
	}
	return path
}

func (im *exportImporter) Import(path string) (*types2.Package, error) {
	if path == "unsafe" {
		return types2.Unsafe, nil
	}
	if im.gloss {
		path = glossStdPath(path)
	}
	resolveExports(im.dir, []string{path})
	if build.IsLocalImport(path) {
		// import "./syntax": the gloss command names the package by
		// its directory, _/abs/dir/syntax.
		dir := im.dir
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			dir = real // as the gloss command sees it
		}
		path = "_" + filepath.ToSlash(filepath.Join(dir, path))
	}
	exportMu.Lock()
	file := exports[path].file
	exportMu.Unlock()
	if file == "" && strings.HasPrefix(path, "golang.org/x/") {
		// A standard package's vendored dependency.
		vpath := "vendor/" + path
		resolveExports(im.dir, []string{vpath})
		exportMu.Lock()
		file = exports[vpath].file
		exportMu.Unlock()
		if file != "" {
			return importer.Import(im.packages, vpath, im.dir, func(string) (io.ReadCloser, error) {
				return os.Open(file)
			})
		}
	}
	if file == "" {
		return nil, fmt.Errorf("could not find export data for %q", path)
	}
	return importer.Import(im.packages, path, im.dir, func(string) (io.ReadCloser, error) {
		return os.Open(file)
	})
}

// checkPackage parses and type-checks the Gloss package in dir, using the
// open documents' text.
func (s *server) checkPackage(dir string) *pkgState {
	ps := &pkgState{dir: dir, files: make(map[string]string), asts: make(map[string]*syntax.File)}
	entries, _ := os.ReadDir(dir)
	names := make(map[string]bool)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".gl") {
			names[filepath.Join(dir, e.Name())] = true
		}
	}
	s.mu.Lock()
	for path := range s.docs {
		if filepath.Dir(path) == dir && strings.HasSuffix(path, ".gl") {
			names[path] = true
		}
	}
	s.mu.Unlock()

	// Parse, keeping the files of the package (not of an external test
	// package).
	var parsed []*syntax.File
	pkgName := ""
	var sorted []string
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	type parsedFile struct {
		path string
		f    *syntax.File
	}
	var all []parsedFile
	implicit := false
	for _, path := range sorted {
		text, ok := s.text(path)
		if !ok {
			continue
		}
		f, _ := syntax.Parse(syntax.NewFileBase(path), strings.NewReader(text), func(err error) {
			if e, ok := err.(syntax.Error); ok {
				ps.diags = append(ps.diags, diag{path, int(e.Pos.Line()) - 1, int(e.Pos.Col()) - 1, e.Msg, false})
			}
		}, nil, syntax.CheckBranches|syntax.GlossMode)
		if f == nil || f.PkgName == nil {
			continue
		}
		all = append(all, parsedFile{path, f})
		if ps.lines == nil {
			ps.lines = make(map[string][]string)
		}
		ps.lines[path] = strings.Split(text, "\n")
		if !strings.HasSuffix(path, "_test.gl") && pkgName == "" && !f.PkgImplicit {
			pkgName = f.PkgName.Value
		}
		implicit = implicit || f.PkgImplicit
	}
	if implicit {
		// Gloss: files without a package clause (see syntax.GlossPackageName).
		var files []*syntax.File
		for _, pf := range all {
			files = append(files, pf.f)
		}
		syntax.GlossPackageName(files, packagePath(dir))
		for _, pf := range all {
			if !strings.HasSuffix(pf.path, "_test.gl") && pkgName == "" {
				pkgName = pf.f.PkgName.Value
			}
		}
	}
	for _, pf := range all {
		if pkgName != "" && pf.f.PkgName.Value != pkgName {
			continue // an external test package
		}
		parsed = append(parsed, pf.f)
		ps.files[pf.path] = pf.path
		ps.asts[pf.path] = pf.f
	}
	if len(parsed) == 0 {
		return ps
	}

	// Resolve the imports.
	imports := []string{preludePath}
	for _, f := range parsed {
		for _, d := range f.DeclList {
			if id, ok := d.(*syntax.ImportDecl); ok && id.Path != nil {
				if p, err := unquote(id.Path.Value); err == nil {
					imports = append(imports, p)
				}
			}
		}
	}
	for i, p := range imports {
		imports[i] = glossStdPath(p)
	}
	resolveExports(dir, imports)

	path := packagePath(dir)
	conf := types2.Config{
		Gloss:        true,
		GlossNoLower: true,
		Importer:     &exportImporter{dir: dir, packages: make(map[string]*types2.Package), gloss: true},
		Sizes:        types2.SizesFor("gc", runtime.GOARCH),
		Error: func(err error) {
			if e, ok := err.(types2.Error); ok {
				ps.diags = append(ps.diags, diag{e.Pos.Base().Filename(), int(e.Pos.Line()) - 1, int(e.Pos.Col()) - 1, e.Msg, false})
			}
		},
		GlossWarn: func(pos syntax.Pos, msg string) {
			ps.diags = append(ps.diags, diag{pos.Base().Filename(), int(pos.Line()) - 1, int(pos.Col()) - 1, msg, true})
		},
	}
	if path != preludePath {
		conf.GlossPrelude = preludePath
	}
	ps.info = &types2.Info{
		Types:      make(map[syntax.Expr]types2.TypeAndValue),
		Defs:       make(map[*syntax.Name]types2.Object),
		Uses:       make(map[*syntax.Name]types2.Object),
		Selections: make(map[*syntax.SelectorExpr]*types2.Selection),
		Scopes:     make(map[syntax.Node]*types2.Scope),
	}
	func() {
		// A bug in the type checker must not stop the server, which
		// checks on a timer, outside any request: report it at the top
		// of the first file and keep what was checked.
		defer func() {
			if r := recover(); r != nil {
				stack := debug.Stack()
				if checkPanicHook != nil {
					checkPanicHook(r, stack)
				}
				fmt.Fprintf(os.Stderr, "gloss lsp: checking %s: panic: %v\n%s", dir, r, stack)
				first := ""
				for p := range ps.asts {
					if first == "" || p < first {
						first = p
					}
				}
				ps.diags = append(ps.diags, diag{first, 0, 0, fmt.Sprintf("internal error in the type checker: %v (please report it)", r), false})
			}
		}()
		ps.pkg, _ = conf.Check(path, parsed, ps.info)
	}()
	return ps
}

// checkPanicHook, if set, is called with a panic of the type checker
// that checkPackage recovered from, and its stack (for tests).
var checkPanicHook func(r any, stack []byte)

func unquote(s string) (string, error) {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '`') {
		return s[1 : len(s)-1], nil
	}
	return "", fmt.Errorf("bad import %s", s)
}

// nameAt returns the name at the 0-based position p in the file path.
func (ps *pkgState) nameAt(path string, p position) *syntax.Name {
	f := ps.asts[path]
	if f == nil {
		return nil
	}
	// The checker adds names of its own at the positions of source text
	// (the any(x) and the narrowed variable of switch typeof(x)): prefer a
	// name that is the source text there and that has an object or type.
	var found, fallback *syntax.Name
	syntax.Inspect(f, func(n syntax.Node) bool {
		if found != nil {
			return false
		}
		name, ok := n.(*syntax.Name)
		if !ok {
			return true
		}
		pos := name.Pos()
		line, col := int(pos.Line())-1, int(pos.Col())-1
		if line != p.Line || p.Character < col || p.Character > col+len(name.Value) {
			return true
		}
		if !ps.isSourceText(path, line, col, name.Value) {
			return true
		}
		if ps.objectOf(name) != nil {
			found = name
		} else if _, ok := ps.info.Types[name]; ok && fallback == nil {
			fallback = name
		} else if fallback == nil {
			fallback = name
		}
		return true
	})
	if found == nil {
		found = fallback
	}
	return found
}

// isSourceText reports whether text is at line, col of the file's source.
func (ps *pkgState) isSourceText(path string, line, col int, text string) bool {
	lines := ps.lines[path]
	if line >= len(lines) {
		return true // no source: trust the name
	}
	l := lines[line]
	// The checker capitalizes Gloss's lowerCamelCase names of Go's
	// functions and methods: fmt.println is fmt.Println.
	return col+len(text) <= len(l) && strings.EqualFold(l[col:col+len(text)], text)
}

func (ps *pkgState) objectOf(n *syntax.Name) types2.Object {
	if ps.info == nil {
		return nil
	}
	if obj := ps.info.Uses[n]; obj != nil {
		return obj
	}
	return ps.info.Defs[n]
}

func (s *server) hover(path string, p position) any {
	ps := s.state(path)
	word := wordAt(ps.lines[path], p)
	if word == "typeof" {
		return markdown("```gloss\nswitch typeof(x) { case T: ... }\n```\n" + typeofDoc)
	}
	n := ps.nameAt(path, p)
	if n == nil {
		// inspect and clone x, whose names the checker rewrote
		if d, ok := builtinDocs[word]; ok {
			return markdown("```gloss\n" + d.sig + "\n```\n" + d.doc)
		}
		return nil
	}
	var text, doc string
	if m, ok := ps.specMethodAt(path, n); ok {
		text = m.String(glossQualifier(ps.pkg))
	} else if obj := ps.objectOf(n); obj != nil {
		if d := predeclaredDoc(obj); d != "" {
			return markdown(d)
		}
		if f, ok := obj.(*types2.Func); ok && f.Pkg() != nil && f.Pkg().Path() == preludePath && f.Signature().Recv() == nil && f.Name() != word {
			// inspect, clone and matches call the prelude's Inspect,
			// Gloss_clone and Gloss_cmp.
			if d, ok := builtinDocs[word]; ok {
				return markdown("```gloss\n" + d.sig + "\n```\n" + d.doc)
			}
		}
		text = types2.ObjectString(obj, glossQualifier(ps.pkg))
		doc = docComment(obj)
	} else if d, ok := builtinDocs[word]; ok {
		// clone, matches, echo and todo, which the compiler rewrites
		return markdown("```gloss\n" + d.sig + "\n```\n" + d.doc)
	} else if tv, ok := ps.info.Types[n]; ok && tv.Type != nil {
		text = n.Value + " " + types2.TypeString(tv.Type, glossQualifier(ps.pkg))
	}
	if text == "" {
		return nil
	}
	if doc != "" {
		doc = "\n" + doc
	}
	return markdown("```gloss\n" + text + "\n```" + doc)
}

func markdown(value string) any {
	return map[string]any{"contents": map[string]any{"kind": "markdown", "value": value}}
}

const typeofDoc = `Matches the type of x: a type parameter's value, a union, or an interface value. In each case, x (a variable or a field path such as s.state) has the case's type. On a type parameter limited to a list of types, the cases must cover the list (or have a default), and each instantiation keeps only its own case. Works as a statement and as a switch expression.`

// wordAt returns the identifier at position p of lines.
func wordAt(lines []string, p position) string {
	if p.Line >= len(lines) {
		return ""
	}
	l := lines[p.Line]
	start, end := p.Character, p.Character
	for start > 0 && start <= len(l) && isIdentRune(rune(l[start-1])) {
		start--
	}
	for end < len(l) && isIdentRune(rune(l[end])) {
		end++
	}
	if start > end || end > len(l) {
		return ""
	}
	return l[start:end]
}

func (s *server) definition(path string, p position) any {
	ps := s.state(path)
	n := ps.nameAt(path, p)
	if n == nil {
		return nil
	}
	obj := ps.objectOf(n)
	if m, ok := ps.specMethodAt(path, n); ok {
		obj = m.fn // its position is the method name's
	}
	if obj == nil || !obj.Pos().IsKnown() {
		return nil
	}
	pos := obj.Pos()
	file := pos.Base().Filename()
	if rest, ok := strings.CutPrefix(file, "$GOROOT"); ok {
		file = goroot() + rest
	}
	if !filepath.IsAbs(file) {
		return nil
	}
	l := position{int(pos.Line()) - 1, int(pos.Col()) - 1}
	return location{URI: pathToURI(file), Range: ps.toProtocol(file, l, 0)}
}

// completion items kinds (LSP CompletionItemKind)
const (
	kindMethod     = 2
	kindFunction   = 3
	kindField      = 5
	kindVariable   = 6
	kindModule     = 9
	kindConstant   = 21
	kindStruct     = 22
	kindEnumMember = 20
	kindKeyword    = 14
)

func objectKind(obj types2.Object) int {
	switch obj := obj.(type) {
	case *types2.Func:
		if obj.Type().(*types2.Signature).Recv() != nil {
			return kindMethod
		}
		return kindFunction
	case *types2.Var:
		if obj.IsField() {
			return kindField
		}
		return kindVariable
	case *types2.Const:
		return kindConstant
	case *types2.TypeName:
		return kindStruct
	case *types2.PkgName:
		return kindModule
	}
	return kindVariable
}

var keywords = []string{"break", "case", "chan", "const", "continue", "default", "defer", "else", "enum", "fallthrough", "for", "func", "go", "goto", "if", "import", "interface", "map", "move", "package", "range", "return", "select", "struct", "switch", "type", "typeof", "var"}

func (s *server) completion(path string, p position) any {
	text, _ := s.text(path)
	lines := strings.Split(text, "\n")
	if p.Line >= len(lines) {
		return []any{}
	}
	line := lines[p.Line]
	if p.Character > len(line) {
		p.Character = len(line)
	}
	before := line[:p.Character]

	// Check the current text now: the completion is requested right after
	// an edit.
	s.check(filepath.Dir(path))
	ps := s.state(path)

	prefix := before[len(strings.TrimRightFunc(before, isIdentRune)):]
	items := []map[string]any{}
	add := func(label string, kind int, detail string) {
		if strings.HasPrefix(label, prefix) && !strings.HasPrefix(label, "Gloss_") && !strings.HasPrefix(label, "GlossDefault_") && !strings.Contains(label, ".") {
			items = append(items, map[string]any{"label": label, "kind": kind, "detail": detail})
		}
	}
	qual := glossQualifier(ps.pkg)
	if ps.info == nil {
		return items
	}

	rest := strings.TrimSuffix(before, prefix)
	if strings.HasSuffix(rest, ".") {
		// x.prefix: find the operand before the dot. In x?.prefix, an
		// optional chain, the members are those of x's Some value.
		col := len(rest) - 1
		chain := strings.HasSuffix(rest, "?.")
		if chain {
			col--
		}
		n := ps.nameAt(path, position{p.Line, col - 1})
		if n == nil {
			return items
		}
		obj := ps.objectOf(n)
		switch obj := obj.(type) {
		case *types2.PkgName:
			scope := obj.Imported().Scope()
			for _, name := range scope.Names() {
				if o := scope.Lookup(name); o != nil && o.Exported() {
					add(glossName(o), objectKind(o), glossDetail(o, qual))
				}
			}
			return items
		case *types2.TypeName:
			if variants, ok := types2.IsGlossEnum(obj.Type()); ok {
				for _, v := range variants {
					add(v, kindEnumMember, obj.Name()+"."+v)
				}
			}
			return items
		}
		var typ types2.Type
		if obj != nil {
			typ = obj.Type()
		} else if tv, ok := ps.info.Types[n]; ok {
			typ = tv.Type
		}
		if typ == nil {
			return items
		}
		if chain {
			elem, ok := types2.GlossOptionElem(typ)
			if !ok {
				return items
			}
			typ = elem
		}
		for _, o := range members(typ) {
			add(glossName(o), objectKind(o), glossDetail(o, qual))
		}
		for _, m := range specMethods(typ, ps.pkg) {
			add(m.name, kindMethod, m.String(qual))
		}
		if ch, ok := typ.Underlying().(*types2.Chan); ok {
			// The methods of channels (types2/gloss_chan.go).
			elem := types2.TypeString(ch.Elem(), qual)
			if ch.Dir() != types2.RecvOnly {
				add("send", kindMethod, "fn send(v "+elem+")")
				add("close", kindMethod, "fn close()")
			}
			if ch.Dir() != types2.SendOnly {
				add("receive", kindMethod, "fn receive() Option["+elem+"]")
			}
		}
		return items
	}

	// A pattern of a match or switch: the variants of the type expected.
	if vs := ps.patternVariants(path, p, before, qual); vs != nil {
		for _, v := range vs {
			add(v.name, kindEnumMember, v.detail)
		}
		return items
	}

	// A value of an expected enum type: its variants first, then the
	// names in scope.
	for _, v := range ps.valueVariants(path, p, before, qual) {
		if strings.HasPrefix(v.name, prefix) {
			items = append(items, map[string]any{"label": v.name, "kind": kindEnumMember, "detail": v.detail, "sortText": "0" + v.name, "preselect": true})
		}
	}

	// A name: the names in scope.
	pos := syntax.MakePos(fileBase(ps, path), uint(p.Line+1), uint(p.Character+1))
	if ps.pkg != nil {
		scope := ps.pkg.Scope().Innermost(pos)
		if scope == nil {
			scope = ps.pkg.Scope()
		}
		seen := make(map[string]bool)
		for sc := scope; sc != nil; sc = sc.Parent() {
			for _, name := range sc.Names() {
				if seen[name] {
					continue
				}
				seen[name] = true
				if sc == types2.Universe && types2.GlossLongType(name) != "" {
					continue // int32: Gloss writes i32
				}
				o := sc.Lookup(name)
				add(name, objectKind(o), types2.ObjectString(o, qual))
			}
		}
		// Gloss's predeclared names that aren't in the universe scope.
		for _, name := range types2.GlossPredeclared() {
			add(name, kindStruct, "type "+name)
		}
	}
	for _, k := range keywords {
		add(k, kindKeyword, "")
	}
	return items
}

func fileBase(ps *pkgState, path string) *syntax.PosBase {
	if f := ps.asts[path]; f != nil {
		return f.Pos().Base()
	}
	return syntax.NewFileBase(path)
}

func isIdentRune(r rune) bool {
	return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r > 127
}

// members returns the fields and methods of values of type t.
func members(t types2.Type) []types2.Object {
	var list []types2.Object
	seen := make(map[string]bool)
	addMethods := func(t types2.Type) {
		if n, ok := types2.Unalias(t).(*types2.Named); ok {
			for i := range n.NumMethods() {
				m := n.Method(i)
				if !seen[m.Name()] {
					seen[m.Name()] = true
					list = append(list, m)
				}
			}
		}
	}
	if p, ok := t.Underlying().(*types2.Pointer); ok {
		t = p.Elem()
	}
	addMethods(t)
	if st, ok := t.Underlying().(*types2.Struct); ok {
		if _, isEnum := types2.IsGlossEnum(t); !isEnum && types2.AsUnionType(t) == nil {
			for i := range st.NumFields() {
				f := st.Field(i)
				if f.Name() != "_" && !seen[f.Name()] {
					seen[f.Name()] = true
					list = append(list, f)
				}
			}
		}
	}
	if it, ok := t.Underlying().(*types2.Interface); ok {
		for i := range it.NumMethods() {
			list = append(list, it.Method(i))
		}
	}
	return list
}

func (s *server) symbols(path string) any {
	text, ok := s.text(path)
	if !ok {
		return []any{}
	}
	f, _ := syntax.Parse(syntax.NewFileBase(path), strings.NewReader(text), func(error) {}, nil, syntax.GlossMode)
	syms := []map[string]any{}
	if f == nil {
		return syms
	}
	add := func(name *syntax.Name, kind int, end syntax.Pos) {
		if name == nil || name.Value == "_" {
			return
		}
		start := position{int(name.Pos().Line()) - 1, int(name.Pos().Col()) - 1}
		stop := position{int(end.Line()) - 1, int(end.Col()) - 1}
		if stop.Line < start.Line {
			stop = start
		}
		r := lspRange{position{start.Line, 0}, stop}
		sel := lspRange{start, position{start.Line, start.Character + len(name.Value)}}
		syms = append(syms, map[string]any{"name": name.Value, "kind": kind, "range": r, "selectionRange": sel})
	}
	for _, d := range f.DeclList {
		switch d := d.(type) {
		case *syntax.FuncDecl:
			kind := 12 // Function
			if d.Recv != nil {
				kind = 6 // Method
			}
			add(d.Name, kind, syntax.EndPos(d))
		case *syntax.OverloadDecl:
			add(d.Name, 12, syntax.EndPos(d))
		case *syntax.TypeDecl:
			kind := 23 // Struct
			switch d.Type.(type) {
			case *syntax.EnumType:
				kind = 10 // Enum
			case *syntax.InterfaceType:
				kind = 11 // Interface
			}
			add(d.Name, kind, syntax.EndPos(d))
		case *syntax.VarDecl:
			for _, n := range d.NameList {
				add(n, 13, syntax.EndPos(d)) // Variable
			}
		case *syntax.ConstDecl:
			for _, n := range d.NameList {
				add(n, 14, syntax.EndPos(d)) // Constant
			}
		}
	}
	return syms
}

func formatSource(src []byte) ([]byte, error) { return syntax.FormatGloss(src) }

// glossName returns the name Gloss code writes for o. The Go naming bridge
// stores a pub function or method capitalized (pub fn println is Println)
// and finds it from the written name by capitalizing its leading lowercase
// letters (types2.glossGoNames), so the written name lowers the leading
// capitals: Println is println, URLPath urlPath. Types, constants,
// package variables and fields keep their capitals: time.Saturday,
// io.EOF.
func glossName(o types2.Object) string {
	name := o.Name()
	if len(name) > 1 && strings.HasSuffix(name, "_") && 'A' <= name[0] && name[0] <= 'Z' && o.Pkg() != nil && o.Parent() == o.Pkg().Scope() {
		// A pub value named like a type of its package: pub fn lexer
		// beside struct Lexer is Lexer_ (types2.pubValueName).
		name = strings.TrimSuffix(name, "_")
		return strings.ToLower(name[:1]) + name[1:]
	}
	if _, ok := o.(*types2.Func); !ok {
		return name
	}
	r := 0
	for r < len(name) && 'A' <= name[r] && name[r] <= 'Z' {
		r++
	}
	switch {
	case r == 0:
		return name
	case r > 1 && r < len(name) && 'a' <= name[r] && name[r] <= 'z':
		r-- // URLPath: the last capital starts the next word
	}
	return strings.ToLower(name[:r]) + name[r:]
}

// glossDetail is the completion detail for o: its declaration, with the
// name as Gloss writes it.
func glossDetail(o types2.Object, qual types2.Qualifier) string {
	d := types2.ObjectString(o, qual)
	if g := glossName(o); g != o.Name() {
		d = strings.Replace(d, o.Name(), g, 1)
	}
	return d
}

// glossQualifier qualifies the names of other packages' objects as Gloss
// code does, by the package's name (fmt.println, not
// gloss/std/fmt.println); the package's own and the prelude's names are
// not qualified.
func glossQualifier(pkg *types2.Package) types2.Qualifier {
	return func(p *types2.Package) string {
		if p == pkg || p.Path() == preludePath {
			return ""
		}
		return p.Name()
	}
}
