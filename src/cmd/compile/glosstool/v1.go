// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// glosstool v1 migrates Gloss code to the v1 language, using the types
// of the code (so it must type-check before):
//
//	-ref    Ref[T] is *T, Ref(v) is &v (&T(...) where v takes its type
//	        from the context), r.get() is *r and r.set(v) is *r = v
//	-decls  type T struct {...} is struct T {...} (likewise enum and
//	        interface), and methods move into their type's braces:
//	        fn (r *T) m() is mut fn m(), fn (r T) m() is fn m(), and
//	        the receiver r is renamed self
//
// Passes are selected by flags; with none, all of them run.
//
//	-lazy   the transformations of List and Map (map, filter, flatMap,
//	        reverse, keys, values, entries) are lazy Seqs: a call whose
//	        result was used as a list gets .collect()
//
//	-generics  type parameters and arguments are written in angle
//	        brackets: fn f<T any>, List<int>, map<K, V>
//
//	glosstool v1 [-n] [-ref] [-decls] [-lazy] [-generics] root...

import (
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

func runV1(args []string) int {
	fs := flag.NewFlagSet("v1", flag.ExitOnError)
	dryRun := fs.Bool("n", false, "report what would change without writing")
	ref := fs.Bool("ref", false, "replace Ref with pointers")
	decls := fs.Bool("decls", false, "keyword type declarations, methods in braces")
	lazy := fs.Bool("lazy", false, "collect the results of List and Map transformations")
	generics := fs.Bool("generics", false, "type parameters and arguments in <>")
	types := fs.Bool("types", false, "the sized numeric types as i32, u8, f64")
	fs.Parse(args)
	passes := v1Passes{*ref, *decls, *lazy, *generics, *types}
	if passes == (v1Passes{}) {
		passes = v1Passes{true, true, true, true, true}
	}
	return migrateV1(fs.Args(), passes, *dryRun)
}

// v1Quiet suppresses the report of type errors, which a package still
// using Ref has until the first pass.
var v1Quiet bool

// v1Passes selects the rewrites of glosstool v1.
type v1Passes struct {
	ref, decls, lazy, generics, types bool
}

// migrateV1 rewrites the Gloss packages under roots to the syntax of v1
// with the passes chosen, or with dryRun reports what would change.
func migrateV1(roots []string, passes v1Passes, dryRun bool) int {
	syntax.GlossOldDecls = true
	syntax.GlossOldGenerics = true
	var pkgs []*idiomPkg
	for _, root := range roots {
		pkgs = append(pkgs, loadV1Pkgs(root)...)
	}
	status := 0
	if passes.decls {
		for _, p := range pkgs {
			v1Decls(p)
		}
	}
	for _, p := range pkgs {
		for _, f := range p.files {
			if passes.ref {
				v1Refs(p, f)
			}
			if passes.lazy {
				v1Lazy(p, f)
			}
			if passes.generics {
				v1Generics(p, f)
			}
			if passes.types {
				v1Types(p, f)
			}
			if len(f.x.edits) == 0 {
				continue
			}
			out, err := f.x.apply()
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", f.name, err)
				status = 1
				continue
			}
			if dryRun {
				fmt.Printf("%s: %d edits\n", f.name, len(f.x.edits))
				continue
			}
			if err := os.WriteFile(f.name, out, 0o666); err != nil {
				fmt.Fprintln(os.Stderr, err)
				status = 1
			}
		}
	}
	return status
}

// loadV1Pkgs type-checks the Gloss packages under root: each directory's
// package with its tests, its external test package, and each file with
// a // run directive (test/gloss) as a program of its own.
func loadV1Pkgs(root string) []*idiomPkg {
	dirs := map[string]bool{}
	filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
		if err == nil && fi.IsDir() && (fi.Name() == "testdata" && path != root) {
			return filepath.SkipDir
		}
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
	var pkgs []*idiomPkg
	for _, dir := range sorted {
		entries, _ := os.ReadDir(dir)
		groups := map[string][]*idiomFile{}
		var programs []*idiomFile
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
			file := &idiomFile{name: name, src: src, ast: f, x: newFixer(src), test: strings.HasSuffix(name, "_test.gl")}
			groups[f.PkgName.Value] = append(groups[f.PkgName.Value], file)
		}
		// A directory of test programs (test/gloss): each file is a
		// program of its own.
		for _, files := range groups {
			for _, file := range files {
				if v1TestDirective(file.src) {
					for _, fs := range groups {
						programs = append(programs, fs...)
					}
					groups = nil
					break
				}
			}
		}
		for _, f := range programs {
			pkgs = append(pkgs, checkV1Pkg(dir, "main", []*idiomFile{f}))
		}
		var names []string
		for n := range groups {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			path := packagePath(dir)
			if strings.HasSuffix(n, "_test") && len(names) > 1 {
				path += "_test"
			}
			pkgs = append(pkgs, checkV1Pkg(dir, path, groups[n]))
		}
	}
	return pkgs
}

