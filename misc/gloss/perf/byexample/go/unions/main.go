package main

import (
	"fmt"
	"strconv"
	"unsafe"
)

// ID holds either an int or a string, tagged inline (no boxing).
type ID struct {
	isStr bool
	n     int
	s     string
}

func IntID(n int) ID    { return ID{n: n} }
func StrID(s string) ID { return ID{isStr: true, s: s} }

type Event struct {
	Name    string
	Payload any // int, string or nil
}

func lookup(id ID) string {
	if id.isStr {
		return "user " + id.s
	}
	return "user #" + strconv.Itoa(id.n)
}

func main() {
	fmt.Println(lookup(IntID(42)), lookup(StrID("ada")))

	id := IntID(7)
	id = StrID("seven")
	fmt.Println(lookup(id))

	var e Event
	fmt.Println(e.Payload == nil)
	e.Payload = 3
	_, isInt := e.Payload.(int)
	fmt.Println(e.Payload == nil, isInt)

	fmt.Println(id == StrID("seven"), id == IntID(7))

	fmt.Println(unsafe.Sizeof(id))
}
