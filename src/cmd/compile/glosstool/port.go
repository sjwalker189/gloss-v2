// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// glosstool port translates a Go package to a first draft in Gloss: the
// mechanical part of porting the standard library (doc/gloss/stdlib.md).
//
//	glosstool port [-tests] [-goarch arch] [-o dir] godir
//
// It type-checks the package and rewrites it:
//
//	- names: exported functions, methods, variables, constants and fields
//	  become pub and lowerCamelCase (Index is index, EOF is eof, UTFMax is
//	  utfMax), also where they are used from other packages; unexported
//	  type names are capitalized
//	- *T is Ref[T], &T{...} is Ref(T(...))
//	- constants defined with iota get their values
//	- composite literals, func and the other syntax as glosstool fix and
//	  fix -tour do
//
// What it can't translate (pointer operations, embedding, goto, uintptr,
// changed parameters, names that collide or are keywords) it reports with
// positions, for porting by hand. The result type-checks as Gloss only
// after that, and its API is Go's: making it idiomatic is the port's work.

import (
	"bytes"
	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
	"flag"
	"fmt"
	"go/build"
	"go/constant"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// portBase is set when porting a package of the base layer: the runtime
// and the packages below the prelude, which keep Go's goto, fallthrough
// and recover (see doc/gloss/selfhost.md, M6).
var portBase bool

func runPort(args []string) int {
	fs := flag.NewFlagSet("port", flag.ExitOnError)
	outDir := fs.String("o", "", "write the .gl files to this directory (default: standard output)")
	tests := fs.Bool("tests", false, "also translate the package's internal _test.go files")
	goarch := fs.String("goarch", "mips64le", "choose the files as for this GOARCH (one without assembly gives the portable versions)")
	goos := fs.String("goos", "", "choose the files as for this GOOS (default: the host's); files that depend on the GOOS keep their build constraints")
	tags := fs.String("tags", "", "comma-separated build tags to choose the files with (purego: the portable versions of crypto)")
	portKeepLitTypes = true
	fs.BoolVar(&portBase, "base", false, "port a package of the base layer (the runtime and the packages below the prelude): keep goto, fallthrough and recover as they are")
	fs.Var(&portImportMap, "importmap", "from=to: the packages whose paths start with from are ported to the paths starting with to (repeatable); imports of ported ones use the ported paths")
	fs.Parse(args)
	// The translation writes the syntax of Gloss before v1 (type T struct,
	// methods with receivers, generics in []), which glosstool v1 then
	// rewrites (see portV1).
	syntax.GlossOldDecls = true
	syntax.GlossOldGenerics = true
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: glosstool port [-tests] [-o dir] godir")
		return 2
	}
	dir, err := filepath.Abs(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	ctxt := build.Default
	ctxt.CgoEnabled = false
	if *goarch != "" {
		ctxt.GOARCH = *goarch
	}
	if *goos != "" {
		ctxt.GOOS = *goos
	}
	if *tags != "" {
		ctxt.BuildTags = strings.Split(*tags, ",")
	}
	bp, err := ctxt.ImportDir(dir, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	names := bp.GoFiles
	if *tests {
		names = append(names, bp.TestGoFiles...)
	}
	p, err := newPorter(dir, names)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	markEmbeddedClashes(p.info)
	// The files that some GOOS leaves out keep their build constraints.
	p.osFiles = map[string]bool{}
	for _, name := range names {
		for _, target := range []string{"darwin/mips64le", "linux/mips64le", "windows/mips64le", "freebsd/mips64le", "plan9/mips64le", "aix/mips64le", "solaris/mips64le", "js/wasm", "wasip1/wasm"} {
			c := ctxt
			c.GOOS, c.GOARCH, _ = strings.Cut(target, "/")
			if ok, err := c.MatchFile(dir, name); err == nil && !ok {
				p.osFiles[name] = true
			}
		}
	}
	// The files are written to a directory, the standard output's to a
	// temporary one, for glosstool v1 to rewrite (see portV1).
	toStdout := *outDir == ""
	if toStdout {
		tmp, err := os.MkdirTemp("", "glossport")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer os.RemoveAll(tmp)
		*outDir = tmp
	}
	if portBase {
		// The translation is checked as the package it is (the base
		// layer's rules go by import path).
		exportMu.Lock()
		pkgPaths[*outDir] = p.pkg.Path()
		exportMu.Unlock()
	}
	status := 0
	for _, f := range p.files {
		out, err := p.port(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f.name, err)
			status = 1
			continue
		}
		dst := filepath.Join(*outDir, strings.TrimSuffix(f.name, ".go")+".gl")
		if err := os.WriteFile(dst, out, 0o666); err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 1
		}
	}
	if c := compatFile(p.pkg.Name(), p.compat); c != "" {
		if err := os.WriteFile(filepath.Join(*outDir, "compat.gl"), []byte(c), 0o666); err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 1
		}
	}
	mapImports(*outDir)
	ungroupTypeDecls(*outDir)
	if os.Getenv("GLOSSPORTSTOP") != "" {
		return status // debugging: the translation before glosstool v1
	}
	if s := portV1(*outDir); s != 0 {
		status = s
	}
	if !portBase { // (the base layer keeps Go's type switches)
		if s := portTypeSwitches(*outDir); s != 0 {
			status = s
		}
	}
	portFixImports(*outDir)
	// Calls of the Gloss standard library's Result-returning functions
	// as two values, as Go wrote them: f, err := os.open(name).get().
	runIdiom([]string{"-bridge", *outDir})
	if toStdout {
		names, _ := filepath.Glob(filepath.Join(*outDir, "*.gl"))
		sort.Strings(names)
		for _, n := range names {
			b, _ := os.ReadFile(n)
			fmt.Printf("// ---- %s ----\n", filepath.Base(n))
			os.Stdout.Write(b)
		}
	}
	sort.Strings(p.notes)
	for _, n := range p.notes {
		fmt.Fprintln(os.Stderr, n)
	}
	return status
}

type portFile struct {
	name string
	src  []byte
	ast  *syntax.File
}

type porter struct {
	pkgNames    map[string]string         // the current file's names of its imports (aliases), by path
	dropAliases map[*types2.TypeName]bool // aliases whose targets take their names
	closers     map[int]int               // ] insertions of pointer types, by offset
	pkg         *types2.Package
	info        *types2.Info
	files       []*portFile
	notes       []string

	renamed    map[types2.Object]string   // objects whose names change
	pub        map[string]bool            // new names of pub package-level objects
	pubMeths   map[string]bool            // "T.m" of pub methods, by new names
	ifaceMeths map[string]bool            // unexported methods of exported interfaces
	reffed     map[*types2.Var]bool       // locals refLocals made Refs
	typePkgs   map[string]bool            // packages typeText named, when recording
	osFiles    map[string]bool            // files that depend on the GOOS
	derefIndex map[*syntax.Operation]bool // *p of (*p)[i], p a pointer to an array
	keepRefs   map[types2.Object]bool     // objects whose uses keep the Go name
	copies     map[types2.Object]string   // changed parameters -> their local copies
	late       []edit                     // closing insertions, after the others at the same offset
	needSys    bool                       // the file being ported needs gloss/sys
	glossSys   string                     // the file's name of gloss/sys
	promotedClash map[*syntax.Name]bool // selections that keep their Go names (see newName)

	exportedIfaces map[*syntax.InterfaceType]bool // the interface types of exported type declarations
	handled        map[syntax.Node]bool           // pointer operations already rewritten
	compat         map[string]compatEntry         // Go APIs used whose Gloss versions differ
	pkgUses        map[string]int                 // uses of the imports in the file being ported, by path
}

func newPorter(dir string, names []string) (*porter, error) {
	p := &porter{dropAliases: map[*types2.TypeName]bool{}, renamed: map[types2.Object]string{}, pub: map[string]bool{}, pubMeths: map[string]bool{}, ifaceMeths: map[string]bool{}, reffed: map[*types2.Var]bool{}, keepRefs: map[types2.Object]bool{}, copies: map[types2.Object]string{}, handled: map[syntax.Node]bool{}}
	var files []*syntax.File
	var srcs [][]byte
	for _, name := range names {
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		if !portBase {
			src, err = expandFallthrough(name, src)
			if err != nil {
				return nil, err
			}
			src, err = expandGoto(name, src)
			if err != nil {
				return nil, err
			}
		}
		srcs = append(srcs, src)
	}
	if !portBase {
		var err error
		srcs, err = expandRecover(names, srcs)
		if err != nil {
			return nil, err
		}
	}
	for i, name := range names {
		src := srcs[i]
		var first error
		errh := func(err error) {
			if first == nil {
				first = err
			}
		}
		f, _ := syntax.Parse(syntax.NewFileBase(name), bytes.NewReader(src), errh, nil, syntax.CheckBranches)
		if first != nil {
			return nil, first
		}
		p.files = append(p.files, &portFile{name, src, f})
		files = append(files, f)
	}
	var imports []string
	for _, f := range files {
		for _, d := range f.DeclList {
			if id, ok := d.(*syntax.ImportDecl); ok && id.Path != nil {
				if s, err := unquote(id.Path.Value); err == nil {
					imports = append(imports, s)
				}
			}
		}
	}
	resolveExports(dir, imports)
	conf := types2.Config{
		Importer: &exportImporter{dir: dir, packages: map[string]*types2.Package{}},
		Sizes:    types2.SizesFor("gc", runtime.GOARCH),
		Error:    func(error) {},
	}
	p.info = &types2.Info{
		Types:      map[syntax.Expr]types2.TypeAndValue{},
		Defs:       map[*syntax.Name]types2.Object{},
		Uses:       map[*syntax.Name]types2.Object{},
		Selections: map[*syntax.SelectorExpr]*types2.Selection{},
		Scopes:     map[syntax.Node]*types2.Scope{},
		Implicits:  map[syntax.Node]types2.Object{},
	}
	pkg, err := conf.Check(packagePath(dir), files, p.info)
	if err != nil {
		return nil, fmt.Errorf("type-checking: %v", err)
	}
	p.pkg = pkg
	p.planRenames()
	p.planTypeParams()
	if portBase {
		p.keepGoNames()
	}
	return p, nil
}

// lowerCamel returns the Gloss name of the exported Go name: its leading
// upper case letters lower case, except the last of several followed by a
// lower case letter (Index is index, ReadAll is readAll; HTTPServer would
// be httpServer, which exports as HttpServer, so it stays HTTPServer). The
// type checker maps it back (glossGoNames).
func lowerCamel(name string) string {
	c := plainLowerCamel(name)
	if glossPredeclaredName[c] {
		// wasm's I32 keeps its name: i32 is a type.
		return name
	}
	if c != name && syntax.ExportedName(c) != name {
		// An initialism-led name (RGBA, EOF, URLValues) keeps its Go
		// spelling, so that pub gives it its Go name: a type with a pub
		// method RGBA still implements Go's color.Color. Gloss code
		// spells it lowerCamel all the same (glossGoNames).
		return name
	}
	return c
}

// plainLowerCamel is lowerCamel without the round-trip rule.
func plainLowerCamel(name string) string {
	n := 0
	for n < len(name) && 'A' <= name[n] && name[n] <= 'Z' {
		n++
	}
	if n > 1 && n < len(name) && 'a' <= name[n] && name[n] <= 'z' {
		n--
	}
	return strings.ToLower(name[:n]) + name[n:]
}

// glossKeywords are the names Gloss reserves beyond Go's keywords.
var glossKeywords = map[string]bool{
	"fn": true, "pub": true, "enum": true, "move": true, "cast": true, "transmute": true,
	"auto_cast": true, "is": true, "yield": true, "clone": true, "echo": true, "todo": true,
	// Go keywords that a lowerCamel name can become
	"map": true, "type": true, "func": true, "range": true, "select": true, "chan": true,
	"case": true, "default": true, "go": true, "defer": true, "return": true, "import": true,
	"package": true, "var": true, "const": true, "struct": true, "interface": true,
	"switch": true, "if": true, "else": true, "for": true, "break": true, "continue": true,
	"goto": true, "fallthrough": true,
}

// shadowed reports whether, at the use n, the name c refers to an object
// other than obj (a local variable that hides the package-level obj's new
// name).
func (p *porter) shadowed(n *syntax.Name, c string, obj types2.Object) bool {
	if obj.Parent() != p.pkg.Scope() {
		return false
	}
	scope := p.pkg.Scope().Innermost(n.Pos())
	if scope == nil {
		return false
	}
	for sc := scope; sc != nil && sc != p.pkg.Scope(); sc = sc.Parent() {
		if other := sc.Lookup(c); other != nil && other != obj && !other.Pos().IsKnown() || other != nil && other != obj && other.Pos().Cmp(n.Pos()) < 0 {
			return true
		}
	}
	return false
}

// glossPredeclared are the names that Gloss predeclares beyond Go's (and
// the prelude's).
var glossPredeclared = map[string]bool{
	"float": true, "inspect": true, "echo": true, "todo": true, "clone": true, "cmp": true,
	"some": true, "none": true, "ok": true, "err": true,
	"trace": true, "assert": true, // the type checker's test builtins
}

func (p *porter) note(pos syntax.Pos, format string, args ...any) {
	p.notes = append(p.notes, fmt.Sprintf("%s:%d:%d: %s", pos.Base().Filename(), pos.Line(), pos.Col(), fmt.Sprintf(format, args...)))
}

