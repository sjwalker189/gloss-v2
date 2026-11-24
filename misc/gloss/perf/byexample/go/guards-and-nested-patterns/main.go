package main

import "fmt"

type Expr interface{ isExpr() }

type Num struct{ N int }
type Neg struct{ X Expr }
type Add struct{ A, B Expr }
type Mul struct{ A, B Expr }

func (Num) isExpr() {}
func (Neg) isExpr() {}
func (Add) isExpr() {}
func (Mul) isExpr() {}

func eval(e Expr) int {
	switch e := e.(type) {
	case Num:
		return e.N
	case Neg:
		return -eval(e.X)
	case Add:
		return eval(e.A) + eval(e.B)
	case Mul:
		return eval(e.A) * eval(e.B)
	}
	return 0
}

// classify takes an Option<Option<int>>: outer is nil for None,
// and *outer is nil for Some(None).
func classify(o **int) string {
	switch {
	case o == nil:
		return "none"
	case *o == nil:
		return "some none"
	case **o == 0:
		return "some some zero"
	case **o < 0:
		return fmt.Sprint("some some negative ", **o)
	default:
		return fmt.Sprint("some some ", **o)
	}
}

func fizzbuzz(n int) string {
	switch {
	case n%3 == 0 && n%5 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	}
	return fmt.Sprint(n)
}

func some(n int) **int {
	p := &n
	return &p
}

func main() {
	num := func(n int) Expr { return Num{n} }
	e := Mul{Add{num(2), num(3)}, Neg{num(4)}}
	fmt.Println(eval(e))

	var someNone *int
	for _, o := range []**int{some(0), some(-5), some(7), &someNone, nil} {
		fmt.Println(classify(o))
	}

	for i := 1; i <= 15; i++ {
		fmt.Print(fizzbuzz(i), " ")
	}
	fmt.Println()
}
