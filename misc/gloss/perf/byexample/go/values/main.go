package main

import "fmt"

func main() {
	fmt.Println("glo" + "ss")

	fmt.Println("1 + 1 =", 1+1)
	fmt.Println("7.0 / 3.0 =", 7.0/3.0)
	var f float64 = 1.5
	var small float32 = 1.5
	fmt.Println(f*2, small*2)

	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)
}