// expandFallthrough replaces each fallthrough statement of the Go source
// with the statements of the next case (Gloss has no fallthrough):
//
//	case 4:            case 4:
//		a()                a()
//		fallthrough        { b() }
//	case 3:            case 3:
//		b()                b()
//
// It works on the Go source, before type-checking, so that the copies are
// translated like the rest.
func expandFallthrough(name string, src []byte) ([]byte, error) {
	for range 64 {
		f, err := syntax.Parse(syntax.NewFileBase(name), bytes.NewReader(src), nil, nil, 0)
		if err != nil {
			return nil, err
		}
		x := newFixer(src)
		done := false
		syntax.Inspect(f, func(n syntax.Node) bool {
			sw, ok := n.(*syntax.SwitchStmt)
			if !ok || done {
				return !done
			}
			// The last fallthrough first, so that the case it copies has
			// no fallthrough left.
			for i := len(sw.Body) - 2; i >= 0; i-- {
				c := sw.Body[i]
				if len(c.Body) == 0 {
					continue
				}
				br, ok := c.Body[len(c.Body)-1].(*syntax.BranchStmt)
				if !ok || br.Tok != syntax.Fallthrough {
					continue
				}
				next := sw.Body[i+1]
				text := ""
				if len(next.Body) > 0 {
					start := x.off(stmtStart(next.Body[0]))
					end := x.end(next.Body[len(next.Body)-1])
					// In a block: the next case has its own scope, where
					// it may declare the names this case declared.
					text = "{\n" + string(src[start:end]) + "\n}"
					// Names this case declares that the copy uses would
					// capture the copy's uses (n := n.(*T) in each case):
					// this case's are renamed name_ft.
					free := map[string]bool{}
					for _, st := range next.Body {
						syntax.Inspect(st, func(n syntax.Node) bool {
							if nm, ok := n.(*syntax.Name); ok {
								free[nm.Value] = true
							}
							return true
						})
					}
					declared := map[string]bool{}
					for _, st := range c.Body {
						if as, ok := st.(*syntax.AssignStmt); ok && as.Op == syntax.Def {
							for _, l := range syntax.UnpackListExpr(as.Lhs) {
								if nm, ok := l.(*syntax.Name); ok && nm.Value != "_" && free[nm.Value] {
									declared[nm.Value] = true
								}
							}
						}
					}
					if len(declared) > 0 {
						// Selections' names and keys are other names.
						skip := map[*syntax.Name]bool{}
						for _, st := range c.Body {
							syntax.Inspect(st, func(n syntax.Node) bool {
								switch n := n.(type) {
								case *syntax.SelectorExpr:
									skip[n.Sel] = true
								case *syntax.KeyValueExpr:
									if nm, ok := n.Key.(*syntax.Name); ok {
										skip[nm] = true
									}
								}
								return true
							})
						}
						// The right side of the declaration refers to the
						// outer name: n_ft := n.(*T).
						for _, st := range c.Body {
							if as, ok := st.(*syntax.AssignStmt); ok && as.Op == syntax.Def && as.Rhs != nil {
								syntax.Inspect(as.Rhs, func(n syntax.Node) bool {
									if nm, ok := n.(*syntax.Name); ok && declared[nm.Value] {
										skip[nm] = true
									}
									return true
								})
								break
							}
						}
						for _, st := range c.Body[:len(c.Body)-1] {
							syntax.Inspect(st, func(n syntax.Node) bool {
								if nm, ok := n.(*syntax.Name); ok && declared[nm.Value] && !skip[nm] {
									o := x.off(nm.Pos())
									x.replace(o, o+len(nm.Value), nm.Value+"_ft")
								}
								return true
							})
						}
					}
				}
				o := x.off(br.Pos())
				x.replace(o, o+len("fallthrough"), text)
				done = true // one at a time
				return false
			}
			return true
		})
		if !done {
			return src, nil
		}
		out, err := x.apply()
		if err != nil {
			return nil, err
		}
		src = out
	}
	return nil, fmt.Errorf("%s: too many fallthrough statements", name)
}

// importsPath reports whether the file imports path.
func importsPath(f *syntax.File, path string) bool {
	for _, d := range f.DeclList {
		if id, ok := d.(*syntax.ImportDecl); ok && id.Path != nil {
			if p, err := unquote(id.Path.Value); err == nil && p == path {
				return true
			}
		}
	}
	return false
}

// stmtStart returns the position of the first token of the statement s.
func stmtStart(s syntax.Stmt) syntax.Pos {
	switch s := s.(type) {
	case *syntax.ExprStmt:
		return syntax.StartPos(s.X)
	case *syntax.AssignStmt:
		return syntax.StartPos(s.Lhs)
	case *syntax.SendStmt:
		return syntax.StartPos(s.Chan)
	case *syntax.LabeledStmt:
		return s.Label.Pos()
	}
	return syntax.StartPos(s)
}

// planRenames decides the new names of the package's objects.
func (p *porter) planRenames() {
	scope := p.pkg.Scope()
	// Package-level objects and their methods and fields.
	taken := map[string]types2.Object{}
	for _, name := range scope.Names() {
		taken[name] = scope.Lookup(name)
	}
	// Names that are keywords in Gloss only (fn, is, ...) get a _, and
	// so do the names Gloss predeclares (wasm's i32 constant).
	for _, obj := range p.info.Defs {
		if obj != nil && !obj.Exported() && (glossKeywords[obj.Name()] || glossPredeclaredName[obj.Name()]) {
			p.renamed[obj] = obj.Name() + "_"
		}
	}
	// Types declared in functions are capitalized too.
	for _, obj := range p.info.Defs {
		if tn, ok := obj.(*types2.TypeName); ok && tn.Parent() != scope && tn.Parent() != nil && !tn.Exported() && !tn.IsAlias() {
			if _, isParam := tn.Type().(*types2.TypeParam); !isParam {
				p.renamed[tn] = strings.ToUpper(tn.Name()[:1]) + tn.Name()[1:]
			}
		}
	}
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		switch obj := obj.(type) {
		case *types2.TypeName:
			if !obj.Exported() {
				base := strings.TrimLeft(name, "_") // _TypeSet is TypeSet
				if base == "" {
					base = "T"
				}
				c := strings.ToUpper(base[:1]) + base[1:]
				if other, ok := taken[c].(*types2.TypeName); ok && other != obj && other.IsAlias() && types2.Unalias(other.Type()) == obj.Type() {
					// type ResponseWriter = responseWriter: responseWriter
					// is ResponseWriter, and the alias goes.
					p.renamed[obj] = c
					p.dropAliases[other] = true
					continue
				}
				if other := taken[c]; other != nil && other != obj {
					// io's teeReader, built by TeeReader, is TeeReaderImpl.
					c += "Impl"
					if taken[c] != nil {
						p.note(obj.Pos(), "type %s: %s is taken; rename by hand", name, c)
						continue
					}
				}
				p.renamed[obj] = c
			} else {
				p.pub[name] = true
			}
			if it, ok := obj.Type().Underlying().(*types2.Interface); ok {
				// The methods of the package's interfaces are lowerCamel too.
				for i := range it.NumExplicitMethods() {
					if m := it.ExplicitMethod(i); !m.Exported() && obj.Exported() {
						// A pub interface's methods are all exported, so
						// the methods that implement them must be pub.
						p.ifaceMeths[m.Name()] = true
					}
					if m := it.ExplicitMethod(i); m.Exported() && !glossKeywords[lowerCamel(m.Name())] {
						p.renamed[m] = lowerCamel(m.Name())
					}
				}
			}
			if named, ok := obj.Type().(*types2.Named); ok {
				p.planMethods(named)
				if st, ok := named.Underlying().(*types2.Struct); ok {
					methods := map[string]bool{}
					for i := range named.NumMethods() {
						methods[named.Method(i).Name()] = true
						methods[lowerCamel(named.Method(i).Name())] = true
					}
					for _, m := range promotedCandidates(st, 0) {
						if isExportedName(m) {
							methods[lowerCamel(m)] = true
						}
					}
					p.planFields(st, methods)
				}
			}
		case *types2.Func, *types2.Var, *types2.Const:
			if !obj.Exported() {
				continue
			}
			c := lowerCamel(name)
			if other := taken[c]; other != nil && other != obj {
				// The unexported object gives way: math's Sqrt and sqrt are
				// sqrt and sqrt_.
				p.renamed[other] = c + "_"
				p.note(other.Pos(), "%s renamed %s_: %s is %s's Gloss name", c, c, c, name)
			}
			if glossKeywords[c] {
				// log.Default keeps its Go name: default is a keyword.
				c = name
			} else if types2.Universe.Lookup(c) != nil || glossPredeclared[c] {
				// pub fn len declares Len, which the package's own code
				// must call Len: len is the predeclared len.
				p.keepRefs[obj] = true
			}
			p.renamed[obj] = c
			p.pub[c] = true
		}
	}
}

// keepGoNames undoes the renames that give Go's names their Gloss
// spelling, for a package of the base layer: it keeps Go's names, and
// Go's rule that a capitalized name is exported, without pub, so that the
// names the compiler, the linker and assembly know (runtime.g,
// runtime.mallocgc) and the API stay as they are. Only the names that
// Gloss reserves (fn, is, i32) still change.
func (p *porter) keepGoNames() {
	for obj := range p.renamed {
		if !glossKeywords[obj.Name()] && !glossPredeclaredName[obj.Name()] {
			delete(p.renamed, obj)
		}
	}
	clear(p.dropAliases)
	clear(p.pub)
	clear(p.pubMeths)
	clear(p.ifaceMeths)
	clear(p.keepRefs)
}

// planIfaceMethods renames the unexported methods of exported interfaces
// (which Gloss exports) whose exported name a field or another method of
// the package already has: go/doc/comment's Text.text is text_, as
// Link has a field Text.
func (p *porter) planIfaceMethods() {
	exported := map[string]bool{} // exported fields and methods, by Go name
	for _, obj := range p.info.Defs {
		switch obj := obj.(type) {
		case *types2.Var:
			if obj.IsField() && obj.Exported() {
				exported[obj.Name()] = true
			}
		case *types2.Func:
			if obj.Exported() && obj.Signature().Recv() != nil {
				exported[obj.Name()] = true
			}
		}
	}
	for name := range p.ifaceMeths {
		if !exported[syntax.ExportedName(name)] {
			continue
		}
		c := name + "_"
		for _, obj := range p.info.Defs {
			if fn, ok := obj.(*types2.Func); ok && fn.Name() == name && fn.Signature().Recv() != nil {
				p.renamed[fn] = c
			}
		}
		delete(p.ifaceMeths, name)
		p.ifaceMeths[c] = true
	}
}

// planTypeParams renames the type parameters named like a package-level
// type's new name (coder is Coder): in a receiver, a type's name would
// declare methods of that instantiation only.
func (p *porter) planTypeParams() {
	p.planIfaceMethods()
	types := map[string]bool{}
	scope := p.pkg.Scope()
	for _, name := range scope.Names() {
		if tn, ok := scope.Lookup(name).(*types2.TypeName); ok {
			if c, ok := p.renamed[tn]; ok {
				types[c] = true
			} else {
				types[name] = true
			}
		}
	}
	for _, obj := range p.info.Defs {
		if tn, ok := obj.(*types2.TypeName); ok {
			if _, isParam := tn.Type().(*types2.TypeParam); isParam && types[tn.Name()] {
				p.renamed[tn] = tn.Name() + "_"
			}
		}
	}
}

func (p *porter) planMethods(named *types2.Named) {
	names := map[string]bool{}
	for i := range named.NumMethods() {
		names[named.Method(i).Name()] = true
	}
	for i := range named.NumMethods() {
		m := named.Method(i)
		if !m.Exported() {
			continue
		}
		c := lowerCamel(m.Name())
		if glossKeywords[c] {
			c = m.Name() // FileMode.Type keeps its Go name: type is a keyword
		}
		if names[c] {
			// The unexported method gives way: bufio's Reset and reset are
			// reset and resetImpl.
			for i := range named.NumMethods() {
				if other := named.Method(i); other.Name() == c {
					if _, done := p.renamed[other]; !done && !names[c+"Impl"] {
						p.renamed[other] = c + "Impl"
					}
				}
			}
		}
		p.renamed[m] = c
		p.pubMeths[p.baseName(named)+"."+c] = true
	}
	// So does one named like an exported method that embedding promotes
	// (asm's Input.line and the Line of its Stack): the forwarder of the
	// promoted method takes the name.
	if st, ok := named.Underlying().(*types2.Struct); ok {
		for _, cand := range promotedCandidates(st, 0) {
			if !isExportedName(cand) || names[cand] {
				continue
			}
			c := lowerCamel(cand)
			if !names[c] {
				continue
			}
			for i := range named.NumMethods() {
				if other := named.Method(i); other.Name() == c {
					if _, done := p.renamed[other]; !done && !names[c+"Impl"] {
						p.renamed[other] = c + "Impl"
					}
				}
			}
		}
	}
}

func (p *porter) planFields(st *types2.Struct, methodNames map[string]bool) {
	for i := range st.NumFields() {
		f := st.Field(i)
		if f.Embedded() {
			if portKeepEmbedding() {
				// Still embedded: named by its type, which may be renamed
				// (stmt is StmtImpl).
				t := f.Type()
				if ptr, ok := t.(*types2.Pointer); ok {
					t = ptr.Elem()
				}
				if named, ok := types2.Unalias(t).(*types2.Named); ok {
					if c, ok := p.renamed[named.Obj()]; ok && c != f.Name() {
						p.renamed[f] = c
					}
				}
				continue
			}
			// Named by embeddedFields; its uses (keys, selections) follow.
			if n := embeddedName(f); n != f.Name() {
				p.renamed[f] = n
			}
			continue
		}
		if !f.Exported() && methodNames[f.Name()] {
			// go/types's Builtin has a field id and the promoted method
			// Id, which Gloss would both write id.
			p.renamed[f] = f.Name() + "_"
		}
		if f.Exported() {
			if c := lowerCamel(f.Name()); methodNames[c] {
				p.note(f.Pos(), "field %s: %s is a method; it keeps its Go name", f.Name(), c)
			} else if glossKeywords[c] {
				p.note(f.Pos(), "field %s: %s is a keyword in Gloss; it keeps its Go name", f.Name(), c)
			} else {
				p.renamed[f] = c
			}
		}
		if s, ok := f.Type().Underlying().(*types2.Struct); ok {
			p.planFields(s, nil) // an anonymous struct's fields
		}
	}
}

