// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// glosstool idiom gives the Gloss standard library's ported packages their
// Gloss API (doc/gloss/stdlib.md, API conventions), for the pub
// package-level functions whose Go shape it recognizes:
//
//	(T, error)          Result[T, error]
//	(T, ok bool)        Option[T]
//	index… returning -1 Option[int]
//	[]T (T not byte)    List[T]
//
// Each such function f becomes the private fRaw, which the package's own
// code calls, and a pub f wraps it. The callers in other packages (and the
// package's tests, test/gloss and the examples) are bridged to the old
// shape (f(x).get(), f(x).unwrap(-1)), which a later pass can make
// idiomatic. A function used as a value outside its package keeps its
// signature. Pub methods of pub types convert the same way (x.mRaw), except
// those an interface asks for (Read, Scan, ...): changing them would break
// the types that implement it.
//
//	glosstool idiom [-n] [-only pkg,...] root...

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"cmd/compile/internal/syntax"
	"cmd/compile/internal/types2"
)

type idiomKind int

const (
	kindResult idiomKind = iota + 1
	kindOption
	kindIndex
	kindList
)

// idiomFunc is a function to convert.
type idiomFunc struct {
	key  string // "pkgpath.Name"
	kind idiomKind
	decl *syntax.FuncDecl
	file *idiomFile
	obj  *types2.Func
	raw  string // the private name of the original
	bad  bool   // used as a value outside its package
}

type idiomFile struct {
	name string
	src  []byte
	ast  *syntax.File
	x    *fixer
	test bool
}

type idiomPkg struct {
	dir   string
	path  string
	files []*idiomFile
	info  *types2.Info
	pkg   *types2.Package
}

