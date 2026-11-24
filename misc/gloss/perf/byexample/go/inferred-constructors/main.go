package main

import "fmt"

type Point struct{ X, Y int }

type Line struct {
	From, To Point
	Label    string
}

type Config struct {
	Name  string
	Tags  []string
	Limit map[string]int
}

func origin() Point { return Point{X: 0, Y: 0} }

func newLine(label string) *Line {
	return &Line{From: Point{0, 0}, To: Point{X: 3, Y: 4}, Label: label}
}

func describe(c Config) string {
	return fmt.Sprintf("%s %v %v", c.Name, c.Tags, c.Limit)
}

func main() {
	var p Point = Point{1, 2}
	fmt.Println(p, origin())

	fmt.Println(*newLine("diagonal"))

	fmt.Println(describe(Config{Name: "svc", Tags: []string{"a", "b"}, Limit: map[string]int{"rps": 100}}))

	pts := []Point{{1, 1}, {2, 4}}
	pts = append(pts, Point{3, 9})
	fmt.Println(pts)
}
