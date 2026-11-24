package main

import (
	"fmt"
	"strconv"
	"strings"
)

func double(n int) int { return n * 2 }

func add(a, b int) int { return a + b }

func clamp(lo, x, hi int) int { return min(max(x, lo), hi) }

func shout(s string) string { return s + "!" }

func atoiOr0(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

func main() {
	fmt.Println(double(3))
	fmt.Println(add(double(3), 10))
	fmt.Println(clamp(0, 250, 100))
	fmt.Println(shout(strings.ToUpper(strings.TrimSpace("  gloss pipes  "))))
	fmt.Println(add(1+2, 3) == 6)

	sum := 0
	for _, s := range []string{"4", "8", "15"} {
		sum += atoiOr0(s)
	}
	total := double(sum)
	fmt.Println(total)

	sum2 := 0
	for _, s := range []string{"4", "8", "15"} {
		sum2 += atoiOr0(s)
	}
	same := double(sum2)
	fmt.Println(same, same == total)
}
