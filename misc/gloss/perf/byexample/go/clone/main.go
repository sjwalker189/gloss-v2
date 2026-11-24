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

// Clone returns a deep copy of t.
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

func main() {
	a := Team{
		Name:    "red",
		Members: []string{"ada", "bob"},
		Scores:  map[string]int{"ada": 3},
		Lead:    &Player{Name: "ada", Level: 1},
	}

	b := a
	b.Members[0] = "cy"
	b.Scores["ada"] = 9
	b.Lead.Level = 5
	fmt.Println(a.Members, a.Scores, *a.Lead)

	c := a.Clone()
	c.Members[0] = "dee"
	c.Scores["ada"] = 0
	c.Lead.Level = 99
	fmt.Println(a.Members, a.Scores, *a.Lead)
	fmt.Println(c.Members, c.Scores, *c.Lead)

	r := &[]int{1, 2, 3}
	r2 := new([]int)
	*r2 = slices.Clone(*r)
	(*r2)[0] = 100
	fmt.Println(*r, *r2, r == r2)
}
