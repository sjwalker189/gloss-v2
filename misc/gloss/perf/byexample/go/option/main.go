package main

import (
	"fmt"
	"strings"
)

type User struct {
	Name  string
	Email *string
}

func find(users []User, name string) (User, bool) {
	for _, u := range users {
		if u.Name == name {
			return u, true
		}
	}
	return User{}, false
}

func showOpt[T any](v T, ok bool) string {
	if !ok {
		return "None"
	}
	return fmt.Sprintf("Some(%v)", v)
}

func showPtr(p *string) string {
	if p == nil {
		return "None"
	}
	return showOpt(*p, true)
}

func main() {
	email := "ada@example.com"
	users := []User{
		{Name: "ada", Email: &email},
		{Name: "bob"},
	}

	if u, ok := find(users, "ada"); ok {
		fmt.Println("found", u.Name)
	} else {
		fmt.Println("not found")
	}

	bob, bobOK := find(users, "bob")
	_, cyOK := find(users, "cy")
	fmt.Println(bobOK, !cyOK)
	if !bobOK {
		bob = User{Name: "nobody"}
	}
	bobEmail := "no email"
	if bob.Email != nil {
		bobEmail = *bob.Email
	}
	fmt.Println(bobEmail)

	if u, ok := find(users, "ada"); ok {
		fmt.Println(strings.ToUpper(u.Name))
	}

	fmt.Println(showPtr(users[0].Email), showPtr(users[1].Email))

	xs := []int{4, 5, 6}
	findInt := func(f func(int) bool) (int, bool) {
		for _, x := range xs {
			if f(x) {
				return x, true
			}
		}
		return 0, false
	}
	first, firstOK := 0, len(xs) > 0
	if firstOK {
		first = xs[0]
	}
	a, aOK := findInt(func(x int) bool { return x > 4 })
	b, bOK := findInt(func(x int) bool { return x > 10 })
	fmt.Println(showOpt(first, firstOK), showOpt(a, aOK), showOpt(b, bOK))
	ages := map[string]int{"ada": 36}
	ada, adaOK := ages["ada"]
	bobAge, bobAgeOK := ages["bob"]
	fmt.Println(showOpt(ada, adaOK), showOpt(bobAge, bobAgeOK))
}
