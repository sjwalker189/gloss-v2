package main

import "fmt"

func worker(done chan bool) {
	fmt.Println("working...")
	done <- true
}

type item struct {
	name string
	n    int
}

func main() {
	messages := make(chan string)
	go func() { messages <- "ping" }()
	if msg, ok := <-messages; ok {
		fmt.Printf("Some(%s)\n", msg)
	} else {
		fmt.Println("None")
	}

	buf := make(chan string, 2)
	buf <- "buffered"
	buf <- "channel"
	fmt.Println(<-buf, <-buf)

	done := make(chan bool, 1)
	go worker(done)
	<-done

	queue := make(chan item, 2)
	queue <- item{"one", 1}
	queue <- item{"two", 2}
	close(queue)
	for it := range queue {
		fmt.Println(it.name, it.n)
	}

	if it, ok := <-queue; ok {
		fmt.Printf("Some((%s, %d))\n", it.name, it.n)
	} else {
		fmt.Println("None")
	}
}
