// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import (
	"fmt"
	"go/build/constraint"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

const debug = false
const trace = false

type parser struct {
	file  *PosBase
	errh  ErrorHandler
	mode  Mode
	gloss bool // parsing Gloss syntax (mode&GlossMode != 0)
	glossBase bool // parsing a file of the base layer (mode&GlossBaseMode != 0)

	// ahead holds tokens scanned beyond the current token (see peek).
	// It is only used when parsing Gloss syntax.
	ahead []tokenState

	// typeDepth is the nesting depth of the type being parsed. A union
	// T1 | T2 is only parsed at depth 0 (see typeOrNil).
	typeDepth int
	pragh     PragmaHandler
	scanner

	base      *PosBase // current position base
	first     error    // first error encountered
	errcnt    int      // number of errors encountered
	pragma    Pragma   // pragmas
	goVersion string   // Go version from //go:build line

	top        bool            // in top of file (before package clause)
	fnest      int             // function nesting level (for error handling)
	curFunc    *Name           // Gloss: the function whose body is being parsed, if any
	xnest      int             // expression nesting level (for complit ambiguity resolution)
	noArrow    bool            // Gloss: in a match pattern or guard, => ends it (no arrow functions)
	armStmt    bool            // Gloss: parsing a match arm's statement, whose list a comma at the end of a line ends
	syncPkgs   map[string]bool // Gloss: the names of imports of "sync" (for select calls)
	syncNames  map[string]bool // Gloss: select and otherwise imported from "sync" by name
	defaults   bool            // Gloss: the parameter list being parsed may have default values
	declParams bool            // Gloss: funcType is parsing a function declaration's type
	patLhs     Expr            // Gloss: pattern of if or for pattern := value, set by header
	patRhs     Expr            // and its value
	indent     []byte          // tracing support
}

func (p *parser) init(file *PosBase, r io.Reader, errh ErrorHandler, pragh PragmaHandler, mode Mode) {
	p.top = true
	p.file = file
	p.errh = errh
	p.mode = mode
	p.gloss = mode&GlossMode != 0
	p.glossBase = mode&GlossBaseMode != 0
	p.ahead = p.ahead[:0]
	p.pragh = pragh
	scanMode := directives
	if p.gloss {
		scanMode |= glossTokens
	}
	p.scanner.init(
		r,
		// Error and directive handler for scanner.
		// Because the (line, col) positions passed to the
		// handler is always at or after the current reading
		// position, it is safe to use the most recent position
		// base to compute the corresponding Pos value.
		func(line, col uint, msg string) {
			if msg[0] != '/' {
				p.errorAt(p.posAt(line, col), msg)
				return
			}

			// otherwise it must be a comment containing a line or go: directive.
			// //line directives must be at the start of the line (column colbase).
			// /*line*/ directives can be anywhere in the line.
			text := commentText(msg)
			if (col == colbase || msg[1] == '*') && strings.HasPrefix(text, "line ") {
				var pos Pos // position immediately following the comment
				if msg[1] == '/' {
					// line comment (newline is part of the comment)
					pos = MakePos(p.file, line+1, colbase)
				} else {
					// regular comment
					// (if the comment spans multiple lines it's not
					// a valid line directive and will be discarded
					// by updateBase)
					pos = MakePos(p.file, line, col+uint(len(msg)))
				}
				p.updateBase(pos, line, col+2+5, text[5:]) // +2 to skip over // or /*
				return
			}

			// go: directive (but be conservative and test)
			if strings.HasPrefix(text, "go:") {
				if p.top && strings.HasPrefix(msg, "//go:build") {
					if x, err := constraint.Parse(msg); err == nil {
						p.goVersion = constraint.GoVersion(x)
					}
				}
				if pragh != nil {
					p.pragma = pragh(p.posAt(line, col+2), p.scanner.blank, text, p.pragma) // +2 to skip over // or /*
				}
			}
		},
		scanMode,
	)

	p.base = file
	p.first = nil
	p.errcnt = 0
	p.pragma = nil

	p.fnest = 0
	p.xnest = 0
	p.indent = nil
}

// takePragma returns the current parsed pragmas
// and clears them from the parser state.
func (p *parser) takePragma() Pragma {
	prag := p.pragma
	p.pragma = nil
	return prag
}

// clearPragma is called at the end of a statement or
// other Go form that does NOT accept a pragma.
// It sends the pragma back to the pragma handler
// to be reported as unused.
func (p *parser) clearPragma() {
	if p.pragma != nil {
		p.pragh(p.pos(), p.scanner.blank, "", p.pragma)
		p.pragma = nil
	}
}

// updateBase sets the current position base to a new line base at pos.
// The base's filename, line, and column values are extracted from text
// which is positioned at (tline, tcol) (only needed for error messages).
func (p *parser) updateBase(pos Pos, tline, tcol uint, text string) {
	i, n, ok := trailingDigits(text)
	if i == 0 {
		return // ignore (not a line directive)
	}
	// i > 0

	if !ok {
		// text has a suffix :xxx but xxx is not a number
		p.errorAt(p.posAt(tline, tcol+i), "invalid line number: "+text[i:])
		return
	}

	var line, col uint
	i2, n2, ok2 := trailingDigits(text[:i-1])
	if ok2 {
		//line filename:line:col
		i, i2 = i2, i
		line, col = n2, n
		if col == 0 || col > PosMax {
			p.errorAt(p.posAt(tline, tcol+i2), "invalid column number: "+text[i2:])
			return
		}
		text = text[:i2-1] // lop off ":col"
	} else {
		//line filename:line
		line = n
	}

	if line == 0 || line > PosMax {
		p.errorAt(p.posAt(tline, tcol+i), "invalid line number: "+text[i:])
		return
	}

	// If we have a column (//line filename:line:col form),
	// an empty filename means to use the previous filename.
	filename := text[:i-1] // lop off ":line"
	trimmed := false
	if filename == "" && ok2 {
		filename = p.base.Filename()
		trimmed = p.base.Trimmed()
	} else if filename != "" {
		filename = filepath.Clean(filename)
		if !filepath.IsAbs(filename) {
			if dir := filepath.Dir(p.file.Filename()); dir != "." {
				filename = filepath.Join(dir, filename)
			}
		}
	}

	p.base = NewLineBase(pos, filename, trimmed, line, col)
}

func commentText(s string) string {
	if s[:2] == "/*" {
		return s[2 : len(s)-2] // lop off /* and */
	}

	// line comment (does not include newline)
	// (on Windows, the line comment may end in \r\n)
	i := len(s)
	if s[i-1] == '\r' {
		i--
	}
	return s[2:i] // lop off //, and \r at end, if any
}

func trailingDigits(text string) (uint, uint, bool) {
	i := strings.LastIndexByte(text, ':') // look from right (Windows filenames may contain ':')
	if i < 0 {
		return 0, 0, false // no ':'
	}
	// i >= 0
	n, err := strconv.ParseUint(text[i+1:], 10, 0)
	return uint(i + 1), uint(n), err == nil
}

func (p *parser) got(tok token) bool {
	if p.tok == tok {
		p.next()
		return true
	}
	return false
}

func (p *parser) want(tok token) {
	if !p.got(tok) {
		p.syntaxError("expected " + tokstring(tok))
		p.advance()
	}
}

// gotAssign is like got(_Assign) but it also accepts ":="
// (and reports an error) for better parser error recovery.
func (p *parser) gotAssign() bool {
	switch p.tok {
	case _Define:
		p.syntaxError("expected =")
		fallthrough
	case _Assign:
		p.next()
		return true
	}
	return false
}

// ----------------------------------------------------------------------------
// Error handling

// posAt returns the Pos value for (line, col) and the current position base.
func (p *parser) posAt(line, col uint) Pos {
	return MakePos(p.base, line, col)
}

// errorAt reports an error at the given position.
func (p *parser) errorAt(pos Pos, msg string) {
	err := Error{pos, msg}
	if p.first == nil {
		p.first = err
	}
	p.errcnt++
	if p.errh == nil {
		panic(p.first)
	}
	p.errh(err)
}

// syntaxErrorAt reports a syntax error at the given position.
func (p *parser) syntaxErrorAt(pos Pos, msg string) {
	if trace {
		p.print("syntax error: " + msg)
	}

	if p.tok == _EOF && p.first != nil {
		return // avoid meaningless follow-up errors
	}

	// add punctuation etc. as needed to msg
	switch {
	case msg == "":
		// nothing to do
	case strings.HasPrefix(msg, "in "), strings.HasPrefix(msg, "at "), strings.HasPrefix(msg, "after "):
		msg = " " + msg
	case strings.HasPrefix(msg, "expected "):
		msg = ", " + msg
	default:
		// plain error - we don't care about current token
		p.errorAt(pos, "syntax error: "+msg)
		return
	}

	// determine token string
	var tok string
	switch p.tok {
	case _Name:
		tok = "name " + p.lit
	case _Semi:
		tok = p.lit
	case _Literal:
		tok = "literal " + p.lit
	case _Operator:
		tok = p.op.String()
	case _AssignOp:
		tok = p.op.String() + "="
	case _IncOp:
		tok = p.op.String()
		tok += tok
	default:
		tok = tokstring(p.tok)
	}

	// TODO(gri) This may print "unexpected X, expected Y".
	//           Consider "got X, expected Y" in this case.
	p.errorAt(pos, "syntax error: unexpected "+tok+msg)
}

// tokstring returns the English word for selected punctuation tokens
// for more readable error messages. Use tokstring (not tok.String())
// for user-facing (error) messages; use tok.String() for debugging
// output.
func tokstring(tok token) string {
	switch tok {
	case _Comma:
		return "comma"
	case _Semi:
		return "semicolon or newline"
	}
	s := tok.String()
	if _Break <= tok && tok <= _Var {
		return "keyword " + s
	}
	return s
}

// Convenience methods using the current token position.
func (p *parser) pos() Pos               { return p.posAt(p.line, p.col) }
func (p *parser) error(msg string)       { p.errorAt(p.pos(), msg) }
func (p *parser) syntaxError(msg string) { p.syntaxErrorAt(p.pos(), msg) }

// The stopset contains keywords that start a statement.
// They are good synchronization points in case of syntax
// errors and (usually) shouldn't be skipped over.
const stopset uint64 = 1<<_Break |
	1<<_Const |
	1<<_Continue |
	1<<_Defer |
	1<<_Fallthrough |
	1<<_For |
	1<<_Go |
	1<<_Goto |
	1<<_If |
	1<<_Return |
	1<<_Select |
	1<<_Switch |
	1<<_Type |
	1<<_Var

// advance consumes tokens until it finds a token of the stopset or followlist.
// The stopset is only considered if we are inside a function (p.fnest > 0).
// The followlist is the list of valid tokens that can follow a production;
// if it is empty, exactly one (non-EOF) token is consumed to ensure progress.
func (p *parser) advance(followlist ...token) {
	if trace {
		p.print(fmt.Sprintf("advance %s", followlist))
	}

	// compute follow set
	// (not speed critical, advance is only called in error situations)
	var followset uint64 = 1 << _EOF // don't skip over EOF
	if len(followlist) > 0 {
		if p.fnest > 0 {
			followset |= stopset
		}
		for _, tok := range followlist {
			followset |= 1 << tok
		}
	}

	for !contains(followset, p.tok) {
		if trace {
			p.print("skip " + p.tok.String())
		}
		p.next()
		if len(followlist) == 0 {
			break
		}
	}

	if trace {
		p.print("next " + p.tok.String())
	}
}

// usage: defer p.trace(msg)()
func (p *parser) trace(msg string) func() {
	p.print(msg + " (")
	const tab = ". "
	p.indent = append(p.indent, tab...)
	return func() {
		p.indent = p.indent[:len(p.indent)-len(tab)]
		if x := recover(); x != nil {
			panic(x) // skip print_trace
		}
		p.print(")")
	}
}

func (p *parser) print(msg string) {
	fmt.Printf("%5d: %s%s\n", p.line, p.indent, msg)
}

// ----------------------------------------------------------------------------
// Package files
//
// Parse methods are annotated with matching Go productions as appropriate.
// The annotations are intended as guidelines only since a single Go grammar
// rule may be covered by multiple parse methods and vice versa.
//
// Excluding methods returning slices, parse methods named xOrNil may return
// nil; all others are expected to return a valid non-nil node.

// SourceFile = PackageClause ";" { ImportDecl ";" } { TopLevelDecl ";" } .
func (p *parser) fileOrNil() *File {
	if trace {
		defer p.trace("file")()
	}

	f := new(File)
	f.pos = p.pos()
	f.Gloss = p.gloss

	// PackageClause
	f.GoVersion = p.goVersion
	p.top = false
	if p.gloss && p.tok != _Package {
		// Gloss: the package clause may be left out.
		f.PkgName = NewName(p.pos(), "")
		f.PkgImplicit = true
	} else {
		if !p.got(_Package) {
			p.syntaxError("package statement must be first")
			return nil
		}
		f.Pragma = p.takePragma()
		f.PkgName = p.name()
		p.want(_Semi)
	}

	// don't bother continuing if package clause has errors
	if p.first != nil {
		return nil
	}

	// Accept import declarations anywhere for error tolerance, but complain.
	// { ( ImportDecl | TopLevelDecl ) ";" }
	prev := _Import
	for p.tok != _EOF {
		if p.tok == _Import && prev != _Import {
			p.syntaxError("imports must appear before other declarations")
		}
		prev = p.tok

		pub := false
		if p.gloss && p.tok == _Name && p.lit == "pub" {
			switch p.peek(0) {
			case _Func, _Type, _Var, _Const, _Struct, _Interface:
				// Gloss: pub marks a declaration other packages can use.
				p.next()
				pub = true
			case _Name:
				if p.ahead[0].lit == "enum" {
					p.next()
					pub = true
				}
			}
		}
		ndecl := len(f.DeclList)

		switch {
		case p.gloss && p.typeKeywordAhead():
			// Gloss: struct T {...}, enum T {...}, interface T {...}
			f.DeclList = append(f.DeclList, p.keywordTypeDecl())
			goto declared
		case p.gloss && !pub && p.extendAhead():
			// Gloss: extend T {...}
			f.DeclList = append(f.DeclList, p.extendDecl()...)
			goto declared
		}

		switch p.tok {
		case _Import:
			p.next()
			f.DeclList = p.appendGroup(f.DeclList, p.importDecl)

		case _Const:
			p.next()
			f.DeclList = p.appendGroup(f.DeclList, p.constDecl)

		case _Type:
			p.next()
			f.DeclList = p.appendGroup(f.DeclList, p.typeDecl)

		case _Var:
			p.next()
			f.DeclList = p.appendGroup(f.DeclList, p.varDecl)

		case _Func:
			p.next()
			if p.gloss && p.tok == _Name && p.peek(0) == _Assign {
				f.DeclList = append(f.DeclList, p.overloadDecl())
				break
			}
			if d := p.funcDeclOrNil(); d != nil {
				f.DeclList = append(f.DeclList, d)
			}

		default:
			if p.gloss && p.tok == _Name && p.odinConstAhead() {
				// Gloss: N :: v
				f.DeclList = append(f.DeclList, p.odinConst())
				break
			}
			if p.tok == _Lbrace && len(f.DeclList) > 0 && isEmptyFuncDecl(f.DeclList[len(f.DeclList)-1]) {
				// opening { of function declaration on next line
				p.syntaxError("unexpected semicolon or newline before {")
			} else {
				p.syntaxError("non-declaration statement outside function body")
			}
			p.advance(_Import, _Const, _Type, _Var, _Func)
			continue
		}
	declared:
		if p.gloss {
			// Gloss: the methods declared in a type's braces are
			// declarations of the file.
			for _, d := range f.DeclList[ndecl:] {
				if td, ok := d.(*TypeDecl); ok {
					for _, m := range td.Methods {
						f.DeclList = append(f.DeclList, m)
					}
				}
			}
		}
		if pub {
			for _, d := range f.DeclList[ndecl:] {
				if fd, ok := d.(*FuncDecl); ok && fd.Recv != nil && fd.Method {
					continue // (a method in the braces of a pub type)
				}
				markPub(d)
			}
		}
		if p.gloss {
			// Gloss: the default values of a function's parameters
			// are constants that its callers, in any package, read.
			for _, d := range f.DeclList[ndecl:] {
				if fd, ok := d.(*FuncDecl); ok {
					f.DeclList = append(f.DeclList, defaultConsts(fd)...)
				}
			}
		}

		// Reset p.pragma BEFORE advancing to the next token (consuming ';')
		// since comments before may set pragmas for the next function decl.
		p.clearPragma()

		if p.tok != _EOF && !p.got(_Semi) {
			p.syntaxError("after top level declaration")
			p.advance(_Import, _Const, _Type, _Var, _Func)
		}
	}
	// p.tok == _EOF

	p.clearPragma()
	f.EOF = p.pos()

	return f
}

func isEmptyFuncDecl(dcl Decl) bool {
	f, ok := dcl.(*FuncDecl)
	return ok && f.Body == nil
}

// ----------------------------------------------------------------------------
// Declarations

// list parses a possibly empty, sep-separated list of elements, optionally
// followed by sep, and closed by close (or EOF). sep must be one of _Comma
// or _Semi, and close must be one of _Rparen, _Rbrace, or _Rbrack.
//
// For each list element, f is called. Specifically, unless we're at close
// (or EOF), f is called at least once. After f returns true, no more list
// elements are accepted. list returns the position of the closing token.
//
// list = [ f { sep f } [sep] ] close .
func (p *parser) list(context string, sep, close token, f func() bool) Pos {
	if debug && (sep != _Comma && sep != _Semi || close != _Rparen && close != _Rbrace && close != _Rbrack && close != _Rangle) {
		panic("invalid sep or close argument for list")
	}

	done := false
	for p.rangleIf(close) && p.tok != _EOF && p.tok != close && !done {
		done = f()
		p.rangleIf(close)
		// sep is optional before close
		if !p.got(sep) && p.tok != close {
			p.syntaxError(fmt.Sprintf("in %s; possibly missing %s or %s", context, tokstring(sep), tokstring(close)))
			p.advance(_Rparen, _Rbrack, _Rbrace)
			if p.tok != close {
				// position could be better but we had an error so we don't care
				return p.pos()
			}
		}
	}

	pos := p.pos()
	if close == _Rangle {
		p.wantRangle()
		return pos
	}
	p.want(close)
	return pos
}

