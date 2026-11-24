package main

import (
	"fmt"
	"iter"
	"slices"
)

func naturals() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; ; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func filter[T any](s iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if f(v) && !yield(v) {
				return
			}
		}
	}
}

func mapSeq[T, U any](s iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range s {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func take[T any](s iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v := range s {
			if !yield(v) {
				return
			}
			i++
			if i >= n {
				return
			}
		}
	}
}

func main() {
	xs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	evensSquared := mapSeq(filter(slices.Values(xs), func(x int) bool { return x%2 == 0 }),
		func(x int) int { return x * x })
	fmt.Println(slices.Collect(evensSquared))
	sum := 0
	for x := range evensSquared {
		sum += x
	}
	fmt.Println(sum)

	for x := range take(evensSquared, 2) {
		fmt.Println("got", x)
	}

	firstOddSquares := take(mapSeq(filter(naturals(), func(n int) bool { return n%2 == 1 }),
		func(n int) int { return n * n }), 5)
	for n := range firstOddSquares {
		fmt.Print(n, " ")
	}
	fmt.Println()
}
