package main

import "fmt"

type Light interface{ isLight() }

type Red struct{}
type Yellow struct{}
type Green struct{}
type Flashing struct{ N int }

func (Red) isLight()      {}
func (Yellow) isLight()   {}
func (Green) isLight()    {}
func (Flashing) isLight() {}

func (Red) String() string        { return "red" }
func (Yellow) String() string     { return "yellow" }
func (Green) String() string      { return "green" }
func (f Flashing) String() string { return fmt.Sprintf("flashing(%d)", f.N) }

func next(l Light) Light {
	switch l := l.(type) {
	case Red:
		return Green{}
	case Yellow:
		return Red{}
	case Green:
		return Yellow{}
	case Flashing:
		if l.N > 0 {
			return Flashing{l.N - 1}
		}
		return Red{}
	}
	panic("unreachable")
}

func main() {
	var l Light = Flashing{1}
	for range 5 {
		fmt.Print(l, " -> ")
		l = next(l)
	}
	fmt.Println(l)
}