func runIdiom(args []string) int {
	fs := flag.NewFlagSet("idiom", flag.ExitOnError)
	dryRun := fs.Bool("n", false, "list the conversions without writing")
	only := fs.String("only", "", "convert only these packages (import paths), but bridge callers everywhere")
	bridgeOnly := fs.Bool("bridge", false, "convert nothing: only bridge the calls that take a Result or Option as two values (code just ported from Go)")
	fs.Parse(args)
	var pkgs []*idiomPkg
	for _, root := range fs.Args() {
		dirs := map[string]bool{}
		filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() && strings.HasSuffix(path, ".gl") {
				dirs[filepath.Dir(path)] = true
			}
			return nil
		})
		var sorted []string
		for d := range dirs {
			sorted = append(sorted, d)
		}
		sort.Strings(sorted)
		for _, d := range sorted {
			pkgs = append(pkgs, loadIdiomPkgs(d)...)
		}
	}
	onlySet := map[string]bool{}
	for _, o := range strings.Split(*only, ",") {
		if o != "" {
			onlySet["gloss/std/"+o] = true
		}
	}
	if *bridgeOnly {
		return idiomBridge(pkgs)
	}
	// The interfaces of every package loaded or imported keep the methods
	// they ask for as they are.
	iface := newIdiomIfaces(pkgs)
	// Plan: the convertible functions of the standard packages.
	funcs := map[string]*idiomFunc{}
	for _, p := range pkgs {
		if !strings.HasPrefix(p.path, "gloss/std/") || len(onlySet) > 0 && !onlySet[p.path] {
			continue
		}
		if strings.Contains(p.path+"/", "/internal/") {
			continue // (plumbing, not API: its callers want Go's shapes)
		}
		for _, f := range p.files {
			if f.test {
				continue
			}
			for _, d := range f.ast.DeclList {
				fd, ok := d.(*syntax.FuncDecl)
				if !ok || !fd.Pub || fd.Body == nil {
					continue
				}
				obj, ok := p.info.Defs[fd.Name].(*types2.Func)
				if !ok || strings.HasPrefix(obj.Name(), "Gloss__") {
					continue // (lowered)
				}
				recvName := ""
				if fd.Recv != nil {
					tn := idiomRecvType(obj)
					if tn == nil || !tn.Exported() || len(fd.TParamList) > 0 || iface.wants(obj) {
						continue
					}
					recvName = tn.Name() + "."
				}
				k := idiomKindOf(obj, fd)
				if k == kindResult && idiomPartial(f.src, f.x.off(fd.Pos())) {
					k = 0 // (its value comes with its error: the pair stays)
				}
				// A package that declares Result, Option or List (sql's
				// Result) hides the prelude's.
				for name, kinds := range map[string][]idiomKind{"Result": {kindResult}, "Option": {kindOption, kindIndex}, "List": {kindList}, "Ok": {kindResult}, "Err": {kindResult}, "Some": {kindOption, kindIndex}, "None": {kindOption, kindIndex}} {
					if p.pkg != nil && p.pkg.Scope().Lookup(name) != nil {
						for _, kk := range kinds {
							if k == kk {
								k = 0
							}
						}
					}
				}
				if k != 0 {
					key := p.path + "." + recvName + obj.Name()
					raw := strings.ToLower(fd.Name.Value[:1]) + fd.Name.Value[1:] + "Raw"
					funcs[key] = &idiomFunc{key: key, kind: k, decl: fd, file: f, obj: obj, raw: raw}
				}
			}
		}
	}
	// The uses: calls, and uses as values (which keep a function as it is).
	type use struct {
		p     *idiomPkg
		f     *idiomFile
		n     *syntax.Name
		call  *syntax.CallExpr // nil for a value use
		multi bool             // the call's results are taken as two values
		fn    *idiomFunc
	}
	var uses []use
	for _, p := range pkgs {
		for _, f := range p.files {
			var stack []syntax.Node
			syntax.Inspect(f.ast, func(n syntax.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return false
				}
				if nm, ok := n.(*syntax.Name); ok {
					o := p.info.Uses[nm]
					if o == nil && len(stack) > 0 {
						// A method named in lowerCamel (x.float() for
						// Float) is recorded as a selection only.
						if sel, ok := stack[len(stack)-1].(*syntax.SelectorExpr); ok && sel.Sel == nm {
							if sl := p.info.Selections[sel]; sl != nil {
								o = sl.Obj()
							}
						}
					}
					if obj, ok := o.(*types2.Func); ok && obj.Pkg() != nil {
						if fn := funcs[idiomKey(obj)]; fn != nil {
							u := use{p: p, f: f, n: nm, fn: fn}
							// nm, or pkg.nm, as the Fun of a call
							var fun syntax.Node = nm
							i := len(stack) - 1
							if sel, ok := stack[i].(*syntax.SelectorExpr); ok && sel.Sel == nm {
								fun = sel
								i--
							}
							if i >= 0 {
								if ie, ok := stack[i].(*syntax.IndexExpr); ok && ie.X == fun {
									fun = ie // f[T](x)
									i--
								}
							}
							if i >= 0 {
								if c, ok := stack[i].(*syntax.CallExpr); ok && c.Fun == fun {
									u.call = c
									u.multi = i > 0 && idiomMultiUse(p.info, stack[:i], c)
								}
							}
							if u.call == nil && (p.path != fn.obj.Pkg().Path() || fn.decl.Recv != nil) {
								fn.bad = true // (a method value would change type)
							}
							uses = append(uses, u)
						}
					}
				}
				stack = append(stack, n)
				return true
			})
		}
	}
	var keys []string
	for k, fn := range funcs {
		if !fn.bad {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	if *dryRun {
		names := []string{"", "Result", "Option", "Index", "List"}
		for _, k := range keys {
			fmt.Printf("%s\t%s\n", names[funcs[k].kind], k)
		}
		for k, fn := range funcs {
			if fn.bad {
				fmt.Printf("kept\t%s (used as a value)\n", k)
			}
		}
		return 0
	}
	// Bridge the uses.
	for _, u := range uses {
		if u.fn.bad {
			continue
		}
		inPkg := u.p.path == u.fn.obj.Pkg().Path() && !u.f.test
		if inPkg {
			// The package's own code calls the original.
			o := u.f.x.off(u.n.Pos())
			u.f.x.replace(o, o+len(u.n.Value), u.fn.raw)
			continue
		}
		if u.call == nil {
			continue // (in the package's tests)
		}
		e := u.f.x.end(u.call)
		switch u.fn.kind {
		case kindResult, kindOption:
			// Only a call taken as two values (v, err := f()) needs the
			// old shape: f()?, f().isErr(), r := f() already treat it as
			// a Result (Gloss reads a (T, error) call as one).
			if u.multi {
				u.f.x.replace(e, e, ".get()")
			}
		case kindIndex:
			u.f.x.replace(e, e, ".unwrap(-1)")
		}
	}
	// The wrappers.
	for _, k := range keys {
		fn := funcs[k]
		x := fn.file.x
		fd := fn.decl
		// pub fn f → fn fRaw
		// The declaration starts at its pub: pub fn name.
		nameAt := x.off(fd.Name.Pos())
		start := bytes.LastIndex(fn.file.src[:nameAt], []byte("pub"))
		head := ""
		if start >= 0 {
			head = strings.Join(strings.Fields(string(fn.file.src[start:nameAt])), " ")
		}
		if fd.Recv == nil && head != "pub fn" || fd.Recv != nil && !strings.HasPrefix(head, "pub fn (") {
			fmt.Fprintf(os.Stderr, "%s: no pub fn before %s\n", fn.file.name, fd.Name.Value)
			continue
		}
		if fd.Recv != nil {
			// pub fn (r T) name → fn (r T) nameRaw
			x.replace(start, start+len("pub "), "")
			x.replace(nameAt, nameAt+len(fd.Name.Value), fn.raw)
		} else {
			x.replace(start, x.off(fd.Name.Pos())+len(fd.Name.Value), "fn "+fn.raw)
		}
		x.replace(start, start, idiomWrapper(fn, x)+"\n\n// "+fn.raw+" is "+fd.Name.Value+" with Go's results.\n")
	}
	// Write.
	n := 0
	for _, p := range pkgs {
		for _, f := range p.files {
			if len(f.x.edits) == 0 {
				continue
			}
			out, err := f.x.apply()
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", f.name, err)
				return 1
			}
			if !bytes.Equal(out, f.src) {
				if err := os.WriteFile(f.name, out, 0o666); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return 1
				}
				n++
			}
		}
	}
	fmt.Fprintf(os.Stderr, "converted %d functions, wrote %d files\n", len(keys), n)
	return 0
}

