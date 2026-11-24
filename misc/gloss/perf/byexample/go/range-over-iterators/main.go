package main

import (
	"fmt"
	"iter"
	"slices"
)

type LinkedList[T any] struct {
	head, tail *element[T]
}

type element[T any] struct {
	next *element[T]
	val  T
}

func (lst *LinkedList[T]) Push(v T) {
	e := &element[T]{val: v}
	if lst.tail == nil {
		lst.head = e
	} else {
		lst.tail.next = e
	}
	lst.tail = e
}

func (lst *LinkedList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for e := lst.head; e != nil; e = e.next {
			if !yield(e.val) {
				return
			}
		}
	}
}

func genFib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 1, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

func main() {
	lst := LinkedList[int]{}
	lst.Push(10)
	lst.Push(13)
	lst.Push(23)

	for e := range lst.All() {
		fmt.Println(e)
	}
	fmt.Println("all:", slices.Collect(lst.All()))

	for n := range genFib() {
		if n >= 10 {
			break
		}
		fmt.Println(n)
	}
}
