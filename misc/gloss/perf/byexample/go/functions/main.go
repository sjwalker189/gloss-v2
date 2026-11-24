package main

import (
	"fmt"
	"strings"
)

func plus(a int, b int) int {
	return a + b
}

func plusPlus(a, b, c int) int {
	return a + b + c
}

func greet(name string, greeting string, times int) string {
	return strings.Repeat(greeting+" "+name+"! ", times)
}

func main() {
	res := plus(1, 2)
	fmt.Println("1+2 =", res)

	res = plusPlus(1, 2, 3)
	fmt.Println("1+2+3 =", res)

	fmt.Println("labeled:", plus(1, 2), plus(10, 20))

	a, b, c := 1, 2, 3
	fmt.Println("shorthand:", plus(a, b), plusPlus(a, 20, c))

	fmt.Println(greet("ada", "hello", 1))
	fmt.Println(greet("ada", "hi", 1))
	fmt.Println(greet("bob", "hello", 2))

	times := func(a, b int) int { return a * b }
	fmt.Println("2*3 =", times(2, 3))
}