func isFacadeSrc(src []byte) bool {
	return bytes.HasPrefix(src, []byte("// Code generated by misc/gloss/stdport/facade"))
}

// idiomKindOf returns how the function's Go shape converts, or 0.
func idiomKindOf(obj *types2.Func, fd *syntax.FuncDecl) idiomKind {
	if idiomKeep[idiomKey(obj)] || obj.Pkg().Path() == "gloss/std/net" && strings.HasPrefix(obj.Name(), "Lookup") {
		return 0
	}
	sig := obj.Signature()
	res := sig.Results()
	switch res.Len() {
	case 2:
		last := res.At(1).Type()
		first := res.At(0).Type()
		if types2.Identical(last, types2.Universe.Lookup("error").Type()) && !types2.Identical(first, last) {
			// A count comes with its error (io.ReadFull's n bytes were
			// read before the error): the pair stays.
			if b, ok := first.Underlying().(*types2.Basic); ok && b.Info()&types2.IsInteger != 0 {
				return 0
			}
			return kindResult
		}
		if b, ok := last.(*types2.Basic); ok && b.Kind() == types2.Bool {
			if n := res.At(1).Name(); n == "ok" || n == "found" || strings.HasPrefix(obj.Name(), "Lookup") {
				if fb, ok := first.(*types2.Basic); !ok || fb.Kind() != types2.Bool {
					return kindOption
				}
			}
		}
	case 1:
		t := res.At(0).Type()
		if b, ok := t.(*types2.Basic); ok && b.Kind() == types2.Int && (strings.HasPrefix(obj.Name(), "Index") || strings.HasPrefix(obj.Name(), "LastIndex")) && returnsMinusOne(fd) {
			return kindIndex
		}
		if s, ok := t.(*types2.Slice); ok && !strings.HasPrefix(obj.Name(), "Append") {
			if e, ok := s.Elem().(*types2.Basic); !ok || e.Kind() != types2.Byte {
				return kindList
			}
		}
	}
	return 0
}