// appendGroup(f) = f | "(" { f ";" } ")" . // ";" is optional before ")"
func (p *parser) appendGroup(list []Decl, f func(*Group) Decl) []Decl {
	if p.tok == _Lparen {
		g := new(Group)
		p.clearPragma()
		p.next() // must consume "(" after calling clearPragma!
		p.list("grouped declaration", _Semi, _Rparen, func() bool {
			if x := f(g); x != nil {
				list = append(list, x)
			}
			return false
		})
	} else {
		if x := f(nil); x != nil {
			list = append(list, x)
		}
	}
	return list
}

// ImportSpec = [ "." | PackageName ] ImportPath .
// ImportPath = string_lit .
func (p *parser) importDecl(group *Group) Decl {
	if trace {
		defer p.trace("importDecl")()
	}

	d := new(ImportDecl)
	d.pos = p.pos()
	d.Group = group
	d.Pragma = p.takePragma()

	switch p.tok {
	case _Name:
		if p.gloss {
			p.syntaxError(`a renamed import is written import "path" as name`)
		}
		d.LocalPkgName = p.name()
	case _Dot:
		if p.gloss {
			p.syntaxError(`a dot import is written import "path" as *`)
		}
		d.LocalPkgName = NewName(p.pos(), ".")
		p.next()
	}
	d.Path = p.oliteral()
	if d.Path == nil {
		p.syntaxError("missing import path")
		p.advance(_Semi, _Rparen)
		return d
	}
	if !d.Path.Bad && d.Path.Kind != StringLit {
		p.syntaxErrorAt(d.Path.Pos(), "import path must be a string")
		d.Path.Bad = true
	}
	// d.Path.Bad || d.Path.Kind == StringLit

	defer p.noteSyncImport(d)
	if p.gloss && p.tok == _Name && p.lit == "as" {
		// Gloss: import "fmt" as format, import "fmt" as { printf, println },
		// import "fmt" as * (every name the package exports)
		p.next()
		switch p.tok {
		case _Name:
			d.LocalPkgName = p.name()
		case _Star:
			d.LocalPkgName = NewName(p.pos(), ".")
			d.All = true
			line := p.line
			p.next()
			p.newlineSemi(line)
		case _Lbrace:
			p.next()
			for p.tok != _EOF && p.tok != _Rbrace {
				if p.tok == _Select {
					// import "sync" as { select }
					d.Names = append(d.Names, NewName(p.pos(), "select"))
					p.next()
				} else {
					d.Names = append(d.Names, p.name())
				}
				if !p.got(_Comma) {
					break
				}
			}
			p.want(_Rbrace)
			if len(d.Names) == 0 {
				p.syntaxError("import \"path\" as { ... } needs at least one name")
			}
		default:
			p.syntaxError("expected a name, { names } or * after as")
			p.advance(_Semi, _Rparen)
		}
	}

	return d
}

// ConstSpec = IdentifierList [ [ Type ] "=" ExpressionList ] .
func (p *parser) constDecl(group *Group) Decl {
	if trace {
		defer p.trace("constDecl")()
	}

	d := new(ConstDecl)
	d.pos = p.pos()
	d.Group = group
	d.Pragma = p.takePragma()

	d.NameList = p.nameList(p.name())
	if p.tok != _EOF && p.tok != _Semi && p.tok != _Rparen {
		d.Type = p.typeOrNil()
		if p.gotAssign() {
			d.Values = p.exprList()
		}
	}

	return d
}

// odinConstAhead reports whether the current name starts a Gloss
// constant declaration, Odin-style: a list of names, ":", an optional
// type, and ":" (N :: v or N : T : v). Nested labels (a: b: for ...) are
// not constant declarations.
func (p *parser) odinConstAhead() bool {
	i := 0
	for p.peek(i) == _Comma && p.peek(i+1) == _Name {
		i += 2
	}
	if p.peek(i) != _Colon {
		return false
	}
	i++
	if p.peek(i) == _Colon {
		return true
	}
	if isStmtKeyword(p.peek(i)) {
		return false
	}
	depth := 0
	for j := i; ; j++ {
		switch p.peek(j) {
		case _Lparen, _Lbrack, _Lbrace:
			depth++
		case _Rparen, _Rbrack, _Rbrace:
			if depth == 0 {
				return false
			}
			depth--
		case _Colon:
			if depth > 0 {
				continue
			}
			if j == i || isStmtKeyword(p.peek(j+1)) {
				return false
			}
			// a: b: c: is a chain of labels
			return !(j == i+1 && p.peek(j+1) == _Name && p.peek(j+2) == _Colon)
		case _Semi, _EOF, _Assign, _Define:
			return false
		}
	}
}

func isStmtKeyword(t token) bool {
	switch t {
	case _For, _Switch, _Select, _If, _Go, _Defer, _Return, _Break, _Continue, _Goto, _Fallthrough, _Lbrace, _Semi, _EOF, _Rbrace:
		return true
	}
	return false
}

// odinConst parses a Gloss constant declaration.
//
//	ConstDecl = IdentifierList ":" [ Type ] ":" ExpressionList .
func (p *parser) odinConst() *ConstDecl {
	d := new(ConstDecl)
	d.pos = p.pos()
	d.Pragma = p.takePragma()
	d.Odin = true
	d.NameList = p.nameList(p.name())
	p.want(_Colon)
	if p.tok != _Colon {
		d.Type = p.type_()
	}
	p.want(_Colon)
	d.Values = p.exprList()
	return d
}

// TypeSpec = identifier [ TypeParams ] [ "=" ] Type .
func (p *parser) typeDecl(group *Group) Decl {
	if trace {
		defer p.trace("typeDecl")()
	}

	d := new(TypeDecl)
	d.pos = p.pos()
	d.Group = group
	d.Pragma = p.takePragma()

	d.Name = p.name()
	if p.gloss && p.lss() {
		// Gloss: type T<P any> U
		p.next()
		d.TParamList = p.paramList(nil, nil, _Rangle, true, false)
		if len(d.TParamList) == 0 {
			p.syntaxError("empty type parameter list")
		}
		d.Alias = p.gotAssign()
		d.Type = p.typeDeclType()
	} else if p.tok == _Lbrack {
		// d.Name "[" ...
		// array/slice type or type parameter list
		pos := p.pos()
		p.next()
		switch p.tok {
		case _Name:
			// We may have an array type or a type parameter list.
			// In either case we expect an expression x (which may
			// just be a name, or a more complex expression) which
			// we can analyze further.
			//
			// A type parameter list may have a type bound starting
			// with a "[" as in: P []E. In that case, simply parsing
			// an expression would lead to an error: P[] is invalid.
			// But since index or slice expressions are never constant
			// and thus invalid array length expressions, if the name
			// is followed by "[" it must be the start of an array or
			// slice constraint. Only if we don't see a "[" do we
			// need to parse a full expression. Notably, name <- x
			// is not a concern because name <- x is a statement and
			// not an expression.
			var x Expr = p.name()
			if p.tok != _Lbrack {
				// To parse the expression starting with name, expand
				// the call sequence we would get by passing in name
				// to parser.expr, and pass in name to parser.pexpr.
				p.xnest++
				x = p.binaryExpr(p.pexpr(x, false), 0)
				p.xnest--
			}
			// Analyze expression x. If we can split x into a type parameter
			// name, possibly followed by a type parameter type, we consider
			// this the start of a type parameter list, with some caveats:
			// a single name followed by "]" tilts the decision towards an
			// array declaration; a type parameter type that could also be
			// an ordinary expression but which is followed by a comma tilts
			// the decision towards a type parameter list.
			if pname, ptype := extractName(x, p.tok == _Comma); pname != nil && (ptype != nil || p.tok != _Rbrack) {
				// d.Name "[" pname ...
				// d.Name "[" pname ptype ...
				// d.Name "[" pname ptype "," ...
				d.TParamList = p.paramList(pname, ptype, _Rbrack, true, false) // ptype may be nil
				if p.gloss {
					p.bracketGenerics(pos)
				}
				d.Alias = p.gotAssign()
				d.Type = p.typeDeclType()
			} else {
				// d.Name "[" pname "]" ...
				// d.Name "[" x ...
				d.Type = p.arrayType(pos, x)
			}
		case _Rbrack:
			// d.Name "[" "]" ...
			p.next()
			d.Type = p.sliceType(pos)
		default:
			// d.Name "[" ...
			d.Type = p.arrayType(pos, nil)
		}
	} else {
		d.Alias = p.gotAssign()
		d.Type = p.typeDeclType()
	}

	if d.Type == nil {
		d.Type = p.badExpr()
		p.syntaxError("in type declaration")
		p.advance(_Semi, _Rparen)
	}

	if p.gloss && !d.Alias {
		kw := ""
		switch d.Type.(type) {
		case *StructType:
			kw = "struct"
		case *EnumType:
			kw = "enum"
		case *InterfaceType:
			kw = "interface"
		}
		if kw != "" && !GlossOldDecls {
			p.errorAt(d.Pos(), fmt.Sprintf("write %s %s { ... }, not type %s %s { ... } (glosstool v1 rewrites it)", kw, d.Name.Value, d.Name.Value, kw))
		}
	}
	if p.gloss && p.tok == _Lbrace && !d.Alias {
		// Gloss: type Celsius float { fn f() float { ... } }
		p.typeMethods(d)
	}

	return d
}

// extractName splits the expression x into (name, expr) if syntactically
// x can be written as name expr. The split only happens if expr is a type
// element (per the isTypeElem predicate) or if force is set.
// If x is just a name, the result is (name, nil). If the split succeeds,
// the result is (name, expr). Otherwise the result is (nil, x).
// Examples:
//
//	x           force    name    expr
//	------------------------------------
//	P*[]int     T/F      P       *[]int
//	P*E         T        P       *E
//	P*E         F        nil     P*E
//	P([]int)    T/F      P       []int
//	P(E)        T        P       E
//	P(E)        F        nil     P(E)
//	P*E|F|~G    T/F      P       *E|F|~G
//	P*E|F|G     T        P       *E|F|G
//	P*E|F|G     F        nil     P*E|F|G
func extractName(x Expr, force bool) (*Name, Expr) {
	switch x := x.(type) {
	case *Name:
		return x, nil
	case *Operation:
		if x.Y == nil {
			break // unary expr
		}
		switch x.Op {
		case Mul:
			if name, _ := x.X.(*Name); name != nil && (force || isTypeElem(x.Y)) {
				// x = name *x.Y
				op := *x
				op.X, op.Y = op.Y, nil // change op into unary *op.Y
				return name, &op
			}
		case Or:
			if name, lhs := extractName(x.X, force || isTypeElem(x.Y)); name != nil && lhs != nil {
				// x = name lhs|x.Y
				op := *x
				op.X = lhs
				return name, &op
			}
		}
	case *CallExpr:
		if name, _ := x.Fun.(*Name); name != nil {
			if len(x.ArgList) == 1 && !x.HasDots && (force || isTypeElem(x.ArgList[0])) {
				// The parser doesn't keep unnecessary parentheses.
				// Set the flag below to keep them, for testing
				// (see go.dev/issues/69206).
				const keep_parens = false
				if keep_parens {
					// x = name (x.ArgList[0])
					px := new(ParenExpr)
					px.pos = x.pos // position of "(" in call
					px.X = x.ArgList[0]
					return name, px
				} else {
					// x = name x.ArgList[0]
					return name, Unparen(x.ArgList[0])
				}
			}
		}
	}
	return nil, x
}

// isTypeElem reports whether x is a (possibly parenthesized) type element expression.
// The result is false if x could be a type element OR an ordinary (value) expression.
func isTypeElem(x Expr) bool {
	switch x := x.(type) {
	case *ArrayType, *StructType, *FuncType, *InterfaceType, *SliceType, *MapType, *ChanType:
		return true
	case *Operation:
		return isTypeElem(x.X) || (x.Y != nil && isTypeElem(x.Y)) || x.Op == Tilde
	case *ParenExpr:
		return isTypeElem(x.X)
	}
	return false
}

// VarSpec = IdentifierList ( Type [ "=" ExpressionList ] | "=" ExpressionList ) .
func (p *parser) varDecl(group *Group) Decl {
	if trace {
		defer p.trace("varDecl")()
	}

	d := new(VarDecl)
	d.pos = p.pos()
	d.Group = group
	d.Pragma = p.takePragma()

	d.NameList = p.nameList(p.name())
	if p.gotAssign() {
		d.Values = p.exprList()
	} else {
		d.Type = p.type_()
		if p.gotAssign() {
			d.Values = p.exprList()
		}
	}

	return d
}

// FunctionDecl = "func" FunctionName [ TypeParams ] ( Function | Signature ) .
// FunctionName = identifier .
// Function     = Signature FunctionBody .
// MethodDecl   = "func" Receiver MethodName ( Function | Signature ) .
// Receiver     = Parameters .
func (p *parser) funcDeclOrNil() *FuncDecl {
	if trace {
		defer p.trace("funcDecl")()
	}

	f := new(FuncDecl)
	f.pos = p.pos()
	f.Pragma = p.takePragma()

	hasRecv := false
	if p.got(_Lparen) {
		hasRecv = true
		rcvr := p.paramList(nil, nil, _Rparen, false, false)
		switch len(rcvr) {
		case 0:
			p.error("method has no receiver")
		default:
			p.error("method has multiple receivers")
			fallthrough
		case 1:
			f.Recv = rcvr[0]
		}
	}

	if p.gloss && hasRecv && !GlossOldDecls {
		p.errorAt(f.pos, "Gloss declares methods in their type's braces: struct T { fn m() { ... } }, with self as the receiver (glosstool v1 rewrites it)")
	}
	if p.gloss && hasRecv && p.tok != _Name && p.tok >= _Break && p.tok <= _Var {
		// Gloss: a keyword can name a method, as in xs.map(f).
		f.Name = NewName(p.pos(), p.tok.String())
		p.next()
		f.TParamList, f.Type = p.funcType("")
	} else if p.gloss && p.tok == _Select {
		// Gloss: fn select (sync's select function)
		f.Name = NewName(p.pos(), "select")
		p.next()
		p.declParams = true
		f.TParamList, f.Type = p.funcType("")
	} else if p.tok == _Name {
		f.Name = p.name()
		p.declParams = p.gloss
		f.TParamList, f.Type = p.funcType("")
	} else {
		f.Name = NewName(p.pos(), "_")
		f.Type = new(FuncType)
		f.Type.pos = p.pos()
		msg := "expected name or ("
		if hasRecv {
			msg = "expected name"
		}
		p.syntaxError(msg)
		p.advance(_Lbrace, _Semi)
	}

	if p.tok == _Lbrace {
		outer := p.curFunc
		p.curFunc = f.Name
		f.Body = p.funcBody()
		p.curFunc = outer
	}

	return f
}

func (p *parser) funcBody() *BlockStmt {
	p.fnest++
	errcnt := p.errcnt
	body := p.blockStmt("")
	p.fnest--

	// Don't check branches if there were syntax errors in the function
	// as it may lead to spurious errors (e.g., see test/switch2.go) or
	// possibly crashes due to incomplete syntax trees.
	if p.mode&CheckBranches != 0 && errcnt == p.errcnt {
		checkBranches(body, p.errh)
	}

	return body
}

// ----------------------------------------------------------------------------
// Expressions

func (p *parser) expr() Expr {
	if trace {
		defer p.trace("expr")()
	}

	return p.binaryExpr(nil, 0)
}

// Expression = UnaryExpr | Expression binary_op Expression .
func (p *parser) binaryExpr(x Expr, prec int) Expr {
	// don't trace binaryExpr - only leads to overly nested trace output

	if x == nil {
		x = p.unaryExpr()
	}
	for (p.tok == _Operator || p.tok == _Star || p.gloss && p.tok == _Name && p.lit == "is" && precCmp > prec) && p.prec > prec || p.gloss && p.tok == _Name && p.lit == "is" && precCmp > prec {
		if p.tok == _Name {
			// Gloss: x is T
			t := new(IsExpr)
			t.pos = p.pos()
			p.next()
			t.X = x
			t.Type = p.type_()
			x = t
			continue
		}
		if p.op == Pipe {
			x = p.pipe(x)
			continue
		}
		t := new(Operation)
		t.pos = p.pos()
		t.Op = p.op
		tprec := p.prec
		p.next()
		t.X = x
		t.Y = p.binaryExpr(nil, tprec)
		x = t
	}
	return x
}

// pipe parses the right-hand side of the Gloss pipeline x |> f. The
// current token is |>. The pipeline is the call of f with x as its first
// argument, or in place of the argument _ if there is one:
//
//	x |> f          f(x)
//	x |> f(a, b)    f(x, a, b)
//	x |> f(a, _)    f(a, x)
//	x |> _.m(a)     x.m(a)
func (p *parser) pipe(x Expr) Expr {
	pos := p.pos()
	if !p.gloss {
		p.syntaxError("unexpected |>")
	}
	p.next()
	f := p.binaryExpr(nil, precPipe)
	if c, ok := f.(*CallExpr); ok && c.Pipe == 0 {
		// x |> _.m(a) is x.m(a), Scala-style.
		if sel, ok := c.Fun.(*SelectorExpr); ok {
			if n, ok := sel.X.(*Name); ok && n.Value == "_" {
				sel.X = x
				c.PipeRecv = true
				return c
			}
		}
	}
	if c, ok := f.(*CallExpr); ok && c.Pipe == 0 && !c.HasDots {
		for i, arg := range c.ArgList {
			if n, ok := arg.(*Name); ok && n.Value == "_" {
				c.ArgList[i] = x
				c.Pipe = i + 1
				return c
			}
		}
		c.ArgList = append([]Expr{x}, c.ArgList...)
		c.Pipe = 1
		return c
	}
	c := new(CallExpr)
	c.pos = pos
	c.Fun = f
	c.ArgList = []Expr{x}
	c.Pipe = 1
	c.Bare = true
	return c
}

