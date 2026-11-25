// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

// Gloss type declarations put the keyword first and hold the type's
// methods in its braces:
//
//	struct Counter {
//		n int
//
//		pub fn get() int { return self.n }
//		pub mut fn inc() { self.n++ }
//	}
//	enum Shape { Circle(r float); Empty; fn area() float { ... } }
//	interface Reader { read(p []byte) Result[int, error] }
//	type Celsius float { fn fahrenheit() float { ... } }
//
// A method's receiver is self: a copy of the value for fn, and a pointer
// to it for mut fn. The parser turns each method into an ordinary
// FuncDecl with the receiver self of type T or *T (T<P, ...> for a
// generic type, with the type's parameter names), so the type checker
// and the back end see Go's methods.
//
// Type parameters and arguments are written in angle brackets:
// struct Pair<K, V> {...}, fn map<U any>(f fn(T) U) Seq<U>,
// map<string, int>. In an expression, Name< starts type arguments only if
// what follows is a type list closed by > and followed by a token that
// can follow an operand, such as ( or . (see typeArgsAhead); otherwise <
// is less than.
//
//	TypeKeywordDecl = ( "struct" | "enum" | "interface" ) identifier [ TypeParams ] "{" { Member ";" } "}" .
//	TypeParams      = "<" TypeParamList [ "," ] ">" .
//	Member          = FieldDecl | Variant | MethodSpec | Method .
//	Method          = [ "pub" ] [ "mut" ] "fn" MethodName Signature FunctionBody .

// A type's methods can also be declared in another file of its package,
// in an extend block there, such as one for one system:
//
//	extend File {
//		fn readdir() ([]string, error) { ... }
//	}
//
//	ExtendDecl = "extend" identifier [ TypeParams ] "{" { Method ";" } "}" .
//
// The type parameters are the type's, named as the methods use them.

// GlossOldDecls makes the parser accept the declarations of earlier
// versions of Gloss, type T struct {...} and methods declared outside
// their type, so that glosstool v1 can rewrite them.
var GlossOldDecls bool

// typeKeywordAhead reports whether the current token starts a keyword
// type declaration: struct T, enum T or interface T.
func (p *parser) typeKeywordAhead() bool {
	switch {
	case p.tok == _Struct, p.tok == _Interface:
		return p.peek(0) == _Name
	case p.tok == _Name && p.lit == "enum":
		return p.peek(0) == _Name
	}
	return false
}

// keywordTypeDecl parses struct T {...}, enum T {...} or interface T
// {...}. The current token is the keyword.
func (p *parser) keywordTypeDecl() *TypeDecl {
	if trace {
		defer p.trace("keywordTypeDecl")()
	}

	d := new(TypeDecl)
	d.pos = p.pos()
	d.Pragma = p.takePragma()
	d.Keyword = true
	kw, kwPos := p.tok, p.pos()
	p.next()
	d.Name = p.name()
	if p.lss() {
		p.next()
		d.TParamList = p.paramList(nil, nil, _Rangle, true, false)
		if len(d.TParamList) == 0 {
			p.syntaxError("empty type parameter list")
		}
	} else if p.tok == _Lbrack {
		p.bracketGenerics(p.pos())
		p.next()
		d.TParamList = p.paramList(nil, nil, _Rbrack, true, false)
		if len(d.TParamList) == 0 {
			p.syntaxError("empty type parameter list")
		}
	}
	switch kw {
	case _Struct:
		st := new(StructType)
		st.pos = kwPos
		p.want(_Lbrace)
		p.list("struct", _Semi, _Rbrace, func() bool {
			if p.methodAhead() {
				d.Methods = append(d.Methods, p.typeMethod(d))
				return false
			}
			p.fieldDecl(st)
			return false
		})
		d.Type = st
	case _Interface:
		it := new(InterfaceType)
		it.pos = kwPos
		p.interfaceBody(it)
		d.Type = it
	default: // enum
		et := new(EnumType)
		et.pos = kwPos
		p.enumBody(et, d)
		d.Type = et
	}
	return d
}

// extendAhead reports whether the current token starts an extend block:
// extend T { or extend T<.
func (p *parser) extendAhead() bool {
	return p.tok == _Name && p.lit == "extend" && p.peek(0) == _Name && (p.peek(1) == _Lbrace || p.peek(1) == _Operator && p.ahead[1].op == Lss)
}

// extendDecl parses extend T {...} and returns its methods. The current
// token is extend.
func (p *parser) extendDecl() []Decl {
	if trace {
		defer p.trace("extendDecl")()
	}

	p.takePragma() // (pragmas go on the methods)
	p.next()
	d := new(TypeDecl) // the type, as far as the methods' receivers need it
	d.pos = p.pos()
	d.Name = p.name()
	if p.lss() {
		p.next()
		d.TParamList = p.paramList(nil, nil, _Rangle, true, false)
		if len(d.TParamList) == 0 {
			p.syntaxError("empty type parameter list")
		}
	}
	p.typeMethods(d)
	var decls []Decl
	for _, m := range d.Methods {
		decls = append(decls, m)
	}
	return decls
}

