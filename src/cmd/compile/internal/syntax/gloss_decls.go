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
// FuncDecl with the receiver self of type T or *T (T[P, ...] for a
// generic type, with the type's parameter names), so the type checker
// and the back end see Go's methods.
//
//	TypeKeywordDecl = ( "struct" | "enum" | "interface" ) identifier [ TypeParams ] "{" { Member ";" } "}" .
//	Member          = FieldDecl | Variant | MethodSpec | Method .
//	Method          = [ "pub" ] [ "mut" ] "fn" MethodName Signature FunctionBody .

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
	if p.tok == _Lbrack {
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

	// The receiver: self T, self T[P, ...], or self *T... for mut fn.
	recv := new(Field)
	recv.pos = fnPos
	recv.Name = NewName(fnPos, "self")
	var rt Expr = NewName(fnPos, d.Name.Value)
	if len(d.TParamList) > 0 {
		ix := new(IndexExpr)
		ix.pos = fnPos
		ix.X = rt
		var args []Expr
		for _, tp := range d.TParamList {
			if tp.Name != nil {
				args = append(args, NewName(fnPos, tp.Name.Value))
			}
		}
		if len(args) == 1 {
			ix.Index = args[0]
		} else {
			l := new(ListExpr)
			l.pos = fnPos
			l.ElemList = args
			ix.Index = l
		}
		rt = ix
	}
	if f.Mut {
		star := new(Operation)
		star.pos = fnPos
		star.Op = Mul
		star.X = rt
		rt = star
	}
	recv.Type = rt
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
	if p.tok == _Lbrace {
		f.Body = p.funcBody()
	} else {
		p.syntaxError("expected method body")
		p.advance(_Semi, _Rbrace)
	}
	return f
}
