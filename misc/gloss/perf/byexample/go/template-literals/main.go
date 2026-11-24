package main

import (
	"fmt"
	"strings"
	"time"
)

type User struct {
	Name  string
	Admin bool
}

func main() {
	name, count := "gloss", 3

	fmt.Println(fmt.Sprintf("hello %s, you have %d messages", name, count))
	fmt.Println(fmt.Sprintf("%d * 1.5 = %v", count, float64(count)*1.5))

	u := User{Name: "ada", Admin: true}
	role := "a user"
	if u.Admin {
		role = "an admin"
	}
	fmt.Println(fmt.Sprintf("%s is %s", strings.ToUpper(u.Name), role))
	fmt.Println(fmt.Sprintf("items: %v, user: %v", []string{"a", "b"}, u))
	fmt.Println(fmt.Sprintf("outer %s", fmt.Sprintf("inner %s", name)))

	fmt.Println(fmt.Sprintf(`pattern for %s: \d+\.\d+`, name))
	report := fmt.Sprintf(`name:  %s
count: %d`, name, count)
	fmt.Println(report)

	fmt.Println(`shell: echo ${HOME}`)

	var d time.Duration = 1500 * time.Millisecond
	fmt.Println(fmt.Sprintf("took %v", d))
}
