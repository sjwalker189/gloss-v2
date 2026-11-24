package main

import (
	"fmt"
	"math"
)

type Shape interface{ isShape() }

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }
type Empty struct{}

func (Circle) isShape() {}
func (Rect) isShape()   {}
func (Empty) isShape()  {}

func area(s Shape) float64 {
	switch s := s.(type) {
	case Circle:
		return math.Pi * s.R * s.R
	case Rect:
		return s.W * s.H
	case Empty:
		return 0
	}
	panic("unreachable")
}

func main() {
	for _, n := range []int{95, 85, 40} {
		var grade string
		switch {
		case n >= 90:
			grade = "A"
		case n >= 80:
			grade = "B"
		default:
			grade = "C"
		}
		fmt.Println(n, grade)
	}

	size := func(n int) string {
		switch n {
		case 0:
			return "none"
		case 1, 2:
			return "few"
		default:
			if n > 100 {
				return "huge"
			}
			return "many"
		}
	}
	fmt.Println(size(0), size(2), size(50), size(500))

	fmt.Printf("%.2f\n", area(Circle{R: 1}))

	var d any
	switch area(Empty{}) {
	case 0:
		d = "nothing"
	default:
		d = 1.0
	}
	fmt.Println(d)

	var name string
	var sides int
	switch Shape(Rect{W: 1, H: 2}).(type) {
	case Rect:
		name, sides = "rectangle", 4
	default:
		name, sides = "other", 0
	}
	fmt.Println(name, sides)
}
