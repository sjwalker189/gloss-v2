package main

import (
	"fmt"
	"math"
)

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }

func areaCircle(c Circle) float64 { return math.Pi * c.R * c.R }
func areaRect(r Rect) float64     { return r.W * r.H }

func describeInt(n int) string         { return fmt.Sprint("int ", n) }
func describeString(s string) string   { return "string " + s }
func describePair(a, b int) string     { return fmt.Sprint("pair ", a, ",", b) }
func describeAll(xs ...float64) string { return fmt.Sprint("floats ", xs) }

func main() {
	fmt.Printf("%.2f\n", areaCircle(Circle{1}))
	fmt.Printf("%.2f\n", areaRect(Rect{2, 3}))

	fmt.Println(describeInt(1))
	fmt.Println(describeString("one"))
	fmt.Println(describePair(1, 2))
	fmt.Println(describeAll(1.5, 2.5, 3.5))

	fmt.Println(areaRect(Rect{1, 1}))
}