func checkV1Pkg(dir, path string, files []*idiomFile) *idiomPkg {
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
		Scopes:     map[syntax.Node]*types2.Scope{},
		Instances:  map[*syntax.Name]types2.Instance{},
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
	nerr := 0
	conf := types2.Config{
		Gloss:        true,
		GlossNoLower: true,
		Importer:     &exportImporter{dir: dir, packages: make(map[string]*types2.Package), gloss: true},
		Sizes:        types2.SizesFor("gc", runtime.GOARCH),
		Error: func(err error) {
			if e, ok := err.(types2.Error); ok && e.Soft {
				return
			}
			if nerr++; nerr <= 3 {
				if !v1Quiet {
					fmt.Fprintln(os.Stderr, "typecheck:", err)
				}
			}
		},
	}
	if strings.HasSuffix(path, "_test") {
		conf.Importer.(*exportImporter).packages = make(map[string]*types2.Package)
	}
	if path != preludePath {
		conf.GlossPrelude = preludePath
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Fprintf(os.Stderr, "typecheck %s: panic: %v\n", dir, r)
			}
		}()
		p.pkg, _ = conf.Check(path, asts, p.info)
	}()
	return p
}

// v1Refs replaces Ref with pointers in f.
func v1Refs(p *idiomPkg, f *idiomFile) {
	x := f.x
	isRef := func(e syntax.Expr) bool {
		n, ok := e.(*syntax.Name)
		if !ok || n.Value != "Ref" {
			return false
		}
		obj := p.info.Uses[n]
		if obj == nil {
			// (Ref receivers and calls are rewritten before they are
			// recorded.)
			return p.pkg == nil || p.pkg.Scope().Lookup("Ref") == nil
		}
		tn, ok := obj.(*types2.TypeName)
		return ok && tn.Pkg() != nil && tn.Pkg().Path() == preludePath
	}
	qual := func(pkg *types2.Package) string {
		if pkg == p.pkg || pkg.Path() == preludePath {
			return ""
		}
		for _, file := range f.ast.DeclList {
			if id, ok := file.(*syntax.ImportDecl); ok && id.Path != nil {
				if ip, _ := unquote(id.Path.Value); glossStdPath(ip) == pkg.Path() || ip == pkg.Path() {
					if id.LocalPkgName != nil {
						return id.LocalPkgName.Value
					}
				}
			}
		}
		return pkg.Name()
	}
	typeString := func(t types2.Type) string {
		return types2.TypeString(t, qual)
	}
	var stack []syntax.Node
	syntax.Inspect(f.ast, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		var parent syntax.Node
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		stack = append(stack, n)
		switch n := n.(type) {
		case *syntax.FuncDecl:
			// A Ref[T] receiver (the checker made it *T in the tree)
			if n.Recv != nil {
				o := x.off(n.Recv.Type.Pos())
				if o >= 3 && x.src[o] == '[' {
					o -= 3 // (an IndexExpr's position is its [)
				}
				if strings.HasPrefix(string(x.src[o:]), "Ref[") {
					if c, ok := x.match[o+3]; ok {
						x.replace(o, o+4, "*")
						x.replace(c, c+1, "")
					}
				}
			}
		case *syntax.IndexExpr:
			// Ref[T] -> *T (not Ref[T](v): the call handles it)
			if !isRef(n.X) {
				break
			}
			if c, ok := parent.(*syntax.CallExpr); ok && c.Fun == n {
				break
			}
			start := x.off(syntax.StartPos(n))
			x.replace(start, x.off(syntax.StartPos(n.Index)), "*")
			x.replace(x.end(n.Index), x.end(n), "")
		case *syntax.CallExpr:
			fun := n.Fun
			var targ syntax.Expr
			if ix, ok := fun.(*syntax.IndexExpr); ok {
				fun, targ = ix.X, ix.Index
			}
			if isRef(fun) && len(n.ArgList) == 1 {
				arg := n.ArgList[0]
				start := x.off(syntax.StartPos(n))
				astart := x.off(syntax.StartPos(arg))
				cend := v1CallEnd(x, n)
				// Ref(T()).m() is (&T()).m(): & binds looser than .m().
				switch par := parent.(type) {
				case *syntax.SelectorExpr:
					if par.X == n {
						x.replace(start, start, "(")
						x.replace(cend, cend, ")")
					}
				case *syntax.IndexExpr:
					if par.X == n {
						x.replace(start, start, "(")
						x.replace(cend, cend, ")")
					}
				}
				aend := cend - 1 // (the checker rewrites some arguments, T() say)
				if targ != nil {
					// Ref[T](v) -> &T(v), or &T(...v), a copy, if v is a
					// value of the struct type T.
					spread := ""
					if tv, ok := p.info.Types[arg]; ok && !tv.IsType() {
						if _, isStruct := tv.Type.Underlying().(*types2.Struct); isStruct {
							if _, lit := syntax.Unparen(arg).(*syntax.CompositeLit); !lit {
								spread = "..."
							}
						}
					} else if strings.HasSuffix(x.text(arg), ".get()") {
						spread = "..." // Ref[T](r.get()): a copy of what r holds
					}
					x.replace(start, astart, "&"+x.text(targ)+"("+spread)
					break
				}
				var T types2.Type
				if tv, ok := p.info.Types[n]; ok {
					if pt, ok := types2.Unalias(tv.Type).(*types2.Pointer); ok {
						T = pt.Elem()
					}
				}
				implicit := false
				switch a := syntax.Unparen(arg).(type) {
				case *syntax.ImplicitSelector:
					implicit = true
				case *syntax.CallExpr:
					_, implicit = a.Fun.(*syntax.ImplicitSelector)
				}
				if implicit && T != nil {
					// Ref(.V(...)) -> &T.V(...)
					x.replace(start, astart, "&"+typeString(T))
					x.replace(aend, cend, "")
					return true
				}
				switch a := syntax.Unparen(arg).(type) {
				case *syntax.CompositeLit:
					if a.Type == nil && T != nil {
						if _, isStruct := types2.Unalias(T).Underlying().(*types2.Struct); isStruct {
							// Ref({f: v}) -> &T(f: v)
							x.replace(start, astart+1, "&"+typeString(T)+"(")
							x.replace(x.off(a.Rbrace), cend, ")")
						} else {
							x.replace(start, astart, "&"+typeString(T)+"(")
						}
						return true
					}
				case *syntax.BasicLit:
					if T != nil {
						x.replace(start, astart, "&"+typeString(T)+"(")
						return true
					}
				case *syntax.Name, *syntax.IndexExpr:
					fmt.Fprintf(os.Stderr, "%s:%d: Ref(%s) copies a variable: check that &%s is right\n", f.name, n.Pos().Line(), x.text(arg), x.text(arg))
				}
				if os.Getenv("V1DEBUG") != "" {
					fmt.Fprintf(os.Stderr, "Ref %q: start %d astart %d aend %d cend %d %T\n", x.text(n), start, astart, aend, cend, arg)
				}
				x.replace(start, astart, "&")
				x.replace(aend, cend, "")
				break
			}
			// r.get() -> *r, r.set(v) -> *r = v
			sel, ok := n.Fun.(*syntax.SelectorExpr)
			// (get and set stay lower case when the checker found no such
			// method, on a *T that isn't a Ref.)
			isGet := sel != nil && (sel.Sel.Value == "Get" || sel.Sel.Value == "get")
			isSet := sel != nil && (sel.Sel.Value == "Set" || sel.Sel.Value == "set")
			if !ok || !isGet && !isSet || p.info.Selections[sel] != nil {
				break
			}
			tv, ok := p.info.Types[sel.X]
			if !ok || tv.IsType() {
				break
			}
			if _, ok := types2.Unalias(tv.Type).(*types2.Pointer); !ok {
				// (or a type parameter P *T)
				if _, ok := types2.CoreType(tv.Type).(*types2.Pointer); !ok {
					break
				}
			}
			xstart := x.off(syntax.StartPos(sel.X))
			xend := x.end(sel.X)
			cend := v1CallEnd(x, n)
			paren := false
			switch op := syntax.Unparen(sel.X).(type) {
			case *syntax.Operation:
				paren = true
			case *syntax.CallExpr:
				_ = op
			}
			if isGet {
				if len(n.ArgList) != 0 {
					break
				}
				outer := false
				switch par := parent.(type) {
				case *syntax.SelectorExpr, *syntax.IndexExpr, *syntax.SliceExpr:
					outer = true
				case *syntax.CallExpr:
					outer = par.Fun == n
				}
				pre, post := "*", ""
				if paren {
					pre, post = "*(", ")"
				}
				if outer {
					pre, post = "("+pre, post+")"
				}
				x.replace(xstart, xstart, pre)
				x.replace(xend, cend, post)
				break
			}
			if len(n.ArgList) != 1 {
				break
			}
			if _, ok := parent.(*syntax.ExprStmt); !ok {
				fmt.Fprintf(os.Stderr, "%s:%d: r.set(v) not in a statement: rewrite by hand\n", f.name, n.Pos().Line())
				break
			}
			arg := n.ArgList[0]
			pre := "*"
			if paren {
				pre = "*("
				x.replace(xend, xend, ")")
			}
			x.replace(xstart, xstart, pre)
			x.replace(xend, x.off(syntax.StartPos(arg)), " = ")
			x.replace(cend-1, cend, "")
		}
		return true
	})
}

