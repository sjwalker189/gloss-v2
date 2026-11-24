package main

import "fmt"

type Point struct{ X, Y float64 }

func (p Point) String() string { return fmt.Sprintf("(%v, %v)", p.X, p.Y) }

func mid(a, b Point) Point {
	return Point{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
}

type pairSB struct {
	S string
	B bool
}

func (p pairSB) String() string { return fmt.Sprintf("(%v, %v)", p.S, p.B) }

type pairIS struct {
	I int
	S string
}

type key struct{ X, Y int }

func main() {
	t := pairIS{1, "one"}
	fmt.Println(t.I, t.S)

	var pair = pairSB{"ok", true}
	fmt.Println(pair)

	fmt.Println(mid(Point{0, 0}, Point{4, 2}))

	n, name := t.I, t.S
	fmt.Println(n, name)

	grid := map[key]string{{0, 0}: "origin", {2, 3}: "treasure"}
	fmt.Println(grid[key{2, 3}], t == pairIS{1, "one"})

	type score struct {
		who string
		pts int
	}
	scores := []score{{"ada", 3}, {"bob", 5}}
	for _, s := range scores {
		who, pts := s.who, s.pts
		fmt.Println(who, pts)
	}

	one := struct{ V int }{5}
	unit := struct{}{}
	_ = unit
	fmt.Println(one.V, "void()")
}
