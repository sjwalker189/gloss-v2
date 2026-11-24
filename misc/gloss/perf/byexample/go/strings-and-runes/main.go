package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	const s = "สวัสดี"
	fmt.Println("Len:", len(s))
	fmt.Println("Rune count:", utf8.RuneCountInString(s))

	for idx, r := range s {
		fmt.Printf("%#U starts at %d\n", r, idx)
	}

	words := strings.Fields("  gloss is go  ")
	fmt.Println(len(words), strings.Join(words, "+"))

	upper := make([]string, 0, len(words))
	for _, w := range words {
		upper = append(upper, strings.ToUpper(w))
	}
	fmt.Println(upper)
}