// UnaryExpr = PrimaryExpr | unary_op UnaryExpr .
func (p *parser) unaryExpr() Expr {
	if trace {
		defer p.trace("unaryExpr")()
	}

	switch p.tok {
	case _Operator, _Star:
		switch p.op {
		case Mul, Add, Sub, Not, Xor, Tilde:
			x := new(Operation)
			x.pos = p.pos()
			x.Op = p.op
			p.next()
			x.X = p.unaryExpr()
			return x

		case And:
			x := new(Operation)
			x.pos = p.pos()
			x.Op = And
			p.next()
			// unaryExpr may have returned a parenthesized composite literal
			// (see comment in operand) - remove parentheses if any
			x.X = Unparen(p.unaryExpr())
			return x
		}

	case _Arrow:
		// receive op (<-x) or receive-only channel (<-chan E)
		pos := p.pos()
		p.next()

		// If the next token is _Chan we still don't know if it is
		// a channel (<-chan int) or a receive op (<-chan int(ch)).
		// We only know once we have found the end of the unaryExpr.

		x := p.unaryExpr()

		// There are two cases:
		//
		//   <-chan...  => <-x is a channel type
		//   <-x        => <-x is a receive operation
		//
		// In the first case, <- must be re-associated with
		// the channel type parsed already:
		//
		//   <-(chan E)   =>  (<-chan E)
		//   <-(chan<-E)  =>  (<-chan (<-E))

		if _, ok := x.(*ChanType); ok {
			// x is a channel type => re-associate <-
			dir := SendOnly
			t := x
			for dir == SendOnly {
				c, ok := t.(*ChanType)
				if !ok {
					break
				}
				dir = c.Dir
				if dir == RecvOnly {
					// t is type <-chan E but <-<-chan E is not permitted
					// (report same error as for "type _ <-<-chan E")
					p.syntaxError("unexpected <-, expected chan")
					// already progressed, no need to advance
				}
				c.Dir = RecvOnly
				t = c.Elem
			}
			if dir == SendOnly {
				// channel dir is <- but channel element E is not a channel
				// (report same error as for "type _ <-chan<-E")
				p.syntaxError(fmt.Sprintf("unexpected %s, expected chan", String(t)))
				// already progressed, no need to advance
			}
			return x
		}

		// x is not a channel type => we have a receive op
		o := new(Operation)
		o.pos = pos
		o.Op = Recv
		o.X = x
		return o
	}

	// TODO(mdempsky): We need parens here so we can report an
	// error for "(x) := true". It should be possible to detect
	// and reject that more efficiently though.
	return p.pexpr(nil, true)
}

// callStmt parses call-like statements that can be preceded by 'defer' and 'go'.
func (p *parser) callStmt() *CallStmt {
	if trace {
		defer p.trace("callStmt")()
	}

	s := new(CallStmt)
	s.pos = p.pos()
	s.Tok = p.tok // _Defer or _Go
	if p.gloss && p.tok == _Name && p.lit == "spawn" {
		s.Tok = _Go
		s.Spawn = true
	}
	p.next()

	if p.gloss && p.tok == _Lbrace {
		// Gloss: go { ... } and defer { ... } run a block, like
		// go func() { ... }().
		s.Call = p.blockCall()
		return s
	}

	x := p.pexpr(nil, p.tok == _Lparen) // keep_parens so we can report error below
	if t := Unparen(x); t != x {
		p.errorAt(x.Pos(), fmt.Sprintf("expression in %s must not be parenthesized", s.Tok))
		// already progressed, no need to advance
		x = t
	}

	s.Call = x
	return s
}

// blockCall parses a Gloss block { ... } as a call of a function literal
// with no parameters and that block as its body.
func (p *parser) blockCall() *CallExpr {
	pos := p.pos()
	f := new(FuncLit)
	f.pos = pos
	f.Type = new(FuncType)
	f.Type.pos = pos
	f.Body = p.funcBody()
	f.Block = true
	c := new(CallExpr)
	c.pos = pos
	c.Fun = f
	return c
}

// Operand     = Literal | OperandName | MethodExpr | "(" Expression ")" .
// Literal     = BasicLit | CompositeLit | FunctionLit .
// BasicLit    = int_lit | float_lit | imaginary_lit | rune_lit | string_lit .
// OperandName = identifier | QualifiedIdent.
func (p *parser) operand(keep_parens bool) Expr {
	if trace {
		defer p.trace("operand " + p.tok.String())()
	}

	if p.gloss && p.tok == _Select && p.peek(0) == _Lparen {
		// Gloss: select(...) calls sync's select (imported as { select })
		n := NewName(p.pos(), "select")
		p.next()
		return n
	}

	switch p.tok {
	case _Name:
		if p.gloss {
			return p.glossName()
		}
		return p.name()

	case _Literal:
		if p.gloss && (p.kind == TemplateHeadLit || p.kind == StringLit && strings.HasPrefix(p.lit, "`") && strings.Contains(p.lit, "\\${")) {
			return p.templateLit()
		}
		return p.oliteral()

	case _Dot:
		// Gloss: .Name is a variant of the expected enum type.
		if p.gloss && p.peek(0) == _Name {
			s := new(ImplicitSelector)
			s.pos = p.pos()
			p.next()
			s.Sel = p.name()
			return s
		}
		x := p.badExpr()
		p.syntaxError("expected expression")
		p.advance(_Rparen, _Rbrack, _Rbrace)
		return x

	case _Switch:
		if p.gloss {
			return p.switchExpr()
		}
		x := p.badExpr()
		p.syntaxError("expected expression")
		p.advance(_Rparen, _Rbrack, _Rbrace)
		return x

	case _Lbrace:
		// Gloss: an object literal whose type is inferred from the
		// context, {k: v, ...}: a struct value or a map. As with other
		// composite literals, it must be parenthesized in the header of
		// an if, for, or switch.
		if p.gloss && p.xnest >= 0 {
			return p.objLit()
		}
		x := p.badExpr()
		p.syntaxError("expected expression")
		p.advance(_Rparen, _Rbrack, _Rbrace)
		return x

	case _Lparen:
		if p.gloss && !p.noArrow && p.arrowAhead() {
			return p.arrowFunc()
		}
		pos := p.pos()
		p.next()
		p.xnest++
		if p.gloss && p.tok == _Rparen {
			// Gloss: there is no empty tuple; the unit value is void().
			p.syntaxErrorAt(pos, "there is no empty tuple (): the unit value is void()")
			t := new(TupleExpr)
			t.pos = pos
			t.Rparen = p.pos()
			p.next()
			p.xnest--
			return t
		}
		if p.gloss && p.tok == _DotDotDot {
			// Gloss: (...v, k: v) is a struct value.
			return p.parenLit(pos, nil)
		}
		x := p.expr()
		if p.gloss && p.tok == _Colon {
			// Gloss: (k: v, ...) is a struct value.
			return p.parenLit(pos, x)
		}
		if p.gloss && p.tok == _Comma {
			// Gloss: (x, y, ...) is a tuple.
			return p.tupleExpr(pos, x)
		}
		p.xnest--
		p.want(_Rparen)

		// Optimization: Record presence of ()'s only where needed
		// for error reporting. Don't bother in other cases; it is
		// just a waste of memory and time.
		//
		// Parentheses are not permitted around T in a composite
		// literal T{}. If the next token is a {, assume x is a
		// composite literal type T (it may not be, { could be
		// the opening brace of a block, but we don't know yet).
		if p.tok == _Lbrace {
			keep_parens = true
		}

		// Parentheses are also not permitted around the expression
		// in a go/defer statement. In that case, operand is called
		// with keep_parens set.
		if keep_parens {
			px := new(ParenExpr)
			px.pos = pos
			px.X = x
			x = px
		}
		return x

	case _Func:
		pos := p.pos()
		p.next()
		_, ftyp := p.funcType("function type")
		if p.tok == _Lbrace {
			p.xnest++

			f := new(FuncLit)
			f.pos = pos
			f.Type = ftyp
			f.Body = p.funcBody()

			p.xnest--
			return f
		}
		return ftyp

	case _Lbrack:
		if p.gloss && !p.brackTypeAhead() {
			return p.listLit()
		}
		return p.type_() // othertype

	case _Chan, _Map, _Struct, _Interface:
		return p.type_() // othertype

	default:
		x := p.badExpr()
		p.syntaxError("expected expression")
		p.advance(_Rparen, _Rbrack, _Rbrace)
		return x
	}

	// Syntactically, composite literals are operands. Because a complit
	// type may be a qualified identifier which is handled by pexpr
	// (together with selector expressions), complits are parsed there
	// as well (operand is only called from pexpr).
}

// pexpr parses a PrimaryExpr.
//
//	PrimaryExpr =
//		Operand |
//		Conversion |
//		PrimaryExpr Selector |
//		PrimaryExpr Index |
//		PrimaryExpr Slice |
//		PrimaryExpr TypeAssertion |
//		PrimaryExpr Arguments .
//
//	Selector       = "." identifier .
//	Index          = "[" Expression "]" .
//	Slice          = "[" ( [ Expression ] ":" [ Expression ] ) |
//	                     ( [ Expression ] ":" Expression ":" Expression )
//	                 "]" .
//	TypeAssertion  = "." "(" Type ")" .
//	Arguments      = "(" [ ( ExpressionList | Type [ "," ExpressionList ] ) [ "..." ] [ "," ] ] ")" .
func (p *parser) pexpr(x Expr, keep_parens bool) Expr {
	if trace {
		defer p.trace("pexpr")()
	}

	if x == nil {
		x = p.operand(keep_parens)
	}

loop:
	for {
		pos := p.pos()
		switch p.tok {
		case _Question:
			// Gloss: x?
			t := new(TryExpr)
			t.pos = pos
			t.X = x
			p.next()
			x = t

		case _QDot:
			// Gloss: x?.f..., optional chaining: the rest of the chain
			// applies to x's Some value.
			c := new(ChainExpr)
			c.pos = pos
			c.X = x
			c.Var = NewName(pos, "?")
			p.next()
			t := new(SelectorExpr)
			t.pos = pos
			t.X = c.Var
			switch {
			case p.tok == _Name:
				t.Sel = p.name()
			case p.tok == _Literal && p.kind == IntLit:
				// x?.0, a tuple element
				t.Sel = NewName(p.pos(), p.lit)
				p.next()
			default:
				p.syntaxError("expected name after ?.")
				t.Sel = NewName(p.pos(), "_")
			}
			c.Body = p.pexpr(t, keep_parens)
			x = c
			break loop

		case _Literal:
			// Gloss: x.0 is scanned as x followed by the literal .0.
			if !p.gloss || !isTupleIndexLit(p.lit, p.kind) {
				break loop
			}
			t := new(SelectorExpr)
			t.pos = pos
			t.X = x
			t.Sel = NewName(pos, p.lit[1:])
			p.next()
			x = t

		case _Dot:
			p.next()
			switch p.tok {
			case _Name:
				// pexpr '.' sym
				t := new(SelectorExpr)
				t.pos = pos
				t.X = x
				t.Sel = p.name()
				x = t

			case _Lparen:
				p.next()
				if p.got(_Type) {
					if p.gloss && !p.glossBase {
						p.errorAt(pos, "Gloss writes a type switch as switch typeof(x), not x.(type)")
					}
					t := new(TypeSwitchGuard)
					// t.Lhs is filled in by parser.simpleStmt
					t.pos = pos
					t.X = x
					x = t
				} else {
					t := new(AssertExpr)
					t.pos = pos
					t.X = x
					t.Type = p.type_()
					x = t
				}
				p.want(_Rparen)

			default:
				p.syntaxError("expected name or (")
				// Keep x as a selector of _ and skip nothing, as
				// go/parser does: x. being typed must not swallow
				// the closing brace and the declarations after it,
				// which the editor still completes against.
				t := new(SelectorExpr)
				t.pos = pos
				t.X = x
				t.Sel = NewName(p.pos(), "_")
				x = t
			}

		case _Operator:
			// Gloss: f<int>(x), List<string>(), sync.Channel<int>(8)
			if !p.gloss || p.op != Lss || !typeArgsTarget(x) || !p.typeArgsAhead() {
				break loop
			}
			x = p.typeArgs(x)

		case _Lbrack:
			p.next()

			var i Expr
			if p.tok != _Colon {
				var comma bool
				if p.tok == _Rbrack {
					// invalid empty instance, slice or index expression; accept but complain
					p.syntaxError("expected operand")
					i = p.badExpr()
				} else {
					i, comma = p.typeList(false)
				}
				if comma || p.tok == _Rbrack {
					p.want(_Rbrack)
					// x[], x[i,] or x[i, j, ...]
					t := new(IndexExpr)
					t.pos = pos
					t.X = x
					t.Index = i
					x = t
					break
				}
			}

			// x[i:...
			// For better error message, don't simply use p.want(_Colon) here (go.dev/issue/47704).
			if !p.got(_Colon) {
				p.syntaxError("expected comma, : or ]")
				p.advance(_Comma, _Colon, _Rbrack)
			}
			p.xnest++
			t := new(SliceExpr)
			t.pos = pos
			t.X = x
			t.Index[0] = i
			if p.tok != _Colon && p.tok != _Rbrack {
				// x[i:j...
				t.Index[1] = p.expr()
			}
			if p.tok == _Colon {
				t.Full = true
				// x[i:j:...]
				if t.Index[1] == nil {
					p.error("middle index required in 3-index slice")
					t.Index[1] = p.badExpr()
				}
				p.next()
				if p.tok != _Rbrack {
					// x[i:j:k...
					t.Index[2] = p.expr()
				} else {
					p.error("final index required in 3-index slice")
					t.Index[2] = p.badExpr()
				}
			}
			p.xnest--
			p.want(_Rbrack)
			x = t

		case _Lparen:
			t := new(CallExpr)
			t.pos = pos
			p.next()
			t.Fun = x
			t.ArgList, t.HasDots = p.argList()
			x = t
			if p.gloss {
				x = p.glossSelect(t)
			}

		case _Lbrace:
			// operand may have returned a parenthesized complit
			// type; accept it but complain if we have a complit
			t := Unparen(x)
			// determine if '{' belongs to a composite literal or a block statement
			complit_ok := false
			switch t.(type) {
			case *Name, *SelectorExpr, *ImplicitSelector:
				if p.xnest >= 0 {
					// x is possibly a composite literal type
					complit_ok = true
				}
			case *IndexExpr:
				if p.xnest >= 0 && !isValue(t) {
					// x is possibly a composite literal type
					complit_ok = true
				}
			case *ArrayType, *SliceType, *StructType, *MapType:
				// x is a comptype
				complit_ok = true
			}
			if !complit_ok {
				break loop
			}
			if t != x {
				p.syntaxError("cannot parenthesize type in composite literal")
				// already progressed, no need to advance
			}
			n := p.complitexpr()
			n.Type = x
			x = n

		default:
			break loop
		}
	}

	return x
}

// isValue reports whether x syntactically must be a value (and not a type) expression.
func isValue(x Expr) bool {
	switch x := x.(type) {
	case *BasicLit, *CompositeLit, *FuncLit, *SliceExpr, *AssertExpr, *TypeSwitchGuard, *CallExpr:
		return true
	case *Operation:
		return x.Op != Mul || x.Y != nil // *T may be a type
	case *ParenExpr:
		return isValue(x.X)
	case *IndexExpr:
		return isValue(x.X) || isValue(x.Index)
	}
	return false
}

// Element = Expression | LiteralValue .
func (p *parser) bare_complitexpr() Expr {
	if trace {
		defer p.trace("bare_complitexpr")()
	}

	if p.tok == _Lbrace {
		// '{' start_complit braced_keyval_list '}'
		return p.complitexpr()
	}

	return p.expr()
}

// LiteralValue = "{" [ ElementList [ "," ] ] "}" .
func (p *parser) complitexpr() *CompositeLit {
	if trace {
		defer p.trace("complitexpr")()
	}

	x := new(CompositeLit)
	x.pos = p.pos()

	p.xnest++
	p.want(_Lbrace)
	x.Rbrace = p.list("composite literal", _Comma, _Rbrace, func() bool {
		if p.gloss && p.tok == _DotDotDot {
			// Gloss: '...' Expression
			s := new(SpreadExpr)
			s.pos = p.pos()
			p.next()
			s.X = p.expr()
			x.ElemList = append(x.ElemList, s)
			return false
		}

		// value
		e := p.bare_complitexpr()
		if p.tok == _Colon {
			// key ':' value
			l := new(KeyValueExpr)
			l.pos = p.pos()
			p.next()
			l.Key = e
			l.Value = p.bare_complitexpr()
			e = l
			x.NKeys++
		}
		x.ElemList = append(x.ElemList, e)
		return false
	})
	p.xnest--

	return x
}

// ----------------------------------------------------------------------------
// Types

func (p *parser) type_() Expr {
	if trace {
		defer p.trace("type_")()
	}

	typ := p.typeOrNil()
	if typ == nil {
		typ = p.badExpr()
		p.syntaxError("expected type")
		p.advance(_Comma, _Colon, _Semi, _Rparen, _Rbrack, _Rbrace)
	}

	return typ
}

func newIndirect(pos Pos, typ Expr) Expr {
	o := new(Operation)
	o.pos = pos
	o.Op = Mul
	o.X = typ
	return o
}

