package main

import (
	"fmt"
	"slices"
	"strings"
)

func apply[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func main() {
	double := func(x int) int { return x * 2 }
	fmt.Println(double(21))

	xs := []int{1, 2, 3}
	fmt.Println(apply(xs, func(x int) int { return x * x }))

	fmt.Println(apply(xs, func(x int) string { return fmt.Sprintf("#%d", x) }))

	words := []string{"pear", "Fig", "apple"}
	slices.SortFunc(words, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	fmt.Println(words)

	greet := func() string { return "hello" }
	fmt.Println(greet())

	var visit func(name string, depth int) = func(name string, _ int) { fmt.Println("visit", name) }
	visit("root", 0)

	total := 0
	add := func(n int) { total += n }
	add(5)
	add(6)
	fmt.Println(total)
}