// v1CallEnd returns the offset just past the closing parenthesis of the
// call c.
func v1CallEnd(x *fixer, c *syntax.CallExpr) int {
	o := x.end(c.Fun)
	for o < len(x.src) && x.src[o] != '(' {
		o++
	}
	if m, ok := x.match[o]; ok {
		return m + 1
	}
	return x.end(c)
}

// v1TestDirective reports whether src begins with a test/ directive
// (// run, // errorcheck, // skip, // compile).
func v1TestDirective(src []byte) bool {
	line := strings.TrimSpace(strings.SplitN(strings.TrimLeft(string(src), "\n"), "\n", 2)[0])
	for _, d := range []string{"// run", "// errorcheck", "// skip", "// compile", "// build"} {
		if strings.HasPrefix(line, d) {
			return true
		}
	}
	return false
}

// v1LazyMethods are the methods of List and Map that were eager.
var v1LazyMethods = map[string]map[string]bool{
	"List": {"Map": true, "Filter": true, "FlatMap": true, "Reverse": true},
	"Map":  {"Keys": true, "Values": true, "Entries": true},
}

// v1SeqMethods are the methods of Seq that a lazy result can go on to.
var v1SeqMethods = map[string]bool{"Map": true, "Filter": true, "FlatMap": true, "Reduce": true, "Find": true, "Any": true, "All": true, "Count": true, "First": true, "Collect": true, "Take": true}

