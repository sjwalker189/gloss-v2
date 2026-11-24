package main

import (
	"fmt"
	"math"
)

type Celsius float64

func main() {
	var f32 float32 = 1
	fmt.Println(f32)

	n := 7
	f := float64(n) / 2
	fmt.Println(f, int(f))
	c := Celsius(21.5)
	fmt.Println(c)

	one := 1.0
	bits := math.Float64bits(one)
	fmt.Printf("%#x %v\n", bits, bits == math.Float64bits(1.0))
	fmt.Println(math.Float64frombits(bits))
}