// newName returns the Gloss spelling of the name n referring to obj.
func (p *porter) newName(n *syntax.Name, obj types2.Object) (string, bool) {
	if p.promotedClash[n] {
		// An exported member promoted through embedding whose Gloss name
		// is the struct's own member's (ElfShdr's link and Section64's
		// Link) keeps its Go name.
		return "", false
	}
	if c, ok := p.renamed[obj]; ok {
		return c, true
	}
	if v, ok := obj.(*types2.Var); ok && v.Embedded() && portKeepEmbedding() {
		// A kept embedded field is named by its type, which may be
		// renamed (object is ObjectImpl).
		t := v.Type()
		if ptr, ok := t.(*types2.Pointer); ok {
			t = ptr.Elem()
		}
		if named, ok := types2.Unalias(t).(*types2.Named); ok {
			if c, ok := p.renamed[named.Obj()]; ok {
				return c, true
			}
		}
		return "", false
	}

	// A field or method of an instance of a generic type is its
	// origin's: w.todo of a *Work[T] is renamed as Work's field is.
	switch o := obj.(type) {
	case *types2.Var:
		if c, ok := p.renamed[o.Origin()]; ok {
			return c, true
		}
	case *types2.Func:
		if c, ok := p.renamed[o.Origin()]; ok {
			return c, true
		}
	}
	if obj.Pkg() == nil || obj.Pkg() == p.pkg || !obj.Exported() || portBase {
		// (The base layer spells other packages' names as Go does.)
		return "", false
	}
	if v, ok := obj.(*types2.Var); ok && v.Embedded() {
		if portKeepEmbedding() {
			return "", false // named by its type, as written
		}
		return embeddedName(v), true // as embeddedFields names it
	}
	// Another package's name is spelled lowerCamel even if initialism-led
	// (io.eof): the checker finds EOF or Eof. A name that would be a
	// keyword (reflect's v.Type()) keeps its Go spelling.
	if glossKeywords[plainLowerCamel(obj.Name())] {
		return "", false
	}
	switch obj := obj.(type) {
	case *types2.Func, *types2.Const:
		return plainLowerCamel(obj.Name()), true
	case *types2.Var:
		return plainLowerCamel(obj.Name()), true // a variable or field of another package
	}
	return "", false
}

// port translates one file.
func (p *porter) port(f *portFile) ([]byte, error) {
	// The names this file gives its imports, for spelling types.
	p.pkgNames = map[string]string{}
	for _, d := range f.ast.DeclList {
		if id, ok := d.(*syntax.ImportDecl); ok && id.LocalPkgName != nil && id.Path != nil {
			if path, err := strconv.Unquote(id.Path.Value); err == nil {
				p.pkgNames[path] = id.LocalPkgName.Value
			}
		}
	}
	src, err := p.renamePass(f)
	if err != nil {
		return nil, err
	}
	src = replaceWords(src, map[string]string{"func": "fn"})
	src, err = p.pubPass(f.name, src)
	if err != nil {
		return nil, err
	}
	if os.Getenv("GLOSSPORTDEBUG") != "" {
		fmt.Fprintf(os.Stderr, "---- %s after renaming:\n%s", f.name, src)
	}
	src = replaceWords(src, map[string]string{"func": "fn"})
	src, err = fixSourceMode(f.name, src, &packageInfo{variants: map[string][]string{}, types: map[string]syntax.Expr{}}, true)
	if err != nil {
		return nil, fmt.Errorf("fix: %v", err)
	}
	if os.Getenv("GLOSSPORTDEBUG") != "" {
		fmt.Fprintf(os.Stderr, "---- %s after fix:\n%s", f.name, src)
	}
	src, err = fixTourSource(f.name, src)
	if err != nil {
		return nil, err
	}
	if portBase {
		// The base layer keeps its directives and build constraints:
		// its files are for all of Gloss's targets.
		return p.keepSymbols(f, src), nil
	}
	if p.osFiles[f.name] {
		return dropLinknames(src), nil // its constraint stays
	}
	return dropLinknames(dropBuildConstraints(src)), nil
}

// parenTerms parenthesizes the terms of the type set A | B (a constraint)
// that start with a type constructor: Gloss reads []byte | string as a
// slice of the union byte | string, so it is ([]byte) | string.
func (p *porter) parenTerms(x *fixer, e syntax.Expr) {
	op, ok := e.(*syntax.Operation)
	if !ok || op.Op != syntax.Or || op.Y == nil || p.handled[op] {
		return
	}
	p.handled[op] = true
	var terms []syntax.Expr
	var flat func(e syntax.Expr)
	flat = func(e syntax.Expr) {
		if o, ok := e.(*syntax.Operation); ok && o.Op == syntax.Or && o.Y != nil {
			flat(o.X)
			flat(o.Y)
			return
		}
		terms = append(terms, e)
	}
	flat(op)
	for _, t := range terms {
		if o, ok := t.(*syntax.Operation); ok && o.Op == syntax.Tilde && o.Y == nil {
			t = o.X
		}
		switch t := t.(type) {
		case *syntax.SliceType, *syntax.ArrayType, *syntax.MapType, *syntax.ChanType:
		case *syntax.Operation:
			if t.Op != syntax.Mul || t.Y != nil {
				continue
			}
		default:
			continue
		}
		s, e := x.off(syntax.StartPos(t)), x.end(t)
		x.replace(s, s, "(")
		p.late = append(p.late, edit{e, e, ")"})
	}
}

// keepSymbols keeps the symbol names of the package-level functions and
// variables of f that are renamed because their names are Gloss keywords
// (maps's clone is clone_), as other packages and assembly reach them by
// name: a //go:linkname directive of the old name names the new one, and
// one is added where there is none.
func (p *porter) keepSymbols(f *portFile, src []byte) []byte {
	var objs []types2.Object
	for obj := range p.renamed {
		if obj.Parent() != p.pkg.Scope() || obj.Pos().Base().Filename() != f.name {
			continue
		}
		switch obj := obj.(type) {
		case *types2.Func:
			if obj.Signature().TypeParams().Len() == 0 { // (a generic one has no symbol of its name)
				objs = append(objs, obj)
			}
		case *types2.Var:
			objs = append(objs, obj)
		}
	}
	sort.Slice(objs, func(i, j int) bool { return objs[i].Name() < objs[j].Name() })
	for _, obj := range objs {
		old, c := obj.Name(), p.renamed[obj]
		directive := regexp.MustCompile(`(?m)^//go:linkname ` + regexp.QuoteMeta(old) + `\b`)
		if directive.Match(src) {
			src = directive.ReplaceAll(src, []byte("//go:linkname "+c))
			continue
		}
		kw := "fn"
		if _, ok := obj.(*types2.Var); ok {
			kw = "var"
		}
		decl := regexp.MustCompile(`(?m)^` + kw + ` ` + regexp.QuoteMeta(c) + `\b`)
		loc := decl.FindIndex(src)
		if loc == nil {
			p.note(obj.Pos(), "%s: renamed %s, which keeps its symbol name only by hand", old, c)
			continue
		}
		line := "//go:linkname " + c + " " + p.pkg.Path() + "." + old + "\n"
		src = append(src[:loc[0]:loc[0]], append([]byte(line), src[loc[0]:]...)...)
		if !regexp.MustCompile(`"unsafe"`).Match(src) {
			if pkg := regexp.MustCompile(`(?m)^package \w+\n`).FindIndex(src); pkg != nil {
				src = append(src[:pkg[1]:pkg[1]], append([]byte("\nimport \"unsafe\" as _\n"), src[pkg[1]:]...)...)
			}
		}
	}
	return src
}

// shameNote matches Go's notes on functions that other modules reach with
// //go:linkname, which don't apply to Gloss.
var shameNote = regexp.MustCompile(`// \w+ should be an internal detail,\n(?://.*\n)*?//go:linkname \w+\n\n?`)

// pushLinkname matches a //go:linkname directive that only exports a name.
var pushLinkname = regexp.MustCompile(`(?m)^//go:linkname \w+\n`)

// dropLinknames removes the //go:linkname directives that make a function
// reachable from other modules, and their notes.
func dropLinknames(src []byte) []byte {
	src = pushLinkname.ReplaceAll(shameNote.ReplaceAll(src, nil), nil)
	// //go:linkname f pkg.f on a function with a body defines pkg.f: a
	// Gloss package mustn't (Go's pkg defines it too).
	var stubs []string
	src = namedPush.ReplaceAllFunc(src, func(m []byte) []byte {
		stubs = append(stubs, strings.Fields(string(m))[1])
		return m[bytes.IndexByte(m, '\n')+1:]
	})
	// The bodyless stubs the directives named (badSetPath for
	// net/url.(*URL).setPath) go too.
	for _, name := range stubs {
		stub := regexp.MustCompile(`(?m)^(?://.*\n)*fn ` + regexp.QuoteMeta(name) + `\(.*\)[^{\n]*\n`)
		src = stub.ReplaceAll(src, nil)
	}
	return src
}

// namedPush matches a //go:linkname directive naming another symbol, on
// a function with a body.
var namedPush = regexp.MustCompile(`(?m)^//go:linkname \w+ \S+\n(?://.*\n)*(?:pub )?fn [^\n]*\{`)

// dropBuildConstraints removes the //go:build lines: port chose the files
// for one configuration, which the Gloss package is.
func dropBuildConstraints(src []byte) []byte {
	var out [][]byte
	lines := bytes.Split(src, []byte("\n"))
	for i := 0; i < len(lines); i++ {
		if bytes.HasPrefix(lines[i], []byte("//go:build ")) {
			if i+1 < len(lines) && len(bytes.TrimSpace(lines[i+1])) == 0 {
				i++ // and the blank line after it
			}
			continue
		}
		out = append(out, lines[i])
	}
	return bytes.Join(out, []byte("\n"))
}

