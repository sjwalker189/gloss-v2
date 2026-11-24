package main

import (
	"fmt"
	"unsafe"
)

type ShapeKind uint8

const (
	Circle ShapeKind = iota
	Rect
	Empty
)

// Shape is a tagged union: Circle uses A as r; Rect uses A, B as w, h.
type Shape struct {
	Kind ShapeKind
	A, B float64
}

func NewCircle(r float64) Shape  { return Shape{Kind: Circle, A: r} }
func NewRect(w, h float64) Shape { return Shape{Kind: Rect, A: w, B: h} }

type TokenKind uint8

const (
	Num TokenKind = iota
	Ident
	Plus
	Minus
)

// Token is a tagged union: Num uses N; Ident uses S.
type Token struct {
	Kind TokenKind
	N    int
	S    string
}

func main() {
	s := NewCircle(1.5)
	t := Token{Kind: Num, N: 42}

	var s2 Shape = NewRect(2, 3)
	tokens := []Token{{Kind: Ident, S: "x"}, {Kind: Plus}, {Kind: Num, N: 1}}

	fmt.Println(s == NewCircle(1.5), s2 == Shape{Kind: Empty})
	fmt.Println(t == Token{Kind: Num, N: 42}, tokens[1] == Token{Kind: Plus})

	var zero Shape
	fmt.Println(zero == Shape{Kind: Circle})

	fmt.Println(unsafe.Sizeof(s), unsafe.Sizeof(t))

	fmt.Println(len(tokens))
}
