package main

import "fmt"

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

type Score = int

type Pair[T any] = [2]T
type Set[T comparable] = map[T]bool

// ID holds an int or a string.
type ID = any

func total(xs []int) int {
	sum := 0
	for _, x := range xs {
		sum += x
	}
	return sum
}

func inspect(id ID) string {
	if s, ok := id.(string); ok {
		return fmt.Sprintf("%q", s)
	}
	return fmt.Sprint(id)
}

func main() {
	var s Score = 90
	var n int = s
	fmt.Println(s+n, total([]int{s, 10}))

	c := Celsius(21.5)
	fmt.Println(c)
	fmt.Println(float64(c) * 2)

	var p Pair[string] = Pair[string]{"left", "right"}
	fmt.Println(p[0], p[1])

	seen := Set[string]{"go": true}
	seen["gloss"] = true
	fmt.Println(len(seen), seen["gloss"], seen["rust"])

	var id ID = "ada"
	fmt.Println(inspect(id))
	id = 7
	fmt.Println(inspect(id))
}
