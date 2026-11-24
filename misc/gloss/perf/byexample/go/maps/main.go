package main

import (
	"fmt"
	"maps"
	"slices"
)

func option(v int, ok bool) string {
	if ok {
		return fmt.Sprintf("Some(%d)", v)
	}
	return "None"
}

func main() {
	m := map[string]int{}
	m["k1"] = 7
	m["k2"] = 13
	fmt.Println("map:", m)

	v1 := m["k1"]
	fmt.Println("v1:", v1)
	fmt.Println("len:", len(m))

	delete(m, "k2")
	fmt.Println("map:", m)

	_, prs := m["k2"]
	fmt.Println("prs:", prs)

	g1, ok1 := m["k1"]
	g2, ok2 := m["k2"]
	fmt.Println("get:", option(g1, ok1), option(g2, ok2))

	n := map[string]int{"foo": 1, "bar": 2}
	keys := slices.Sorted(maps.Keys(n))
	fmt.Println("keys:", keys)

	var empty map[string]int
	fmt.Println("nil:", empty["x"], len(empty), empty == nil)

	counts := make(map[rune]int)
	for _, r := range "hello" {
		counts[r]++
	}
	fmt.Println("counts:", counts['l'])
}