// idiomKeep are the functions whose Go shape means more than it looks:
// sort.Find's index is where the target would be when it isn't found.
// So do the functions whose value comes with its error (a partial AST,
// the data read so far, the records found): their docs say so.
var idiomKeep = map[string]bool{
	"gloss/std/sort.Find":                            true,
	"gloss/std/encoding/json/jsontext.AppendQuote":   true,
	"gloss/std/encoding/json/jsontext.AppendUnquote": true,
	"gloss/std/go/parser.ParseExpr":                  true,
	"gloss/std/go/parser.ParseExprFrom":              true,
	"gloss/std/go/parser.ParseFile":                  true,
	"gloss/std/go/parser.ParseDir":                   true,
	"gloss/std/go/build.ArchChar":                    true,
	"gloss/std/io.ReadAll":                           true,
	"gloss/std/net/url.ParseQuery":                   true,
	"gloss/std/bufio.ReadWriter.ReadBytes":           true,
	"gloss/std/bufio.ReadWriter.ReadSlice":           true,
	"gloss/std/bufio.ReadWriter.ReadString":          true,
	"gloss/std/bufio.ReadWriter.Peek":                true,
	"gloss/std/go/types.Config.Check":                true,
	"gloss/std/encoding/json.Number.Float64":         true,
}

