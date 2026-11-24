package main

import "fmt"

type Shape interface{ isShape() }

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }
type Triangle struct{ A, B, C float64 }
type Empty struct{}

func (Circle) isShape()   {}
func (Rect) isShape()     {}
func (Triangle) isShape() {}
func (Empty) isShape()    {}

type Event interface{ isEvent() }

type Click struct{ X, Y int }
type Key struct{ R rune }
type Resize struct{ Width, Height int }
type Quit struct{}

func (Click) isEvent()  {}
func (Key) isEvent()    {}
func (Resize) isEvent() {}
func (Quit) isEvent()   {}

func describe(e Event) string {
	switch e := e.(type) {
	case Click:
		return fmt.Sprintf("click at %d,%d", e.X, e.Y)
	case Key:
		return fmt.Sprintf("key %q", e.R)
	case Resize:
		if e.Height == 0 {
			return fmt.Sprintf("collapse to width %d", e.Width)
		}
		return fmt.Sprintf("resize to %dx%d", e.Width, e.Height)
	case Quit:
		return "quit"
	}
	return ""
}

func perimeter(s Shape) float64 {
	switch s := s.(type) {
	case Circle:
		return 2 * 3.14159 * s.R
	case Rect:
		return 2 * (s.W + s.H)
	case Triangle:
		return s.A + s.B + s.C
	case Empty:
		return 0
	}
	return 0
}

func kind(s Shape) string {
	switch s.(type) {
	case Circle:
		return "round"
	case Rect, Triangle:
		return "polygon"
	case Empty:
		return "nothing"
	}
	panic("unreachable")
}

func main() {
	for _, e := range []Event{Click{3, 4}, Key{'q'}, Resize{Width: 80, Height: 24}, Resize{Width: 80}, Quit{}} {
		fmt.Println(describe(e))
	}
	fmt.Println(perimeter(Triangle{3, 4, 5}), perimeter(Empty{}))
	fmt.Println(kind(Circle{R: 2}), kind(Rect{W: 1, H: 1}))

	var s Shape = Circle{R: 5}
	if _, ok := s.(Circle); ok {
		fmt.Println("s is a circle")
	}

	var fs []func() float64
	for _, s := range []Shape{Circle{R: 1}, Rect{W: 2, H: 3}} {
		switch s := s.(type) {
		case Circle:
			r := s.R
			fs = append(fs, func() float64 { return r })
		case Rect:
			w, h := s.W, s.H
			fs = append(fs, func() float64 { return w * h })
		}
	}
	fmt.Println(fs[0](), fs[1]())
}
