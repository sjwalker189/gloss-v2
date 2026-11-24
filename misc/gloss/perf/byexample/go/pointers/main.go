package main

import "fmt"

type Server struct {
	host string
	sent int
}

func (s *Server) send(msg string) {
	s.sent++
}

func (s *Server) describe() string {
	return fmt.Sprintf("%s: %d sent", s.host, s.sent)
}

func bump(n *int) { *n++ }

type Node struct {
	value int
	next  *Node
}

func length(n *Node) int {
	if n.next != nil {
		return 1 + length(n.next)
	}
	return 1
}

func main() {
	srv := Server{host: "db"}
	srv.send("hello")
	fmt.Println(srv.describe())

	count := 1
	bump(&count)
	fmt.Println(count)

	xs := []int{1, 2, 3}
	r := &xs[1]
	*r = 20
	fmt.Println(xs)

	list := &Node{value: 1, next: &Node{value: 2, next: nil}}
	fmt.Println(length(list))
}