// typeOrNil is like type_ but it returns nil if there was no type
// instead of reporting an error.
//
//	Type     = TypeName | TypeLit | "(" Type ")" .
//	TypeName = identifier | QualifiedIdent .
//	TypeLit  = ArrayType | StructType | PointerType | FunctionType | InterfaceType |
//		      SliceType | MapType | Channel_Type .
func (p *parser) typeOrNil() Expr {
	if !p.gloss {
		return p.typeOrNil1()
	}
	// Gloss: T1 | T2 | ... is a union type. The union binds loosest:
	// []int | string is a union of []int and string.
	p.typeDepth++
	t := p.typeOrNil1()
	p.typeDepth--
	if t == nil || p.typeDepth != 0 || p.tok != _Operator || p.op != Or {
		return t
	}
	u := new(UnionType)
	u.pos = t.Pos()
	u.ElemList = []Expr{t}
	for p.tok == _Operator && p.op == Or {
		p.next()
		p.typeDepth++
		u.ElemList = append(u.ElemList, p.type_())
		p.typeDepth--
	}
	return u
}

func (p *parser) typeOrNil1() Expr {
	if trace {
		defer p.trace("typeOrNil")()
	}

	pos := p.pos()
	switch p.tok {
	case _Star:
		// ptrtype
		p.next()
		return newIndirect(pos, p.type_())

	case _Question:
		// Gloss: ?T, an Option
		if p.gloss {
			p.next()
			t := new(OptionType)
			t.pos = pos
			t.Elem = p.type_()
			return t
		}

	case _Operator:
		// Gloss: ??T, scanned as the operator ??
		if p.gloss && p.op == Coalesce {
			p.next()
			inner := new(OptionType)
			inner.pos = MakePos(pos.Base(), pos.Line(), pos.Col()+1)
			inner.Elem = p.type_()
			t := new(OptionType)
			t.pos = pos
			t.Elem = inner
			return t
		}

	case _Arrow:
		// recvchantype
		p.next()
		p.want(_Chan)
		t := new(ChanType)
		t.pos = pos
		t.Dir = RecvOnly
		t.Elem = p.chanElem()
		return t

	case _Func:
		// fntype
		p.next()
		_, t := p.funcType("function type")
		return t

	case _Lbrack:
		// '[' oexpr ']' ntype
		// '[' _DotDotDot ']' ntype
		p.next()
		if p.got(_Rbrack) {
			return p.sliceType(pos)
		}
		return p.arrayType(pos, nil)

	case _Chan:
		// _Chan non_recvchantype
		// _Chan _Comm ntype
		p.next()
		t := new(ChanType)
		t.pos = pos
		if p.got(_Arrow) {
			t.Dir = SendOnly
		}
		t.Elem = p.glossChanElem(pos)
		return t

	case _Map:
		// _Map '[' ntype ']' ntype
		// Gloss: _Map '<' ntype ',' ntype '>'
		p.next()
		t := new(MapType)
		t.pos = pos
		if p.gloss && p.lss() {
			p.next()
			t.Key = p.type_()
			p.want(_Comma)
			t.Value = p.type_()
			p.wantRangle()
			return t
		}
		if p.gloss {
			p.bracketGenerics(pos)
		}
		p.want(_Lbrack)
		t.Key = p.type_()
		if p.gloss && p.got(_Comma) {
			// Gloss: map[K, V]
			t.Value = p.type_()
			p.want(_Rbrack)
			return t
		}
		p.want(_Rbrack)
		t.Value = p.type_()
		return t

	case _Struct:
		return p.structType()

	case _Interface:
		return p.interfaceType()

	case _Name:
		if p.gloss && (p.lit == "send" || p.lit == "recv") && p.peek(0) == _Chan {
			// Gloss: send chan T and recv chan T are Go's chan<- T and
			// <-chan T.
			t := new(ChanType)
			t.pos = pos
			t.Dir = SendOnly
			if p.lit == "recv" {
				t.Dir = RecvOnly
			}
			p.next()
			chanPos := p.pos()
			p.next()
			t.Elem = p.glossChanElem(chanPos)
			return t
		}
		if p.gloss && p.lit == "enum" && p.peek(0) == _Lbrace {
			return p.enumType()
		}
		return p.qualifiedName(nil)

	case _Lparen:
		p.next()
		depth := p.typeDepth
		p.typeDepth = 0 // unions are allowed in parentheses
		if p.gloss && (p.tok == _Rparen || p.tok != _Rparen && p.tupleTypeAhead()) {
			if p.tok == _Rparen {
				p.syntaxErrorAt(pos, "there is no empty tuple type (): the unit type is void")
			}
			t := p.tupleType(pos)
			p.typeDepth = depth
			return t
		}
		t := p.type_()
		p.typeDepth = depth
		p.want(_Rparen)
		// The parser doesn't keep unnecessary parentheses.
		// Set the flag below to keep them, for testing
		// (see e.g. tests for go.dev/issue/68639).
		const keep_parens = false
		if keep_parens {
			px := new(ParenExpr)
			px.pos = pos
			px.X = t
			t = px
		}
		return t
	}

	return nil
}

func (p *parser) typeInstance(typ Expr) Expr {
	if trace {
		defer p.trace("typeInstance")()
	}

	pos := p.pos()
	if p.gloss && p.lss() {
		return p.typeArgs(typ)
	}
	if p.gloss {
		p.bracketGenerics(pos)
	}
	p.want(_Lbrack)
	x := new(IndexExpr)
	x.pos = pos
	x.X = typ
	if p.tok == _Rbrack {
		p.syntaxError("expected type argument list")
		x.Index = p.badExpr()
	} else {
		x.Index, _ = p.typeList(true)
	}
	p.want(_Rbrack)
	return x
}

// If context != "", type parameters are not permitted.
func (p *parser) funcType(context string) ([]*Field, *FuncType) {
	if trace {
		defer p.trace("funcType")()
	}

	typ := new(FuncType)
	typ.pos = p.pos()
	decl := p.declParams
	p.declParams = false

	var tparamList []*Field
	if p.gloss && p.lss() {
		// Gloss: fn f<T any>(...)
		p.next()
		if context != "" {
			p.syntaxErrorAt(typ.pos, context+" must have no type parameters")
		}
		tparamList = p.paramList(nil, nil, _Rangle, true, false)
		if len(tparamList) == 0 {
			p.syntaxError("empty type parameter list")
		}
	} else if p.got(_Lbrack) {
		if p.gloss {
			p.bracketGenerics(typ.pos)
		}
		if context != "" {
			// accept but complain
			p.syntaxErrorAt(typ.pos, context+" must have no type parameters")
		}
		if p.tok == _Rbrack {
			p.syntaxError("empty type parameter list")
			p.next()
		} else {
			tparamList = p.paramList(nil, nil, _Rbrack, true, false)
		}
	}

	p.want(_Lparen)
	p.defaults = decl // the parameters of a declared function may have defaults
	typ.ParamList = p.paramList(nil, nil, _Rparen, false, true)
	if p.gloss && p.tok == _Operator && p.op == Sub && p.gtrAhead() {
		// fn f(x int) -> int, as in Odin and Rust
		p.syntaxError("Gloss writes the result type right after the parameters, without ->: fn f(x int) int")
		p.next()
		p.next()
	}
	typ.ResultList = p.funcResult()

	return tparamList, typ
}

// "[" has already been consumed, and pos is its position.
// If len != nil it is the already consumed array length.
func (p *parser) arrayType(pos Pos, len Expr) Expr {
	if trace {
		defer p.trace("arrayType")()
	}

	if len == nil && !p.got(_DotDotDot) {
		p.xnest++
		len = p.expr()
		p.xnest--
	}
	if p.tok == _Comma {
		// Trailing commas are accepted in type parameter
		// lists but not in array type declarations.
		// Accept for better error handling but complain.
		p.syntaxError("unexpected comma; expected ]")
		p.next()
	}
	p.want(_Rbrack)
	t := new(ArrayType)
	t.pos = pos
	t.Len = len
	t.Elem = p.type_()
	return t
}

// "[" and "]" have already been consumed, and pos is the position of "[".
func (p *parser) sliceType(pos Pos) Expr {
	t := new(SliceType)
	t.pos = pos
	t.Elem = p.type_()
	return t
}

// glossChanElem parses the element type of the channel type whose chan
// keyword is at pos: Gloss's chan[T] (the [ right after chan), or chan T.
func (p *parser) glossChanElem(pos Pos) Expr {
	if p.gloss && p.tok == _Lbrack && p.line == pos.Line() && p.col == pos.Col()+4 {
		p.next()
		p.xnest++
		t := p.type_()
		p.xnest--
		p.want(_Rbrack)
		return t
	}
	return p.chanElem()
}

func (p *parser) chanElem() Expr {
	if trace {
		defer p.trace("chanElem")()
	}

	typ := p.typeOrNil()
	if typ == nil {
		typ = p.badExpr()
		p.syntaxError("missing channel element type")
		// assume element type is simply absent - don't advance
	}

	return typ
}

// StructType = "struct" "{" { FieldDecl ";" } "}" .
func (p *parser) structType() *StructType {
	if trace {
		defer p.trace("structType")()
	}

	typ := new(StructType)
	typ.pos = p.pos()

	p.want(_Struct)
	p.want(_Lbrace)
	p.list("struct type", _Semi, _Rbrace, func() bool {
		p.fieldDecl(typ)
		return false
	})

	return typ
}

// InterfaceType = "interface" "{" { ( MethodDecl | EmbeddedElem ) ";" } "}" .
func (p *parser) interfaceType() *InterfaceType {
	if trace {
		defer p.trace("interfaceType")()
	}

	typ := new(InterfaceType)
	typ.pos = p.pos()

	p.want(_Interface)
	p.interfaceBody(typ)
	return typ
}

// interfaceBody parses the braces of an interface type into typ.
func (p *parser) interfaceBody(typ *InterfaceType) {
	p.want(_Lbrace)
	p.list("interface type", _Semi, _Rbrace, func() bool {
		var f *Field
		if p.gloss && p.tok == _Name && p.lit == "pub" {
			// Gloss: pub m() exports the method of a non-pub interface.
			p.next()
			if p.tok != _Name {
				p.syntaxError("expected method name after pub")
				p.advance(_Semi, _Rbrace)
				return false
			}
			f = p.methodDecl()
			if f != nil && f.Name != nil {
				f.Pub = true
				typ.MethodList = append(typ.MethodList, f)
				return false
			}
		}
		if p.tok == _Name {
			f = p.methodDecl()
		}
		if f == nil || f.Name == nil {
			f = p.embeddedElem(f)
		}
		typ.MethodList = append(typ.MethodList, f)
		return false
	})

}

// Result = Parameters | Type .
func (p *parser) funcResult() []*Field {
	if trace {
		defer p.trace("funcResult")()
	}

	if p.got(_Lparen) {
		return p.paramList(nil, nil, _Rparen, false, false)
	}

	pos := p.pos()
	if typ := p.typeOrNil(); typ != nil {
		f := new(Field)
		f.pos = pos
		f.Type = typ
		return []*Field{f}
	}

	return nil
}

func (p *parser) addField(styp *StructType, pos Pos, name *Name, typ Expr, tag *BasicLit) {
	if tag != nil {
		for i := len(styp.FieldList) - len(styp.TagList); i > 0; i-- {
			styp.TagList = append(styp.TagList, nil)
		}
		styp.TagList = append(styp.TagList, tag)
	}

	f := new(Field)
	f.pos = pos
	f.Name = name
	f.Type = typ
	styp.FieldList = append(styp.FieldList, f)

	if debug && tag != nil && len(styp.FieldList) != len(styp.TagList) {
		panic("inconsistent struct field list")
	}
}

// FieldDecl      = (IdentifierList Type | AnonymousField) [ Tag ] .
// AnonymousField = [ "*" ] TypeName .
// Tag            = string_lit .
func (p *parser) fieldDecl(styp *StructType) {
	if trace {
		defer p.trace("fieldDecl")()
	}
	defer p.resetTypeDepth()()

	pos := p.pos()
	if p.gloss && p.tok == _Name && p.lit == "pub" {
		// Gloss: pub name T exports the field. pub T, pub []T, ... declare
		// a field named pub.
		pub := p.name()
		if p.tok != _Name {
			names := p.nameList(pub)
			typ := p.type_()
			tag := p.oliteral()
			for _, name := range names {
				p.addField(styp, name.Pos(), name, typ, tag)
			}
			return
		}
		n := len(styp.FieldList)
		p.fieldDecl(styp)
		added := styp.FieldList[n:]
		if len(added) == 1 && added[0].Name == nil {
			// pub T: the field pub of type T
			added[0].Name = pub
			return
		}
		for _, f := range added {
			f.Pub = true
		}
		return
	}
	switch p.tok {
	case _Name:
		name := p.name()
		if p.tok == _Dot || p.tok == _Literal || p.tok == _Semi || p.tok == _Rbrace || p.gloss && p.lss() {
			// embedded type
			typ := p.qualifiedName(name)
			tag := p.oliteral()
			p.addField(styp, pos, nil, typ, tag)
			break
		}

		// name1, name2, ... Type [ tag ]
		names := p.nameList(name)
		var typ Expr

		// Careful dance: We don't know if we have an embedded instantiated
		// type T[P1, P2, ...] or a field T of array/slice type [P]E or []E.
		if len(names) == 1 && p.tok == _Lbrack {
			typ = p.arrayOrTArgs()
			if typ, ok := typ.(*IndexExpr); ok {
				// embedded type T[P1, P2, ...]
				typ.X = name // name == names[0]
				tag := p.oliteral()
				p.addField(styp, pos, nil, typ, tag)
				break
			}
		} else {
			// T P
			typ = p.type_()
		}

		tag := p.oliteral()

		for _, name := range names {
			p.addField(styp, name.Pos(), name, typ, tag)
		}

	case _Star:
		p.next()
		var typ Expr
		if p.tok == _Lparen {
			// *(T)
			p.syntaxError("cannot parenthesize embedded type")
			p.next()
			typ = p.qualifiedName(nil)
			p.got(_Rparen) // no need to complain if missing
		} else {
			// *T
			typ = p.qualifiedName(nil)
		}
		tag := p.oliteral()
		p.addField(styp, pos, nil, newIndirect(pos, typ), tag)

	case _Lparen:
		p.syntaxError("cannot parenthesize embedded type")
		p.next()
		var typ Expr
		if p.tok == _Star {
			// (*T)
			pos := p.pos()
			p.next()
			typ = newIndirect(pos, p.qualifiedName(nil))
		} else {
			// (T)
			typ = p.qualifiedName(nil)
		}
		p.got(_Rparen) // no need to complain if missing
		tag := p.oliteral()
		p.addField(styp, pos, nil, typ, tag)

	default:
		p.syntaxError("expected field name or embedded type")
		p.advance(_Semi, _Rbrace)
	}
}

func (p *parser) arrayOrTArgs() Expr {
	if trace {
		defer p.trace("arrayOrTArgs")()
	}

	pos := p.pos()
	p.want(_Lbrack)
	if p.got(_Rbrack) {
		return p.sliceType(pos)
	}

	// x [n]E or x[n,], x[n1, n2], ...
	n, comma := p.typeList(false)
	p.want(_Rbrack)
	if !comma {
		if elem := p.typeOrNil(); elem != nil {
			// x [n]E
			t := new(ArrayType)
			t.pos = pos
			t.Len = n
			t.Elem = elem
			return t
		}
	}

	// x[n,], x[n1, n2], ...
	t := new(IndexExpr)
	t.pos = pos
	// t.X will be filled in by caller
	t.Index = n
	return t
}

func (p *parser) oliteral() *BasicLit {
	if p.tok == _Literal {
		b := new(BasicLit)
		b.pos = p.pos()
		b.Value = p.lit
		b.Kind = p.kind
		b.Bad = p.bad
		p.next()
		return b
	}
	return nil
}

// MethodSpec        = MethodName Signature | InterfaceTypeName .
// MethodName        = identifier .
// InterfaceTypeName = TypeName .
func (p *parser) methodDecl() *Field {
	if trace {
		defer p.trace("methodDecl")()
	}

	f := new(Field)
	f.pos = p.pos()
	name := p.name()

	const context = "interface method"

	switch p.tok {
	case _Lparen:
		// method
		f.Name = name
		_, f.Type = p.funcType(context)

	case _Lbrack:
		// Careful dance: We don't know if we have a generic method m[T C](x T)
		// or an embedded instantiated type T[P1, P2] (we accept generic methods
		// for generality and robustness of parsing but complain with an error).
		pos := p.pos()
		p.next()

		// Empty type parameter or argument lists are not permitted.
		// Treat as if [] were absent.
		if p.tok == _Rbrack {
			// name[]
			pos := p.pos()
			p.next()
			if p.tok == _Lparen {
				// name[](
				p.errorAt(pos, "empty type parameter list")
				f.Name = name
				_, f.Type = p.funcType(context)
			} else {
				p.errorAt(pos, "empty type argument list")
				f.Type = name
			}
			break
		}

		// A type argument list looks like a parameter list with only
		// types. Parse a parameter list and decide afterwards.
		list := p.paramList(nil, nil, _Rbrack, false, false)
		if len(list) == 0 {
			// The type parameter list is not [] but we got nothing
			// due to other errors (reported by paramList). Treat
			// as if [] were absent.
			if p.tok == _Lparen {
				f.Name = name
				_, f.Type = p.funcType(context)
			} else {
				f.Type = name
			}
			break
		}

		// len(list) > 0
		if list[0].Name != nil {
			// generic method
			f.Name = name
			_, f.Type = p.funcType(context)
			p.errorAt(pos, "interface method must have no type parameters")
			break
		}

		// embedded instantiated type
		t := new(IndexExpr)
		t.pos = pos
		t.X = name
		if len(list) == 1 {
			t.Index = list[0].Type
		} else {
			// len(list) > 1
			l := new(ListExpr)
			l.pos = list[0].Pos()
			l.ElemList = make([]Expr, len(list))
			for i := range list {
				l.ElemList[i] = list[i].Type
			}
			t.Index = l
		}
		f.Type = t

	default:
		// embedded type
		f.Type = p.qualifiedName(name)
	}

	return f
}

