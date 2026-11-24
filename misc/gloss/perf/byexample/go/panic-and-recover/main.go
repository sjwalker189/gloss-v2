package main

import (
	"fmt"
	"strconv"
)

func mayPanic() {
	panic("a problem")
}

func atoiOr(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered. Error:\n", r)
		}
	}()

	fmt.Println(atoiOr("12", 0))
	fmt.Println(atoiOr("x", -1))

	mayPanic()

	fmt.Println("After mayPanic()")
}