// renamePass renames, rewrites pointers and gives iota constants their
// values.
func (p *porter) renamePass(f *portFile) ([]byte, error) {
	p.needSys = false
	p.promotedClash = map[*syntax.Name]bool{}
	if portKeepEmbedding() {
		syntax.Inspect(f.ast, func(n syntax.Node) bool {
			sel, ok := n.(*syntax.SelectorExpr)
			if !ok {
				return true
			}
			s := p.info.Selections[sel]
			if s == nil || len(s.Index()) < 2 || !s.Obj().Exported() {
				return true
			}
			c := lowerCamel(s.Obj().Name())
			t := s.Recv()
			if ptr, ok := t.Underlying().(*types2.Pointer); ok {
				t = ptr.Elem()
			}
			// The struct's own members (depth 0) named c.
			if obj, index, _ := types2.LookupFieldOrMethod(t, true, s.Obj().Pkg(), c); obj != nil && len(index) == 1 {
				p.promotedClash[sel.Sel] = true
			} else if obj, index, _ := types2.LookupFieldOrMethod(t, true, p.pkg, c); obj != nil && len(index) == 1 {
				p.promotedClash[sel.Sel] = true
			}
			return true
		})
	}
	// gloss/sys is sys, or glosssys if the file imports another sys
	// (cmd/internal/sys).
	// (In any file of the package: methods move between files.)
	p.glossSys = "sys"
	for _, pf := range p.files {
		for _, d := range pf.ast.DeclList {
			if id, ok := d.(*syntax.ImportDecl); ok && id.Path != nil && id.Path.Value != `"gloss/sys"` && (strings.HasSuffix(id.Path.Value, `/sys"`) || id.LocalPkgName != nil && id.LocalPkgName.Value == "sys") {
				p.glossSys = "glosssys"
			}
		}
	}
	p.closers = map[int]int{}
	x := newFixer(f.src)
	p.exportedIfaces = map[*syntax.InterfaceType]bool{}
	for _, d := range f.ast.DeclList {
		if td, ok := d.(*syntax.TypeDecl); ok && isExportedName(td.Name.Value) {
			if it, ok := td.Type.(*syntax.InterfaceType); ok {
				p.exportedIfaces[it] = true
			}
		}
	}
	p.pkgUses = map[string]int{}
	// Renamed imports are written import "path" as name in Gloss, and
	// dot imports import "path" as *.
	for _, d := range f.ast.DeclList {
		id, ok := d.(*syntax.ImportDecl)
		if !ok || id.Path == nil || id.LocalPkgName == nil {
			continue
		}
		name := id.LocalPkgName.Value
		if name == "." {
			name = "*"
		}
		start := x.off(id.LocalPkgName.Pos())
		end := x.off(id.Path.Pos()) + len(id.Path.Value)
		x.replace(start, end, id.Path.Value+" as "+name)
	}
	syntax.Inspect(f.ast, func(n syntax.Node) bool {
		if id, ok := n.(*syntax.Name); ok {
			if pn, ok := p.info.Uses[id].(*types2.PkgName); ok {
				p.pkgUses[pn.Imported().Path()]++
			}
		}
		return true
	})
	// The aliases whose targets take their names.
	for _, d := range f.ast.DeclList {
		if td, ok := d.(*syntax.TypeDecl); ok && td.Alias {
			if tn, ok := p.info.Defs[td.Name].(*types2.TypeName); ok && p.dropAliases[tn] {
				start := x.lineStart(x.off(td.Name.Pos()))
				end := x.lineEnd(x.end(td.Type)) + 1
				if td.Group == nil {
					// type X = y: the whole declaration
					start = x.lineStart(x.off(td.Pos()))
				}
				x.replace(start, end, "")
				p.handled[td] = true
			}
		}
	}
	// (*p)[i] and (*p)[i:j] of pointers to arrays.
	p.derefIndex = map[*syntax.Operation]bool{}
	syntax.Inspect(f.ast, func(n syntax.Node) bool {
		var e syntax.Expr
		switch n := n.(type) {
		case *syntax.IndexExpr:
			e = n.X
		case *syntax.SliceExpr:
			e = n.X
		}
		if d, ok := syntax.Unparen(e).(*syntax.Operation); ok && d.Op == syntax.Mul && d.Y == nil {
			if tv, ok := p.info.Types[d]; ok && !tv.IsType() {
				if _, isArray := tv.Type.Underlying().(*types2.Array); isArray {
					p.derefIndex[d] = true
				}
			}
		}
		return true
	})
	// The function literals in function declarations.
	inFuncDecl := map[*syntax.FuncLit]bool{}
	for _, d := range f.ast.DeclList {
		if fd, ok := d.(*syntax.FuncDecl); ok && fd.Body != nil {
			syntax.Inspect(fd.Body, func(n syntax.Node) bool {
				if fl, ok := n.(*syntax.FuncLit); ok {
					inFuncDecl[fl] = true
				}
				return true
			})
		}
	}
	syntax.Inspect(f.ast, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.Name:
			obj := p.info.Defs[n]
			if v, ok := obj.(*types2.Var); ok && v.Embedded() {
				// The type of an embedded field (which embeddedFields
				// names) is its own name's use.
				obj = p.info.Uses[n]
			}
			if obj == nil {
				obj = p.info.Uses[n]
			}
			if obj == nil {
				return true
			}
			if c, ok := p.copies[obj]; ok && p.info.Uses[n] == obj {
				o := x.off(n.Pos())
				x.replace(o, o+len(n.Value), c)
				return true
			}
			if p.keepRefs[obj] && p.info.Uses[n] == obj {
				return true
			}
			if c, ok := p.newName(n, obj); ok {
				if p.info.Uses[n] == obj && p.shadowed(n, c, obj) {
					// A local named c hides it here: keep the Go name,
					// which Gloss also resolves.
					return true
				}
				o := x.off(n.Pos())
				x.replace(o, o+len(n.Value), c)
			}
		case *syntax.BasicLit:
			if n.Kind == syntax.StringLit && strings.HasPrefix(n.Value, "`") && strings.Contains(n.Value, "${") {
				// A raw string with ${ would be a template literal: \${
				// stands for ${.
				o := x.off(n.Pos())
				for i := 0; i+1 < len(n.Value); i++ {
					if n.Value[i] == '$' && n.Value[i+1] == '{' {
						x.replace(o+i, o+i, "\\")
					}
				}
			}
		case *syntax.TypeDecl:
			for _, tp := range n.TParamList {
				p.parenTerms(x, tp.Type)
			}
		case *syntax.FuncDecl:
			for _, tp := range n.TParamList {
				p.parenTerms(x, tp.Type)
			}
			if n.Body != nil && !portBase { // (the base layer's parameters are Go's, variables)
				p.copyChangedParams(x, n.Recv, n.Type, n.Body)
				// (Locals and variables whose address is taken stay as
				// they are: Gloss v1 has &x of any variable. refLocals
				// and refVars made them Refs before v1.)
			}
		case *syntax.FuncLit:
			if !portBase {
				p.copyChangedParams(x, nil, n.Type, n.Body)
			}
		case *syntax.Operation:
			if !p.handled[n] && !portBase {
				p.operation(x, n)
			}
		case *syntax.AssignStmt:
			if !portBase {
				p.derefAssign(x, n)
			}
		case *syntax.ReturnStmt:
			if !portBase {
				p.returnAddr(x, n)
			}
		case *syntax.CompositeLit:
			if !portBase {
				p.listLit(x, n)
			}
		case *syntax.SelectorExpr:
			if p.sysName(x, n) || p.compatCall(x, n) {
				return false
			}
			p.promoted(x, n)
		case *syntax.StructType:
			p.pubFields(x, n)
			p.embeddedFields(x, n)
		case *syntax.InterfaceType:
			if !p.exportedIfaces[n] && !portBase {
				p.pubMethods(x, n)
			}
			for _, f := range n.MethodList {
				if f.Name == nil {
					p.parenTerms(x, f.Type)
				}
			}
		case *syntax.BranchStmt:
			if (n.Tok == syntax.Goto || n.Tok == syntax.Fallthrough) && !portBase {
				p.note(n.Pos(), "%s: rewrite with labeled break/continue or a list of cases", n.Tok)
			}
		case *syntax.ConstDecl:
			if !portBase { // (the base layer keeps iota)
				p.constValues(x, n)
			}
		case *syntax.CallExpr:
			p.fieldCall(x, n)
			if tv, ok := p.info.Types[n.Fun]; ok && tv.IsType() && len(n.ArgList) == 1 {
				switch tv.Type.Underlying().(type) {
				case *types2.Struct:
					// S(v) converts: cast(S)(v) (S(v) would construct an
					// S). ((*T)(p) converts in Gloss as in Go.)
					// (In parentheses: cast(T) x.m() would cast x.m().)
					o := x.off(syntax.StartPos(n.Fun))
					if _, paren := n.Fun.(*syntax.ParenExpr); paren {
						x.replace(o, o, "(cast")
					} else {
						x.replace(o, o, "(cast(")
						e := x.end(n.Fun)
						p.late = append(p.late, edit{e, e, ")"})
					}
					ce := x.end(n)
					p.late = append(p.late, edit{ce, ce, ")"})
				}
			}
			if id, ok := n.Fun.(*syntax.Name); ok && id.Value == "new" && p.info.Uses[id] == types2.Universe.Lookup("new") && len(n.ArgList) == 1 && !portBase {
				// new(T) of a named type is Ref(T()), T's zero value.
				if tv := p.info.Types[n.ArgList[0]]; tv.IsType() {
					if _, named := tv.Type.(*types2.Named); named {
						o := x.off(id.Pos())
						x.replace(o, o+len("new"), "Ref")
						e := x.end(n.ArgList[0])
						x.replace(e, e, "()")
						return true
					}
				}
				if tv := p.info.Types[n.ArgList[0]]; tv.IsType() {
					if _, isPtr := tv.Type.(*types2.Pointer); isPtr {
						// new(*T) is a pointer to a nil *T: &(*T)(nil).
						x.replace(x.off(id.Pos()), x.end(n), "&("+p.typeText(tv.Type)+")(nil)")
						return false
					}
					// new(T) of an unnamed type is Ref[T](zero).
					zero := p.zeroText(tv.Type)
					if _, array := tv.Type.(*types2.Array); array {
						zero = "[]"
					}
					x.replace(x.off(id.Pos()), x.end(n), "Ref["+p.typeText(tv.Type)+"]("+zero+")")
					return false
				}
				if tv := p.info.Types[n.ArgList[0]]; !tv.IsType() {
					// new(v) is Ref(v)
					o := x.off(id.Pos())
					x.replace(o, o+len("new"), "Ref")
					return true
				}
				p.note(n.Pos(), "new: use Ref(T()) or a Ref of a value")
			}
		}
		return true
	})
	for name, tv := range p.info.Types {
		if b := tv.Type; b != nil && name.Pos().Base().Filename() == f.name && !portBase {
			if basic, ok := b.(*types2.Basic); ok && basic.Kind() == types2.Uintptr && tv.IsType() {
				// Gloss has no uintptr: gloss/sys names Go's.
				if n, ok := name.(*syntax.Name); ok && n.Value == "uintptr" {
					o := x.off(n.Pos())
					x.replace(o, o+len("uintptr"), p.glossSys+".Uintptr")
					p.needSys = true
				} else {
					p.note(name.Pos(), "uintptr: Gloss has none (use uint, or move the code to gloss/sys)")
				}
			}
		}
	}
	// (Closers are not deduplicated: two constructs may end at one
	// offset, each with its own ")".)
	for _, e := range p.late {
		x.edits = append(x.edits, e)
	}
	p.late = nil
	for o, n := range p.closers {
		x.replace(o, o, strings.Repeat("]", n))
	}
	p.closers = map[int]int{}
	p.forwardMethods(x, f)
	if p.needSys && !importsPath(f.ast, "gloss/sys") {
		o := x.lineEnd(x.off(f.ast.PkgName.Pos())) + 1
		if p.glossSys != "sys" {
			x.replace(o, o, "\nimport \"gloss/sys\" as "+p.glossSys+"\n")
		} else {
			x.replace(o, o, "\nimport \"gloss/sys\"\n")
		}
	}
	p.needSys = false
	p.dropUnusedImports(x, f)
	return x.apply()
}

// copyChangedParams gives the parameters (and receiver) of a function that
// its body assigns to a local copy, since Gloss parameters are immutable.
// The copy is named after the parameter with a trailing underscore, and
// the body uses it in place of the parameter.
func (p *porter) copyChangedParams(x *fixer, recv *syntax.Field, ftype *syntax.FuncType, body *syntax.BlockStmt) {
	params := map[types2.Object]bool{}
	fields := append([]*syntax.Field{recv}, ftype.ParamList...)
	for _, f := range fields {
		if f != nil && f.Name != nil {
			if obj := p.info.Defs[f.Name]; obj != nil {
				params[obj] = true
			}
		}
	}
	changed := map[types2.Object]bool{}
	var lhs func(e syntax.Expr)
	lhs = func(e syntax.Expr) {
		switch e := syntax.Unparen(e).(type) {
		case *syntax.ListExpr:
			for _, l := range e.ElemList {
				lhs(l)
			}
		case *syntax.Name:
			if obj := p.info.Uses[e]; params[obj] {
				changed[obj] = true
			}
		case *syntax.SelectorExpr, *syntax.IndexExpr:
			// p.f = v and p[i] = v change a parameter p that holds a
			// struct or array (not one that refers to it).
			root := e
			for {
				switch r := syntax.Unparen(root).(type) {
				case *syntax.SelectorExpr:
					if t := p.info.Types[r.X].Type; t != nil {
						if _, isStruct := t.Underlying().(*types2.Struct); !isStruct {
							return
						}
					}
					root = r.X
					continue
				case *syntax.IndexExpr:
					if t := p.info.Types[r.X].Type; t != nil {
						if _, isArray := t.Underlying().(*types2.Array); !isArray {
							return
						}
					}
					root = r.X
					continue
				case *syntax.Name:
					if obj := p.info.Uses[r]; params[obj] {
						changed[obj] = true
					}
				}
				return
			}
		}
	}
	syntax.Inspect(body, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.AssignStmt:
			if n.Op != syntax.Def {
				lhs(n.Lhs)
			}
		case *syntax.CallExpr:
			// x.m() of a method with a pointer receiver changes x (Gloss:
			// a Ref receiver can't be called on a parameter).
			if sel, ok := syntax.Unparen(n.Fun).(*syntax.SelectorExpr); ok {
				if s := p.info.Selections[sel]; s != nil && s.Kind() == types2.MethodVal {
					if sig, ok := s.Obj().Type().(*types2.Signature); ok && sig.Recv() != nil {
						if _, ptrRecv := sig.Recv().Type().(*types2.Pointer); ptrRecv {
							if _, xPtr := s.Recv().Underlying().(*types2.Pointer); !xPtr {
								lhs(sel.X)
							}
						}
					}
				}
			}
		case *syntax.RangeClause:
			if !n.Def && n.Lhs != nil {
				lhs(n.Lhs)
			}
		}
		return true
	})
	// Parameters whose address is taken are copied too: &p of the copy.
	syntax.Inspect(body, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Operation); ok && a.Op == syntax.And && a.Y == nil {
			lhs(a.X)
		}
		return true
	})
	if len(changed) == 0 {
		return
	}
	// The names the function declares, which a copy mustn't hide.
	taken := map[string]bool{}
	for _, f := range append(fields, ftype.ResultList...) {
		if f != nil && f.Name != nil {
			taken[f.Name.Value] = true
		}
	}
	syntax.Inspect(body, func(n syntax.Node) bool {
		if nm, ok := n.(*syntax.Name); ok && p.info.Defs[nm] != nil {
			taken[nm.Value] = true
		}
		return true
	})
	var decls strings.Builder
	for _, f := range fields {
		if f == nil || f.Name == nil {
			continue
		}
		obj := p.info.Defs[f.Name]
		if !changed[obj] {
			continue
		}
		pname := f.Name.Value
		if r, ok := p.renamed[obj]; ok {
			pname = r // fn is fn_
		}
		c := pname + "_"
		for taken[c] {
			c += "_" // a result may be named ptr_ already
		}
		taken[c] = true
		p.copies[obj] = c
		fmt.Fprintf(&decls, "\n\t%s := %s", c, pname)
	}
	o := x.off(body.Pos()) + 1 // after {
	if len(body.List) > 0 && body.List[0].Pos().Line() == body.Pos().Line() {
		// { return f(p) } on one line: the copies end their statements.
		decls.WriteString("\n\t")
	}
	x.replace(o, o, decls.String())
}

// embeddedName returns the name of the field that the embedded field f
// becomes: its type's name, lower camel (fmtFlags, reader).
func embeddedName(f *types2.Var) string {
	name := safeFieldName(lowerCamel(f.Name()))
	if embeddedClash[f] {
		// A field of the struct has the name (LabeledStmt's Stmt and
		// embedded stmt).
		return name + "Embed"
	}
	// A field named like a method it promotes (an embedded error's
	// Error) is name_, so that the method can be forwarded.
	t := f.Type()
	if ptr, ok := t.(*types2.Pointer); ok {
		t = ptr.Elem()
	}
	var methods []*types2.Func
	if named, ok := t.(*types2.Named); ok {
		for i := range named.NumMethods() {
			methods = append(methods, named.Method(i))
		}
	}
	if it, ok := t.Underlying().(*types2.Interface); ok {
		for i := range it.NumMethods() {
			methods = append(methods, it.Method(i))
		}
	}
	for _, m := range methods {
		if m.Exported() && lowerCamel(m.Name()) == name {
			return name + "_"
		}
	}
	return name
}

// hasComplex reports whether the signature t mentions a complex type.
func hasComplex(t types2.Type) bool {
	return strings.Contains(types2.TypeString(t, nil), "complex")
}

// hasExportedMembers reports whether the type t (or what it points to)
// has exported fields or methods.
func hasExportedMembers(t types2.Type) bool {
	if ptr, ok := t.(*types2.Pointer); ok {
		t = ptr.Elem()
	}
	if named, ok := t.(*types2.Named); ok {
		for i := range named.NumMethods() {
			if named.Method(i).Exported() {
				return true
			}
		}
	}
	switch u := t.Underlying().(type) {
	case *types2.Struct:
		for i := range u.NumFields() {
			if u.Field(i).Exported() || u.Field(i).Embedded() && hasExportedMembers(u.Field(i).Type()) {
				return true
			}
		}
	case *types2.Interface:
		for i := range u.NumMethods() {
			if u.Method(i).Exported() {
				return true
			}
		}
	}
	return false
}

// safeFieldName returns name, or name_ if it is a keyword (an embedded
// jsonopts.Struct is the field struct_).
func safeFieldName(name string) string {
	if glossKeywords[name] {
		return name + "_"
	}
	return name
}