// returnsMinusOne reports whether the function returns -1 somewhere.
func returnsMinusOne(fd *syntax.FuncDecl) bool {
	found := false
	syntax.Inspect(fd.Body, func(n syntax.Node) bool {
		if r, ok := n.(*syntax.ReturnStmt); ok && r.Results != nil {
			if op, ok := r.Results.(*syntax.Operation); ok && op.Op == syntax.Sub && op.Y == nil {
				if lit, ok := op.X.(*syntax.BasicLit); ok && lit.Value == "1" {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

// idiomWrapper returns the pub wrapper of the function.
func idiomWrapper(fn *idiomFunc, x *fixer) string {
	fd := fn.decl
	ft := fd.Type
	var tparams, targs string
	if len(fd.TParamList) > 0 {
		var ps, as []string
		for _, f := range fd.TParamList {
			ps = append(ps, f.Name.Value+" "+x.text(f.Type))
			as = append(as, f.Name.Value)
		}
		tparams, targs = "["+strings.Join(ps, ", ")+"]", "["+strings.Join(as, ", ")+"]"
	}
	var params, args []string
	for i, f := range ft.ParamList {
		name := fmt.Sprintf("a%d", i)
		if f.Name != nil && f.Name.Value != "_" {
			name = f.Name.Value
		}
		t := idiomTypeText(x, f.Type)
		if dt, ok := f.Type.(*syntax.DotsType); ok {
			t = "..." + idiomTypeText(x, dt.Elem)
			args = append(args, name+"...")
		} else {
			args = append(args, name)
		}
		params = append(params, name+" "+t)
	}
	call := fn.raw + targs + "(" + strings.Join(args, ", ") + ")"
	head := "pub fn " + fd.Name.Value + tparams + "(" + strings.Join(params, ", ") + ") "
	if r := fd.Recv; r != nil {
		// The receiver clause, from the source: (b Ref[Buffer]).
		src := fn.file.src[:x.off(fd.Name.Pos())]
		open := bytes.LastIndex(src, []byte("fn ("))
		close := bytes.LastIndexByte(src, ')')
		recv := strings.TrimSpace(string(src[open+len("fn (") : close]))
		rn := "r__"
		if r.Name != nil && r.Name.Value != "_" {
			rn = r.Name.Value
		} else if r.Name == nil {
			recv = rn + " " + recv
		} else {
			recv = rn + strings.TrimPrefix(recv, "_")
		}
		call = rn + "." + call
		head = "pub fn (" + recv + ") " + fd.Name.Value + "(" + strings.Join(params, ", ") + ") "
	}
	switch fn.kind {
	case kindResult:
		t := x.text(ft.ResultList[0].Type)
		return head + "Result[" + t + ", error] {\n\tv__, err__ := " + call + "\n\tif err__ != nil {\n\t\treturn Err(err__)\n\t}\n\treturn Ok(v__)\n}"
	case kindOption:
		t := x.text(ft.ResultList[0].Type)
		return head + "Option[" + t + "] {\n\tif v__, ok__ := " + call + "; ok__ {\n\t\treturn Some(v__)\n\t}\n\treturn None\n}"
	case kindIndex:
		return head + "Option<int> {\n\tif i__ := " + call + "; i__ >= 0 {\n\t\treturn Some(i__)\n\t}\n\treturn None\n}"
	case kindList:
		t := ft.ResultList[0].Type.(*syntax.SliceType)
		return head + "List[" + x.text(t.Elem) + "] { return List(" + call + ") }"
	}
	return ""
}

// loadIdiomPkgs parses and type-checks the Gloss package in dir with its
// tests, or each program of a directory of them (test/gloss).
func loadIdiomPkgs(dir string) []*idiomPkg {
	entries, _ := os.ReadDir(dir)
	var files []*idiomFile
	programs := false
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".gl") {
			continue
		}
		name := filepath.Join(dir, e.Name())
		src, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		f, err := parseGloss(name, src)
		if err != nil || f == nil {
			fmt.Fprintf(os.Stderr, "skipping %s: %v\n", name, err)
			continue
		}
		if strings.HasSuffix(f.PkgName.Value, "_test") {
			continue
		}
		if hasRunDirective(src) {
			programs = true
		}
		files = append(files, &idiomFile{name: name, src: src, ast: f, x: newFixer(src), test: strings.HasSuffix(name, "_test.gl")})
	}
	if len(files) == 0 {
		return nil
	}
	if programs {
		var ps []*idiomPkg
		for _, f := range files {
			if hasRunDirective(f.src) {
				ps = append(ps, checkIdiomPkg(dir, "main", []*idiomFile{f}))
			}
		}
		return ps
	}
	return []*idiomPkg{checkIdiomPkg(dir, packagePath(dir), files)}
}

func checkIdiomPkg(dir, path string, files []*idiomFile) *idiomPkg {
	p := &idiomPkg{dir: dir, path: path, files: files}
	var asts []*syntax.File
	for _, f := range files {
		asts = append(asts, f.ast)
	}
	p.info = &types2.Info{
		Types:      map[syntax.Expr]types2.TypeAndValue{},
		Defs:       map[*syntax.Name]types2.Object{},
		Uses:       map[*syntax.Name]types2.Object{},
		Selections: map[*syntax.SelectorExpr]*types2.Selection{},
	}
	imports := []string{preludePath}
	for _, f := range asts {
		for _, d := range f.DeclList {
			if id, ok := d.(*syntax.ImportDecl); ok && id.Path != nil {
				if ip, err := unquote(id.Path.Value); err == nil {
					imports = append(imports, glossStdPath(ip))
				}
			}
		}
	}
	resolveExports(dir, imports)
	conf := types2.Config{
		Gloss:        true,
		GlossNoLower: true,
		Importer:     &exportImporter{dir: dir, packages: make(map[string]*types2.Package), gloss: true},
		Sizes:        types2.SizesFor("gc", runtime.GOARCH),
		Error: func(err error) {
			if os.Getenv("IDIOMDEBUG") != "" {
				fmt.Fprintln(os.Stderr, "typecheck:", err)
			}
		},
	}
	if path != preludePath {
		conf.GlossPrelude = preludePath
	}
	p.pkg, _ = conf.Check(path, asts, p.info)
	return p
}

// hasRunDirective reports whether the file is a test/gloss program.
func hasRunDirective(src []byte) bool {
	return bytes.HasPrefix(src, []byte("// run")) || bytes.HasPrefix(src, []byte("// errorcheck")) || bytes.HasPrefix(src, []byte("// compile"))
}

// idiomTypeText returns the source text of the type t (a function type's
// position is its parameters': its fn goes back on).
func idiomTypeText(x *fixer, t syntax.Expr) string {
	s := x.text(t)
	if _, ok := t.(*syntax.FuncType); ok && !strings.HasPrefix(s, "fn") {
		s = "fn" + s
	}
	return s
}

// idiomMultiUse reports whether the call c, whose enclosing nodes are
// stack, has its results taken as two values: v, err := c; var v, err =
// c; return c from a function of two results; g(c) passing them on.
func idiomMultiUse(info *types2.Info, stack []syntax.Node, c *syntax.CallExpr) bool {
	switch p := stack[len(stack)-1].(type) {
	case *syntax.AssignStmt:
		if p.Rhs == syntax.Expr(c) {
			_, list := p.Lhs.(*syntax.ListExpr)
			return list
		}
	case *syntax.VarDecl:
		return p.Values == syntax.Expr(c) && len(p.NameList) > 1
	case *syntax.ReturnStmt:
		if p.Results != syntax.Expr(c) {
			return false
		}
		for i := len(stack) - 2; i >= 0; i-- {
			switch f := stack[i].(type) {
			case *syntax.FuncLit:
				// (An arrow function's results are inferred.)
				if sig, ok := info.Types[f].Type.(*types2.Signature); ok {
					return sig.Results().Len() > 1
				}
				return len(f.Type.ResultList) > 1
			case *syntax.FuncDecl:
				return len(f.Type.ResultList) > 1
			}
		}
	case *syntax.CallExpr:
		return len(p.ArgList) == 1 && p.ArgList[0] == syntax.Expr(c)
	}
	return false
}

// idiomRecvType returns the named type of the method's receiver, or nil.
func idiomRecvType(obj *types2.Func) *types2.TypeName {
	r := obj.Signature().Recv()
	if r == nil {
		return nil
	}
	t := r.Type()
	if p, ok := t.(*types2.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := t.(*types2.Named); ok {
		return n.Origin().Obj()
	}
	return nil
}

// idiomKey returns the plan key of a function or concrete method.
func idiomKey(obj *types2.Func) string {
	if obj.Signature().Recv() == nil {
		return obj.Pkg().Path() + "." + obj.Name()
	}
	tn := idiomRecvType(obj)
	if tn == nil {
		return ""
	}
	if _, ok := tn.Type().Underlying().(*types2.Interface); ok {
		return "" // (a call through an interface)
	}
	return obj.Pkg().Path() + "." + tn.Name() + "." + obj.Name()
}

// idiomIfaces are the interfaces of a set of packages, by method name.
type idiomIfaces map[string][]*types2.Interface

func newIdiomIfaces(pkgs []*idiomPkg) idiomIfaces {
	m := idiomIfaces{}
	seen := map[*types2.Package]bool{}
	var visit func(p *types2.Package, imported bool)
	visit = func(p *types2.Package, imported bool) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		for _, name := range p.Scope().Names() {
			if imported && !token_IsExported(name) {
				continue // (only what other packages can implement)
			}
			if tn, ok := p.Scope().Lookup(name).(*types2.TypeName); ok {
				if it, ok := tn.Type().Underlying().(*types2.Interface); ok {
					for i := 0; i < it.NumMethods(); i++ {
						m[it.Method(i).Name()] = append(m[it.Method(i).Name()], it)
					}
				}
			}
		}
		for _, q := range p.Imports() {
			visit(q, true)
		}
	}
	for _, p := range pkgs {
		visit(p.pkg, false)
	}
	return m
}

// wants reports whether an interface may ask for the method obj: some
// interface has a method of that name with as many parameters and
// results. (Matching by shape rather than by types2.Implements is
// deliberately conservative: each package is checked with its own
// importer, so the same interface can come from several of them.)
func (m idiomIfaces) wants(obj *types2.Func) bool {
	sig := obj.Signature()
	for _, it := range m[obj.Name()] {
		for i := 0; i < it.NumMethods(); i++ {
			im := it.Method(i)
			if im.Name() != obj.Name() {
				continue
			}
			isig := im.Signature()
			if isig.Params().Len() == sig.Params().Len() && isig.Results().Len() == sig.Results().Len() {
				return true
			}
		}
	}
	return false
}

func token_IsExported(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}

// idiomPartial reports whether the doc comment before the declaration at
// off says that the function returns data along with its error (the data
// read before the error, a partial result): a Result would lose it.
func idiomPartial(src []byte, off int) bool {
	lines := strings.Split(string(src[:off]), "\n")
	var doc []string
	for i := len(lines) - 2; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(l, "//") {
			break
		}
		doc = append(doc, l)
	}
	d := strings.ToLower(strings.Join(doc, " "))
	for _, phrase := range []string{"before the error", "partial", "along with", "the error itself", "returned data", "data read", "even if", "as well as an error", "and an error"} {
		if strings.Contains(d, phrase) {
			return true
		}
	}
	return false
}

// idiomBridge appends .get() to the calls whose Result or Option is taken
// as two values (v, err := f()), the shape Go code expects, and writes the
// files it changed.
func idiomBridge(pkgs []*idiomPkg) int {
	n, files := 0, 0
	for _, p := range pkgs {
		for _, f := range p.files {
			var stack []syntax.Node
			syntax.Inspect(f.ast, func(nd syntax.Node) bool {
				if nd == nil {
					stack = stack[:len(stack)-1]
					return false
				}
				if c, ok := nd.(*syntax.CallExpr); ok && len(stack) > 0 && idiomPreludeEnum(p.info.Types[c].Type) && !idiomBridged(stack, c) {
					switch {
					case idiomListNav(p.info, c):
						// Go's l.Front(), e.Next() return nil at the end;
						// the Gloss list returns None.
						e := f.x.end(c)
						f.x.replace(e, e, ".unwrap(nil)")
						n++
					case idiomMultiUse(p.info, stack, c):
						e := f.x.end(c)
						f.x.replace(e, e, ".get()")
						n++
					}
				}
				stack = append(stack, nd)
				return true
			})
			if len(f.x.edits) == 0 {
				continue
			}
			out, err := f.x.apply()
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", f.name, err)
				return 1
			}
			if err := os.WriteFile(f.name, out, 0o666); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			files++
		}
	}
	fmt.Fprintf(os.Stderr, "bridged %d calls in %d files\n", n, files)
	return 0
}

// idiomPreludeEnum reports whether t is the prelude's Result or Option.
func idiomPreludeEnum(t types2.Type) bool {
	n, ok := t.(*types2.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != preludePath {
		return false
	}
	return n.Obj().Name() == "Result" || n.Obj().Name() == "Option"
}

// idiomListNav reports whether c calls one of container/list's
// navigation methods (front, back, next, prev), which return an Option of
// an element where Go's return a possibly nil one.
func idiomListNav(info *types2.Info, c *syntax.CallExpr) bool {
	sel, ok := c.Fun.(*syntax.SelectorExpr)
	if !ok {
		return false
	}
	sl := info.Selections[sel]
	if sl == nil || sl.Obj().Pkg() == nil || sl.Obj().Pkg().Path() != "gloss/std/container/list" {
		return false
	}
	switch sl.Obj().Name() {
	case "Front", "Back", "Next", "Prev":
		return true
	}
	return false
}

// idiomBridged reports whether the call c, whose enclosing nodes are
// stack, is already bridged: c.get(), c.unwrap(x).
func idiomBridged(stack []syntax.Node, c *syntax.CallExpr) bool {
	if sel, ok := stack[len(stack)-1].(*syntax.SelectorExpr); ok && sel.X == syntax.Expr(c) {
		switch sel.Sel.Value {
		case "get", "unwrap", "Get", "Unwrap":
			return true
		}
	}
	return false
}
