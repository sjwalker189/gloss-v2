// Package gobench holds the benchmark workloads written in idiomatic Go.
package gobench

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ---- 1. Error handling: parse "name:age:score" records ----

type Record struct {
	Name  string
	Age   int
	Score float64
}

var ErrFormat = errors.New("bad record")

func parseRecord(line string) (Record, error) {
	name, rest, ok := strings.Cut(line, ":")
	if !ok {
		return Record{}, ErrFormat
	}
	ageStr, scoreStr, ok := strings.Cut(rest, ":")
	if !ok {
		return Record{}, ErrFormat
	}
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		return Record{}, err
	}
	score, err := strconv.ParseFloat(scoreStr, 64)
	if err != nil {
		return Record{}, err
	}
	return Record{Name: name, Age: age, Score: score}, nil
}

func ParseAll(lines []string) (float64, error) {
	total := 0.0
	for _, l := range lines {
		r, err := parseRecord(l)
		if err != nil {
			return 0, fmt.Errorf("line %q: %w", l, err)
		}
		total += r.Score
	}
	return total, nil
}

// CountValid parses every line and counts failures (errors on the hot path).
func CountValid(lines []string) (ok, bad int) {
	for _, l := range lines {
		if _, err := parseRecord(l); err != nil {
			bad++
		} else {
			ok++
		}
	}
	return ok, bad
}

// ---- 2. Sum types: shapes ----

type Shape interface{ Area() float64 }

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }
type Triangle struct{ A, B, C float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }
func (r Rect) Area() float64   { return r.W * r.H }
func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func MakeShapes(n int) []Shape {
	out := make([]Shape, n)
	for i := range n {
		f := float64(i%10 + 1)
		switch i % 3 {
		case 0:
			out[i] = Circle{f}
		case 1:
			out[i] = Rect{f, f + 1}
		default:
			out[i] = Triangle{3 * f, 4 * f, 5 * f}
		}
	}
	return out
}

func TotalArea(shapes []Shape) float64 {
	t := 0.0
	for _, s := range shapes {
		t += s.Area()
	}
	return t
}

// ---- 3. Expression trees ----

type Expr interface{ Eval(env map[string]int) int }

type Num int
type Var string
type Add struct{ L, R Expr }
type Mul struct{ L, R Expr }
type Neg struct{ X Expr }

func (n Num) Eval(map[string]int) int       { return int(n) }
func (v Var) Eval(env map[string]int) int   { return env[string(v)] }
func (a *Add) Eval(env map[string]int) int  { return a.L.Eval(env) + a.R.Eval(env) }
func (m *Mul) Eval(env map[string]int) int  { return m.L.Eval(env) * m.R.Eval(env) }
func (n *Neg) Eval(env map[string]int) int  { return -n.X.Eval(env) }

func BuildExpr(depth int) Expr {
	if depth == 0 {
		if depth%2 == 0 {
			return Var("x")
		}
		return Num(3)
	}
	switch depth % 3 {
	case 0:
		return &Add{BuildExpr(depth - 1), Num(depth)}
	case 1:
		return &Mul{BuildExpr(depth - 1), &Neg{Num(2)}}
	default:
		return &Add{Num(1), BuildExpr(depth - 1)}
	}
}

// ---- 4. Collection pipeline ----

type User struct {
	Name string
	Age  int
}

func MakeUsers(n int) []User {
	out := make([]User, n)
	for i := range n {
		out[i] = User{Name: strings.Repeat("u", i%12+1), Age: i % 80}
	}
	return out
}

func AdultNameLen(users []User) int {
	total := 0
	for _, u := range users {
		if u.Age >= 18 {
			total += len(u.Name)
		}
	}
	return total
}

func AdultNames(users []User) []string {
	var out []string
	for _, u := range users {
		if u.Age >= 18 {
			out = append(out, strings.ToUpper(u.Name))
		}
	}
	return out
}

// ---- 5. Optional lookup ----

func LookupSum(m map[string]int, keys []string) int {
	total := 0
	for _, k := range keys {
		if v, ok := m[k]; ok {
			total += v
		} else {
			total--
		}
	}
	return total
}

// ---- 6. Dynamic values: a JSON-like encoder ----

func Encode(b *strings.Builder, v any) {
	switch v := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case float64:
		b.WriteString(strconv.FormatFloat(v, 'g', -1, 64))
	case string:
		b.WriteString(strconv.Quote(v))
	case []any:
		b.WriteByte('[')
		for i, x := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			Encode(b, x)
		}
		b.WriteByte(']')
	}
}

func MakeDoc(n int) any {
	items := make([]any, n)
	for i := range n {
		switch i % 4 {
		case 0:
			items[i] = float64(i)
		case 1:
			items[i] = "s" + strconv.Itoa(i)
		case 2:
			items[i] = i%8 == 2
		default:
			items[i] = []any{float64(i), nil}
		}
	}
	return items
}

// ---- 7. Context ----

type reqKey struct{}

func handler(ctx context.Context, n int) int { return middle(ctx, n) }
func middle(ctx context.Context, n int) int  { return leaf(ctx, n) }
func leaf(ctx context.Context, n int) int {
	if ctx.Err() != nil {
		return 0
	}
	id, _ := ctx.Value(reqKey{}).(int)
	return id + n
}

func ContextWork(n int) int {
	ctx := context.WithValue(context.Background(), reqKey{}, 7)
	total := 0
	for i := range n {
		total += handler(ctx, i)
	}
	return total
}

// ---- 8. String formatting ----

func Greeting(name string, n int, score float64) string {
	return fmt.Sprintf("hello %s, you have %d messages and a score of %v", name, n, score)
}

// ---- 9. Multiple results ----

func divmod(a, b int) (int, int) { return a / b, a % b }

func DivmodSum(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		q, r := divmod(i*7919, i%13+1)
		total += q + r
	}
	return total
}