// embeddedFields names the embedded fields of the struct: Gloss has no
// embedding. Selections promoted through them name them (promoted).
func (p *porter) embeddedFields(x *fixer, st *syntax.StructType) {
	if portKeepEmbedding() {
		return
	}
	for _, f := range st.FieldList {
		if f.Name != nil {
			continue
		}
		tv, ok := p.info.Types[f.Type]
		if !ok {
			continue
		}
		_ = tv
		// The field object is recorded for the embedded type's name, whose
		// type is renamed like a use of it.
		var obj *types2.Var
		syntax.Inspect(f.Type, func(n syntax.Node) bool {
			if id, ok := n.(*syntax.Name); ok && obj == nil {
				if v, ok := p.info.Defs[id].(*types2.Var); ok {
					obj = v
					t := v.Type()
					if ptr, ok := t.(*types2.Pointer); ok {
						t = ptr.Elem()
					}
					if named, ok := t.(*types2.Named); ok {
						if c, ok := p.renamed[named.Obj()]; ok {
							o := x.off(id.Pos())
							x.replace(o, o+len(id.Value), c)
						}
					}
				}
			}
			return obj == nil
		})
		name := lowerCamel(strings.TrimPrefix(syntax.String(f.Type), "*"))
		if i := strings.LastIndex(name, "."); i >= 0 {
			name = lowerCamel(name[i+1:])
		}
		name = safeFieldName(name)
		if obj != nil {
			name = embeddedName(obj)
		}
		prefix := name + " "
		if obj != nil && (obj.Exported() || hasExportedMembers(obj.Type())) {
			// (Go promotes an unexported type's exported members, which
			// other packages reach through the field.)
			prefix = "pub " + prefix
		}
		o := x.off(syntax.StartPos(f.Type))
		x.replace(o, o, prefix)
	}
}

// promoted rewrites a selection promoted through embedded fields to name
// them: x.plus is x.fmtFlags.plus when plus is a field of the embedded
// fmtFlags.
func (p *porter) promoted(x *fixer, sel *syntax.SelectorExpr) {
	if portKeepEmbedding() {
		return
	}
	s := p.info.Selections[sel]
	if s == nil || len(s.Index()) < 2 {
		return
	}
	var path []string
	t := s.Recv()
	for _, i := range s.Index()[:len(s.Index())-1] {
		if ptr, ok := t.Underlying().(*types2.Pointer); ok {
			t = ptr.Elem()
		}
		st, ok := t.Underlying().(*types2.Struct)
		if !ok {
			return
		}
		f := st.Field(i)
		if !f.Embedded() || f.Pkg() != nil && !p.ported(f.Pkg().Path()) {
			// (A Go type keeps its embedding: the selection is promoted
			// in Gloss too, from there.)
			break
		}
		path = append(path, embeddedName(f))
		t = f.Type()
	}
	if len(path) == 0 {
		return
	}
	e := x.end(sel.X)
	x.replace(e, e, "."+strings.Join(path, "."))
}

// ported reports whether the package of the import path is the package
// being ported or a Gloss port, whose embedded fields are named fields;
// not a Go package (or a facade aliasing one's types), whose embedding
// Gloss keeps.
func (p *porter) ported(path string) bool {
	if path == p.pkg.Path() {
		return true
	}
	if mapped, ok := portImportMap.mapped(path); ok {
		return mapped != ""
	}
	files, _ := filepath.Glob(filepath.Join(goroot(), "src", "gloss", "std", filepath.FromSlash(path), "*.gl"))
	for _, f := range files {
		if strings.HasSuffix(f, "_test.gl") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil || bytes.HasPrefix(b, []byte("// Code generated by misc/gloss/stdport/facade")) {
			return false
		}
		return true
	}
	return false
}

// forwardMethods writes, after each struct type with embedded fields, the
// methods that the embedding promoted, forwarding to the (now named)
// fields: Gloss has no embedding, and the methods may implement
// interfaces.
func (p *porter) forwardMethods(x *fixer, f *portFile) {
	if portKeepEmbedding() {
		return
	}
	added := map[string]bool{} // imports added
	for _, d := range f.ast.DeclList {
		td, ok := d.(*syntax.TypeDecl)
		if !ok {
			continue
		}
		tn, ok := p.info.Defs[td.Name].(*types2.TypeName)
		if !ok {
			continue
		}
		named, ok := tn.Type().(*types2.Named)
		if !ok {
			continue
		}
		if _, ok := named.Underlying().(*types2.Struct); !ok {
			continue
		}
		recvName := p.typeText(named)
		p.typePkgs = map[string]bool{}
		defer func() { p.typePkgs = nil }()
		var b strings.Builder
		seen := map[string]bool{}
		// The Gloss names the type's own methods and fields take.
		for i := range named.NumMethods() {
			m := named.Method(i)
			if r, ok := p.renamed[m]; ok {
				seen[r] = true // (line is lineImpl: Line is forwarded)
				continue
			}
			seen[m.Name()], seen[lowerCamel(m.Name())] = true, true
		}
		st := named.Underlying().(*types2.Struct)
		for i := range st.NumFields() {
			fl := st.Field(i)
			if fl.Embedded() {
				seen[embeddedName(fl)] = true
				continue
			}
			if r, ok := p.renamed[fl]; ok {
				seen[r] = true // (id is id_: the method Id is forwarded)
				continue
			}
			seen[fl.Name()], seen[lowerCamel(fl.Name())] = true, true
		}
		for _, cand := range promotedCandidates(st, 0) {
			if seen[cand] || seen[lowerCamel(cand)] {
				continue
			}
			seen[cand], seen[lowerCamel(cand)] = true, true
			obj, index, indirect := types2.LookupFieldOrMethod(named, true, p.pkg, cand)
			fn, ok := obj.(*types2.Func)
			if !ok || len(index) < 2 || hasComplex(fn.Type()) {
				continue // (Gloss has no complex numbers to forward)
			}
			{
				recv := recvName
				// A method of a pointer receiver reached without going
				// through a pointer needs a Ref receiver.
				if fsig := fn.Type().(*types2.Signature); fsig.Recv() != nil {
					if _, ptrRecv := fsig.Recv().Type().(*types2.Pointer); ptrRecv && !indirect {
						recv = "Ref[" + recvName + "]"
					}
				}
				// The path of named fields to the method.
				var path []string
				t := types2.Type(named)
				for _, idx := range index[:len(index)-1] {
					if ptr, ok := t.Underlying().(*types2.Pointer); ok {
						t = ptr.Elem()
					}
					st, ok := t.Underlying().(*types2.Struct)
					if !ok {
						break
					}
					fld := st.Field(idx)
					path = append(path, embeddedName(fld))
					t = fld.Type()
				}
				sig := fn.Type().(*types2.Signature)
				var params, args []string
				for j := range sig.Params().Len() {
					v := sig.Params().At(j)
					pname := fmt.Sprintf("a%d", j)
					ptype := p.typeText(v.Type())
					if sig.Variadic() && j == sig.Params().Len()-1 {
						ptype = "..." + p.typeText(v.Type().(*types2.Slice).Elem())
						pname += "..."
						params = append(params, fmt.Sprintf("a%d %s", j, ptype))
						args = append(args, pname)
						continue
					}
					params = append(params, pname+" "+ptype)
					args = append(args, pname)
				}
				var results []string
				for j := range sig.Results().Len() {
					results = append(results, p.typeText(sig.Results().At(j).Type()))
				}
				res := ""
				switch len(results) {
				case 0:
				case 1:
					res = " " + results[0]
				default:
					res = " (" + strings.Join(results, ", ") + ")"
				}
				name := fn.Name()
				if r, ok := p.renamed[fn]; ok && !fn.Exported() {
					name = r // clone is clone_
				}
				pub := "" // the pub pass marks the methods of exported names pub
				if fn.Exported() {
					if !glossKeywords[lowerCamel(name)] {
						name = lowerCamel(name)
					}
					p.pubMeths[p.baseName(named)+"."+name] = true
				}
				ret := ""
				if len(results) > 0 {
					ret = "return "
				}
				fmt.Fprintf(&b, "\n%sfn (r %s) %s(%s)%s { %sr.%s.%s(%s) }\n", pub, recv, name, strings.Join(params, ", "), res, ret, strings.Join(path, "."), name, strings.Join(args, ", "))
			}
		}
		if b.Len() > 0 {
			// Import the packages the methods' types name, in order.
			var paths []string
			for path := range p.typePkgs {
				paths = append(paths, path)
			}
			sort.Strings(paths)
			for _, path := range paths {
				if !importsPath(f.ast, path) && !added[path] {
					added[path] = true
					e := x.end(f.ast.PkgName)
					x.replace(e, e, "\n\nimport "+strconv.Quote(path))
				}
			}
			// After the line of the struct's closing brace, or of the
			// closing parenthesis of its type ( ... ) group.
			o := x.off(td.Type.Pos())
			for o < len(x.src) && x.src[o] != '{' {
				o++
			}
			e := x.lineEnd(x.match[o]) + 1
			if td.Group != nil {
				for _, d2 := range f.ast.DeclList {
					if td2, ok := d2.(*syntax.TypeDecl); ok && td2.Group == td.Group {
						g := x.off(td2.Pos())
						for g > 0 && x.src[g] != '(' {
							g--
						}
						if c, ok := x.match[g]; ok {
							e = x.lineEnd(c) + 1
						}
						break
					}
				}
			}
			x.replace(e, e, b.String())
		}
	}
}

// promotedCandidates returns the names of the methods of the embedded
// fields of st, to depth 4: the methods the embedding may promote.
func promotedCandidates(st *types2.Struct, depth int) []string {
	if depth > 4 {
		return nil
	}
	var names []string
	for i := range st.NumFields() {
		f := st.Field(i)
		if !f.Embedded() {
			continue
		}
		t := types2.Unalias(f.Type())
		if ptr, ok := t.(*types2.Pointer); ok {
			t = types2.Unalias(ptr.Elem())
		}
		if named, ok := t.(*types2.Named); ok {
			for j := range named.NumMethods() {
				names = append(names, named.Method(j).Name())
			}
		}
		switch u := t.Underlying().(type) {
		case *types2.Interface:
			for j := range u.NumMethods() {
				names = append(names, u.Method(j).Name())
			}
		case *types2.Struct:
			names = append(names, promotedCandidates(u, depth+1)...)
		}
	}
	return names
}

// pubMethods marks the exported methods of an interface pub (all methods
// of a pub interface are exported anyway).
func (p *porter) pubMethods(x *fixer, it *syntax.InterfaceType) {
	for _, m := range it.MethodList {
		if m.Name == nil {
			continue
		}
		if obj := p.info.Defs[m.Name]; obj != nil && obj.Exported() {
			o := x.off(m.Name.Pos())
			x.replace(o, o, "pub ")
		}
	}
}

// pubFields marks the struct's exported fields pub: Gloss exports a
// field only if it says so.
func (p *porter) pubFields(x *fixer, st *syntax.StructType) {
	var typ syntax.Expr
	for _, f := range st.FieldList {
		if f.Name == nil || f.Type == typ {
			continue // embedded, or a later name of a group (a, b T)
		}
		typ = f.Type
		if obj := p.info.Defs[f.Name]; obj != nil && obj.Exported() {
			o := x.off(f.Name.Pos())
			x.replace(o, o, "pub ")
		}
	}
}

// dropUnusedImports removes the imports that compat helpers made unused.
func (p *porter) dropUnusedImports(x *fixer, f *portFile) {
	for _, d := range f.ast.DeclList {
		id, ok := d.(*syntax.ImportDecl)
		if !ok || id.Path == nil || id.LocalPkgName != nil && (id.LocalPkgName.Value == "_" || id.LocalPkgName.Value == ".") {
			continue
		}
		path, err := unquote(id.Path.Value)
		if err != nil {
			continue
		}
		if n, ok := p.pkgUses[path]; ok && n <= 0 {
			start := x.lineStart(x.off(id.Path.Pos()))
			x.replace(start, x.lineEnd(x.off(id.Path.Pos()))+1, "")
		}
	}
}

// fieldCall parenthesizes the call of a function held by a field whose
// lower-camel name is also a method's: in Gloss, x.split(a) calls the
// method Split, and (x.split)(a) the function in the field split.
func (p *porter) fieldCall(x *fixer, call *syntax.CallExpr) {
	sel, ok := syntax.Unparen(call.Fun).(*syntax.SelectorExpr)
	if !ok || sel != call.Fun {
		return
	}
	s := p.info.Selections[sel]
	if s == nil || s.Kind() != types2.FieldVal {
		return
	}
	name := s.Obj().Name()
	exported := strings.ToUpper(name[:1]) + name[1:]
	if exported == name {
		return
	}
	if m, _, _ := types2.LookupFieldOrMethod(s.Recv(), true, p.pkg, exported); m != nil {
		if _, isMethod := m.(*types2.Func); isMethod {
			start := x.off(syntax.StartPos(sel))
			x.replace(start, start, "(")
			e := x.end(sel)
			x.replace(e, e, ")")
		}
	}
}

// compatCall rewrites a use of a Go API whose Gloss version differs
// (compatTable): its Gloss name, or a helper with Go's signature.
// sysPackages are Go's internal packages that Gloss reaches through
// gloss/sys, and the prefixes of their names there: bytealg.IndexByteString
// is sys.indexByteString, godebug.New sys.godebugNew, godebug.Setting
// sys.GodebugSetting.
var sysPackages = map[string]string{
	"internal/bytealg":     "",
	"internal/godebug":     "godebug",
	"internal/oserror":     "oserror",
	"internal/chacha8rand": "chacha8rand",
}

// sysName rewrites the selector pkg.Name of a package that Gloss reaches
// through gloss/sys, reporting whether it did.
func (p *porter) sysName(x *fixer, sel *syntax.SelectorExpr) bool {
	if len(portImportMap) > 0 || portBase {
		// The toolchain's translations (-importmap) and the base layer
		// use the internal packages as they are.
		return false
	}
	id, ok := sel.X.(*syntax.Name)
	if !ok {
		return false
	}
	pn, isPkg := p.info.Uses[id].(*types2.PkgName)
	if !isPkg {
		return false
	}
	prefix, ok := sysPackages[pn.Imported().Path()]
	if !ok {
		return false
	}
	name := sel.Sel.Value
	switch {
	case func() bool { _, ok := p.info.Uses[sel.Sel].(*types2.TypeName); return ok }():
		name = strings.ToUpper(prefix[:min(1, len(prefix))]) + prefix[min(1, len(prefix)):] + name
	case prefix == "":
		name = lowerCamel(name)
	default:
		name = prefix + name
	}
	x.replace(x.off(syntax.StartPos(sel)), x.end(sel), p.glossSys+"."+name)
	p.pkgUses[pn.Imported().Path()]--
	p.needSys = true
	return true
}