// typeMethods parses the methods of the type declaration d written
// after its type, type T U { ... }. The current token is {.
func (p *parser) typeMethods(d *TypeDecl) {
	p.want(_Lbrace)
	p.list("type", _Semi, _Rbrace, func() bool {
		if !p.methodAhead() {
			p.syntaxError("expected method (fn, mut fn or pub fn)")
			p.advance(_Semi, _Rbrace)
			return false
		}
		d.Methods = append(d.Methods, p.typeMethod(d))
		return false
	})
}

// methodAhead reports whether the current token starts a method in a
// type's braces: fn, mut fn, pub fn or pub mut fn. (mut fn( is a field
// named mut of a function type.)
func (p *parser) methodAhead() bool {
	switch {
	case p.tok == _Func:
		return true
	case p.tok == _Name && p.lit == "mut":
		return p.peek(0) == _Func && p.peek(1) != _Lparen
	case p.tok == _Name && p.lit == "pub":
		switch p.peek(0) {
		case _Func:
			return true
		case _Name:
			return p.ahead[0].lit == "mut" && p.peek(1) == _Func
		}
	}
	return false
}

// typeMethod parses a method in the braces of the type declaration d.
func (p *parser) typeMethod(d *TypeDecl) *FuncDecl {
	if trace {
		defer p.trace("typeMethod")()
	}

	f := new(FuncDecl)
	f.pos = p.pos()
	f.Pragma = p.takePragma()
	f.Method = true
	if p.tok == _Name && p.lit == "pub" {
		p.next()
		f.Pub = true
	}
	if p.tok == _Name && p.lit == "mut" {
		p.next()
		f.Mut = true
	}
	fnPos := p.pos()
	p.want(_Func)

	// The receiver: self T, self T<P, ...>, or self *T... for mut fn.
	recv := new(Field)
	recv.pos = fnPos
	recv.Name = NewName(fnPos, "self")
	recv.Type = p.recvType(d, fnPos, f.Mut)
	f.Recv = recv

	if p.tok != _Name && p.tok >= _Break && p.tok <= _Var {
		// a keyword can name a method, as in xs.map(f)
		f.Name = NewName(p.pos(), p.tok.String())
		p.next()
	} else {
		f.Name = p.name()
	}
	p.declParams = true
	f.TParamList, f.Type = p.funcType("") // (the prelude's methods can have type parameters)
	for _, r := range f.Type.ResultList {
		// A result of type self has the receiver's type, *T in a mut
		// fn: mut fn set(v int) self { ...; return self } chains.
		if n, ok := r.Type.(*Name); ok && n.Value == "self" {
			r.Type = p.recvType(d, n.Pos(), f.Mut)
		}
	}
	if p.tok == _Lbrace {
		outer := p.curFunc
		p.curFunc = f.Name
		f.Body = p.funcBody()
		p.curFunc = outer
	} else {
		p.syntaxError("expected method body")
		p.advance(_Semi, _Rbrace)
	}
	return f
}

// GlossOldGenerics makes the parser accept type parameters and arguments
// in square brackets, fn f[T any], List[int], map[K, V], as earlier
// versions of Gloss wrote them, so that glosstool v1 -generics can
// rewrite them.
var GlossOldGenerics bool

// bracketGenerics reports type parameters or arguments written in square
// brackets at pos, unless GlossOldGenerics is set.
func (p *parser) bracketGenerics(pos Pos) {
	if !GlossOldGenerics {
		p.errorAt(pos, "Gloss writes type parameters and arguments in <>, as in List<int> and map<K, V> (glosstool v1 -generics rewrites them)")
	}
}

// lss reports whether the current token is <.
func (p *parser) lss() bool {
	return p.tok == _Operator && p.op == Lss
}

// rangle turns a current token that starts with >, the end of a type
// parameter or argument list, into _Rangle, splitting >> into > >, >= into
// > =, and >>= into > >=. It reports whether the current token is _Rangle.
func (p *parser) rangle() bool {
	var rest tokenState
	switch {
	case p.tok == _Rangle:
		return true
	case p.tok == _Operator && p.op == Gtr:
		p.tok = _Rangle
		return true
	case p.tok == _Operator && p.op == Shr:
		rest = tokenState{tok: _Operator, op: Gtr, prec: precCmp, lit: ""}
	case p.tok == _Operator && p.op == Geq:
		rest = tokenState{tok: _Assign}
	case p.tok == _AssignOp && p.op == Shr:
		rest = tokenState{tok: _Operator, op: Geq, prec: precCmp}
	default:
		return false
	}
	rest.line, rest.col = p.line, p.col+1
	p.ahead = append([]tokenState{rest}, p.ahead...)
	p.tok, p.op, p.prec = _Rangle, 0, 0
	return true
}

