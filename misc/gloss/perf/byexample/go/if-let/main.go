package main

import (
	"fmt"
	"strconv"
)

type Shape interface{ isShape() }

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }
type Empty struct{}

func (Circle) isShape() {}
func (Rect) isShape()   {}
func (Empty) isShape()  {}

func find(xs []string, x string) (int, bool) {
	for i, y := range xs {
		if y == x {
			return i, true
		}
	}
	return 0, false
}

func main() {
	names := []string{"ada", "grace", "linus"}

	if i, ok := find(names, "grace"); ok {
		fmt.Println("grace is at", i)
	}
	if i, ok := find(names, "ken"); ok {
		fmt.Println("ken is at", i)
	} else {
		fmt.Println("no ken")
	}

	for _, s := range []Shape{Circle{R: 1}, Rect{W: 2, H: 3}, Empty{}} {
		if c, ok := s.(Circle); ok {
			fmt.Println("circle of radius", c.R)
		} else if r, ok := s.(Rect); ok {
			fmt.Println("rect of area", r.W*r.H)
		} else {
			fmt.Println("something else")
		}
	}

	if n, err := strconv.Atoi("42"); err == nil {
		fmt.Println("parsed", n)
	}

	three := 3
	pair := struct {
		N    *int
		Name string
	}{&three, "three"}
	if pair.N != nil {
		fmt.Println(*pair.N, "is", pair.Name)
	}
}
