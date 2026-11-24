package main

import (
	"fmt"
	"math"
)

const Greeting = "constant"

const MaxUsers int = 100

const Width, Height = 640, 480

type Celsius float64

const Boiling Celsius = 100
const Area = Width * Height

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
)

func (d Weekday) String() string {
	switch d {
	case Sunday:
		return "Weekday.Sunday"
	case Monday:
		return "Weekday.Monday"
	case Tuesday:
		return "Weekday.Tuesday"
	}
	return fmt.Sprintf("Weekday(%d)", int(d))
}

func main() {
	fmt.Println(Greeting, MaxUsers, Area, Boiling)

	const n = 500000000
	const d = 3e20 / n
	fmt.Println(d)
	fmt.Println(int64(d))
	fmt.Println(math.Sin(n))

	var grid [Height / 160][Width / 160]int
	fmt.Println(len(grid), len(grid[0]))

	fmt.Println(Sunday.String(), Tuesday.String())
}
