package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type Shape interface{ isShape() }

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }

func (Circle) isShape() {}
func (Rect) isShape()   {}

func (c Circle) String() string { return fmt.Sprintf("Shape.Circle(r: %v)", c.R) }
func (r Rect) String() string   { return fmt.Sprintf("Shape.Rect(w: %v, h: %v)", r.W, r.H) }

type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprintf("Point(X: %d, Y: %d)", p.X, p.Y) }

func area(s Shape) float64 {
	switch s := s.(type) {
	case Circle:
		return 3.14 * s.R * s.R
	case Rect:
		return s.W * s.H
	}
	panic("unreachable")
}

func echo(line int, text string) {
	fmt.Fprintf(os.Stderr, "echo.gl:%d\n%s\n", line, text)
}

func optString(o *int) string {
	if o == nil {
		return "None"
	}
	return fmt.Sprintf("Some(%d)", *o)
}

func main() {
	a := area(Rect{W: 2, H: 3})
	echo(30, fmt.Sprint(a))
	total := 10 + a
	fmt.Println("total:", total)

	echo(36, fmt.Sprintf("%q", "text"))
	echo(37, Circle{R: 1}.String())

	one := 1
	opts := []*int{&one, nil}
	parts := make([]string, len(opts))
	for i, o := range opts {
		parts[i] = optString(o)
	}
	echo(38, "["+strings.Join(parts, ", ")+"]")

	echo(39, fmt.Sprintf("(%d, %v)", 1, Point{2, 3}))

	m := map[string]int{"b": 2, "a": 1}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts = parts[:0]
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%q: %d", k, m[k]))
	}
	echo(40, "{"+strings.Join(parts, ", ")+"}")

	p := &Point{4, 5}
	s := "&" + p.String()
	echo(44, s)
	fmt.Println(s)
}
