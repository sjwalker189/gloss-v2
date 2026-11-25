package main

import "fmt"

type Address struct {
	city string
	zip  *string
}

func (a *Address) show() { fmt.Println("lives in", a.city) }

type User struct {
	name    string
	address *Address
	manager *User
}

func (u *User) greet() string { return "hello, " + u.name }

func find(users []*User, name string) *User {
	for _, u := range users {
		if u.name == name {
			return u
		}
	}
	return nil
}

func some(s string, ok bool) string {
	if !ok {
		return "None"
	}
	return "Some(" + s + ")"
}

func main() {
	home := &Address{city: "Wellington"}
	ada := &User{name: "ada", address: home}
	bob := &User{name: "bob", manager: ada}
	users := []*User{ada, bob}

	if u := find(users, "ada"); u != nil {
		fmt.Println(some(u.name, true))
	}
	fmt.Println(some("", find(users, "cy") != nil))
	if u := find(users, "ada"); u != nil {
		fmt.Println(some(u.greet(), true))
	}

	if u := find(users, "bob"); u != nil && u.manager != nil && u.manager.address != nil {
		fmt.Println(some(u.manager.address.city, true))
	}
	b := find(users, "bob")
	fmt.Println(some("", b != nil && b.address != nil))

	city := "unknown"
	if b != nil && b.address != nil {
		city = b.address.city
	}
	fmt.Println(city)
	zip := "no zip"
	if home.zip != nil {
		zip = *home.zip
	}
	fmt.Println(zip)

	fmt.Println("Some(2)", "None")

	if a := find(users, "ada"); a != nil && a.address != nil {
		a.address.show()
	}

	fmt.Println(managerName(bob), managerName(ada))
}

func managerName(u *User) string {
	if u.manager == nil {
		return "None"
	}
	return "Some(" + u.manager.name + ")"
}