// EmbeddedElem = MethodSpec | EmbeddedTerm { "|" EmbeddedTerm } .
func (p *parser) embeddedElem(f *Field) *Field {
	if trace {
		defer p.trace("embeddedElem")()
	}

	if f == nil {
		f = new(Field)
		f.pos = p.pos()
		f.Type = p.embeddedTerm()
	}

	for p.tok == _Operator && p.op == Or {
		t := new(Operation)
		t.pos = p.pos()
		t.Op = Or
		p.next()
		t.X = f.Type
		t.Y = p.embeddedTerm()
		f.Type = t
	}

	return f
}

// EmbeddedTerm = [ "~" ] Type .
func (p *parser) embeddedTerm() Expr {
	if trace {
		defer p.trace("embeddedTerm")()
	}
	// Gloss: A | B in a type set is parsed by embeddedElem, as in Go,
	// not as a union type.
	p.typeDepth++
	defer func() { p.typeDepth-- }()

	if p.tok == _Operator && p.op == Tilde {
		t := new(Operation)
		t.pos = p.pos()
		t.Op = Tilde
		p.next()
		t.X = p.type_()
		return t
	}

	t := p.typeOrNil()
	if t == nil {
		t = p.badExpr()
		p.syntaxError("expected ~ term or type")
		p.advance(_Operator, _Semi, _Rparen, _Rbrack, _Rbrace)
	}

	return t
}

// ParameterDecl = [ IdentifierList ] [ "..." ] Type .
func (p *parser) paramDeclOrNil(name *Name, follow token) *Field {
	if trace {
		defer p.trace("paramDeclOrNil")()
	}
	defer p.resetTypeDepth()()

	// type set notation is ok in type parameter lists
	typeSetsOk := follow == _Rbrack || follow == _Rangle

	pos := p.pos()
	if name != nil {
		pos = name.pos
	} else if typeSetsOk && p.tok == _Operator && p.op == Tilde {
		// "~" ...
		return p.embeddedElem(nil)
	}

	f := new(Field)
	f.pos = pos

	if p.tok == _Name || name != nil {
		// name
		if name == nil {
			name = p.name()
		}

		if p.tok == _Lbrack {
			// name "[" ...
			f.Type = p.arrayOrTArgs()
			if typ, ok := f.Type.(*IndexExpr); ok {
				// name "[" ... "]"
				typ.X = name
			} else {
				// name "[" n "]" E
				f.Name = name
			}
			if typeSetsOk && p.tok == _Operator && p.op == Or {
				// name "[" ... "]" "|" ...
				// name "[" n "]" E "|" ...
				f = p.embeddedElem(f)
			}
			return f
		}

		if p.tok == _Dot || p.gloss && p.lss() {
			// name "." ...
			// Gloss: name "<" ...
			f.Type = p.qualifiedName(name)
			if typeSetsOk && p.tok == _Operator && p.op == Or {
				// name "." name "|" ...
				f = p.embeddedElem(f)
			}
			return f
		}

		if typeSetsOk && p.tok == _Operator && p.op == Or {
			// name "|" ...
			f.Type = name
			return p.embeddedElem(f)
		}

		f.Name = name
		if p.gloss && p.tok == _Colon {
			// fn f(x: int), as in Odin and TypeScript
			typ := "T"
			if p.peek(0) == _Name {
				typ = p.peekLit(0)
			}
			p.syntaxError("Gloss writes a parameter as its name and type, without a colon: " + name.Value + " " + typ)
			p.next()
		}
	}

	if p.tok == _DotDotDot {
		// [name] "..." ...
		t := new(DotsType)
		t.pos = p.pos()
		p.next()
		t.Elem = p.typeOrNil()
		if t.Elem == nil {
			f.Type = p.badExpr()
			p.syntaxError("... is missing type")
		} else {
			f.Type = t
		}
		return f
	}

	if typeSetsOk && p.tok == _Operator && p.op == Tilde {
		// [name] "~" ...
		f.Type = p.embeddedElem(nil).Type
		return f
	}

	f.Type = p.typeOrNil()
	if typeSetsOk && p.tok == _Operator && p.op == Or && f.Type != nil {
		// [name] type "|"
		f = p.embeddedElem(f)
	}
	if f.Name != nil || f.Type != nil {
		return f
	}

	p.syntaxError("expected " + tokstring(follow))
	p.advance(_Comma, follow)
	return nil
}

// Parameters    = "(" [ ParameterList [ "," ] ] ")" .
// ParameterList = ParameterDecl { "," ParameterDecl } .
// "(" or "[" has already been consumed.
// If name != nil, it is the first name after "(" or "[".
// If typ != nil, name must be != nil, and (name, typ) is the first field in the list.
// In the result list, either all fields have a name, or no field has a name.
func (p *parser) paramList(name *Name, typ Expr, close token, requireNames, dddok bool) (list []*Field) {
	if trace {
		defer p.trace("paramList")()
	}

	allowDefaults := p.defaults
	p.defaults = false // not in nested parameter lists

	// p.list won't invoke its function argument if we're at the end of the
	// parameter list. If we have a complete field, handle this case here.
	if name != nil && typ != nil && p.tok == close {
		p.next()
		par := new(Field)
		par.pos = name.pos
		par.Name = name
		par.Type = typ
		return []*Field{par}
	}

	var named int // number of parameters that have an explicit name and type
	var typed int // number of parameters that have an explicit type
	end := p.list("parameter list", _Comma, close, func() bool {
		var par *Field
		if typ != nil {
			if debug && name == nil {
				panic("initial type provided without name")
			}
			par = new(Field)
			par.pos = name.pos
			par.Name = name
			par.Type = typ
		} else {
			par = p.paramDeclOrNil(name, close)
		}
		name = nil // 1st name was consumed if present
		typ = nil  // 1st type was consumed if present
		if p.gloss && par != nil && close == _Rparen && p.tok == _Assign {
			// Gloss: name T = default
			pos := p.pos()
			p.next()
			par.Default = p.expr()
			if !allowDefaults {
				p.errorAt(pos, "only the parameters of a declared function (fn f(...)) can have default values")
			}
		}
		if par != nil {
			if debug && par.Name == nil && par.Type == nil {
				panic("parameter without name or type")
			}
			if par.Name != nil && par.Type != nil {
				named++
			}
			if par.Type != nil {
				typed++
			}
			list = append(list, par)
		}
		return false
	})

	if len(list) == 0 {
		return
	}

	// distribute parameter types (len(list) > 0)
	if named == 0 && !requireNames {
		// all unnamed and we're not in a type parameter list => found names are named types
		for _, par := range list {
			if typ := par.Name; typ != nil {
				par.Type = typ
				par.Name = nil
			}
		}
	} else if named != len(list) {
		// some named or we're in a type parameter list => all must be named
		var errPos Pos // left-most error position (or unknown)
		var typ Expr   // current type (from right to left)
		for i := len(list) - 1; i >= 0; i-- {
			par := list[i]
			if par.Type != nil {
				typ = par.Type
				if par.Name == nil {
					errPos = StartPos(typ)
					par.Name = NewName(errPos, "_")
				}
			} else if typ != nil {
				par.Type = typ
			} else {
				// par.Type == nil && typ == nil => we only have a par.Name
				errPos = par.Name.Pos()
				t := p.badExpr()
				t.pos = errPos // correct position
				par.Type = t
			}
		}
		if errPos.IsKnown() {
			// Not all parameters are named because named != len(list).
			// If named == typed, there must be parameters that have no types.
			// They must be at the end of the parameter list, otherwise types
			// would have been filled in by the right-to-left sweep above and
			// there would be no error.
			// If requireNames is set, the parameter list is a type parameter
			// list.
			var msg string
			if named == typed {
				errPos = end // position error at closing token ) or ]
				if requireNames {
					msg = "missing type constraint"
				} else {
					msg = "missing parameter type"
				}
			} else {
				if requireNames {
					msg = "missing type parameter name"
					// go.dev/issue/60812
					if len(list) == 1 {
						msg += " or invalid array length"
					}
				} else {
					msg = "missing parameter name"
				}
			}
			p.syntaxErrorAt(errPos, msg)
		}
	}

	// check use of ...
	first := true // only report first occurrence
	for i, f := range list {
		if t, _ := f.Type.(*DotsType); t != nil && (!dddok || i+1 < len(list)) {
			if first {
				first = false
				if dddok {
					p.errorAt(t.pos, "can only use ... with final parameter")
				} else {
					p.errorAt(t.pos, "invalid use of ...")
				}
			}
			// use T instead of invalid ...T
			f.Type = t.Elem
		}
	}

	return
}

func (p *parser) badExpr() *BadExpr {
	b := new(BadExpr)
	b.pos = p.pos()
	return b
}

// ----------------------------------------------------------------------------
// Statements

// SimpleStmt = EmptyStmt | ExpressionStmt | SendStmt | IncDecStmt | Assignment | ShortVarDecl .
func (p *parser) simpleStmt(lhs Expr, keyword token) SimpleStmt {
	if trace {
		defer p.trace("simpleStmt")()
	}

	if keyword == _For && p.tok == _Range {
		// _Range expr
		if debug && lhs != nil {
			panic("invalid call of simpleStmt")
		}
		return p.newRangeClause(nil, false)
	}

	if lhs == nil {
		lhs = p.exprList()
	}

	if _, ok := lhs.(*ListExpr); !ok && p.tok != _Assign && p.tok != _Define {
		// expr
		pos := p.pos()
		switch p.tok {
		case _AssignOp:
			// lhs op= rhs
			op := p.op
			p.next()
			return p.newAssignStmt(pos, op, lhs, p.expr())

		case _IncOp:
			// lhs++ or lhs--
			op := p.op
			p.next()
			return p.newAssignStmt(pos, op, lhs, nil)

		case _Arrow:
			// lhs <- rhs
			s := new(SendStmt)
			s.pos = pos
			p.next()
			s.Chan = lhs
			s.Value = p.expr()
			return s

		default:
			// expr
			s := new(ExprStmt)
			s.pos = lhs.Pos()
			s.X = lhs
			return s
		}
	}

	// expr_list
	switch p.tok {
	case _Assign, _Define:
		pos := p.pos()
		var op Operator
		if p.tok == _Define {
			op = Def
		}
		p.next()

		if keyword == _For && p.tok == _Range {
			// expr_list op= _Range expr
			return p.newRangeClause(lhs, op == Def)
		}

		// expr_list op= expr_list
		rhs := p.exprList()

		if x, ok := rhs.(*TypeSwitchGuard); ok && keyword == _Switch && op == Def {
			if lhs, ok := lhs.(*Name); ok {
				// switch … lhs := rhs.(type)
				x.Lhs = lhs
				s := new(ExprStmt)
				s.pos = x.Pos()
				s.X = x
				return s
			}
		}

		return p.newAssignStmt(pos, op, lhs, rhs)

	default:
		p.syntaxError("expected := or = or comma")
		p.advance(_Semi, _Rbrace)
		// make the best of what we have
		if x, ok := lhs.(*ListExpr); ok {
			lhs = x.ElemList[0]
		}
		s := new(ExprStmt)
		s.pos = lhs.Pos()
		s.X = lhs
		return s
	}
}

func (p *parser) newRangeClause(lhs Expr, def bool) *RangeClause {
	r := new(RangeClause)
	r.pos = p.pos()
	p.next() // consume _Range
	r.Lhs = lhs
	r.Def = def
	r.X = p.expr()
	return r
}

func (p *parser) newAssignStmt(pos Pos, op Operator, lhs, rhs Expr) *AssignStmt {
	a := new(AssignStmt)
	a.pos = pos
	a.Op = op
	a.Lhs = lhs
	a.Rhs = rhs
	return a
}

func (p *parser) labeledStmtOrNil(label *Name) Stmt {
	if trace {
		defer p.trace("labeledStmt")()
	}

	s := new(LabeledStmt)
	s.pos = p.pos()
	s.Label = label

	p.want(_Colon)

	if p.tok == _Rbrace {
		// We expect a statement (incl. an empty statement), which must be
		// terminated by a semicolon. Because semicolons may be omitted before
		// an _Rbrace, seeing an _Rbrace implies an empty statement.
		e := new(EmptyStmt)
		e.pos = p.pos()
		s.Stmt = e
		return s
	}

	s.Stmt = p.stmtOrNil()
	if s.Stmt != nil {
		return s
	}

	// report error at line of ':' token
	p.syntaxErrorAt(s.pos, "missing statement after label")
	// we are already at the end of the labeled statement - no need to advance
	return nil // avoids follow-on errors (see e.g., fixedbugs/bug274.go)
}

// context must be a non-empty string unless we know that p.tok == _Lbrace.
func (p *parser) blockStmt(context string) *BlockStmt {
	if trace {
		defer p.trace("blockStmt")()
	}

	s := new(BlockStmt)
	s.pos = p.pos()

	// people coming from C may forget that braces are mandatory in Go
	if !p.got(_Lbrace) {
		p.syntaxError("expected { after " + context)
		if p.tok == _Rbrace {
			// A header being typed, if x. or for range x., right
			// before the enclosing block's }: leave the } to that
			// block, not to swallow the declarations after it.
			s.Rbrace = p.pos()
			return s
		}
		p.advance(_Name, _Rbrace)
		s.Rbrace = p.pos() // in case we found "}"
		if p.got(_Rbrace) {
			return s
		}
	}

	s.List = p.stmtList()
	s.Rbrace = p.pos()
	p.want(_Rbrace)

	return s
}

func (p *parser) declStmt(f func(*Group) Decl) *DeclStmt {
	if trace {
		defer p.trace("declStmt")()
	}

	s := new(DeclStmt)
	s.pos = p.pos()

	p.next() // _Const, _Type, or _Var
	s.DeclList = p.appendGroup(nil, f)

	return s
}

func (p *parser) forStmt() Stmt {
	if trace {
		defer p.trace("forStmt")()
	}

	s := new(ForStmt)
	s.pos = p.pos()

	s.Init, s.Cond, s.Post = p.header(_For)
	if p.patLhs != nil {
		// Gloss: for pattern := value { body } loops while the pattern
		// matches: for { if pattern := value { body } else { break } }.
		pat, val := p.patLhs, p.patRhs
		p.patLhs, p.patRhs = nil, nil
		body := p.blockStmt("for clause")
		// The positions keep scopes in source order: the if starts at
		// the body's brace, and its else after the body.
		brk := new(BranchStmt)
		brk.pos = body.Rbrace
		brk.Tok = _Break
		els := new(BlockStmt)
		els.pos = body.Rbrace
		els.List = []Stmt{brk}
		els.Rbrace = body.Rbrace
		test := new(IfStmt)
		test.pos = body.pos
		test.Let, test.Cond, test.Then, test.Else = pat, val, body, els
		s.Init, s.Cond, s.Post = nil, nil, nil
		s.Body = new(BlockStmt)
		s.Body.pos = body.pos
		s.Body.List = []Stmt{test}
		s.Body.Rbrace = body.Rbrace
		return s
	}
	s.Body = p.blockStmt("for clause")

	return s
}

func (p *parser) header(keyword token) (init SimpleStmt, cond Expr, post SimpleStmt) {
	p.want(keyword)

	if p.tok == _Lbrace {
		if keyword == _If {
			p.syntaxError("missing condition in if statement")
			cond = p.badExpr()
		}
		return
	}
	// p.tok != _Lbrace

	outer := p.xnest
	p.xnest = -1

	if p.tok != _Semi {
		// accept potential varDecl but complain
		if p.got(_Var) {
			p.syntaxError(fmt.Sprintf("var declaration not allowed in %s initializer", keyword.String()))
		}
		init = p.simpleStmt(nil, keyword)
		// If we have a range clause, we are done (can only happen for keyword == _For).
		if _, ok := init.(*RangeClause); ok {
			p.xnest = outer
			return
		}
	}

	var condStmt SimpleStmt
	var semi struct {
		pos Pos
		lit string // valid if pos.IsKnown()
	}
	if _, ok := init.(*ExprStmt); ok && p.tok == _Rbrace {
		// if x. being typed before the enclosing block's }: take x
		// as the condition and leave the } (see blockStmt).
		p.syntaxError("expected {")
		condStmt, init = init, nil
		goto done
	}
	if p.tok != _Lbrace {
		if p.tok == _Semi {
			semi.pos = p.pos()
			semi.lit = p.lit
			p.next()
		} else {
			// asking for a '{' rather than a ';' here leads to a better error message
			p.want(_Lbrace)
			if p.tok != _Lbrace {
				p.advance(_Lbrace, _Rbrace) // for better synchronization (e.g., go.dev/issue/22581)
			}
		}
		if keyword == _For {
			if p.tok != _Semi {
				if p.tok == _Lbrace {
					p.syntaxError("expected for loop condition")
					goto done
				}
				condStmt = p.simpleStmt(nil, 0 /* range not permitted */)
			}
			p.want(_Semi)
			if p.tok != _Lbrace {
				post = p.simpleStmt(nil, 0 /* range not permitted */)
				if a, _ := post.(*AssignStmt); a != nil && a.Op == Def {
					p.syntaxErrorAt(a.Pos(), "cannot declare in post statement of for loop")
				}
			}
		} else if p.tok != _Lbrace {
			condStmt = p.simpleStmt(nil, keyword)
		}
	} else {
		condStmt = init
		init = nil
	}

done:
	// unpack condStmt
	switch s := condStmt.(type) {
	case nil:
		if keyword == _If && semi.pos.IsKnown() {
			if semi.lit != "semicolon" {
				p.syntaxErrorAt(semi.pos, fmt.Sprintf("unexpected %s, expected { after if clause", semi.lit))
			} else {
				p.syntaxErrorAt(semi.pos, "missing condition in if statement")
			}
			b := new(BadExpr)
			b.pos = semi.pos
			cond = b
		}
	case *ExprStmt:
		cond = s.X
	case *AssignStmt:
		if p.gloss && s.Op == Def && (keyword == _If || keyword == _For) && isPatternLhs(s.Lhs) {
			// Gloss: if pattern := value { ... } and the loop form.
			p.patLhs, p.patRhs = s.Lhs, s.Rhs
			cond = s.Rhs
			break
		}
		p.badCondStmt(s)
	default:
		p.badCondStmt(s)
	}

	p.xnest = outer
	return
}

