package main

import "fmt"

// intSeq returns a function that yields successive
// integers each time it is called.
func intSeq() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

func main() {
	nextInt := intSeq()
	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())

	newInts := intSeq()
	fmt.Println(newInts())

	adder := func(x int) func(int) int {
		return func(y int) int { return x + y }
	}
	add10 := adder(10)
	fmt.Println(add10(5))
}
