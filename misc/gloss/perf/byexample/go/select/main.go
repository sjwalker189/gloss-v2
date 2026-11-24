package main

import (
	"fmt"
	"time"
)

func main() {
	c1 := make(chan string)
	c2 := make(chan string)

	go func() {
		time.Sleep(10 * time.Millisecond)
		c1 <- "one"
	}()
	go func() {
		time.Sleep(50 * time.Millisecond)
		c2 <- "two"
	}()

	for range 2 {
		var msg string
		select {
		case msg = <-c1:
		case msg = <-c2:
		}
		fmt.Println("received", msg)
	}

	c3 := make(chan string)
	var res string
	select {
	case res = <-c3:
	case <-time.After(20 * time.Millisecond):
		res = "timeout"
	}
	fmt.Println(res)

	out := make(chan int, 1)
	for range 2 {
		select {
		case out <- 1:
			fmt.Println("sent")
		default:
			fmt.Println("full")
		}
	}
}
