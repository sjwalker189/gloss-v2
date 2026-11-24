package main

import "fmt"

type Shape interface{ isShape() }

type Circle struct{ r float64 }

type Rect struct{ w, h float64 }

func (Circle) isShape() {}
func (Rect) isShape()   {}

func main() {
	var shape Shape = Rect{w: 2, h: 3}
	opt := 5
	pair := struct {
		a int
		b string
	}{1, "a"}
	var id any = "x"
	_, isString := id.(string)
	fmt.Println(shape == Rect{w: 2, h: 3}, fmt.Sprintf("Some(%d)", opt), pair.b, isString)
}
