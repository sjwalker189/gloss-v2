package main

import (
	"fmt"
	"math"
)

type Shape interface {
	area() float64
	String() string
	scale(f float64) Shape
}

type Circle struct{ r float64 }

type Rect struct{ w, h float64 }

type Empty struct{}

func (c Circle) area() float64 { return math.Pi * c.r * c.r }
func (r Rect) area() float64   { return r.w * r.h }
func (Empty) area() float64    { return 0 }

func (c Circle) String() string { return fmt.Sprintf("Circle(r=%g)", c.r) }
func (r Rect) String() string   { return fmt.Sprintf("Rect(%gx%g)", r.w, r.h) }
func (Empty) String() string    { return "Empty" }

func (c Circle) scale(f float64) Shape { return Circle{r: c.r * f} }
func (r Rect) scale(f float64) Shape   { return Rect{w: r.w * f, h: r.h * f} }
func (e Empty) scale(f float64) Shape  { return e }

func main() {
	shapes := []Shape{Circle{r: 1}, Rect{w: 2, h: 3}, Empty{}}
	for _, s := range shapes {
		fmt.Printf("%v has area %.2f\n", s, s.area())
	}

	s := shapes[1]
	s = s.scale(10)
	fmt.Println(s)
}
