package main

import (
	"fmt"
	"strings"
	"time"
)

func f(from string) {
	for i := range 3 {
		fmt.Println(from, ":", i)
	}
}

func shout(s string) string { return strings.ToUpper(s) + "!" }

func fetch(id int) (string, error) {
	time.Sleep(20 * time.Millisecond)
	if id < 0 {
		return "", fmt.Errorf("no item %d", id)
	}
	return fmt.Sprintf("item %d", id), nil
}

type result struct {
	item string
	err  error
}

func fetchAll(ids []int) ([]string, error) {
	tasks := make([]chan result, 0, len(ids))
	for _, id := range ids {
		ch := make(chan result, 1)
		go func() {
			item, err := fetch(id)
			ch <- result{item, err}
		}()
		tasks = append(tasks, ch)
	}
	var items []string
	for _, t := range tasks {
		r := <-t
		if r.err != nil {
			return nil, r.err
		}
		items = append(items, r.item)
	}
	return items, nil
}

func main() {
	f("direct")

	t := make(chan struct{})
	go func() {
		f("goroutine")
		close(t)
	}()
	<-t

	msg := "going"
	b := make(chan struct{})
	go func() {
		fmt.Println(msg)
		close(b)
	}()
	<-b
	done := false
	select {
	case <-b:
		done = true
	default:
	}
	fmt.Println("done", done)

	names := []string{"ada", "bob", "cy"}
	tasks := make([]chan string, 0, len(names))
	for _, name := range names {
		ch := make(chan string, 1)
		go func() { ch <- shout(name) }()
		tasks = append(tasks, ch)
	}
	shouts := make([]string, 0, len(tasks))
	for _, t := range tasks {
		shouts = append(shouts, <-t)
	}
	fmt.Println(shouts)

	start := time.Now()
	items, err := fetchAll([]int{1, 2, 3})
	fast := time.Since(start) < 50*time.Millisecond
	if err != nil {
		fmt.Printf("Err(%v) %v\n", err, fast)
	} else {
		fmt.Printf("Ok(%v) %v\n", items, fast)
	}

	if items, err := fetchAll([]int{1, -2, 3}); err != nil {
		fmt.Printf("Err(%v)\n", err)
	} else {
		fmt.Printf("Ok(%v)\n", items)
	}
}
