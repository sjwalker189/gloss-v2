package main

import (
	"fmt"
	"maps"
	"slices"
)

type Player struct {
	Name  string
	Level int
}

type Team struct {
	Name    string
	Members []string
	Scores  map[string]int
	Lead    *Player
}

func (t Team) Clone() Team {
	c := t
	c.Members = slices.Clone(t.Members)
	c.Scores = maps.Clone(t.Scores)
	if t.Lead != nil {
		lead := *t.Lead
		c.Lead = &lead
	}
	return c
}

func (t Team) Equal(u Team) bool {
	if t.Name != u.Name || !slices.Equal(t.Members, u.Members) || !maps.Equal(t.Scores, u.Scores) {
		return false
	}
	if t.Lead == nil || u.Lead == nil {
		return t.Lead == u.Lead
	}
	return *t.Lead == *u.Lead
}

func main() {
	a := Team{
		Name:    "red",
		Members: []string{"ada", "bob"},
		Scores:  map[string]int{"ada": 3},
		Lead:    &Player{Name: "ada", Level: 1},
	}

	b := a.Clone()
	fmt.Println(a.Equal(b))

	b.Lead.Level = 2
	fmt.Println(a.Equal(b))

	r1, r2 := &[]int{1, 2, 3}, &[]int{1, 2, 3}
	fmt.Println(r1 == r2, slices.Equal(*r1, *r2))

	var none []int
	fmt.Println(slices.Equal(none, []int{}))
}
