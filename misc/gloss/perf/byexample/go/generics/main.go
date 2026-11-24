package main

import "fmt"

func slicesIndex[S ~[]E, E comparable](s S, v E) int {
	for i := range s {
		if v == s[i] {
			return i
		}
	}
	return -1
}

type Stack[T any] struct {
	elems []T
}

func (s *Stack[T]) push(v T) {
	s.elems = append(s.elems, v)
}

// Go methods can't have their own type parameters, so map is a function.
func mapStack[T, U any](s Stack[T], f func(T) U) Stack[U] {
	var out Stack[U]
	for _, e := range s.elems {
		out.push(f(e))
	}
	return out
}

func main() {
	var s = []string{"foo", "bar", "zoo"}
	fmt.Println("index of zoo:", slicesIndex(s, "zoo"))

	lst := Stack[int]{}
	lst.push(10)
	lst.push(13)
	lst.push(23)
	fmt.Println("list:", lst.elems)

	strs := mapStack(lst, func(n int) string { return fmt.Sprintf("<%d>", n) })
	fmt.Println("mapped:", strs.elems)

	fmt.Println(slicesIndex[[]string, string](s, "bar"), 1 < 2 && 3 > 2)
}