// yieldAhead reports whether the current name yield starts a Gloss yield
// statement: whether it is followed by the start of an expression other
// than (, which is a call of a function named yield.
func (p *parser) yieldAhead() bool {
	switch p.peek(0) {
	case _Name, _Literal, _Lbrack, _Lbrace, _Func, _Arrow:
		return true
	}
	return false
}

// DefaultConstName returns the name of the constant holding the default
// value of the parameter param of the function or method fn (as Go names
// it: Words for pub fn words) of the receiver type recv ("" for a
// function).
func DefaultConstName(recv, fn, param string) string {
	if recv != "" {
		return "GlossDefault_" + recv + "_" + fn + "_" + param
	}
	return "GlossDefault_" + fn + "_" + param
}

// defaultConsts returns the constant declarations for the default values
// of the parameters of the function declaration d (see DefaultConstName):
// const GlossDefault_f_p = v.
func defaultConsts(d *FuncDecl) []Decl {
	var list []Decl
	if d.Name == nil || d.Type == nil {
		return nil
	}
	name := d.Name.Value
	if d.Pub {
		name = ExportedName(name)
	}
	recv := ""
	if d.Recv != nil {
		recv = recvBaseName(d.Recv.Type)
	}
	for _, par := range d.Type.ParamList {
		if par.Default == nil || par.Name == nil {
			continue
		}
		c := new(ConstDecl)
		c.pos = par.Default.Pos()
		c.NameList = []*Name{NewName(par.Name.Pos(), DefaultConstName(recv, name, par.Name.Value))}
		c.Values = par.Default
		list = append(list, c)
	}
	return list
}

// recvBaseName returns the name of the base type of the receiver type t:
// Server for *Server[T].
func recvBaseName(t Expr) string {
	for {
		switch x := t.(type) {
		case *Operation:
			t = x.X // *T
		case *IndexExpr:
			t = x.X // T[P]
		case *ParenExpr:
			t = x.X
		case *Name:
			return x.Value
		default:
			return ""
		}
	}
}

// markPub marks the Gloss declaration d pub.
func markPub(d Decl) {
	switch d := d.(type) {
	case *ConstDecl:
		d.Pub = true
	case *TypeDecl:
		d.Pub = true
	case *VarDecl:
		d.Pub = true
	case *FuncDecl:
		d.Pub = true
	}
}

// ExportedName returns the Go name of a name declared by a Gloss pub
// declaration: the name with its first letter upper case, which Go
// exports. Gloss code refers to it by the name as written.
func ExportedName(name string) string {
	if name == "" || name[0] < 'a' || name[0] > 'z' || name == "main" || name == "init" {
		return name
	}
	return string(name[0]-'a'+'A') + name[1:]
}

// isPatternLhs reports whether the left side of := is a Gloss pattern
// rather than a list of names.
func isPatternLhs(x Expr) bool {
	switch x := x.(type) {
	case *Name:
		// A capitalized name is a variant: if Empty := s { ... }.
		return x.Value != "" && 'A' <= x.Value[0] && x.Value[0] <= 'Z'
	case *ListExpr:
		for _, e := range x.ElemList {
			if _, ok := e.(*Name); !ok {
				return true
			}
		}
		return false
	}
	return true
}

// badCondStmt reports a statement used as a condition.
func (p *parser) badCondStmt(s SimpleStmt) {
	{
		// A common syntax error is to write '=' instead of '==',
		// which turns an expression into an assignment. Provide
		// a more explicit error message in that case to prevent
		// further confusion.
		var str string
		if as, ok := s.(*AssignStmt); ok && as.Op == 0 {
			// Emphasize complex Lhs and Rhs of assignment with parentheses to highlight '='.
			str = "assignment " + emphasize(as.Lhs) + " = " + emphasize(as.Rhs)
		} else {
			str = String(s)
		}
		p.syntaxErrorAt(s.Pos(), fmt.Sprintf("cannot use %s as value", str))
	}
}

// emphasize returns a string representation of x, with (top-level)
// binary expressions emphasized by enclosing them in parentheses.
func emphasize(x Expr) string {
	s := String(x)
	if op, _ := x.(*Operation); op != nil && op.Y != nil {
		// binary expression
		return "(" + s + ")"
	}
	return s
}

func (p *parser) ifStmt() *IfStmt {
	if trace {
		defer p.trace("ifStmt")()
	}

	s := new(IfStmt)
	s.pos = p.pos()

	if p.gloss && p.peek(0) == _Name && p.peekLit(0) == "let" {
		// Gloss: if let pattern = x { ... }, the old spelling of
		// if pattern := x { ... }
		p.want(_If)
		p.syntaxError("Gloss writes if pattern := value, without let")
		p.next()
		s.Let = p.expr()
		if p.tok != _Assign {
			p.syntaxError("expected = after if let pattern")
		} else {
			p.next()
		}
		outer := p.xnest
		p.xnest = -1
		s.Cond = p.expr()
		p.xnest = outer
	} else {
		s.Init, s.Cond, _ = p.header(_If)
		if p.patLhs != nil {
			s.Let, s.Cond = p.patLhs, p.patRhs
			p.patLhs, p.patRhs = nil, nil
		}
	}
	s.Then = p.blockStmt("if clause")

	if p.got(_Else) {
		switch p.tok {
		case _If:
			s.Else = p.ifStmt()
		case _Lbrace:
			s.Else = p.blockStmt("")
		default:
			p.syntaxError("else must be followed by if or statement block")
			p.advance(_Name, _Rbrace)
		}
	}

	return s
}

func (p *parser) switchStmt() *SwitchStmt {
	if trace {
		defer p.trace("switchStmt")()
	}

	s := new(SwitchStmt)
	s.pos = p.pos()

	s.Init, s.Tag, _ = p.header(_Switch)

	if !p.got(_Lbrace) {
		p.syntaxError("missing { after switch clause")
		p.advance(_Case, _Default, _Rbrace)
	}
	for p.tok != _EOF && p.tok != _Rbrace {
		s.Body = append(s.Body, p.caseClause())
	}
	s.Rbrace = p.pos()
	p.want(_Rbrace)

	return s
}

func (p *parser) selectStmt() *SelectStmt {
	if trace {
		defer p.trace("selectStmt")()
	}

	s := new(SelectStmt)
	s.pos = p.pos()

	p.want(_Select)
	if !p.got(_Lbrace) {
		p.syntaxError("missing { after select clause")
		p.advance(_Case, _Default, _Rbrace)
	}
	for p.tok != _EOF && p.tok != _Rbrace {
		s.Body = append(s.Body, p.commClause())
	}
	s.Rbrace = p.pos()
	p.want(_Rbrace)

	return s
}

func (p *parser) caseClause() *CaseClause {
	if trace {
		defer p.trace("caseClause")()
	}

	c := new(CaseClause)
	c.pos = p.pos()

	switch p.tok {
	case _Case:
		p.next()
		if p.gloss && p.tok == _Colon {
			// case: in Odin
			p.syntaxError("a case for everything else is written default:")
			break
		}
		c.Cases = p.exprList()
		if p.gloss && p.got(_If) {
			// Gloss: case pattern if guard:
			c.Guard = p.expr()
		}

	case _Default:
		p.next()

	default:
		p.syntaxError("expected case or default or }")
		p.advance(_Colon, _Case, _Default, _Rbrace)
	}

	c.Colon = p.pos()
	p.want(_Colon)
	c.Body = p.stmtList()

	return c
}

func (p *parser) commClause() *CommClause {
	if trace {
		defer p.trace("commClause")()
	}

	c := new(CommClause)
	c.pos = p.pos()

	switch p.tok {
	case _Case:
		p.next()
		c.Comm = p.simpleStmt(nil, 0)

		// The syntax restricts the possible simple statements here to:
		//
		//     lhs <- x (send statement)
		//     <-x
		//     lhs = <-x
		//     lhs := <-x
		//
		// All these (and more) are recognized by simpleStmt and invalid
		// syntax trees are flagged later, during type checking.

	case _Default:
		p.next()

	default:
		p.syntaxError("expected case or default or }")
		p.advance(_Colon, _Case, _Default, _Rbrace)
	}

	c.Colon = p.pos()
	p.want(_Colon)
	c.Body = p.stmtList()
	if p.gloss && c.Comm != nil {
		p.glossComm(c)
	}

	return c
}

// glossComm rewrites the Gloss channel calls of the select case c to
// Go's channel operations:
//
//	case ch.send(v):          case ch <- v:
//	case ch.receive():        case <-ch:
//	case x := ch.receive():   case v, ok := <-ch: x := Gloss_received(v, ok)
//
// (and likewise x = ch.receive()). As outside a select, x is an Option:
// None once ch is closed.
func (p *parser) glossComm(c *CommClause) {
	chanCall := func(x Expr, method string, nargs int) (Expr, *CallExpr) {
		call, _ := x.(*CallExpr)
		if call == nil || len(call.ArgList) != nargs {
			return nil, nil
		}
		sel, _ := call.Fun.(*SelectorExpr)
		if sel == nil || sel.Sel.Value != method {
			return nil, nil
		}
		return sel.X, call
	}
	recv := func(pos Pos, ch Expr) *Operation {
		op := new(Operation)
		op.pos = pos
		op.Op = Recv
		op.X = ch
		op.Method = true
		return op
	}
	switch s := c.Comm.(type) {
	case *ExprStmt:
		if ch, call := chanCall(s.X, "send", 1); ch != nil {
			send := new(SendStmt)
			send.pos = s.pos
			send.Chan = ch
			send.Value = call.ArgList[0]
			send.Method = true
			c.Comm = send
		} else if ch, call := chanCall(s.X, "receive", 0); ch != nil {
			s.X = recv(call.pos, ch)
		}
	case *AssignStmt:
		ch, call := chanCall(s.Rhs, "receive", 0)
		if ch == nil || s.Op != 0 && s.Op != Def {
			return
		}
		// v, ok := <-ch; then lhs := Gloss_received(v, ok)
		v := NewName(call.pos, "gloss_received_v")
		ok := NewName(call.pos, "gloss_received_ok")
		list := new(ListExpr)
		list.pos = s.pos
		list.ElemList = []Expr{v, ok}
		comm := new(AssignStmt)
		comm.pos = s.pos
		comm.Op = Def
		comm.Lhs = list
		comm.Rhs = recv(call.pos, ch)
		c.Comm = comm

		conv := new(CallExpr)
		conv.pos = call.pos
		conv.Fun = NewName(call.pos, "Gloss_received")
		conv.ArgList = []Expr{NewName(call.pos, v.Value), NewName(call.pos, ok.Value)}
		bind := new(AssignStmt)
		bind.pos = s.pos
		bind.Op = s.Op
		bind.Lhs = s.Lhs
		bind.Rhs = conv
		c.Body = append([]Stmt{bind}, c.Body...)
	}
}

// stmtOrNil parses a statement if one is present, or else returns nil.
//
//	Statement =
//		Declaration | LabeledStmt | SimpleStmt |
//		GoStmt | ReturnStmt | BreakStmt | ContinueStmt | GotoStmt |
//		FallthroughStmt | Block | IfStmt | SwitchStmt | SelectStmt | ForStmt |
//		DeferStmt .
func (p *parser) stmtOrNil() Stmt {
	if trace {
		defer p.trace("stmt " + p.tok.String())()
	}

	if p.gloss && p.curFunc != nil && (p.tok == _Func || p.tok == _Name && p.lit == "mut" && p.peek(0) == _Func) && p.funcDeclAhead() {
		// fn g() inside f's body: f's body is most likely missing a }.
		name := p.peekLit(0)
		if p.tok == _Name {
			name = p.peekLit(1)
		}
		p.syntaxError(fmt.Sprintf("fn %s declared inside the body of %s (line %d): is a } missing above?", name, p.curFunc.Value, p.curFunc.Pos().Line()))
		p.advance(_Rbrace)
		return nil
	}

	if p.gloss && p.typeKeywordAhead() {
		// Gloss: a local struct T {...}, enum T {...} or interface T {...}
		s := new(DeclStmt)
		s.pos = p.pos()
		d := p.keywordTypeDecl()
		if len(d.Methods) > 0 {
			p.errorAt(d.Methods[0].Pos(), "a type declared in a function can't have methods")
			d.Methods = nil
		}
		s.DeclList = []Decl{d}
		return s
	}

	// Most statements (assignments) start with an identifier;
	// look for it first before doing anything more expensive.
	if p.tok == _Name {
		if p.gloss && p.lit == "yield" && p.yieldAhead() {
			// Gloss: yield v, in a generator
			s := new(YieldStmt)
			s.pos = p.pos()
			p.next()
			s.Results = p.exprList()
			return s
		}
		if p.gloss && p.lit == "spawn" && p.spawnAhead() {
			// Gloss: spawn f(x) and spawn { ... } start a goroutine
			return p.callStmt()
		}
		if p.gloss && p.lit == "match" && p.matchStmtAhead() {
			// Gloss: a match statement (match x { ... })
			pos := p.pos()
			p.next()
			return p.match(pos, false).(*SwitchStmt)
		}
		if p.gloss && p.odinConstAhead() {
			// Gloss: N :: v
			s := new(DeclStmt)
			s.pos = p.pos()
			s.DeclList = []Decl{p.odinConst()}
			return s
		}
		p.clearPragma()
		lhs := p.exprList()
		if label, ok := lhs.(*Name); ok && p.tok == _Colon {
			return p.labeledStmtOrNil(label)
		}
		return p.simpleStmt(lhs, 0)
	}

	switch p.tok {
	case _Var:
		return p.declStmt(p.varDecl)

	case _Const:
		return p.declStmt(p.constDecl)

	case _Type:
		return p.declStmt(p.typeDecl)
	}

	p.clearPragma()

	switch p.tok {
	case _Lbrace:
		return p.blockStmt("")

	case _Operator, _Star:
		switch p.op {
		case Add, Sub, Mul, And, Xor, Not:
			return p.simpleStmt(nil, 0) // unary operators
		}

	case _Literal, _Func, _Lparen, // operands
		_Lbrack, _Struct, _Map, _Chan, _Interface, // composite types
		_Arrow: // receive operator
		return p.simpleStmt(nil, 0)

	case _For:
		return p.forStmt()

	case _Switch:
		return p.switchStmt()

	case _Select:
		return p.selectStmt()

	case _If:
		return p.ifStmt()

	case _Fallthrough:
		s := new(BranchStmt)
		s.pos = p.pos()
		p.next()
		s.Tok = _Fallthrough
		return s

	case _Break, _Continue:
		s := new(BranchStmt)
		s.pos = p.pos()
		s.Tok = p.tok
		p.next()
		if p.tok == _Name {
			s.Label = p.name()
		}
		return s

	case _Go, _Defer:
		return p.callStmt()

	case _Goto:
		s := new(BranchStmt)
		s.pos = p.pos()
		s.Tok = _Goto
		p.next()
		s.Label = p.name()
		return s

	case _Return:
		s := new(ReturnStmt)
		s.pos = p.pos()
		p.next()
		if p.tok != _Semi && p.tok != _Rbrace {
			s.Results = p.exprList()
		}
		return s

	case _Semi:
		s := new(EmptyStmt)
		s.pos = p.pos()
		return s
	}

	return nil
}

// StatementList = { Statement ";" } .
func (p *parser) stmtList() (l []Stmt) {
	if trace {
		defer p.trace("stmtList")()
	}

	for p.tok != _EOF && p.tok != _Rbrace && p.tok != _Case && p.tok != _Default {
		s := p.stmtOrNil()
		p.clearPragma()
		if s == nil {
			break
		}
		l = append(l, s)
		// ";" is optional before "}"
		if !p.got(_Semi) && p.tok != _Rbrace {
			p.syntaxError("at end of statement")
			p.advance(_Semi, _Rbrace, _Case, _Default)
			p.got(_Semi) // avoid spurious empty statement
		}
	}
	return
}

// argList parses a possibly empty, comma-separated list of arguments,
// optionally followed by a comma (if not empty), and closed by ")".
// The last argument may be followed by "...".
//
// argList = [ arg { "," arg } [ "..." ] [ "," ] ] ")" .
func (p *parser) argList() (list []Expr, hasDots bool) {
	if trace {
		defer p.trace("argList")()
	}

	p.xnest++
	p.list("argument list", _Comma, _Rparen, func() bool {
		if p.gloss && p.tok == _DotDotDot {
			// Gloss: ...tuple spreads a tuple into the arguments.
			s := new(SpreadExpr)
			s.pos = p.pos()
			p.next()
			s.X = p.expr()
			list = append(list, s)
			return false
		}
		if p.gloss && p.tok == _Colon && p.peek(0) == _Name {
			// Gloss: :name is short for name: name.
			l := new(KeyValueExpr)
			l.pos = p.pos()
			p.next()
			n := p.name()
			l.Key = n
			l.Value = NewName(n.Pos(), n.Value)
			l.Short = true
			list = append(list, l)
			hasDots = p.got(_DotDotDot)
			return hasDots
		}
		e := p.expr()
		if p.gloss && p.tok == _Colon {
			// Gloss: name: value labels an argument.
			l := new(KeyValueExpr)
			l.pos = p.pos()
			p.next()
			l.Key = e
			l.Value = p.expr()
			e = l
		}
		list = append(list, e)
		hasDots = p.got(_DotDotDot)
		return hasDots
	})
	p.xnest--

	return
}

// ----------------------------------------------------------------------------
// Common productions

