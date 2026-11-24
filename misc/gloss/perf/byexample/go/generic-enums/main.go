package main

import (
	"cmp"
	"fmt"
	"strconv"
)

type Either[L, R any] interface{ isEither() }

type Left[L, R any] struct{ V L }
type Right[L, R any] struct{ V R }

func (Left[L, R]) isEither()  {}
func (Right[L, R]) isEither() {}

func parse(s string) Either[int, string] {
	if n, err := strconv.Atoi(s); err == nil {
		return Left[int, string]{n}
	}
	return Right[int, string]{s}
}

// Tree is a persistent binary tree; nil is a leaf.
type Tree[T any] struct {
	Left  *Tree[T]
	Value T
	Right *Tree[T]
}

func insert[T cmp.Ordered](t *Tree[T], v T) *Tree[T] {
	if t == nil {
		return &Tree[T]{nil, v, nil}
	}
	if v < t.Value {
		return &Tree[T]{insert(t.Left, v), t.Value, t.Right}
	}
	return &Tree[T]{t.Left, t.Value, insert(t.Right, v)}
}

func walk[T any](t *Tree[T], visit func(T)) {
	if t == nil {
		return
	}
	walk(t.Left, visit)
	visit(t.Value)
	walk(t.Right, visit)
}

func main() {
	for _, s := range []string{"42", "gloss"} {
		switch e := parse(s).(type) {
		case Left[int, string]:
			fmt.Println("number", e.V)
		case Right[int, string]:
			fmt.Println("word", e.V)
		}
	}

	var t *Tree[int]
	for _, v := range []int{5, 2, 8, 1, 9} {
		t = insert(t, v)
	}
	walk(t, func(v int) { fmt.Print(v, " ") })
	fmt.Println()
}
