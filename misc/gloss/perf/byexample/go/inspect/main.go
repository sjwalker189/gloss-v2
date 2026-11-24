package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Point struct{ X, Y int }

func (p Point) Inspect() string {
	return fmt.Sprintf("Point(X: %d, Y: %d)", p.X, p.Y)
}

type Shape interface{ Inspect() string }

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }

func (c Circle) Inspect() string { return fmt.Sprintf("Shape.Circle(r: %v)", c.R) }
func (r Rect) Inspect() string   { return fmt.Sprintf("Shape.Rect(w: %v, h: %v)", r.W, r.H) }

type User struct {
	Name  string
	Email *string
	Tags  []string
}

func inspectStrings(xs []string) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = strconv.Quote(x)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

func inspectInts(xs []int) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = strconv.Itoa(x)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

func inspectMap(m map[string]int) string {
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range slices.Sorted(maps.Keys(m)) {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%q: %d", k, m[k])
	}
	b.WriteByte('}')
	return b.String()
}

func (u User) Inspect() string {
	email := "None"
	if u.Email != nil {
		email = "Some(" + strconv.Quote(*u.Email) + ")"
	}
	return fmt.Sprintf("User(Name: %q, Email: %s, Tags: %s)", u.Name, email, inspectStrings(u.Tags))
}

func main() {
	p := Point{1, 2}
	fmt.Println(p, p.Inspect())

	fmt.Println(inspectInts([]int{1, 2, 3}), inspectMap(map[string]int{"b": 2, "a": 1}))

	var s Shape = Rect{W: 2, H: 3}
	fmt.Println(s.Inspect(), fmt.Sprintf("(%d, %q)", 1, "one"))

	u := User{Name: "ada", Email: nil, Tags: []string{"admin"}}
	fmt.Println(u.Inspect())

	pp := &p
	three := 3
	fmt.Println("&"+pp.Inspect(), fmt.Sprintf("Some(%d)", three))

	fmt.Println(inspectStrings([]string{"", " x "}))
}
