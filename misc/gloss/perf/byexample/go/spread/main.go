package main

import "fmt"

type UserDTO struct {
	Name  string
	Email string
	Admin bool
}

type User struct {
	ID    int
	Name  string
	Email string
}

func fromDTO(dto UserDTO, id int) User {
	return User{ID: id, Name: dto.Name, Email: dto.Email}
}

func main() {
	u := fromDTO(UserDTO{Name: "ada", Email: "ada@example.com", Admin: true}, 1)
	fmt.Printf("%+v\n", u)

	v := u
	v.Name = "grace"
	fmt.Printf("%+v\n", v)

	w := v
	fmt.Printf("%+v\n", w)

	ru := &u
	x := *ru
	x.ID = 2
	fmt.Printf("%+v\n", x)
}