func (p *porter) compatCall(x *fixer, sel *syntax.SelectorExpr) bool {
	id, ok := sel.X.(*syntax.Name)
	if !ok {
		return false
	}
	if _, isPkg := p.info.Uses[id].(*types2.PkgName); !isPkg {
		return false
	}
	obj := p.info.Uses[sel.Sel]
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	key := obj.Pkg().Path() + "." + obj.Name()
	e, ok := compatTable[key]
	if !ok || portBase {
		return false
	}
	if !p.ported(obj.Pkg().Path()) {
		// No Gloss version yet (bytes): the Go package is used as it is.
		return false
	}
	if e.rename != "" {
		o := x.off(sel.Sel.Pos())
		x.replace(o, o+len(sel.Sel.Value), e.rename)
		return true
	}
	if e.sys != "" {
		x.replace(x.off(syntax.StartPos(sel)), x.end(sel), p.glossSys+"."+e.sys)
		p.pkgUses[p.info.Uses[id].(*types2.PkgName).Imported().Path()]--
		p.needSys = true
		return true
	}
	if p.compat == nil {
		p.compat = map[string]compatEntry{}
	}
	p.compat[key] = e
	x.replace(x.off(syntax.StartPos(sel)), x.end(sel), e.helper)
	p.pkgUses[p.info.Uses[id].(*types2.PkgName).Imported().Path()]--
	return true
}

// zeroText returns Gloss source for the zero value of t.
func (p *porter) zeroText(t types2.Type) string {
	if _, isParam := t.(*types2.TypeParam); isParam {
		return p.typeText(t) + "()"
	}
	switch u := t.Underlying().(type) {
	case *types2.Basic:
		if _, named := t.(*types2.Named); !named {
			switch {
			case u.Info()&types2.IsBoolean != 0:
				return "false"
			case u.Info()&types2.IsString != 0:
				return `""`
			case u.Info()&types2.IsNumeric != 0:
				return "0"
			}
		}
	case *types2.Pointer, *types2.Slice, *types2.Map, *types2.Chan, *types2.Signature, *types2.Interface:
		if _, named := t.(*types2.Named); !named {
			return "nil"
		}
	}
	return p.typeText(t) + "()"
}

// typeText returns Gloss source for the type t.
func (p *porter) typeText(t types2.Type) string {
	if named, ok := t.(*types2.Named); ok && named.Obj().Pkg() == p.pkg && named.TypeArgs().Len() == 0 {
		if c, ok := p.renamed[named.Obj()]; ok {
			return c
		}
	}
	// Spell the types that hold pointers the Gloss way.
	switch t := t.(type) {
	case *types2.Basic:
		if t.Kind() == types2.Uintptr && !portBase {
			p.needSys = true
			return p.glossSys + ".Uintptr"
		}
	case *types2.TypeParam:
		if c, ok := p.renamed[t.Obj()]; ok {
			return c
		}
	case *types2.Named:
		if t.TypeArgs().Len() > 0 {
			// T[A, B], its arguments spelled the Gloss way.
			name := t.Obj().Name()
			if c, ok := p.renamed[t.Obj()]; ok {
				name = c
			} else if pkg := t.Obj().Pkg(); pkg != nil && pkg != p.pkg {
				if p.typePkgs != nil {
					p.typePkgs[pkg.Path()] = true
				}
				name = p.pkgName(pkg) + "." + name
			}
			var args []string
			for i := range t.TypeArgs().Len() {
				args = append(args, p.typeText(t.TypeArgs().At(i)))
			}
			return name + "[" + strings.Join(args, ", ") + "]"
		}
	case *types2.Pointer:
		if portBase {
			return "*" + p.typeText(t.Elem())
		}
		return "Ref[" + p.typeText(t.Elem()) + "]"
	case *types2.Slice:
		return "[]" + p.typeText(t.Elem())
	case *types2.Array:
		return fmt.Sprintf("[%d]%s", t.Len(), p.typeText(t.Elem()))
	case *types2.Map:
		return "map[" + p.typeText(t.Key()) + "]" + p.typeText(t.Elem())
	}
	return types2.TypeString(t, func(pkg *types2.Package) string {
		if pkg == p.pkg {
			return ""
		}
		if p.typePkgs != nil {
			p.typePkgs[pkg.Path()] = true
		}
		return p.pkgName(pkg)
	})
}

// pkgName returns the name the current file knows pkg by: its import's
// alias (cryptobyte_asn1), or its name.
func (p *porter) pkgName(pkg *types2.Package) string {
	for _, path := range []string{pkg.Path(), strings.TrimPrefix(pkg.Path(), "vendor/")} {
		if n, ok := p.pkgNames[path]; ok && n != "_" && n != "." {
			return n
		}
	}
	return pkg.Name()
}

// listLit rewrites a composite literal of a named array or slice type,
// D{a, b}, as D([a, b]), and one whose type is elided, {a, b}, as [a, b]:
// in Gloss, T(a, b) constructs a struct.
func (p *porter) listLit(x *fixer, lit *syntax.CompositeLit) {
	tv, ok := p.info.Types[lit]
	if !ok {
		return
	}
	switch tv.Type.Underlying().(type) {
	case *types2.Array, *types2.Slice:
	case *types2.Map:
		if ptr, ok := tv.Type.Underlying().(*types2.Map).Elem().Underlying().(*types2.Pointer); ok {
			// map[K]*T{k: {...}} elides &T: Ref(T(...)).
			for _, e := range lit.ElemList {
				if kv, ok := e.(*syntax.KeyValueExpr); ok {
					if el, ok := kv.Value.(*syntax.CompositeLit); ok && el.Type == nil {
						o := x.off(el.Pos())
						x.replace(o, o, "Ref("+p.typeText(ptr.Elem()))
						end := x.off(el.Rbrace) + 1
						p.late = append(p.late, edit{end, end, ")"})
					}
				}
			}
		}
		// A literal of a named map type is a conversion of a map
		// literal: FuncMap({"a": a}).
		if _, named := tv.Type.(*types2.Named); named && lit.Type != nil {
			if _, isMap := lit.Type.(*syntax.MapType); !isMap {
				open := x.end(lit.Type)
				for open < len(x.src) && x.src[open] != '{' {
					open++
				}
				end := x.off(lit.Rbrace)
				x.replace(open, open+1, "({")
				x.replace(end, end+1, "})")
			}
		}
		return
	default:
		return
	}
	// Gloss list literals have no keys: drop the keys, and fill the gaps
	// they leave with zero values.
	var elem types2.Type
	switch t := tv.Type.Underlying().(type) {
	case *types2.Array:
		elem = t.Elem()
	case *types2.Slice:
		elem = t.Elem()
	}
	if ptr, ok := elem.Underlying().(*types2.Pointer); ok {
		// []*T{{...}} elides &T: Ref(T{...}).
		for _, e := range lit.ElemList {
			v := e
			if kv, ok := e.(*syntax.KeyValueExpr); ok {
				v = kv.Value
			}
			if el, ok := v.(*syntax.CompositeLit); ok && el.Type == nil {
				o := x.off(el.Pos())
				x.replace(o, o, "Ref("+p.typeText(ptr.Elem()))
				end := x.off(el.Rbrace) + 1
				p.late = append(p.late, edit{end, end, ")"})
			}
		}
	}
	if p.unorderedListLit(x, lit, tv.Type) {
		return
	}
	next := int64(0)
	for _, e := range lit.ElemList {
		kv, ok := e.(*syntax.KeyValueExpr)
		if !ok {
			next++
			continue
		}
		ktv := p.info.Types[kv.Key]
		k, exact := int64(-1), false
		if ktv.Value != nil {
			k, exact = constant.Int64Val(constant.ToInt(ktv.Value))
		}
		if !exact || k < next {
			p.note(kv.Pos(), "keyed list literal out of order: write the elements in order (Gloss list literals have no keys)")
			break
		}
		start := x.off(syntax.StartPos(kv.Key))
		fill := ""
		if k > next {
			z := p.zeroText(elem)
			fill = strings.Repeat(z+", ", int(k-next))
		}
		x.replace(start, x.off(syntax.StartPos(kv.Value)), fill)
		next = k + 1
	}
	switch lit.Type.(type) {
	case *syntax.ArrayType, *syntax.SliceType:
		return // the literal fixer writes []T([a, b])
	}
	open := x.off(lit.Pos())
	if lit.Type != nil {
		open = x.end(lit.Type)
	}
	for open < len(x.src) && x.src[open] != '{' {
		open++
	}
	end := x.off(lit.Rbrace)
	if lit.Type != nil {
		x.replace(open, open+1, "([")
		x.replace(end, end+1, "])")
	} else {
		x.replace(open, open+1, "[")
		x.replace(end, end+1, "]")
	}
}

// refLocals makes a local struct variable whose address is taken, and
// which is otherwise only used through its fields and methods, a Ref:
//
//	var b strings.Builder      b := Ref(strings.Builder())
//	f(&b)                      f(b)
//	b.writeString("x")         b.writeString("x")
//
// unorderedListLit rewrites the keyed list literal lit of type t whose
// keys are constants out of order as a function literal that makes the
// list and assigns its elements, reporting whether it did:
//
//	[...]T{b: y, a: x}    fn() [2]T { var a_ [2]T; a_[b] = y; a_[a] = x; return a_ }()
//
// (Gloss list literals have no keys; the elements' text stays in place.)
func (p *porter) unorderedListLit(x *fixer, lit *syntax.CompositeLit, t types2.Type) bool {
	next, max, ordered := int64(0), int64(-1), true
	for _, e := range lit.ElemList {
		kv, ok := e.(*syntax.KeyValueExpr)
		k := next
		if ok {
			ktv := p.info.Types[kv.Key]
			if ktv.Value == nil {
				return false
			}
			var exact bool
			k, exact = constant.Int64Val(constant.ToInt(ktv.Value))
			if !exact {
				return false
			}
			if k < next {
				ordered = false
			}
		}
		next = k + 1
		max = maxInt64(max, k)
	}
	if ordered || lit.Type == nil {
		return false
	}
	T := p.typeText(t)
	header := "fn() " + T + " {\n\tvar a_ " + T + "\n\t"
	if _, isSlice := t.Underlying().(*types2.Slice); isSlice {
		header = fmt.Sprintf("fn() %s {\n\ta_ := make(%s, %d)\n\t", T, T, max+1)
	}
	open := x.end(lit.Type)
	for open < len(x.src) && x.src[open] != '{' {
		open++
	}
	x.replace(x.off(syntax.StartPos(lit.Type)), open+1, header)
	next = 0
	for _, e := range lit.ElemList {
		v := e
		if kv, ok := e.(*syntax.KeyValueExpr); ok {
			ko := x.off(syntax.StartPos(kv.Key))
			x.replace(ko, ko, "a_[")
			colon := x.end(kv.Key)
			for colon < len(x.src) && x.src[colon] != ':' {
				colon++
			}
			x.replace(colon, colon+1, "] =")
			v = kv.Value
		} else {
			vo := x.off(syntax.StartPos(e))
			x.replace(vo, vo, fmt.Sprintf("a_[%d] = ", next))
		}
		next++
		// The comma after the element ends its statement.
		c := x.end(v)
		for c < len(x.src) && (x.src[c] == ' ' || x.src[c] == '\t') {
			c++
		}
		if c < len(x.src) && x.src[c] == ',' {
			x.replace(c, c+1, ";")
		}
	}
	rb := x.off(lit.Rbrace)
	x.replace(rb, rb+1, "\n\treturn a_\n}()")
	return true
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func (p *porter) refLocals(x *fixer, body *syntax.BlockStmt) {
	type local struct {
		decl  *syntax.VarDecl
		addrs []*syntax.Operation
		ok    bool
	}
	locals := map[types2.Object]*local{}
	syntax.Inspect(body, func(n syntax.Node) bool {
		if ds, ok := n.(*syntax.DeclStmt); ok {
			for _, d := range ds.DeclList {
				if vd, ok := d.(*syntax.VarDecl); ok && len(vd.NameList) == 1 && vd.Values == nil && vd.Type != nil {
					if obj := p.info.Defs[vd.NameList[0]]; obj != nil {
						if _, isStruct := obj.Type().Underlying().(*types2.Struct); isStruct {
							if _, named := obj.Type().(*types2.Named); named {
								locals[obj] = &local{decl: vd, ok: true}
							}
						}
					}
				}
			}
		}
		return true
	})
	if len(locals) == 0 {
		return
	}
	// Classify the uses: &x, x.f / x.m(), or other (which disqualifies x).
	var stack []syntax.Node
	syntax.Inspect(body, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		if name, ok := n.(*syntax.Name); ok {
			if l := locals[p.info.Uses[name]]; l != nil && len(stack) > 0 {
				switch parent := stack[len(stack)-1].(type) {
				case *syntax.Operation:
					if parent.Op == syntax.And && parent.Y == nil {
						l.addrs = append(l.addrs, parent)
					} else {
						l.ok = false
					}
				case *syntax.SelectorExpr:
					if parent.X != name {
						l.ok = false
					}
				default:
					l.ok = false
				}
			}
		}
		stack = append(stack, n)
		return true
	})
	for _, l := range locals {
		if !l.ok || len(l.addrs) == 0 {
			continue
		}
		name := l.decl.NameList[0]
		start := x.lineStart(x.off(name.Pos()))
		for start < len(x.src) && (x.src[start] == ' ' || x.src[start] == '\t') {
			start++
		}
		end := x.end(l.decl.Type)
		typ := x.text(l.decl.Type)
		if v, ok := p.info.Defs[name].(*types2.Var); ok {
			typ = p.typeText(v.Type()) // renamed, type parameters too
		}
		nameText := name.Value
		if v, ok := p.info.Defs[name].(*types2.Var); ok {
			nameText = p.localName(v, name.Value) // pub is pub_
		}
		x.replace(start, end, nameText+" := Ref("+typ+"())")
		if v, ok := p.info.Defs[name].(*types2.Var); ok {
			p.reffed[v] = true
		}
		for _, a := range l.addrs {
			p.handled[a] = true
			o := x.off(a.Pos())
			x.replace(o, o+1, "")
		}
	}
}

