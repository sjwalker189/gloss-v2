package main

import "fmt"

type Account struct {
	owner   string
	balance int
}

func (a *Account) deposit(n int) {
	a.balance += n
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d", a.owner, a.balance)
}

func deposited(a Account, n int) Account {
	a.balance += n
	return a
}

func countdown(n int) []int {
	var out []int
	for i := n; i > 0; i-- {
		out = append(out, i)
	}
	return out
}

func increment(n *int) { *n += 1 }

func double(xs []int) {
	for i := range xs {
		xs[i] *= 2
	}
}

func main() {
	a := Account{owner: "ada", balance: 10}
	b := deposited(a, 5)
	fmt.Println(a, "/", b)

	a.deposit(1)
	fmt.Println(a)

	shared := &Account{owner: "grace"}
	other := shared
	other.deposit(100)
	fmt.Println(*shared)

	n := 1
	increment(&n)
	fmt.Println(n)

	fmt.Println(countdown(3))

	xs := []int{1, 2, 3}
	double(xs)
	fmt.Println(xs)
}