func (p *parser) name() *Name {
	// no tracing to avoid overly verbose output

	if p.tok == _Name {
		n := NewName(p.pos(), p.lit)
		p.next()
		return n
	}

	n := NewName(p.pos(), "_")
	p.syntaxError("expected name")
	p.advance()
	return n
}

// IdentifierList = identifier { "," identifier } .
// The first name must be provided.
func (p *parser) nameList(first *Name) []*Name {
	if trace {
		defer p.trace("nameList")()
	}

	if debug && first == nil {
		panic("first name not provided")
	}

	l := []*Name{first}
	for p.got(_Comma) {
		l = append(l, p.name())
	}

	return l
}

// The first name may be provided, or nil.
func (p *parser) qualifiedName(name *Name) Expr {
	if trace {
		defer p.trace("qualifiedName")()
	}

	var x Expr
	switch {
	case name != nil:
		x = name
	case p.tok == _Name:
		x = p.name()
	default:
		x = NewName(p.pos(), "_")
		p.syntaxError("expected name")
		p.advance(_Dot, _Semi, _Rbrace)
	}

	if p.tok == _Dot {
		s := new(SelectorExpr)
		s.pos = p.pos()
		p.next()
		s.X = x
		s.Sel = p.name()
		x = s
	}

	if p.tok == _Lbrack || p.gloss && p.lss() {
		x = p.typeInstance(x)
	}

	return x
}

// ExpressionList = Expression { "," Expression } .
func (p *parser) exprList() Expr {
	if trace {
		defer p.trace("exprList")()
	}

	arm := p.armStmt
	p.armStmt = false
	x := p.expr()
	if arm && p.tok == _Comma && p.commaEndsLine() {
		// Gloss: the comma ending a match arm, Ok(v) => f(v),
		return x
	}
	if p.got(_Comma) {
		list := []Expr{x, p.expr()}
		for p.got(_Comma) {
			list = append(list, p.expr())
		}
		t := new(ListExpr)
		t.pos = x.Pos()
		t.ElemList = list
		x = t
	}
	return x
}

// typeList parses a non-empty, comma-separated list of types,
// optionally followed by a comma. If strict is set to false,
// the first element may also be a (non-type) expression.
// If there is more than one argument, the result is a *ListExpr.
// The comma result indicates whether there was a (separating or
// trailing) comma.
//
// typeList = arg { "," arg } [ "," ] .
func (p *parser) typeList(strict bool) (x Expr, comma bool) {
	if trace {
		defer p.trace("typeList")()
	}

	p.xnest++
	if strict {
		x = p.type_()
	} else {
		x = p.expr()
	}
	if p.got(_Comma) {
		comma = true
		if t := p.typeOrNil(); t != nil {
			list := []Expr{x, t}
			for p.got(_Comma) {
				if t = p.typeOrNil(); t == nil {
					break
				}
				list = append(list, t)
			}
			l := new(ListExpr)
			l.pos = x.Pos() // == list[0].Pos()
			l.ElemList = list
			x = l
		}
	}
	p.xnest--
	return
}

// Unparen returns e with any enclosing parentheses stripped.
func Unparen(x Expr) Expr {
	for {
		p, ok := x.(*ParenExpr)
		if !ok {
			break
		}
		x = p.X
	}
	return x
}

// UnpackListExpr unpacks a *ListExpr into a []Expr.
func UnpackListExpr(x Expr) []Expr {
	switch x := x.(type) {
	case nil:
		return nil
	case *ListExpr:
		return x.ElemList
	default:
		return []Expr{x}
	}
}

// ----------------------------------------------------------------------------
// Gloss

// tokenState is the scanner state describing one token.
type tokenState struct {
	line, col uint
	blank     bool
	tok       token
	lit       string
	bad       bool
	kind      LitKind
	op        Operator
	prec      int
	pragma    Pragma // directives scanned (by peek) before the token
}

func (p *parser) tokenState() tokenState {
	s := &p.scanner
	return tokenState{line: s.line, col: s.col, blank: s.blank, tok: s.tok, lit: s.lit, bad: s.bad, kind: s.kind, op: s.op, prec: s.prec}
}

func (p *parser) setTokenState(t tokenState) {
	s := &p.scanner
	s.line, s.col, s.blank, s.tok, s.lit, s.bad, s.kind, s.op, s.prec = t.line, t.col, t.blank, t.tok, t.lit, t.bad, t.kind, t.op, t.prec
}

// next advances to the next token. Tokens already scanned by peek are
// consumed first.
func (p *parser) next() {
	if len(p.ahead) > 0 {
		t := p.ahead[0]
		p.setTokenState(t)
		p.ahead = p.ahead[1:]
		if t.pragma != nil {
			// The directives before the token, which peek scanned
			// early, are the parser's now, as if scanned now.
			p.clearPragma()
			p.pragma = t.pragma
		}
		return
	}
	p.scanner.next()
}

// newlineSemi is called after a token that ends a line as a name does but
// after which the scanner inserts no semicolon, such as the * of import
// "p" as * or the > of List<int>: if the current token is on a later line
// than line, it inserts the semicolon the scanner would have.
func (p *parser) newlineSemi(line uint) {
	if p.tok == _Semi || p.tok == _EOF || p.line == line {
		return
	}
	cur := p.tokenState()
	// The directives scanned before the current token are its own.
	cur.pragma, p.pragma = p.pragma, nil
	p.ahead = append([]tokenState{cur}, p.ahead...)
	p.tok, p.lit = _Semi, "newline"
}

// peek returns the i'th token after the current token (peek(0) is the
// next token) without consuming any tokens.
func (p *parser) peek(i int) token {
	for len(p.ahead) <= i {
		cur := p.tokenState()
		// Directives scanned on the way go with the token (see next),
		// not to whatever the parser is parsing now.
		prag := p.pragma
		p.pragma = nil
		p.scanner.next()
		t := p.tokenState()
		t.pragma = p.pragma
		p.pragma = prag
		p.ahead = append(p.ahead, t)
		p.setTokenState(cur)
	}
	return p.ahead[i].tok
}

// gtrAhead reports whether the next token is >.
func (p *parser) gtrAhead() bool {
	switch p.peek(0) {
	case _Rangle:
		return true
	case _Operator:
		return p.ahead[0].op == Gtr
	}
	return false
}

// funcDeclAhead reports whether the current fn (or mut fn) starts the
// declaration of a named function, fn g( or fn g<, rather than a function
// literal or type.
func (p *parser) funcDeclAhead() bool {
	i := 0
	if p.tok == _Name { // mut
		i = 1
	}
	if p.peek(i) != _Name {
		return false
	}
	switch p.peek(i + 1) {
	case _Lparen:
		return true
	case _Operator:
		return p.ahead[i+1].op == Lss
	}
	return false
}

// peekLit returns the literal of the i'th token after the current token.
func (p *parser) peekLit(i int) string {
	p.peek(i)
	return p.ahead[i].lit
}

// arrowAhead reports whether the current '(' token starts the parameter
// list of an arrow function, that is, whether the matching ')' is
// followed by '=>'.
func (p *parser) arrowAhead() bool {
	// An arrow parameter list is empty or starts with a name.
	if t := p.peek(0); t != _Rparen && t != _Name {
		return false
	}
	depth := 0
	for i := 0; ; i++ {
		switch p.peek(i) {
		case _Lparen, _Lbrack, _Lbrace:
			depth++
		case _Rparen, _Rbrack, _Rbrace:
			if depth == 0 {
				return p.peek(i+1) == _FatArrow
			}
			depth--
		case _EOF:
			return false
		case _Operator:
			// Gloss: the < and > of type arguments, (m Map<K, V>) => ...
			// and ??T, an Option of an Option.
			if op := p.ahead[i].op; depth == 0 && op != Lss && op != Gtr && op != Shr && op != Coalesce {
				return false
			}
		case _Literal, _AssignOp, _IncOp, _Assign, _Define, _Semi, _Colon, _FatArrow:
			// None of these can appear in a parameter list outside
			// brackets: this is a parenthesized expression.
			if depth == 0 {
				return false
			}
		}
	}
}

// arrowFunc parses an arrow function whose parameter list starts at the
// current '(' token.
//
//	ArrowFunc = "(" [ ParameterList [ "," ] ] ")" "=>" ArrowBody .
func (p *parser) arrowFunc() *FuncLit {
	if trace {
		defer p.trace("arrowFunc")()
	}

	pos := p.pos()
	p.want(_Lparen)
	params := p.paramList(nil, nil, _Rparen, false, true)

	// In (a, b) => ..., a and b are parameter names, not types.
	unnamed := true
	for _, f := range params {
		if f.Name != nil {
			unnamed = false
			break
		}
	}
	if unnamed {
		for _, f := range params {
			name, ok := f.Type.(*Name)
			if !ok {
				p.errorAt(f.Pos(), "arrow function parameters must be named")
				continue
			}
			f.Name = name
			f.Type = nil
		}
	}
	return p.arrowBody(pos, params)
}

// arrowBody parses the "=> body" part of an arrow function.
//
//	ArrowBody = "=>" ( Block | Expression ) .
func (p *parser) arrowBody(pos Pos, params []*Field) *FuncLit {
	f := new(FuncLit)
	f.pos = pos
	f.Arrow = true
	f.Type = new(FuncType)
	f.Type.pos = pos
	f.Type.ParamList = params

	p.want(_FatArrow)
	p.xnest++
	if p.tok == _Lbrace {
		f.Body = p.funcBody()
	} else {
		p.fnest++
		s := new(ReturnStmt)
		s.pos = p.pos()
		s.Results = p.expr()
		p.fnest--
		f.Body = new(BlockStmt)
		f.Body.pos = s.pos
		f.Body.List = []Stmt{s}
		f.Body.Rbrace = EndPos(s.Results)
		f.ArrowExpr = true
	}
	p.xnest--
	return f
}

// glossName parses a name in operand position. Besides plain names, it
// recognizes the arrow function x => body and the soft keywords cast,
// transmute and auto_cast.
func (p *parser) glossName() Expr {
	n := p.name()
	switch {
	case n.Value == "todo" && p.tok == _Literal && (p.kind == StringLit || p.kind == TemplateHeadLit):
		// todo "message": the message is the rest of the expression
		// (todo "area of " + name)
		t := new(TodoExpr)
		t.pos = n.pos
		t.Message = p.expr()
		return t

	case n.Value == "todo" && p.tok == _Lparen:
		// todo("message"): the old form
		p.syntaxError(`todo("message") is now written todo "message"`)
		p.next()
		t := new(TodoExpr)
		t.pos = n.pos
		p.xnest++
		if p.tok != _Rparen {
			t.Message = p.expr()
		}
		p.xnest--
		p.want(_Rparen)
		return t

	case n.Value == "todo" && p.tok == _Name && p.lit == "as":
		// todo as message: an older form
		p.syntaxError(`todo as "message" is now written todo "message"`)
		p.next()
		t := new(TodoExpr)
		t.pos = n.pos
		t.Message = p.expr()
		return t

	case n.Value == "clone" && p.cloneOperand():
		// clone x
		c := new(CallExpr)
		c.pos = n.pos
		c.Fun = n
		c.ArgList = []Expr{p.unaryExpr()}
		c.Prefix = true
		return c

	case n.Value == "echo" && p.echoOperand(n.pos):
		// echo x
		e := new(EchoExpr)
		e.pos = n.pos
		e.X = p.expr()
		return e

	case n.Value == "spawn" && (p.tok == _Name || p.tok == _Lbrace && p.xnest >= 0):
		// spawn f(x) or spawn { ... }: a Task
		return p.spawnExpr(n.pos)

	case n.Value == "match" && p.matchAhead(n.pos):
		// match x { pattern => value, ... }
		return p.match(n.pos, true).(Expr)

	case p.tok == _FatArrow && !p.noArrow:
		// x => body
		par := new(Field)
		par.pos = n.pos
		par.Name = n
		return p.arrowBody(n.pos, []*Field{par})

	case (n.Value == "cast" || n.Value == "transmute") && p.tok == _Lparen:
		// cast(Type) x, transmute(Type) x
		p.next()
		p.xnest++
		typ := p.type_()
		p.xnest--
		p.want(_Rparen)
		x := p.unaryExpr()
		if n.Value == "transmute" {
			t := new(TransmuteExpr)
			t.pos = n.pos
			t.Type = typ
			t.X = x
			return t
		}
		// cast(T) x is the conversion T(x).
		c := new(CallExpr)
		c.pos = n.pos
		c.Fun = typ
		c.ArgList = []Expr{x}
		c.Cast = true
		return c

	case n.Value == "auto_cast" && p.startsOperand():
		// auto_cast x
		a := new(AutoCastExpr)
		a.pos = n.pos
		a.X = p.unaryExpr()
		return a
	}
	return n
}

// startsOperand reports whether the current token can start a unary
// expression.
func (p *parser) startsOperand() bool {
	switch p.tok {
	case _Name, _Literal, _Lparen, _Lbrack, _Lbrace, _Func, _Map, _Chan, _Struct, _Interface, _Star, _Arrow:
		return true
	case _Operator:
		switch p.op {
		case Add, Sub, Not, Xor, And, Tilde:
			return true
		}
	}
	return false
}

// overloadDecl parses an overload set declaration after the func keyword.
//
//	OverloadDecl = "func" identifier "=" "{" [ ExpressionList [ "," ] ] "}" .
func (p *parser) overloadDecl() *OverloadDecl {
	if trace {
		defer p.trace("overloadDecl")()
	}

	d := new(OverloadDecl)
	d.pos = p.pos()
	d.Pragma = p.takePragma()
	d.Name = p.name()
	p.want(_Assign)
	if !p.got(_Lbrace) {
		p.syntaxError("expected { after = in overload set declaration")
		p.advance(_Semi, _Rbrace)
		return d
	}
	p.xnest++
	d.Rbrace = p.list("overload set", _Comma, _Rbrace, func() bool {
		d.List = append(d.List, p.expr())
		return false
	})
	p.xnest--
	return d
}

// tupleExpr parses the rest of the tuple expression (x, ...) after its
// first element x. The current token is the ',' following x.
// parenLit parses the rest of the Gloss struct value (k: v, ...v, ...)
// whose type is inferred from the context. The opening ( has been
// consumed. If first is not nil, it is the first key and the current
// token is the colon after it.
func (p *parser) parenLit(pos Pos, first Expr) *CompositeLit {
	p.errorAt(pos, "Gloss writes a struct value as {f: v}, not (f: v)")
	x := new(CompositeLit)
	x.pos = pos
	x.Form = ParenLit
	elem := func(e Expr) {
		if p.tok == _Colon {
			l := new(KeyValueExpr)
			l.pos = p.pos()
			p.next()
			l.Key = e
			l.Value = p.expr()
			e = l
			x.NKeys++
		}
		x.ElemList = append(x.ElemList, e)
	}
	if first != nil {
		elem(first)
		if !p.got(_Comma) && p.tok != _Rparen {
			p.syntaxError("in struct value; possibly missing comma or )")
			p.advance(_Rparen, _Rbrack, _Rbrace)
		}
	}
	x.Rbrace = p.list("struct value", _Comma, _Rparen, func() bool {
		if p.tok == _DotDotDot {
			s := new(SpreadExpr)
			s.pos = p.pos()
			p.next()
			s.X = p.expr()
			x.ElemList = append(x.ElemList, s)
			return false
		}
		elem(p.expr())
		return false
	})
	p.xnest--
	return x
}

// objLit parses a Gloss object literal: a struct value or a map whose
// type comes from the context. The current token is {.
//
//	ObjLit  = "{" [ ObjElem { "," ObjElem } [ "," ] ] "}" .
//	ObjElem = Expression [ ":" Expression ] | "..." Expression .
func (p *parser) objLit() *CompositeLit {
	x := new(CompositeLit)
	x.pos = p.pos()
	x.Form = ObjLit
	p.next()
	p.xnest++
	x.Rbrace = p.list("object literal", _Comma, _Rbrace, func() bool {
		if p.tok == _DotDotDot {
			s := new(SpreadExpr)
			s.pos = p.pos()
			p.next()
			s.X = p.expr()
			x.ElemList = append(x.ElemList, s)
			return false
		}
		e := p.expr()
		if p.tok == _Colon {
			l := new(KeyValueExpr)
			l.pos = p.pos()
			p.next()
			l.Key = e
			l.Value = p.expr()
			e = l
			x.NKeys++
		}
		x.ElemList = append(x.ElemList, e)
		return false
	})
	p.xnest--
	return x
}

// brackTypeAhead reports whether the current [ token starts an array or
// slice type, [N]T, [...]T or []T, rather than a Gloss list or map
// literal: whether the matching ] is followed by a type.
func (p *parser) brackTypeAhead() bool {
	depth := 0
	for i := 0; ; i++ {
		switch p.peek(i) {
		case _DotDotDot:
			if i == 0 && p.peek(1) == _Rbrack {
				return true
			}
		case _Lparen, _Lbrack, _Lbrace:
			depth++
		case _Rparen, _Rbrace:
			depth--
		case _Rbrack:
			if depth == 0 {
				switch p.peek(i + 1) {
				case _Name, _Lbrack, _Star, _Map, _Chan, _Func, _Struct, _Interface, _Arrow:
					return true
				case _Lparen:
					return i == 0 // [](T, U) but [x](y)
				}
				return false
			}
			depth--
		case _Comma, _Colon:
			if depth == 0 {
				return false
			}
		case _EOF, _Semi:
			return false
		}
	}
}