// sharedPlace reports whether e denotes a place that Gloss's & can make a
// Ref to: an element of a slice, a field of a value a pointer refers to,
// or an element or field of such a place (types2's sharedPlace).
func (p *porter) sharedPlace(e syntax.Expr) bool {
	switch e := syntax.Unparen(e).(type) {
	case *syntax.IndexExpr:
		t := p.info.Types[e.X].Type
		if t == nil {
			return false
		}
		switch u := t.Underlying().(type) {
		case *types2.Slice:
			return true
		case *types2.Pointer:
			_, isArray := u.Elem().Underlying().(*types2.Array)
			return isArray
		case *types2.Array:
			return p.sharedPlace(e.X)
		}
	case *syntax.SelectorExpr:
		if v, ok := p.info.Uses[e.Sel].(*types2.Var); ok && !v.IsField() && v.Pkg() != nil && v.Parent() == v.Pkg().Scope() {
			return true // another package's variable
		}
		s := p.info.Selections[e]
		if s == nil || s.Kind() != types2.FieldVal {
			return false
		}
		if s.Indirect() {
			return true
		}
		return p.sharedPlace(e.X)
	case *syntax.Operation:
		return e.Op == syntax.Mul && e.Y == nil
	case *syntax.Name:
		if v, ok := p.info.Uses[e].(*types2.Var); ok && v.Parent() == p.pkg.Scope() {
			return true // a package-level variable
		}
	}
	return false
}

// isDeref reports whether e is a pointer dereference *p (not a type *T).
// refView returns the type to view the pointer of the deref d through, if
// the pointee has a Get or Set method of its own that would hide the
// Ref's get and set: a Ref of its underlying type ("" if there is none).
func (p *porter) refView(d *syntax.Operation) string {
	tv, ok := p.info.Types[d]
	if !ok {
		return ""
	}
	named, ok := types2.Unalias(tv.Type).(*types2.Named)
	if !ok {
		return ""
	}
	for _, m := range []string{"Get", "Set", "get", "set"} {
		if obj, _, _ := types2.LookupFieldOrMethod(types2.NewPointer(named), true, p.pkg, m); obj != nil {
			if _, isMethod := obj.(*types2.Func); isMethod {
				return p.typeText(named.Underlying())
			}
		}
	}
	return ""
}

func (p *porter) isDeref(e syntax.Expr) (*syntax.Operation, bool) {
	d, ok := syntax.Unparen(e).(*syntax.Operation)
	if !ok || d.Op != syntax.Mul || d.Y != nil {
		return nil, false
	}
	if tv, ok := p.info.Types[d]; ok && tv.IsType() {
		return nil, false
	}
	return d, true
}

// exprText returns the source of e, with the name of a parameter's copy.
func (p *porter) exprText(x *fixer, e syntax.Expr) string {
	if n, ok := syntax.Unparen(e).(*syntax.Name); ok {
		if c, ok := p.copies[p.info.Uses[n]]; ok {
			return c
		}
	}
	return x.text(e)
}

// derefAssign rewrites *p = v as p.set(v), and *p op= v and *p++ as
// p.set(p.get() op v).
func (p *porter) derefAssign(x *fixer, n *syntax.AssignStmt) {
	if l, ok := n.Lhs.(*syntax.ListExpr); ok && n.Op == 0 {
		// *p, err = f() stays: Gloss v1 has Go's pointers.
		for _, e := range l.ElemList {
			if d, ok := p.isDeref(e); ok {
				p.handled[d] = true
			}
		}
		return
	}
	d, ok := p.isDeref(n.Lhs)
	if !ok || n.Op == syntax.Def {
		return
	}
	p.handled[d] = true
	ptr := p.exprText(x, d.X)
	if u := p.refView(d); u != "" {
		// T's own Set would hide set: *p = v stays (Gloss v1 has Go's
		// pointers).
		return
	}
	if u := p.refView(d); u != "" {
		p.needSys = true
		star := x.off(d.Pos())
		lhsEnd := x.end(n.Lhs)
		switch {
		case n.Rhs == nil:
			op := "+"
			if n.Op == syntax.Sub {
				op = "-"
			}
			x.replace(star, star+1, "sys.store(")
			x.replace(lhsEnd, x.lineEnd(lhsEnd), ", sys.deref("+ptr+") "+op+" 1)")
		case n.Op == 0:
			x.replace(star, star+1, "sys.store(")
			x.replace(lhsEnd, x.off(syntax.StartPos(n.Rhs)), ", ")
			e := x.end(n.Rhs)
			p.late = append(p.late, edit{e, e, ")"})
		default:
			x.replace(star, star+1, "sys.store(")
			x.replace(lhsEnd, x.off(syntax.StartPos(n.Rhs)), ", sys.deref("+ptr+") "+n.Op.String()+" (")
			e := x.end(n.Rhs)
			p.late = append(p.late, edit{e, e, "))"})
		}
		return
	}
	start := x.off(n.Pos())
	if lhsStart := x.off(syntax.StartPos(n.Lhs)); lhsStart < start {
		start = lhsStart
	}
	star := x.off(d.Pos())
	x.replace(star, star+1, "")
	lhsEnd := x.end(n.Lhs)
	if n.Rhs == nil {
		// *p++, *p--
		op := "+"
		if n.Op == syntax.Sub {
			op = "-"
		}
		x.replace(lhsEnd, x.lineEnd(lhsEnd), ".set("+ptr+".get() "+op+" 1)")
		return
	}
	rhsStart := x.off(syntax.StartPos(n.Rhs))
	if n.Op == 0 {
		x.replace(lhsEnd, rhsStart, ".set(")
		e := x.end(n.Rhs)
		p.late = append(p.late, edit{e, e, ")"})
		return
	}
	x.replace(lhsEnd, rhsStart, ".set("+ptr+".get() "+n.Op.String()+" (")
	e := x.end(n.Rhs)
	p.late = append(p.late, edit{e, e, "))"})
}

// returnAddr rewrites return &x, of a local variable x, as return Ref(x):
// nothing can observe x after the return, so a copy is the same.
func (p *porter) returnAddr(x *fixer, n *syntax.ReturnStmt) {
	if n.Results == nil {
		return
	}
	var results []syntax.Expr
	if l, ok := n.Results.(*syntax.ListExpr); ok {
		results = l.ElemList
	} else {
		results = []syntax.Expr{n.Results}
	}
	for _, r := range results {
		a, ok := syntax.Unparen(r).(*syntax.Operation)
		if !ok || a.Op != syntax.And || a.Y != nil || p.handled[a] {
			continue // (refLocals made a Ref of a local already)
		}
		if name, ok := syntax.Unparen(a.X).(*syntax.Name); ok {
			if v, ok := p.info.Uses[name].(*types2.Var); ok && !v.IsField() && v.Parent() != p.pkg.Scope() {
				p.handled[a] = true
				o := x.off(a.Pos())
				x.replace(o, o+1, "Ref(")
				e := x.end(a.X)
				x.replace(e, e, ")")
			}
		}
	}
}

// operation rewrites *T to Ref[T] and &T{...} to Ref(T{...}), and reports
// the other pointer operations.
func (p *porter) operation(x *fixer, n *syntax.Operation) {
	switch {
	case n.Op == syntax.Mul && n.Y == nil:
		if tv, ok := p.info.Types[n]; ok && tv.IsType() {
			// *T is Ref[T]. The closing brackets are counted per offset
			// (**T, *[]*T end at one offset; equal insertions there
			// would be one), and inserted at the end.
			if p.handled[n] {
				return // a type shared by several fields
			}
			p.handled[n] = true
			start := x.off(n.Pos())
			x.replace(start, start+1, "Ref[")
			p.closers[x.end(n.X)]++
		} else if p.derefIndex[n] {
			// (*p)[i] of a pointer to an array is p[i].
			start := x.off(n.Pos())
			x.replace(start, start+1, "")
		} else {
			// *p reads the Ref: p.get()
			start := x.off(n.Pos())
			e := x.end(n.X)
			if u := p.refView(n); u != "" {
				// T's own Get would hide get: *p stays (Gloss v1 has
				// Go's pointers).
				return
			}
			x.replace(start, start+1, "")
			x.replace(e, e, ".get()")
		}
	case n.Op == syntax.And && n.Y == nil:
		if p.sharedPlace(n.X) {
			return // Gloss's & makes a Ref to a field of a Ref or an element of a slice
		}
		if _, ok := syntax.Unparen(n.X).(*syntax.CompositeLit); ok {
			start := x.off(n.Pos())
			x.replace(start, start+1, "Ref(")
			e := x.end(n.X)
			x.replace(e, e, ")")
		}
		// Otherwise &x stays: Gloss v1 takes the address of any variable,
		// field or element.
	}
}

// constValues gives the constants of a group that uses iota (or repeats
// an earlier specification implicitly) their values.
func (p *porter) constValues(x *fixer, d *syntax.ConstDecl) {
	usesIota := d.Values == nil
	if d.Values != nil {
		syntax.Inspect(d.Values, func(n syntax.Node) bool {
			if id, ok := n.(*syntax.Name); ok && id.Value == "iota" {
				usesIota = true
			}
			return true
		})
	}
	if !usesIota {
		return
	}
	var vals []string
	var typ string
	for _, n := range d.NameList {
		c, ok := p.info.Defs[n].(*types2.Const)
		if !ok {
			return
		}
		v := c.Val().ExactString()
		if c.Val().Kind() == constant.Int {
			v = c.Val().String()
		}
		vals = append(vals, v)
		if b, ok := c.Type().(*types2.Basic); !ok || b.Info()&types2.IsUntyped == 0 {
			typ = types2.TypeString(c.Type(), func(pkg *types2.Package) string {
				if pkg == p.pkg {
					return ""
				}
				return pkg.Name()
			})
			if name, ok := c.Type().(*types2.Named); ok && name.Obj().Pkg() == p.pkg {
				if r, ok := p.renamed[name.Obj()]; ok {
					typ = r
				}
			}
		}
	}
	last := d.NameList[len(d.NameList)-1]
	start := x.end(last)
	end := start
	if d.Type != nil {
		end = x.end(d.Type)
	}
	if d.Values != nil {
		end = x.end(d.Values)
	}
	text := " = " + strings.Join(vals, ", ")
	if typ != "" {
		text = " " + typ + text
	}
	x.replace(start, end, text)
}

// pubPass marks the declarations of pub names pub, splitting groups that
// mix pub and other names.
func (p *porter) pubPass(name string, src []byte) ([]byte, error) {
	f, err := parseGloss(name, src)
	if err != nil {
		if os.Getenv("GLOSSPORTDEBUG") != "" {
			fmt.Fprintf(os.Stderr, "---- %s after renaming (bad):\n%s", name, src)
		}
		return nil, fmt.Errorf("after renaming: %v", err)
	}
	x := newFixer(src)
	isPub := func(d syntax.Decl) bool {
		switch d := d.(type) {
		case *syntax.FuncDecl:
			if d.Recv != nil {
				return d.Name.Value != "" && p.isPubMethod(d)
			}
			return p.pub[d.Name.Value]
		case *syntax.TypeDecl:
			return p.pub[d.Name.Value]
		case *syntax.ConstDecl:
			return p.pub[d.NameList[0].Value]
		case *syntax.VarDecl:
			return p.pub[d.NameList[0].Value]
		}
		return false
	}
	keyword := func(d syntax.Decl) string {
		switch d.(type) {
		case *syntax.ConstDecl:
			return "const"
		case *syntax.VarDecl:
			return "var"
		case *syntax.TypeDecl:
			return "type"
		}
		return "fn"
	}
	// kwOffset returns the offset of the keyword before the declaration
	// (or group) starting at off.
	kwOffset := func(off int, kw string) int {
		return bytes.LastIndex(src[:off], []byte(kw))
	}
	for i := 0; i < len(f.DeclList); i++ {
		d := f.DeclList[i]
		group := declGroup(d)
		if group == nil {
			if isPub(d) {
				o := kwOffset(x.off(d.Pos()), keyword(d))
				x.replace(o, o, "pub ")
			}
			continue
		}
		// The declarations of the group.
		j := i
		for j < len(f.DeclList) && declGroup(f.DeclList[j]) == group {
			j++
		}
		decls := f.DeclList[i:j]
		i = j - 1
		npub := 0
		for _, d := range decls {
			if isPub(d) {
				npub++
			}
		}
		// The group's keyword is the last one before the declarations
		// that a ( follows whose ) is after them (a ( in a comment isn't).
		first := x.off(decls[0].Pos())
		kw, open := -1, -1
		for k := kwOffset(first, keyword(decls[0])); k >= 0; k = kwOffset(k, keyword(decls[0])) {
			o := x.nextTok(k + len(keyword(decls[0])))
			if o < len(x.src) && x.src[o] == '(' {
				if c, ok := x.match[o]; ok && c > first {
					kw, open = k, o
					break
				}
			}
		}
		if kw < 0 {
			return nil, fmt.Errorf("%s: can't find the group of %s", name, keyword(decls[0]))
		}
		switch npub {
		case 0:
		case len(decls):
			x.replace(kw, kw, "pub ")
		default:
			// Split into a pub group and the rest.
			closeParen := x.match[open]
			var pubText, other strings.Builder
			for _, d := range decls {
				t := string(src[x.lineStart(x.off(d.Pos())):x.lineEnd(x.end(d))])
				if isPub(d) {
					pubText.WriteString(t + "\n")
				} else {
					other.WriteString(t + "\n")
				}
			}
			k := keyword(decls[0])
			x.replace(kw, closeParen+1, "pub "+k+" (\n"+pubText.String()+")\n\n"+k+" (\n"+other.String()+")")
		}
	}
	return x.apply()
}

// baseName returns the new name of the named type, without type
// arguments.
func (p *porter) baseName(named *types2.Named) string {
	if c, ok := p.renamed[named.Obj()]; ok {
		return c
	}
	return named.Obj().Name()
}

