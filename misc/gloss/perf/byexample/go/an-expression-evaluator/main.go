package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Token interface{ isToken() }

type (
	Num    float64
	Ident  string
	Op     byte
	LParen struct{}
	RParen struct{}
)

func (Num) isToken()    {}
func (Ident) isToken()  {}
func (Op) isToken()     {}
func (LParen) isToken() {}
func (RParen) isToken() {}

type Expr interface{ isExpr() }

type (
	Lit    float64
	Var    string
	Binary struct {
		op   byte
		a, b Expr
	}
	Neg struct{ x Expr }
)

func (Lit) isExpr()    {}
func (Var) isExpr()    {}
func (Binary) isExpr() {}
func (Neg) isExpr()    {}

type BadCharError struct {
	pos int
	c   byte
}

type UnexpectedError struct{ what string }

type UnknownError struct{ name string }

type DivByZeroError struct{}

func (e BadCharError) Error() string {
	return fmt.Sprintf("unexpected %q at %d", e.c, e.pos)
}
func (e UnexpectedError) Error() string { return "unexpected " + e.what }
func (e UnknownError) Error() string    { return "unknown variable " + e.name }
func (DivByZeroError) Error() string    { return "division by zero" }

func tokenize(s string) ([]Token, error) {
	var toks []Token
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ':
			i++
		case c >= '0' && c <= '9' || c == '.':
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.') {
				j++
			}
			n, err := strconv.ParseFloat(s[i:j], 64)
			if err != nil {
				n = 0
			}
			toks = append(toks, Num(n))
			i = j
		case c >= 'a' && c <= 'z':
			j := i
			for j < len(s) && s[j] >= 'a' && s[j] <= 'z' {
				j++
			}
			toks = append(toks, Ident(s[i:j]))
			i = j
		case strings.IndexByte("+-*/", c) >= 0:
			toks = append(toks, Op(c))
			i++
		case c == '(':
			toks = append(toks, LParen{})
			i++
		case c == ')':
			toks = append(toks, RParen{})
			i++
		default:
			return nil, BadCharError{pos: i, c: c}
		}
	}
	return toks, nil
}

type Parser struct {
	toks []Token
	pos  int
}

func (p *Parser) peek() (Token, bool) {
	if p.pos < len(p.toks) {
		return p.toks[p.pos], true
	}
	return nil, false
}

func (p *Parser) next() { p.pos++ }

// expr = term { ("+" | "-") term }
func (p *Parser) expr() (Expr, error) {
	left, err := p.term()
	if err != nil {
		return nil, err
	}
	for {
		tok, _ := p.peek()
		op, ok := tok.(Op)
		if !ok || (op != '+' && op != '-') {
			return left, nil
		}
		p.next()
		right, err := p.term()
		if err != nil {
			return nil, err
		}
		left = Binary{byte(op), left, right}
	}
}

// term = factor { ("*" | "/") factor }
func (p *Parser) term() (Expr, error) {
	left, err := p.factor()
	if err != nil {
		return nil, err
	}
	for {
		tok, _ := p.peek()
		op, ok := tok.(Op)
		if !ok || (op != '*' && op != '/') {
			return left, nil
		}
		p.next()
		right, err := p.factor()
		if err != nil {
			return nil, err
		}
		left = Binary{byte(op), left, right}
	}
}

// factor = number | ident | "-" factor | "(" expr ")"
func (p *Parser) factor() (Expr, error) {
	tok, ok := p.peek()
	p.next()
	if !ok {
		return nil, UnexpectedError{"end of input"}
	}
	switch t := tok.(type) {
	case Num:
		return Lit(t), nil
	case Ident:
		return Var(t), nil
	case Op:
		if t == '-' {
			x, err := p.factor()
			if err != nil {
				return nil, err
			}
			return Neg{x}, nil
		}
	case LParen:
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		if t, ok := p.peek(); !ok || t != (RParen{}) {
			return nil, UnexpectedError{"end of input, missing )"}
		}
		p.next()
		return e, nil
	}
	return nil, UnexpectedError{"token"}
}

func eval(e Expr, env map[string]float64) (float64, error) {
	switch e := e.(type) {
	case Lit:
		return float64(e), nil
	case Var:
		if v, ok := env[string(e)]; ok {
			return v, nil
		}
		return 0, UnknownError{string(e)}
	case Neg:
		x, err := eval(e.x, env)
		if err != nil {
			return 0, err
		}
		return -x, nil
	case Binary:
		x, err := eval(e.a, env)
		if err != nil {
			return 0, err
		}
		y, err := eval(e.b, env)
		if err != nil {
			return 0, err
		}
		switch e.op {
		case '+':
			return x + y, nil
		case '-':
			return x - y, nil
		case '*':
			return x * y, nil
		default:
			if y == 0 {
				return 0, DivByZeroError{}
			}
			return x / y, nil
		}
	}
	panic("unreachable")
}

func calc(src string, env map[string]float64) (float64, error) {
	toks, err := tokenize(src)
	if err != nil {
		return 0, err
	}
	p := Parser{toks: toks}
	e, err := p.expr()
	if err != nil {
		return 0, err
	}
	if p.pos != len(p.toks) {
		return 0, UnexpectedError{"trailing input"}
	}
	return eval(e, env)
}

func main() {
	env := map[string]float64{"x": 4, "pi": 3.14159}
	inputs := []string{
		"1 + 2 * 3",
		"(1 + 2) * 3",
		"-x * x + 2",
		"2 * pi * x",
		"10 / (x - 4)",
		"y + 1",
		"3 $ 4",
		"(1 + 2",
	}
	for _, in := range inputs {
		var msg string
		if v, err := calc(in, env); err != nil {
			msg = "error: " + err.Error()
		} else {
			msg = strconv.FormatFloat(v, 'g', 6, 64)
		}
		fmt.Printf("%-14s => %s\n", in, msg)
	}
}