// v1Lazy adds .collect() to the calls of f of the formerly eager methods
// of List and Map whose results are used as lists.
func v1Lazy(p *idiomPkg, f *idiomFile) {
	x := f.x
	var stack []syntax.Node
	syntax.Inspect(f.ast, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		stack = append(stack, n)
		call, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*syntax.SelectorExpr)
		if !ok {
			return true
		}
		s := p.info.Selections[sel]
		if s == nil {
			return true
		}
		fn, ok := s.Obj().(*types2.Func)
		if !ok || fn.Pkg() == nil || fn.Pkg().Path() != preludePath {
			return true
		}
		rt := fn.Type().(*types2.Signature).Recv().Type()
		if pt, ok := rt.(*types2.Pointer); ok {
			rt = pt.Elem()
		}
		named, ok := types2.Unalias(rt).(*types2.Named)
		if !ok || !v1LazyMethods[named.Origin().Obj().Name()][fn.Name()] {
			return true
		}
		// The parent: a method call on the result that Seq has too
		// keeps the chain lazy.
		if len(stack) >= 3 {
			if ps, ok := stack[len(stack)-2].(*syntax.SelectorExpr); ok && ps.X == n {
				if pc, ok := stack[len(stack)-3].(*syntax.CallExpr); ok && pc.Fun == ps {
					if v1SeqMethods[v1MethodName(p, ps)] {
						return true
					}
				}
			}
		}
		// for x := range xs.map(f) (one variable) works on a Seq.
		if len(stack) >= 2 {
			if rc, ok := stack[len(stack)-2].(*syntax.RangeClause); ok && rc.X == n {
				if l, ok := rc.Lhs.(*syntax.Name); ok && rc.Def || ok && l != nil {
					if _, isList := rc.Lhs.(*syntax.ListExpr); !isList {
						return true
					}
				}
			}
		}
		end := v1CallEnd(x, call)
		x.replace(end, end, ".collect()")
		return true
	})
}

// v1MethodName returns the name of the method selected by sel, as
// declared.
func v1MethodName(p *idiomPkg, sel *syntax.SelectorExpr) string {
	if s := p.info.Selections[sel]; s != nil {
		return s.Obj().Name()
	}
	return ""
}