func (p *porter) isPubMethod(d *syntax.FuncDecl) bool {
	// Methods exported in Go (by the receiver's base type's new name).
	t := d.Recv.Type
	for {
		switch e := t.(type) {
		case *syntax.Operation: // *T
			t = e.X
			continue
		case *syntax.IndexExpr: // Ref[T], T[P]
			if n, ok := e.X.(*syntax.Name); ok && n.Value == "Ref" {
				t = e.Index
			} else {
				t = e.X
			}
			continue
		case *syntax.ParenExpr:
			t = e.X
			continue
		}
		break
	}
	n, ok := t.(*syntax.Name)
	return ok && p.pubMeths[n.Value+"."+d.Name.Value] || p.ifaceMeths[d.Name.Value]
}

func declGroup(d syntax.Decl) *syntax.Group {
	switch d := d.(type) {
	case *syntax.ConstDecl:
		return d.Group
	case *syntax.VarDecl:
		return d.Group
	case *syntax.TypeDecl:
		return d.Group
	}
	return nil
}

func newFixer(src []byte) *fixer {
	x := &fixer{src: src, done: map[syntax.Node]bool{}}
	x.lines = []int{0}
	for i, c := range src {
		if c == '\n' {
			x.lines = append(x.lines, i+1)
		}
	}
	x.match = matchBrackets(src)
	return x
}

// lineStart returns the offset of the start of the line holding o,
// including the comment lines just before it.
func (x *fixer) lineStart(o int) int {
	s := bytes.LastIndexByte(x.src[:o], '\n') + 1
	for s > 0 {
		prev := bytes.LastIndexByte(x.src[:s-1], '\n') + 1
		if !bytes.HasPrefix(bytes.TrimSpace(x.src[prev:s]), []byte("//")) {
			break
		}
		s = prev
	}
	return s
}

// lineEnd returns the offset of the end of the line holding o-1.
func (x *fixer) lineEnd(o int) int {
	if e := bytes.IndexByte(x.src[o:], '\n'); e >= 0 {
		return o + e
	}
	return len(x.src)
}

// isExportedName reports whether the Go name is exported.
func isExportedName(name string) bool {
	return name != "" && 'A' <= name[0] && name[0] <= 'Z'
}

// portV1 rewrites the files the translation wrote to dir, in the syntax
// of Gloss before v1, as glosstool v1 does: Ref first, as the other
// passes need the package to type-check; then the declarations and the
// rest; then the type parameters of the declarations that pass wrote.
// The package is checked where it is (Gloss has no modules): in the
// Gloss tree, under its import path.
func portV1(dir string) int {
	status := 0
	// (Ref, the sized types and local type declarations again last: the
	// declarations pass moves methods into braces as their original text.)
	// (Generics before declarations: both insert text at the end of a
	// type, map<K, struct{}> and its method block.)
	// (And after Ref: map[Ref[T]]V's brackets are edited by both.)
	for i, stage := range []v1Passes{{ref: true}, {ref: true, types: true}, {generics: true}, {ref: true, decls: true, lazy: true, types: true}, {generics: true}, {ref: true, types: true, decls: true}} {
		v1Quiet = i == 0
		if s := migrateV1([]string{dir}, stage, false); s != 0 {
			status = s
		}
	}
	return status
}

// portTypeSwitches rewrites the type switches of the files in dir to
// switch typeof, as glosstool typeof does.
func portTypeSwitches(dir string) int {
	status := 0
	names, _ := filepath.Glob(filepath.Join(dir, "*.gl"))
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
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
		}
		if !bytes.Equal(out, src) {
			os.WriteFile(name, out, 0o666)
		}
	}
	return status
}

// ungroupTypeDecls splits the type ( ... ) groups of the files in dir into
// separate type declarations, which glosstool v1 can rewrite to struct T
// { ... } with their methods.
func ungroupTypeDecls(dir string) {
	names, _ := filepath.Glob(filepath.Join(dir, "*.gl"))
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		f, err := parseGloss(name, src)
		if err != nil || f == nil {
			continue
		}
		x := newFixer(src)
		done := map[*syntax.Group]bool{}
		pubOf := map[*syntax.Group]bool{}
		for _, d := range f.DeclList {
			td, ok := d.(*syntax.TypeDecl)
			if !ok || td.Group == nil {
				continue
			}
			if !done[td.Group] {
				done[td.Group] = true
				// "type (" ... ")": drop both.
				// The ( ends the last line above the first specification
				// that isn't a comment (its doc comment may hold some).
				open := x.lineStartOf(x.off(td.Pos()))
				for open > 0 {
					prev := x.lineStartOf(open - 1)
					line := strings.TrimSpace(string(x.src[prev : open-1]))
					open = prev
					if line != "" && !strings.HasPrefix(line, "//") {
						break
					}
				}
				for end := x.lineEnd(open) - 1; end >= open; end-- {
					if x.src[end] == '(' {
						open = end
						break
					}
				}
				kw := open
				for kw > 0 && !bytes.HasPrefix(x.src[kw:], []byte("type")) {
					kw--
				}
				closeOff, ok := x.match[open]
				if !ok {
					continue
				}
				// pub type ( ... ): each declaration is pub.
				pub := kw >= 4 && string(x.src[kw-4:kw]) == "pub "
				if pub {
					kw -= 4
				}
				pubOf[td.Group] = pub
				x.replace(kw, open+1, "")
				x.replace(closeOff, closeOff+1, "")
			}
			o := x.off(td.Pos())
			if pubOf[td.Group] {
				x.replace(o, o, "pub type ")
			} else {
				x.replace(o, o, "type ")
			}
		}
		if len(done) == 0 {
			continue
		}
		if out, err := x.apply(); err == nil {
			os.WriteFile(name, out, 0o666)
		}
	}
}

// embeddedClash holds the embedded fields whose name, lower camel, is
// also the name of another field of their struct.
var embeddedClash = map[*types2.Var]bool{}

// markEmbeddedClashes fills embeddedClash for the struct types of info.
func markEmbeddedClashes(info *types2.Info) {
	mark := func(st *types2.Struct) {
		for i := range st.NumFields() {
			f := st.Field(i)
			if !f.Embedded() {
				continue
			}
			name := safeFieldName(lowerCamel(f.Name()))
			for j := range st.NumFields() {
				g := st.Field(j)
				if j != i && !g.Embedded() && lowerCamel(g.Name()) == name {
					embeddedClash[f] = true
				}
			}
		}
	}
	for _, obj := range info.Defs {
		if tn, ok := obj.(*types2.TypeName); ok {
			if st, ok := tn.Type().Underlying().(*types2.Struct); ok {
				mark(st)
			}
		}
	}
	for _, tv := range info.Types {
		if st, ok := tv.Type.(*types2.Struct); ok {
			mark(st)
		}
	}
}

// portFixImports gives each file of dir the imports it uses: glosstool v1
// moves methods into their types' braces, which may be in another file
// than the imports the methods use. A file gets the imports of the other
// files that it names (strconv.itoa) and loses the ones it doesn't.
func portFixImports(dir string) {
	names, _ := filepath.Glob(filepath.Join(dir, "*.gl"))
	type fileImports struct {
		name  string
		src   []byte
		f     *syntax.File
		names map[string]*syntax.ImportDecl // by local name
		used  map[string]bool               // X of the selections X.f
	}
	var files []*fileImports
	all := map[string]string{} // local name -> import path
	aliasOf := map[string]bool{} // local names that rename their packages
	declared := map[string]bool{}
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		f, err := parseGloss(name, src)
		if err != nil || f == nil {
			if os.Getenv("GLOSSPORTDEBUG") != "" {
				fmt.Fprintf(os.Stderr, "portFixImports: %s: %v\n", name, err)
			}
			continue
		}
		fi := &fileImports{name: name, src: src, f: f, names: map[string]*syntax.ImportDecl{}, used: map[string]bool{}}
		for _, d := range f.DeclList {
			switch d := d.(type) {
			case *syntax.ImportDecl:
				if d.Path == nil || len(d.Names) > 0 || d.All {
					continue
				}
				path, err := strconv.Unquote(d.Path.Value)
				if err != nil {
					continue
				}
				local := path[strings.LastIndex(path, "/")+1:]
				if elems := strings.Split(path, "/"); len(elems) > 1 && len(local) > 1 && local[0] == 'v' && strings.Trim(local[1:], "0123456789") == "" {
					local = elems[len(elems)-2] // math/rand/v2 is rand
				}
				if d.LocalPkgName != nil {
					if d.LocalPkgName.Value == "_" || d.LocalPkgName.Value == "." {
						continue
					}
					local = d.LocalPkgName.Value // import "p" as name
					aliasOf[local] = true
				}
				fi.names[local] = d
				all[local] = path
			case *syntax.TypeDecl:
				declared[d.Name.Value] = true
			case *syntax.FuncDecl:
				if d.Recv == nil && !d.Method {
					declared[d.Name.Value] = true // (not methods: LSym.hash)
				}
			case *syntax.VarDecl:
				for _, n := range d.NameList {
					declared[n.Value] = true
				}
			case *syntax.ConstDecl:
				for _, n := range d.NameList {
					declared[n.Value] = true
				}
			}
		}
		syntax.Inspect(f, func(n syntax.Node) bool {
			if sel, ok := n.(*syntax.SelectorExpr); ok {
				if x, ok := sel.X.(*syntax.Name); ok {
					fi.used[x.Value] = true
				}
			}
			return true
		})
		files = append(files, fi)
	}
	for _, fi := range files {
		x := newFixer(fi.src)
		changed := false
		linkname := bytes.Contains(fi.src, []byte("//go:linkname"))
		for local, d := range fi.names {
			if linkname && local == "unsafe" {
				continue // //go:linkname needs unsafe imported
			}
			if !fi.used[local] {
				// import "p": the whole line.
				start := x.off(d.Pos())
				for start > 0 && x.src[start-1] != '\n' {
					start--
				}
				end := x.lineEnd(x.end(d.Path)) + 1
				if end > len(x.src) {
					end = len(x.src)
				}
				if line := bytes.TrimSpace(x.src[start:end]); bytes.HasPrefix(line, []byte("import")) || d.Group != nil && bytes.HasPrefix(line, []byte(`"`)) {
					x.replace(start, end, "")
					changed = true
				}
			}
		}
		imported := map[string]bool{} // paths the file imports, by any name
		for _, d := range fi.names {
			if path, err := strconv.Unquote(d.Path.Value); err == nil {
				imported[path] = true
			}
		}
		var add []string
		for local := range fi.used {
			if _, ok := fi.names[local]; ok || declared[local] {
				continue
			}
			// (A plain name that the file imports under another may be
			// a variable, url beside net/url as urlpkg; an alias is a
			// package's.)
			if path, ok := all[local]; ok && (!imported[path] || aliasOf[local]) && !slices.Contains(add, path) {
				add = append(add, path)
			}
		}
		sort.Strings(add)
		if len(add) > 0 {
			e := x.end(fi.f.PkgName)
			if fi.f.PkgName == nil || e == 0 {
				e = 0
			}
			var b strings.Builder
			for _, path := range add {
				b.WriteString("\nimport " + strconv.Quote(path))
				for local, pth := range all {
					if pth == path && aliasOf[local] && fi.used[local] {
						b.WriteString(" as " + local)
						break
					}
				}
			}
			if e == 0 {
				x.replace(0, 0, strings.TrimPrefix(b.String(), "\n")+"\n")
			} else {
				x.replace(e, e, "\n"+b.String())
			}
			changed = true
		}
		if changed {
			if out, err := x.apply(); err == nil {
				os.WriteFile(fi.name, out, 0o666)
			}
		}
	}
}

// An importMap maps the import paths of ported packages (-importmap).
type importMap []struct{ from, to string }

func (m *importMap) String() string { return fmt.Sprint(*m) }

func (m *importMap) Set(v string) error {
	from, to, ok := strings.Cut(v, "=")
	if !ok {
		return fmt.Errorf("want from=to")
	}
	*m = append(*m, struct{ from, to string }{from, to})
	return nil
}

var portImportMap importMap

// mapped returns the ported path of the package path and true if a
// mapping covers it; the path is "" if the package isn't ported yet (has
// no Gloss files there).
func (m importMap) mapped(path string) (string, bool) {
	for _, e := range m {
		if path == strings.TrimSuffix(e.from, "/") || strings.HasPrefix(path, e.from) {
			to := e.to + strings.TrimPrefix(path, e.from)
			if path == strings.TrimSuffix(e.from, "/") {
				to = strings.TrimSuffix(e.to, "/")
			}
			files, _ := filepath.Glob(filepath.Join(goroot(), "src", filepath.FromSlash(to), "*.gl"))
			for _, f := range files {
				if !strings.HasSuffix(f, "_test.gl") {
					return to, true
				}
			}
			return "", true
		}
	}
	return "", false
}

// mapImports rewrites the imports of the files in dir of packages ported
// under -importmap to their ported paths.
func mapImports(dir string) {
	if len(portImportMap) == 0 {
		return
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*.gl"))
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		f, err := parseGloss(name, src)
		if err != nil || f == nil {
			continue
		}
		x := newFixer(src)
		changed := false
		for _, d := range f.DeclList {
			id, ok := d.(*syntax.ImportDecl)
			if !ok || id.Path == nil {
				continue
			}
			path, err := strconv.Unquote(id.Path.Value)
			if err != nil {
				continue
			}
			if to, ok := portImportMap.mapped(path); ok && to != "" {
				start := x.off(id.Path.Pos())
				x.replace(start, start+len(id.Path.Value), strconv.Quote(to))
				changed = true
			}
		}
		if changed {
			if out, err := x.apply(); err == nil {
				os.WriteFile(name, out, 0o666)
			}
		}
	}
}

// glossPredeclaredName holds the names that Gloss predeclares and Go
// doesn't, which a lower-camel Go name must not become.
var glossPredeclaredName = map[string]bool{
	"i8": true, "i16": true, "i32": true, "i64": true,
	"u8": true, "u16": true, "u32": true, "u64": true,
	"f32": true, "f64": true, "isize": true, "usize": true,
}

// portKeepEmbedding reports whether the translation keeps Go's struct
// embedding: the toolchain's (-importmap), whose packages Gloss lets
// embed (types2's isToolchainPort).
func portKeepEmbedding() bool { return len(portImportMap) > 0 || portBase }

// glossMode returns the mode to parse Gloss files with: the base layer's
// when porting it.
func glossMode() syntax.Mode {
	if portBase {
		return syntax.GlossMode | syntax.GlossBaseMode
	}
	return syntax.GlossMode
}
