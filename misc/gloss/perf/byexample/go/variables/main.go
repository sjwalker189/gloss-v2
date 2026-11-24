package main

import "fmt"

func main() {
	var a = "initial"
	fmt.Println(a)

	var b, c int = 1, 2
	fmt.Println(b, c)

	var d = true
	fmt.Println(d)

	var e int
	fmt.Println(e)

	f := "apple"
	fmt.Println(f)

	g, h := "pear", 3
	fmt.Println(g, h)

	n := "42"
	n2 := len(n)
	fmt.Println(n2 + 1)
}
