package main

import (
	"errors"
	"fmt"
)

type Account struct {
	Balance int
}

var ErrInsufficient = errors.New("insufficient funds")

func withdraw(a Account, amount int) (Account, error) {
	if amount > a.Balance {
		return Account{}, ErrInsufficient
	}
	return Account{Balance: a.Balance - amount}, nil
}

// ParseError is the set of digit-parsing failures.
type ParseError interface {
	error
	isParseError()
}

type EmptyError struct{}
type BadDigitError struct{ R rune }

func (EmptyError) Error() string      { return "empty" }
func (e BadDigitError) Error() string { return fmt.Sprintf("bad digit %q", e.R) }
func (EmptyError) isParseError()      {}
func (BadDigitError) isParseError()   {}

func digits(s string) (int, ParseError) {
	if s == "" {
		return 0, EmptyError{}
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, BadDigitError{r}
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}

func check(a Account) error {
	if a.Balance < 0 {
		return errors.New("overdrawn")
	}
	return nil
}

func main() {
	acct := Account{Balance: 100}
	if err := check(acct); err != nil {
		fmt.Printf("Err(%v)\n", err)
	} else {
		fmt.Println("Ok()")
	}

	if a, err := withdraw(acct, 30); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("new balance", a.Balance)
	}

	r, rerr := withdraw(acct, 300)
	fmt.Println(rerr != nil, rerr == ErrInsufficient)
	if rerr != nil {
		fmt.Printf("Err(%v)\n", rerr)
	} else {
		fmt.Printf("Ok(%v)\n", r)
	}

	for _, s := range []string{"123", "", "12x"} {
		var msg string
		n, err := digits(s)
		switch e := err.(type) {
		case nil:
			msg = fmt.Sprint("ok ", n)
		case EmptyError:
			msg = "empty input"
		case BadDigitError:
			msg = fmt.Sprintf("bad digit %q", e.R)
		}
		fmt.Println(msg)
	}

	x, err := digits("x")
	if err != nil {
		x = -1
	}
	fmt.Println(x)
	a, werr := withdraw(acct, 10)
	fmt.Println(a.Balance, werr)
}
