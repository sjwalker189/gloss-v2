package main

import "fmt"

type Order struct {
	Items []string
	Total float64
}

func parse(line string) Order {
	return Order{Items: []string{line}, Total: 9.5}
}

func validate(o Order) (Order, error) {
	panic("check stock levels")
}

func discount(o Order) float64 {
	if o.Total > 100 {
		panic("`todo` expression evaluated. This code has not yet been implemented.")
	}
	return 0
}

func run(f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panic:", r)
		}
	}()
	f()
}

func main() {
	o := parse("book")
	fmt.Println(o, discount(o))

	run(func() { validate(o) })
	run(func() { discount(Order{Total: 500}) })
}
