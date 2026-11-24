package main

import "fmt"

type Base struct {
	num int
}

func (b Base) describe() string {
	return fmt.Sprintf("base with num=%v", b.num)
}

type Container struct {
	base Base
	str  string
}

func (c Container) describe() string {
	return c.base.describe() + ", str=" + c.str
}

type Describer interface {
	describe() string
}

type NamedDescriber interface {
	Describer
	name() string
}

type Labeled struct {
	num   int
	label string
}

func (l Labeled) describe() string { return fmt.Sprint("labeled ", l.num) }

func (l Labeled) name() string { return l.label }

func main() {
	co := Container{base: Base{num: 1}, str: "some name"}
	fmt.Printf("co={num: %v, str: %v}\n", co.base.num, co.str)
	fmt.Println("describe:", co.describe())

	var d Describer = co
	fmt.Println("describer:", d.describe())

	b := Base{num: 7}
	l := Labeled{num: b.num, label: "seven"}
	var nd NamedDescriber = l
	fmt.Println(nd.name(), "-", nd.describe())
}