// rangleIf calls rangle if close is _Rangle. It returns true, for use in
// conditions.
func (p *parser) rangleIf(close token) bool {
	if close == _Rangle {
		p.rangle()
	}
	return true
}

// wantRangle consumes the > that ends a type parameter or argument list.
// Like ], it ends a line: a newline after it is a semicolon.
func (p *parser) wantRangle() {
	if !p.rangle() {
		p.syntaxError("expected >")
		p.advance(_Comma, _Rparen, _Rbrack, _Rbrace, _Semi)
		return
	}
	line := p.line
	p.next()
	p.newlineSemi(line)
}

// typeArgs parses the type arguments of x: the current token is <.
func (p *parser) typeArgs(x Expr) Expr {
	if trace {
		defer p.trace("typeArgs")()
	}

	t := new(IndexExpr)
	t.pos = p.pos()
	t.X = x
	t.Angle = true
	p.next()
	p.xnest++
	var list []Expr
	for !p.rangle() && p.tok != _EOF {
		list = append(list, p.type_())
		p.rangle()
		if !p.got(_Comma) {
			break
		}
	}
	p.xnest--
	switch len(list) {
	case 0:
		p.syntaxError("expected type argument list")
		t.Index = p.badExpr()
	case 1:
		t.Index = list[0]
	default:
		l := new(ListExpr)
		l.pos = list[0].Pos()
		l.ElemList = list
		t.Index = l
	}
	p.wantRangle()
	return t
}

// typeArgsTarget reports whether x, an operand followed by <, can take
// type arguments: a name or a selector, such as List or sync.Channel.
func typeArgsTarget(x Expr) bool {
	switch x := x.(type) {
	case *Name:
		return true
	case *SelectorExpr:
		return typeArgsTarget(x.X)
	}
	return false
}

// typeArgsAhead reports whether the current < starts type arguments
// rather than a comparison, by looking ahead: the tokens up to the
// matching > must be ones a list of types can have, and the token after
// it one that can follow an operand. So List<int>() and f<T>(x) are type
// arguments, and a < b && c > d is not.
func (p *parser) typeArgsAhead() bool {
	depth := 1  // < >
	nested := 0 // ( ) [ ] { }
	for i := 0; ; i++ {
		tok := p.peek(i)
		switch tok {
		case _Name, _Dot, _Comma, _Star, _Func, _Map, _Struct, _Interface, _Literal, _DotDotDot, _Chan:
			// can be in a type
		case _Lparen, _Lbrack, _Lbrace:
			nested++
		case _Rparen, _Rbrack, _Rbrace:
			if nested == 0 {
				return false
			}
			nested--
		case _Semi:
			// struct { a int; b int }
			if nested == 0 {
				return false
			}
		case _Operator:
			switch p.ahead[i].op {
			case Lss:
				depth++
			case Gtr:
				depth--
			case Shr:
				depth -= 2
			case Or:
				// a union, Option<int | string>
				continue
			default:
				return false
			}
			if depth < 0 {
				return false
			}
			if depth == 0 {
				if nested != 0 {
					return false
				}
				return typeArgsFollow(p.peek(i+1), p.ahead[i+1].op)
			}
		default:
			return false
		}
	}
}

// typeArgsFollow reports whether tok (with operator op) can follow the
// type arguments of an operand in an expression: List<int>(),
// sync.spawn<int>(f), Option<int>.None, f(g<T>, x), [List<int>],
// case T<int>:, List<int> => (a match arm), xs |> List<int> |> f.
func typeArgsFollow(tok token, op Operator) bool {
	switch tok {
	case _Lparen, _Dot, _Rparen, _Rbrack, _Rbrace, _Comma, _Semi, _Colon, _Lbrace, _FatArrow, _EOF:
		return true
	case _Operator:
		return op == Pipe
	}
	return false
}

// recvType returns the type of self in a method of the type declaration
// d at pos: T, T<P, ...> if d is generic, and a pointer to it in a mut fn.
func (p *parser) recvType(d *TypeDecl, pos Pos, mut bool) Expr {
	var rt Expr = NewName(pos, d.Name.Value)
	if len(d.TParamList) > 0 {
		ix := new(IndexExpr)
		ix.pos = pos
		ix.Angle = true
		ix.X = rt
		var args []Expr
		for _, tp := range d.TParamList {
			if tp.Name != nil {
				args = append(args, NewName(pos, tp.Name.Value))
			}
		}
		if len(args) == 1 {
			ix.Index = args[0]
		} else {
			l := new(ListExpr)
			l.pos = pos
			l.ElemList = args
			ix.Index = l
		}
		rt = ix
	}
	if mut {
		star := new(Operation)
		star.pos = pos
		star.Op = Mul
		star.X = rt
		rt = star
	}
	return rt
}
