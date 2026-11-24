package main

import "fmt"

func divmod(a, b int) (int, int) {
	return a / b, a % b
}

func minmax(xs []int) (int, int) {
	lo, hi := xs[0], xs[0]
	for _, x := range xs {
		lo, hi = min(lo, x), max(hi, x)
	}
	return lo, hi
}

func add(a, b int) int { return a + b }

func swap[A, B any](a A, b B) (B, A) {
	return b, a
}

func main() {
	q, r := divmod(17, 5)
	fmt.Println(q, r)

	r0, r1 := divmod(17, 5)
	_, m := divmod(9, 4)
	fmt.Printf("(%d, %d) %d %d\n", r0, r1, r0, m)

	fmt.Println(add(r0, r1))
	fmt.Println(add(minmax([]int{5, -2, 9})))

	fmt.Println(swap(divmod(7, 2)))
	s, n := swap("x", 1)
	fmt.Println(s, n)

	both := func() (int, int) { return 1, 2 }
	a, b := both()
	fmt.Println(a + b)
}
