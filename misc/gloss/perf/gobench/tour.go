package gobench

import (
	"iter"
	"sort"
	"strconv"
	"sync"
)

// The workloads of the tour syntax, written in idiomatic Go. glbench/tour.gl
// has the Gloss versions.

// ---- 10. Chained list methods ----

// ScoreChain filters, maps and sums with loops.
func ScoreChain(xs []int) int {
	total := 0
	for _, x := range xs {
		if x%3 != 0 {
			total += x * x
		}
	}
	return total
}

// TopNames sorts the names of the users older than 30 and keeps 10.
func TopNames(us []User) []string {
	var names []string
	for _, u := range us {
		if u.Age > 30 {
			names = append(names, u.Name)
		}
	}
	sort.Strings(names)
	if len(names) > 10 {
		names = names[:10]
	}
	return names
}

// ---- 11. Map methods ----

// GroupCounts groups words by their first letter and counts them.
func GroupCounts(words []string) int {
	groups := map[byte][]string{}
	for _, w := range words {
		groups[w[0]] = append(groups[w[0]], w)
	}
	keys := make([]byte, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	n := 0
	for i, k := range keys {
		n += i * len(groups[k])
	}
	return n
}

// ---- 12. Generators ----

func fib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

// FibSum sums the first n Fibonacci numbers modulo 1e9+7.
func FibSum(n int) int {
	s, i := 0, 0
	for x := range fib() {
		if i == n {
			break
		}
		s = (s + x%1_000_000_007) % 1_000_000_007
		i++
	}
	return s
}

// ---- 13. Linked list traversal ----

type Node struct {
	val  int
	next *Node
}

func MakeChain(n int) *Node {
	var head *Node
	for i := n; i > 0; i-- {
		head = &Node{val: i, next: head}
	}
	return head
}

func ChainSum(head *Node) int {
	s := 0
	for e := head; e != nil; e = e.next {
		s += e.val
	}
	return s
}

// ---- 14. Deep copy and comparison ----

type Player struct {
	Name  string
	Level int
}

type Team struct {
	Name    string
	Members []string
	Scores  map[string]int
	Lead    *Player
	History [][]int
}

func MakeTeam(n int) Team {
	t := Team{Name: "red", Scores: map[string]int{}, Lead: &Player{Name: "ada", Level: 3}}
	for i := range n {
		name := "p" + strconv.Itoa(i)
		t.Members = append(t.Members, name)
		t.Scores[name] = i
		t.History = append(t.History, []int{i, i * 2, i * 3})
	}
	return t
}

// CloneTeam is the hand-written deep copy of t.
func CloneTeam(t Team) Team {
	c := t
	c.Members = append([]string(nil), t.Members...)
	c.Scores = make(map[string]int, len(t.Scores))
	for k, v := range t.Scores {
		c.Scores[k] = v
	}
	if t.Lead != nil {
		p := *t.Lead
		c.Lead = &p
	}
	c.History = make([][]int, len(t.History))
	for i, h := range t.History {
		c.History[i] = append([]int(nil), h...)
	}
	return c
}

// EqualTeams is the hand-written deep comparison of a and b.
func EqualTeams(a, b Team) bool {
	if a.Name != b.Name || len(a.Members) != len(b.Members) || len(a.Scores) != len(b.Scores) || len(a.History) != len(b.History) {
		return false
	}
	for i := range a.Members {
		if a.Members[i] != b.Members[i] {
			return false
		}
	}
	for k, v := range a.Scores {
		if w, ok := b.Scores[k]; !ok || v != w {
			return false
		}
	}
	if (a.Lead == nil) != (b.Lead == nil) || a.Lead != nil && *a.Lead != *b.Lead {
		return false
	}
	for i := range a.History {
		if len(a.History[i]) != len(b.History[i]) {
			return false
		}
		for j := range a.History[i] {
			if a.History[i][j] != b.History[i][j] {
				return false
			}
		}
	}
	return true
}

// ---- 15. Goroutine handles ----

// SpawnSum starts n goroutines that each sum a range, and waits for them.
func SpawnSum(n int) int {
	results := make([]int, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s := 0
			for j := range 1000 {
				s += i * j
			}
			results[i] = s
		}(i)
	}
	wg.Wait()
	t := 0
	for _, r := range results {
		t += r
	}
	return t
}

// ChanPipe sends n values through a buffered channel.
func ChanPipe(n int) int {
	ch := make(chan int, 64)
	go func() {
		for i := range n {
			ch <- i
		}
		close(ch)
	}()
	s := 0
	for v := range ch {
		s += v
	}
	return s
}

// ---- 16. Struct values and labeled arguments ----

type Vec struct{ X, Y, Z float64 }

func vadd(a, b Vec) Vec { return Vec{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }

func scale(v Vec, k float64) Vec { return Vec{v.X * k, v.Y * k, v.Z * k} }

// VecSum builds and combines small struct values.
func VecSum(n int) float64 {
	acc := Vec{}
	for i := range n {
		f := float64(i)
		acc = vadd(acc, scale(Vec{X: f, Y: f + 1, Z: f + 2}, 0.5))
	}
	return acc.X + acc.Y + acc.Z
}
