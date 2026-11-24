package main

import (
	"fmt"
	"strings"
)

// Value holds an int, a string, a []string or nil.
type Value any

func describe(v Value) string {
	switch v := v.(type) {
	case nil:
		return "nothing"
	case string:
		return "text " + strings.ToUpper(v)
	case []string:
		return fmt.Sprintf("list of %d", len(v))
	case int:
		return fmt.Sprintf("number %d", v*2)
	}
	return "?"
}

func sumInts(vs []Value) int {
	total := 0
	for _, v := range vs {
		if n, ok := v.(int); ok && n > 0 {
			total += n
		}
	}
	return total
}

func main() {
	vs := []Value{nil, "hi", []string{"a", "b"}, 21, -4}
	for _, v := range vs {
		fmt.Println(describe(v))
	}
	fmt.Println(sumInts(vs))
}
