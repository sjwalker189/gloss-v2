package main

import (
	"fmt"
	"slices"
)

func main() {
	var s []string
	fmt.Println("uninit:", s, s == nil, len(s) == 0)

	s = make([]string, 3)
	s[0], s[1], s[2] = "a", "b", "c"
	fmt.Println("set:", s, "len:", len(s))

	s = append(s, "d")
	s = append(s, "e", "f")
	fmt.Println("apd:", s)

	more := []string{"g", "h"}
	s = append(s, more...)
	fmt.Println("spread:", s)

	c := make([]string, len(s))
	copy(c, s)
	fmt.Println("cpy:", c)

	fmt.Println("sl1:", s[2:5])
	fmt.Println("sl2:", s[:5])

	t := []string{"g", "h", "i"}
	fmt.Println("dcl:", t, slices.Equal(t, []string{"g", "h", "i"}))

	var empty []int = []int{}
	fs := []float64{1, 2}
	fmt.Println("typed:", empty, fs)

	mixed := []any{1, "two", 3}
	for _, v := range mixed {
		var d string
		switch v := v.(type) {
		case int:
			d = fmt.Sprint("int ", v)
		case string:
			d = "string " + v
		}
		fmt.Println("mixed:", d)
	}

	if i := slices.Index(s, "d"); i >= 0 {
		fmt.Printf("idx: Some(%d)\n", i)
	} else {
		fmt.Println("idx: None")
	}
}
