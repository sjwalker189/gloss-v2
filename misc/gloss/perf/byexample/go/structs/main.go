package main

import "fmt"

type Person struct {
	Name string
	age  int
}

func newPerson(name string) Person {
	return Person{Name: name, age: 42}
}

func main() {
	fmt.Println(Person{"Bob", 20})
	fmt.Println(Person{Name: "Alice", age: 30})
	fmt.Println(Person{Name: "Fred"})
	fmt.Println(newPerson("Jon"))

	s := Person{Name: "Sean", age: 50}
	fmt.Println(s.Name)

	t := s
	t.age = 51
	fmt.Println(s.age, t.age)

	sp := &s
	sp.age = 52
	fmt.Println(sp.age)

	fmt.Println(Person{})

	older := s
	older.age = s.age + 10
	fmt.Println(older)

	dog := struct {
		name   string
		isGood bool
	}{"Rex", true}
	fmt.Println(dog)
}
