package main

import "fmt"

type Rect struct {
	width, height int
}

func (r *Rect) scale(f int) {
	r.width *= f
	r.height *= f
}

func (r *Rect) widen(by int) *Rect {
	r.width += by
	return r
}

func (r Rect) area() int {
	return r.width * r.height
}

func (r Rect) perim() int {
	return 2*r.width + 2*r.height
}

func main() {
	r := Rect{width: 10, height: 5}
	fmt.Println("area: ", r.area())
	fmt.Println("perim:", r.perim())

	r.scale(2)
	fmt.Println("scaled:", r)

	r.widen(1).widen(2).scale(10)
	fmt.Println("chained:", r)
}