// listLit parses a Gloss list or map literal. The current token is [.
//
//	ListLit = "[" [ Expression { "," Expression } [ "," ] ] "]" .
//	MapLit  = "[" ( ":" | KeyValue { "," KeyValue } [ "," ] ) "]" .
func (p *parser) listLit() *CompositeLit {
	x := new(CompositeLit)
	x.pos = p.pos()
	x.Form = ListLit
	p.next()
	p.xnest++
	if p.tok == _Colon && p.peek(0) == _Rbrack {
		// [:] was the empty map.
		p.errorAt(x.pos, "Gloss writes the empty map as {}, not [:]")
		p.next()
		x.Form = MapLit
	}
	x.Rbrace = p.list("list literal", _Comma, _Rbrack, func() bool {
		e := p.expr()
		if p.tok == _Colon {
			l := new(KeyValueExpr)
			l.pos = p.pos()
			p.next()
			l.Key = e
			l.Value = p.expr()
			e = l
			if x.NKeys == 0 {
				p.errorAt(x.pos, "Gloss writes a map as {k: v}, not [k: v]")
			}
			x.NKeys++
			x.Form = MapLit
		}
		x.ElemList = append(x.ElemList, e)
		return false
	})
	p.xnest--
	return x
}

func (p *parser) tupleExpr(pos Pos, x Expr) *TupleExpr {
	t := new(TupleExpr)
	t.pos = pos
	t.ElemList = []Expr{x}
	for p.got(_Comma) && p.tok != _Rparen {
		t.ElemList = append(t.ElemList, p.expr())
	}
	p.xnest--
	t.Rparen = p.pos()
	p.want(_Rparen)
	return t
}

// tupleTypeAhead reports whether the type following the current '('
// token's successor is followed by ',' and thus starts a tuple type.
// The current token is the first token after '('.
func (p *parser) tupleTypeAhead() bool {
	depth := 0
	for i := -1; ; i++ {
		var tok token
		var op Operator
		if i < 0 {
			tok, op = p.tok, p.op
		} else {
			tok = p.peek(i)
			op = p.ahead[i].op
		}
		switch tok {
		case _Operator:
			// the < and > of type arguments, (Map<K, V>, int)
			switch op {
			case Lss:
				depth++
			case Gtr:
				depth--
			case Shr:
				depth -= 2
			}
		case _Lparen, _Lbrack, _Lbrace:
			depth++
		case _Rparen, _Rbrack, _Rbrace:
			if depth == 0 {
				return false
			}
			depth--
		case _Comma:
			if depth == 0 {
				return true
			}
		case _EOF:
			// An unclosed bracket (or <) runs to the end of the file:
			// stop there, rather than peek at EOF forever.
			return false
		case _Semi:
			if depth == 0 {
				return false
			}
		}
	}
}

// tupleType parses a tuple type after its opening '('.
//
//	TupleType = "(" [ Type { "," Type } [ "," ] ] ")" .
func (p *parser) tupleType(pos Pos) *TupleType {
	t := new(TupleType)
	t.pos = pos
	for p.tok != _Rparen && p.tok != _EOF {
		t.ElemList = append(t.ElemList, p.type_())
		if !p.got(_Comma) {
			break
		}
	}
	t.Rparen = p.pos()
	p.want(_Rparen)
	return t
}

// isTupleIndexLit reports whether the literal lit of the given kind is a
// tuple index selector such as .0 or .12, which the scanner scans as a
// floating-point literal.
func isTupleIndexLit(lit string, kind LitKind) bool {
	if kind != FloatLit || len(lit) < 2 || lit[0] != '.' {
		return false
	}
	for _, c := range lit[1:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return lit == ".0" || lit[1] != '0'
}

// enumType parses an enum type. The current token is the name "enum".
//
//	EnumType = "enum" "{" { Variant ";" } "}" .
//	Variant  = identifier [ "(" [ TypeList [ "," ] ] ")" | "{" { FieldDecl ";" } "}" ] .
func (p *parser) enumType() *EnumType {
	if trace {
		defer p.trace("enumType")()
	}

	t := new(EnumType)
	t.pos = p.pos()
	p.next() // enum
	p.enumBody(t, nil)
	return t
}

// enumBody parses the braces of an enum type into t. If d is not nil,
// they may declare methods of d's type too.
func (p *parser) enumBody(t *EnumType, d *TypeDecl) {
	p.want(_Lbrace)
	for p.tok != _EOF && p.tok != _Rbrace {
		if d != nil && p.methodAhead() {
			d.Methods = append(d.Methods, p.typeMethod(d))
			if !p.got(_Semi) && p.tok != _Rbrace {
				p.syntaxError("in enum; expected ; or } after method")
				p.advance(_Semi, _Rbrace)
				p.got(_Semi)
			}
			continue
		}
		v := new(Variant)
		v.pos = p.pos()
		v.Name = p.name()
		switch p.tok {
		case _Lparen:
			// Name(T, ...) is a tuple variant, Name(f T, ...) a
			// struct variant.
			p.next()
			p.xnest++
			list := p.paramList(nil, nil, _Rparen, false, false)
			p.xnest--
			if len(list) > 0 && list[0].Name != nil {
				v.Struct = true
				v.Paren = true
				v.FieldList = list
				v.TagList = make([]*BasicLit, len(list))
			} else {
				v.Tuple = true
				for _, f := range list {
					v.ElemList = append(v.ElemList, f.Type)
				}
			}
		case _Lbrace:
			p.next()
			v.Struct = true
			st := new(StructType)
			p.xnest++
			p.list("variant", _Semi, _Rbrace, func() bool {
				p.fieldDecl(st)
				return false
			})
			p.xnest--
			v.FieldList, v.TagList = st.FieldList, st.TagList
		}
		t.VariantList = append(t.VariantList, v)
		if !p.got(_Semi) && p.tok != _Rbrace {
			p.syntaxError("in enum; expected ; or } after variant")
			p.advance(_Semi, _Rbrace)
			p.got(_Semi)
		}
	}
	t.Rbrace = p.pos()
	p.want(_Rbrace)
}

// switchExpr parses a switch expression. The current token is switch.
//
//	SwitchExpr = "switch" [ SimpleStmt ";" ] [ Expression ] "{" { SwitchArm } "}" .
//	SwitchArm  = ( "case" ExpressionList [ "if" Expression ] | "default" ) ":" Expression ";" .
func (p *parser) switchExpr() *SwitchExpr {
	if trace {
		defer p.trace("switchExpr")()
	}

	s := new(SwitchExpr)
	s.pos = p.pos()
	outer := p.xnest
	p.xnest = 0 // the header may use composite literals like a switch statement
	s.Init, s.Tag, _ = p.header(_Switch)
	if !p.got(_Lbrace) {
		p.syntaxError("missing { after switch clause")
		p.advance(_Case, _Default, _Rbrace)
	}
	p.xnest++
	for p.tok != _EOF && p.tok != _Rbrace {
		c := new(CaseClause)
		c.pos = p.pos()
		switch p.tok {
		case _Case:
			p.next()
			c.Cases = p.exprList()
			if p.got(_If) {
				c.Guard = p.expr()
			}
		case _Default:
			p.next()
		default:
			p.syntaxError("expected case or default or }")
			p.advance(_Colon, _Case, _Default, _Rbrace)
		}
		c.Colon = p.pos()
		p.want(_Colon)
		c.Value = p.expr()
		s.Body = append(s.Body, c)
		if !p.got(_Semi) && p.tok != _Rbrace {
			p.syntaxError("in switch expression; expected ; or } after case value")
			p.advance(_Case, _Default, _Rbrace)
		}
	}
	p.xnest = outer
	s.Rbrace = p.pos()
	p.want(_Rbrace)
	return s
}

// spawnAhead reports whether the current token, the name spawn, starts a
// spawn statement: it is followed by a name or a block.
func (p *parser) spawnAhead() bool {
	t := p.peek(0)
	return t == _Name || t == _Lbrace
}

// spawnExpr parses the operand of the spawn expression at pos: a call
// f(args) or a block. spawn f(args) is the call Fun(f, args) marked
// Spawn, for which the checker picks one of the prelude's Gloss_spawn
// functions; spawn { ... } calls Gloss_spawnVoid0 with a function
// literal.
func (p *parser) spawnExpr(pos Pos) Expr {
	c := new(CallExpr)
	c.pos = pos
	c.Spawn = true
	c.Fun = NewName(pos, "Gloss_spawn")
	if p.tok == _Lbrace {
		block := p.blockCall()
		c.ArgList = []Expr{block.Fun}
		return c
	}
	x := p.pexpr(nil, false)
	call, ok := x.(*CallExpr)
	if !ok {
		p.errorAt(x.Pos(), "spawn needs a function call or a block")
		return x
	}
	if call.HasDots {
		p.errorAt(call.Pos(), "spawn of a call with ... is not supported: spawn a block")
	}
	c.ArgList = append([]Expr{call.Fun}, call.ArgList...)
	return c
}

// matchAhead reports whether the current token, after the name match at
// pos, starts the matched value of a match expression. A name or literal
// always does. A token that can follow a name in Go (an operator, ( or [)
// does only if a space separates it from match and, for an operator, none
// from its operand: match (a, b) and match *p, but match(x) is a call.
func (p *parser) matchAhead(pos Pos) bool {
	return p.operandAfter(pos, 5, p.tok, p.op, p.line, p.col, func() (uint, uint) {
		p.peek(0)
		return p.ahead[0].line, p.ahead[0].col
	})
}

// matchStmtAhead is matchAhead for a statement: the current token is the
// name match.
func (p *parser) matchStmtAhead() bool {
	p.peek(0)
	next := p.ahead[0]
	pos := MakePos(p.base, p.line, p.col)
	return p.operandAfter(pos, 5, next.tok, next.op, next.line, next.col, func() (uint, uint) {
		p.peek(1)
		return p.ahead[1].line, p.ahead[1].col
	})
}

// operandAfter reports whether the token tok (operator op) at line:col,
// after a name of length n at pos, starts an operand of that name, as for
// match and echo. after returns the position of the token after tok.
func (p *parser) operandAfter(pos Pos, n uint, tok token, op Operator, line, col uint, after func() (uint, uint)) bool {
	switch tok {
	case _Name, _Literal:
		return true
	}
	if line != pos.Line() || col <= pos.Col()+n {
		return false // not separated by a space
	}
	width := uint(0)
	switch tok {
	case _Lparen, _Lbrack:
		return true
	case _Star:
		width = 1
	case _Arrow:
		width = 2
	case _Operator:
		switch op {
		case Not, Sub, Add, Xor, And, Tilde:
			width = 1
		}
	}
	if width == 0 {
		return false
	}
	l, c := after()
	return l == line && c == col+width
}

// match parses a match expression (expr) or statement after the name
// match at pos. Both are a pattern switch: a match expression is a
// switch expression and a match statement a switch statement, with
// Match set.
//
//	Match    = "match" Expression "{" { MatchArm ( "," | ";" ) } "}" .
//	MatchArm = ( Pattern { "|" Pattern } [ "if" Expression ] | "_" ) "=>" Body .
//
// In a match expression, Body is an expression; in a statement, it is a
// block or a simple statement (including return, break and continue),
// and only a block may be followed by a comma: return x, y is one
// statement.
func (p *parser) match(pos Pos, expr bool) Node {
	outer := p.xnest
	p.xnest = -1
	tag := p.expr()
	p.xnest = outer
	if !p.got(_Lbrace) {
		p.syntaxError("missing { after match value")
		p.advance(_Rbrace)
	}
	p.xnest++
	var body []*CaseClause
	for p.tok != _EOF && p.tok != _Rbrace {
		c := new(CaseClause)
		c.pos = p.pos()
		p.noArrow = true
		if p.tok == _Name && p.lit == "_" && p.peek(0) == _FatArrow {
			p.next() // _ => matches the rest: a default clause
		} else if p.tok == _Default {
			p.errorAt(p.pos(), "a match writes _ => for the remaining values, not default =>")
			p.next()
		} else {
			c.Cases = matchAlternatives(p.expr())
			if p.got(_If) {
				c.Guard = p.expr()
			}
		}
		p.noArrow = false
		c.Colon = p.pos()
		p.want(_FatArrow)
		block := false
		if expr {
			c.Value = p.expr()
		} else if p.tok == _Lbrace {
			b := p.blockStmt("")
			c.Body = b.List
			block = true
		} else {
			p.armStmt = true
			if st := p.stmtOrNil(); st != nil {
				c.Body = []Stmt{st}
			}
			p.armStmt = false
		}
		body = append(body, c)
		// An arm ends with a comma or a newline. A statement arm that
		// isn't a block ends with a newline or a comma at the end of the
		// line: its statement may itself hold a list (return x, err).
		if (expr || block || p.tok == _Comma && p.commaEndsLine()) && p.got(_Comma) {
			p.got(_Semi)
		} else if !p.got(_Semi) && p.tok != _Rbrace {
			p.syntaxError("in match; expected , or newline after arm")
			p.advance(_Comma, _Semi, _Rbrace)
			p.got(_Comma)
			p.got(_Semi)
		}
	}
	p.xnest--
	rbrace := p.pos()
	p.want(_Rbrace)
	if expr {
		x := new(SwitchExpr)
		x.pos = pos
		x.Tag, x.Body, x.Rbrace, x.Match = tag, body, rbrace, true
		return x
	}
	st := new(SwitchStmt)
	st.pos = pos
	st.Tag, st.Body, st.Rbrace, st.Match = tag, body, rbrace, true
	return st
}

// commaEndsLine reports whether the current token, a comma, is the last
// token on its line or is followed by }.
func (p *parser) commaEndsLine() bool {
	return p.peek(0) == _Rbrace || p.ahead[0].line > p.line
}

// matchAlternatives splits the pattern a | b | c of a match arm into its
// alternatives.
func matchAlternatives(x Expr) Expr {
	var list []Expr
	var walk func(x Expr)
	walk = func(x Expr) {
		if o, ok := x.(*Operation); ok && o.Op == Or && o.Y != nil {
			walk(o.X)
			walk(o.Y)
			return
		}
		list = append(list, x)
	}
	walk(x)
	if len(list) == 1 {
		return list[0]
	}
	l := new(ListExpr)
	l.pos = list[0].Pos()
	l.ElemList = list
	return l
}

// resetTypeDepth sets the type nesting depth to 0, so that a union type
// may be parsed, and returns a function restoring it. Field and parameter
// types are such types: in struct{ x int | string }, the type of x is a
// union.
func (p *parser) resetTypeDepth() func() {
	depth := p.typeDepth
	p.typeDepth = 0
	return func() { p.typeDepth = depth }
}

// typeDeclType parses the type of a type declaration. Gloss had move
// struct types (affine values); they are removed (spec D25), and move
// struct is reported and parsed as an ordinary struct.
func (p *parser) typeDeclType() Expr {
	if !p.gloss || p.tok != _Name || p.lit != "move" || p.peek(0) != _Struct {
		return p.typeOrNil()
	}
	p.errorAt(p.pos(), "move types are removed: use struct (Gloss has pointers, and states as types, but no moves)")
	p.next() // move
	return p.typeOrNil()
}

// echoOperand reports whether the current token, after the name echo
// at pos, starts the operand of echo x. Tokens that can't follow a name
// in Go always do. A token that can (an operator, ( or [) does only if it
// is separated from echo by a space and, for an operator, attached to
// its operand: echo -x and echo (a, b) are echo x, while echo - x,
// echo(x) and echo[i] keep their Go meaning (with a shadowed echo).
// cloneOperand reports whether the name clone is followed by its operand,
// as in clone x, rather than used as a name or called, as in clone(x).
func (p *parser) cloneOperand() bool {
	switch p.tok {
	case _Name, _Literal, _Lbrack, _Lbrace, _Func:
		return true
	}
	return false
}

func (p *parser) echoOperand(pos Pos) bool {
	switch p.tok {
	case _Name, _Literal, _Func, _Switch, _Map, _Chan, _Struct, _Interface:
		return true
	case _Lbrace:
		return p.xnest >= 0 // echo {k: v}
	}
	spaced := p.line != pos.Line() || p.col > pos.Col()+4
	if !spaced {
		return false
	}
	switch p.tok {
	case _Lparen:
		return true
	case _Lbrack:
		return true // echo [1, 2], echo []T{...}
	}
	width := uint(0)
	switch p.tok {
	case _Star:
		width = 1
	case _Arrow:
		width = 2
	case _Operator:
		switch p.op {
		case Not, Sub, Add, Xor, And, Tilde:
			width = 1
		}
	}
	if width == 0 {
		return false
	}
	p.peek(0)
	next := p.ahead[0]
	return next.line == p.line && next.col == p.col+width
}

// templateLit parses a template literal `text${x}text...`. The scanner
// returns its parts as literals of kind TemplateHeadLit,
// TemplateMiddleLit and TemplateTailLit around the tokens of the
// expressions (or a StringLit without expressions).
func (p *parser) templateLit() *TemplateLit {
	t := new(TemplateLit)
	t.pos = p.pos()
	if p.kind == StringLit {
		t.Parts = []string{templateText(p.lit[1 : len(p.lit)-1])}
		t.Rquote = p.pos()
		p.next()
		return t
	}
	t.Parts = []string{templateText(p.lit[1 : len(p.lit)-2])}
	p.next()
	for {
		if p.tok == _Literal && (p.kind == TemplateMiddleLit || p.kind == TemplateTailLit) {
			p.syntaxError("expected expression in ${ } of template literal")
			t.Exprs = append(t.Exprs, p.badExpr())
		} else {
			p.xnest++
			t.Exprs = append(t.Exprs, p.expr())
			p.xnest--
		}
		if p.tok != _Literal || p.kind != TemplateMiddleLit && p.kind != TemplateTailLit {
			p.syntaxError("expected } in template literal")
			t.Parts = append(t.Parts, "")
			t.Rquote = p.pos()
			return t
		}
		lit := p.lit
		t.Rquote = p.pos()
		if p.kind == TemplateTailLit {
			end := len(lit)
			if p.bad || !strings.HasSuffix(lit, "`") {
				end = len(lit) + 1
			}
			t.Parts = append(t.Parts, templateText(lit[1:end-1]))
			p.next()
			return t
		}
		t.Parts = append(t.Parts, templateText(lit[1:len(lit)-2]))
		p.next()
	}
}

// templateText returns the text of a part of a template literal: like a
// raw string, without carriage returns, and with \${ standing for ${.
func templateText(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	return strings.ReplaceAll(s, "\\${", "${")
}
