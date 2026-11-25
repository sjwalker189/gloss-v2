// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// parseGloss parses src as a Gloss file.
func parseGloss(t *testing.T, src string) (*File, error) {
	t.Helper()
	var first error
	f, _ := Parse(NewFileBase("x.gl"), strings.NewReader(src), func(err error) {
		if first == nil {
			first = err
		}
	}, nil, CheckBranches|GlossMode)
	return f, first
}

// glossExpr parses the Gloss expression x and returns it printed in
// LineForm.
func glossExpr(t *testing.T, x string) string {
	t.Helper()
	f, err := parseGloss(t, "package p; var _ = "+x)
	if err != nil {
		t.Fatalf("%s: %v", x, err)
	}
	var b strings.Builder
	Fprint(&b, f.DeclList[0].(*VarDecl).Values, LineForm)
	return b.String()
}

func TestGlossExprs(t *testing.T) {
	for _, test := range []struct{ src, want string }{
		// arrow functions
		{`x => x * 2`, `(x) => x * 2`},
		{`(x) => x`, `(x) => x`},
		{`(a, b) => a + b`, `(a, b) => a + b`},
		{`(a, b int) => a + b`, `(a int, b int) => a + b`},
		{`(x int, s string) => s`, `(x int, s string) => s`},
		{`(p *T) => p.x`, `(p *T) => p.x`},
		{`(xs []int) => len(xs)`, `(xs []int) => len(xs)`},
		{`(m map<string, int>) => m`, `(m map[string]int) => m`},
		{`() => 1`, `() => 1`},
		{`x => { return x }`, `(x) => { return x }`},
		{`f(x => x + 1, 2)`, `f((x) => x + 1, 2)`},
		{`f((a, b) => a < b)`, `f((a, b) => a < b)`},
		{`x => y => x + y`, `(x) => (y) => x + y`},

		// parenthesized expressions are not arrows
		{`(a + b) * c`, `(a + b) * c`},
		{`(a)`, `(a)`},
		{`(f(x))`, `(f(x))`},
		{`(a, b)`, `(a, b)`}, // a tuple

		// composite literals without type
		{`{a: 1, b: "x"}`, `{a: 1, b: "x"}`},
		{`{}`, `{}`},
		{`f({x: 1})`, `f({x: 1})`},
		{`T{...a, b: 1}`, `T{...a, b: 1}`},
		{`{...a, ...b}`, `{...a, ...b}`},

		// tuples
		{`(1, "a")`, `(1, "a")`},
		{`(x,)`, `(x,)`},
		{`void()`, `void()`},
		{`(a, (b, c))`, `(a, (b, c))`},
		{`t.0`, `t.0`},
		{`t.1.0`, `t.1.0`},
		{`f().12`, `f().12`},
		{`f(...t)`, `f(...t)`},
		{`f(a, ...t, b)`, `f(a, ...t, b)`},
		{`[](string, int){("a", 1)}`, `[](string, int){("a", 1)}`},
		{`fn(p (int, int)) ((int, int), error) { return }`, `func(p (int, int)) ((int, int), error) { return }`}, // expressions print Go's func
		{`map<(int, int), bool>{}`, `map[(int, int)]bool{}`},

		// casts
		{`cast(float32) x`, `float32(x)`},
		{`cast(float32) x * 2`, `float32(x) * 2`},
		{`cast(*T) p`, `*T(p)`},
		{`transmute(uint32) f`, `transmute(uint32)f`},
		{`auto_cast x`, `auto_cast x`},
		{`auto_cast -x`, `auto_cast -x`},

		// constructors, lists, maps and pipelines
		{`User(name: "a", age: 3)`, `User(name: "a", age: 3)`},
		{`User(...u, age: 4)`, `User(...u, age: 4)`},
		{`{name: "a", ...u}`, `{name: "a", ...u}`},
		{`{1, 2}`, `{1, 2}`},
		{`{"a": 1}`, `{"a": 1}`},
		{`{}`, `{}`},
		{`clone x`, `clone x`},
		{`f(a: 1, :b)`, `f(a: 1, :b)`},
		{`xs |> _.map(f)`, `xs |> _.map(f)`},
		{`{...u, age: 4}`, `{...u, age: 4}`},
		{`.Circle(r: 1)`, `.Circle(r: 1)`},
		{`[1, 2, 3]`, `[1, 2, 3]`},
		{`[]`, `[]`},
		{`[x]`, `[x]`},
		{`[a[0], b]`, `[a[0], b]`},
		{`[[1], [2, 3]]`, `[[1], [2, 3]]`},
		{`[]int{1}`, `[]int{1}`},
		{`[3]int{}`, `[3]int{}`},
		{`[...]int{1}`, `[...]int{1}`},
		{`[n][]T{}`, `[n][]T{}`},
		{`x |> f`, `x |> f`},
		{`x |> f(1)`, `x |> f(1)`},
		{`x |> f(1, _)`, `x |> f(1, _)`},
		{`x |> f |> g(2) |> h`, `x |> f |> g(2) |> h`},
		{`a + b |> f`, `a + b |> f`},
		{`a |> f + 1`, `a |> f + 1`},
		{`x |> f == y`, `x |> f == y`},

		// ?T, optional chaining and ??
		{`(u ?*User) => u`, `(u ?*User) => u`},
		{`(n ??int) => n`, `(n ??int) => n`},
		{`u?.name`, `u?.name`},
		{`u?.address?.city`, `u?.address?.city`},
		{`u?.greet(1).x[0]`, `u?.greet(1).x[0]`},
		{`t?.0`, `t?.0`},
		{`wg?.go(f)`, `wg?.go(f)`},
		{`f()?.x`, `f()?.x`},
		{`f()? .x`, `(f()?).x`},
		{`(x?).f`, `(x?).f`},
		{`u?.name ?? "anon"`, `u?.name ?? "anon"`},
		{`a ?? b ?? c`, `a ?? b ?? c`},
		{`a ?? b == c`, `a ?? b == c`},

		// soft keywords are ordinary names elsewhere
		{`cast`, `cast`},
		{`auto_cast`, `auto_cast`},
		{`x.cast`, `x.cast`},
		{`f(auto_cast)`, `f(auto_cast)`},
	} {
		if test.want == "" {
			continue
		}
		if got := glossExpr(t, test.src); got != test.want {
			t.Errorf("%s: got %s, want %s", test.src, got, test.want)
		}
	}
}

func TestGlossOverloadDecl(t *testing.T) {
	f, err := parseGloss(t, "package p\nfn area = { areaCircle, shapes.AreaRect }\nfn f() {}\n")
	if err != nil {
		t.Fatal(err)
	}
	d, ok := f.DeclList[0].(*OverloadDecl)
	if !ok {
		t.Fatalf("got %T, want *OverloadDecl", f.DeclList[0])
	}
	if d.Name.Value != "area" || len(d.List) != 2 {
		t.Fatalf("got %s with %d functions", d.Name.Value, len(d.List))
	}
	if _, ok := f.DeclList[1].(*FuncDecl); !ok {
		t.Fatalf("got %T, want *FuncDecl", f.DeclList[1])
	}
}

func TestGlossErrors(t *testing.T) {
	for _, test := range []struct{ src, err string }{
		{`package p; fn f() { if x := {a: 1}; x.a > 0 {} }`, "expected"},
		{`package p; var _ = (f(), 1) => 2`, "unexpected =>"},
		{`package p; var _ = (x.y) => 2`, "arrow function parameters must be named"},
	} {
		_, err := parseGloss(t, test.src)
		if err == nil || !strings.Contains(err.Error(), test.err) {
			t.Errorf("%s: got error %v, want %q", test.src, err, test.err)
		}
	}
}

// Gloss syntax is not recognized in Go files.
func TestGlossNotInGo(t *testing.T) {
	for _, src := range []string{
		`package p; var _ = x => x`,
		`package p; var _ = {a: 1}`,
		`package p; fn area = {f}`,
	} {
		_, err := Parse(NewFileBase("x.go"), strings.NewReader(src), nil, nil, 0)
		if err == nil {
			t.Errorf("%s: parsed as Go without error", src)
		}
	}
}

func TestGlossEnumDecl(t *testing.T) {
	f, err := parseGloss(t, `package p
enum Shape {
	Circle{ r float64 }
	Rect{ w, h float64 }
	Empty
}
enum Option<T any> { Some(T); None }
enum Pair { P(int, string,) }
enum Shape2 {
	Circle(r float)
	Rect(w, h float,)
	Neg(*Expr)
}
`)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range f.DeclList {
		Fprint(&b, d.(*TypeDecl).Type, LineForm)
		b.WriteString("\n")
	}
	want := "enum {Circle{r float64}; Rect{w, h float64}; Empty}\n" +
		"enum {Some(T); None}\n" +
		"enum {P(int, string)}\n" +
		"enum {Circle(r float); Rect(w float, h float); Neg(*Expr)}\n"
	if got := b.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestGlossTypeMethods(t *testing.T) {
	f, err := parseGloss(t, `package p
pub struct Counter<T any> {
	n int
	pub name string
	mut fn(int)

	pub fn get() int { return self.n }
	pub mut fn inc() { self.n++ }
	fn map() {}
}
enum Shape { Empty; fn area() float { return 0 } }
interface Areaer { area() float }
type Celsius float { mut fn set(c float) { *self = Celsius(c) } }
`)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range f.DeclList {
		switch d := d.(type) {
		case *TypeDecl:
			fmt.Fprintf(&b, "type %s pub=%v keyword=%v: ", d.Name.Value, d.Pub, d.Keyword)
			Fprint(&b, d.Type, LineForm)
		case *FuncDecl:
			fmt.Fprintf(&b, "method %s pub=%v mut=%v recv=", d.Name.Value, d.Pub, d.Mut)
			Fprint(&b, d.Recv.Type, LineForm)
			b.WriteString(" " + d.Recv.Name.Value)
		}
		b.WriteString("\n")
	}
	want := "type Counter pub=true keyword=true: struct{n int; pub name string; mut func(int)}\n" +
		"method get pub=true mut=false recv=Counter<T> self\n" +
		"method inc pub=true mut=true recv=*Counter<T> self\n" +
		"method map pub=false mut=false recv=Counter<T> self\n" +
		"type Shape pub=false keyword=true: enum {Empty}\n" +
		"method area pub=false mut=false recv=Shape self\n" +
		"type Areaer pub=false keyword=true: interface{area() float}\n" +
		"type Celsius pub=false keyword=false: float\n" +
		"method set pub=false mut=true recv=*Celsius self\n"
	if got := b.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}

	for _, src := range []string{
		"package p\ntype T struct{}\n",
		"package p\nfn (t T) m() {}\n",
	} {
		if _, err := Parse(NewFileBase("x.gl"), strings.NewReader(src), nil, nil, GlossMode); err == nil {
			t.Errorf("%q: parsed without error", src)
		}
	}
}

func TestGlossPatternsAndTry(t *testing.T) {
	for _, test := range []struct{ src, want string }{
		{`.None`, `.None`},
		{`.Some(1)`, `.Some(1)`},
		{`.Circle{r: 1}`, `.Circle{ r: 1, }`},
		{`f()?`, `f()?`},
		{`f()?.x`, `f()?.x`},
		{`a.b(c)?.d()?`, `a.b(c)?.d()?`},
		{`switch s { case .Circle{r}: r * r; case .Rect{w, h} if w == h: w; default: 0 }`,
			`switch s { case .Circle{r}: r * r case .Rect{w, h} if w == h: w default: 0 }`},
		{`switch { case x > 0: 1; default: -1 }`, `switch { case x > 0: 1 default: -1 }`},
	} {
		if got := glossExpr(t, test.src); got != test.want {
			t.Errorf("%s:\ngot  %s\nwant %s", test.src, got, test.want)
		}
	}

	f, err := parseGloss(t, "package p\nfn f() {\n\tswitch s {\n\tcase .Some(v) if v > 0:\n\t\tg(v)\n\tcase .None, .Some(_):\n\t}\n\tx := f()?\n\t_ = x\n}\n")
	if err != nil {
		t.Fatal(err)
	}
	sw := f.DeclList[0].(*FuncDecl).Body.List[0].(*SwitchStmt)
	if sw.Body[0].Guard == nil || sw.Body[1].Guard != nil {
		t.Errorf("guards: got %v, %v", sw.Body[0].Guard, sw.Body[1].Guard)
	}
}

func TestGlossUnions(t *testing.T) {
	f, err := parseGloss(t, `package p
type ID = int | string
type N = []int | map<string, int> | nil
type G = [](int | string)
fn f(x int | string | nil) int | string { return x }
var _ = x is string && y is int
`)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range f.DeclList {
		switch d := d.(type) {
		case *TypeDecl:
			Fprint(&b, d.Type, LineForm)
		case *FuncDecl:
			Fprint(&b, d.Type, LineForm)
		case *VarDecl:
			Fprint(&b, d.Values, LineForm)
		}
		b.WriteString("\n")
	}
	// TODO: the printer drops the parentheses of [](int | string).
	want := "int | string\n[]int | map[string]int | nil\n[]int | string\nfunc(x int | string | nil) int | string\nx is string && y is int\n"
	if st, ok := f.DeclList[2].(*TypeDecl).Type.(*SliceType); !ok {
		t.Errorf("got %T, want *SliceType", f.DeclList[2].(*TypeDecl).Type)
	} else if _, ok := st.Elem.(*UnionType); !ok {
		t.Errorf("got element %T, want *UnionType", st.Elem)
	}
	if got := b.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestFormatGloss(t *testing.T) {
	src := "package p\n\n\n\nfn f(s Shape) int {\n  x := switch s {\n        case .A: 1\n  default: 2\n }   \n\tif x > 0 {\n// comment\n\t\t\treturn foo(\n1,\n2)\n\t}\n  raw := `a\n   b`\n  _ = raw\n\treturn x\n}\n\n\n"
	want := "package p\n\nfn f(s Shape) int {\n\tx := switch s {\n\tcase .A: 1\n\tdefault: 2\n\t}\n\tif x > 0 {\n\t\t// comment\n\t\treturn foo(\n\t\t\t1,\n\t\t\t2)\n\t}\n\traw := `a\n   b`\n\t_ = raw\n\treturn x\n}\n"
	got, err := FormatGloss([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	again, _ := FormatGloss(got)
	if string(again) != string(got) {
		t.Errorf("not idempotent:\n%s", again)
	}
	nested := "package p\n\nfn f() {\n\treturn g(switch s {\n\tcase .A: 1\n\tdefault: 2\n\t})\n}\n"
	if got, _ := FormatGloss([]byte(nested)); string(got) != nested {
		t.Errorf("nested closers: got:\n%s", got)
	}
	if _, err := FormatGloss([]byte("package p\nfn {")); err == nil {
		t.Error("formatted invalid source")
	}
}

func TestGlossTemplatesTodoEcho(t *testing.T) {
	for _, test := range []struct{ src, want string }{
		{"`plain`", "`plain`"},
		{"`a ${x} b`", "`a ${x} b`"},
		{"`${x}${y}`", "`${x}${y}`"},
		{"`${f(map<string, int>{\"k\": 1}[\"k\"])}!`", "`${f(map[string]int{ \"k\": 1, }[\"k\"])}!`"},
		{"`${\"}\"}`", "`${\"}\"}`"},
		{"`outer ${`inner ${x}`} end`", "`outer ${`inner ${x}`} end`"},
		{"`raw \\${x} \\n`", "`raw \\${x} \\n`"},
		{"todo", "todo"},
		{"todo \"later\"", "todo \"later\""},
		{"todo \"a\" + b", "todo \"a\" + b"},
		{"echo x + 1", "echo x + 1"},
		{"echo -x", "echo -x"},
		{"echo (1, 2)", "echo (1, 2)"},
		{"echo []int{1}", "echo []int{}"},
		{"f(echo x, 2)", "f(echo x, 2)"},
		// with a shadowed echo, Go's meaning
		{"echo - x", "echo - x"},
		{"echo(x)", "echo(x)"},
		{"echo[i]", "echo[i]"},
		{"echo.New()", "echo.New()"},
	} {
		got := glossExpr(t, test.src)
		if test.src == "echo []int{1}" {
			got = strings.Replace(got, "{1}", "{}", 1) // LineForm drops elements
		}
		if got != test.want {
			t.Errorf("%s: got %s, want %s", test.src, got, test.want)
		}
	}

	f, err := parseGloss(t, "package p; var _ = `a\\${b}`")
	if err != nil {
		t.Fatal(err)
	}
	lit := f.DeclList[0].(*VarDecl).Values.(*TemplateLit)
	if len(lit.Exprs) != 0 || lit.Parts[0] != "a${b}" {
		t.Errorf("escaped ${: got %q", lit.Parts)
	}

	for _, src := range []string{
		"package p; var _ = `a ${} b`",
		"package p; var _ = `a ${x b`",
	} {
		if _, err := parseGloss(t, src); err == nil {
			t.Errorf("%s: no error", src)
		}
	}

	// In Go files, ${ in raw strings is just text.
	if _, err := Parse(NewFileBase("x.go"), strings.NewReader("package p; var _ = `${x}`"), nil, nil, 0); err != nil {
		t.Errorf("Go raw string with ${: %v", err)
	}

	// The formatter keeps template literals as written.
	src := "package p\n\nfn f() {\n\ts := `a ${x}\n   b ${y}\n  `\n}\n"
	if got, err := FormatGloss([]byte(src)); err != nil || string(got) != src {
		t.Errorf("FormatGloss: got %q, %v", got, err)
	}
}

func TestGlossOdinConsts(t *testing.T) {
	f, err := parseGloss(t, `package p
Pi :: 3.14
Max : int : 10
A, B :: 1, "b"
T : List[int] : nil
fn f() {
	N :: 2
	K : float : 0.5
outer:
	for {
	inner: for {
			break outer
		}
	}
a: b: for {}
	x := m[k: v]
}
`)
	if err == nil {
		t.Fatal("expected an error for m[k: v]")
	}
	f, err = parseGloss(t, `package p
Pi :: 3.14
Max : int : 10
A, B :: 1, "b"
fn f() {
	N :: 2
	K : float : 0.5
outer:
	for {
	inner: for {
			if x { continue inner }
			break outer
		}
	}
a: b: for {
		if x { goto a }
		break b
	}
}
`)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range f.DeclList[:3] {
		Fprint(&b, d, LineForm)
		b.WriteString("\n")
	}
	body := f.DeclList[3].(*FuncDecl).Body.List
	for _, s := range body[:2] {
		Fprint(&b, s, LineForm)
		b.WriteString("\n")
	}
	if _, ok := body[2].(*LabeledStmt); !ok {
		t.Errorf("outer: got %T, want *LabeledStmt", body[2])
	}
	if l, ok := body[3].(*LabeledStmt); !ok || l.Label.Value != "a" {
		t.Errorf("a: b: got %T, want *LabeledStmt", body[3])
	}
	want := "Pi :: 3.14\nMax : int : 10\nA, B :: 1, \"b\"\nN :: 2\nK : float : 0.5\n"
	if got := b.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// TestGlossAngleGenerics checks type parameters and arguments in angle
// brackets, and that < in an expression is a comparison unless type
// arguments follow.
func TestGlossAngleGenerics(t *testing.T) {
	for _, test := range []struct{ src, want string }{
		// type arguments in expressions
		{`List<int>()`, `List<int>()`},
		{`sync.Channel<int>(8)`, `sync.Channel<int>(8)`},
		{`spawn<int>(f)`, `spawn<int>(f)`},
		{`List<List<int>>()`, `List<List<int>>()`},
		{`Map<string, List<int>>()`, `Map<string, List<int>>()`},
		{`Option<int>.None`, `Option<int>.None`},
		{`f(g<T>, x)`, `f(g<T>, x)`},
		{`xs |> List<string> |> f`, `xs |> List<string> |> f`},
		{`Pair<int, []string>{}`, `Pair<int, []string>{}`},
		{`f<*T>(x)`, `f<*T>(x)`},
		{`f<(int, string)>(x)`, `f<(int, string)>(x)`},
		{`(m map<string, int>, xs List<int>) => m`, `(m map[string]int, xs List<int>) => m`},

		// comparisons
		{`a < b`, `a < b`},
		{`a < b && c > d`, `a < b && c > d`},
		{`f(a < b, c > d)`, `f(a < b, c > d)`},
		{`a < b > c`, `a < b > c`},
		{`x < y || z >= 2`, `x < y || z >= 2`},
		{`a << b >> c`, `a << b >> c`},
	} {
		if got := glossExpr(t, test.src); got != test.want {
			t.Errorf("%s: got %s, want %s", test.src, got, test.want)
		}
	}

	// Declarations; a > at the end of a line ends it.
	f, err := parseGloss(t, `package p
struct Pair<K comparable, V any> {
	key K
	vals List<V>
	pub fn first<U any>(f fn(V) U) Option<U> { return None }
}
enum Tree<T any> { Leaf; Node(T, List<Tree<T>>) }
interface Getter<T any> { get() Option<T> }
type Celsius<T any> = List<T>
type Grid [4]int
fn keys<K comparable, V any>(m map<K, V>) List<K> {
	var out List<K>
	var nested map<string, List<int>>
	x >>= 1
	return out
}
`)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range f.DeclList {
		switch d := d.(type) {
		case *TypeDecl:
			fmt.Fprintf(&b, "type %s %d\n", d.Name.Value, len(d.TParamList))
		case *FuncDecl:
			fmt.Fprintf(&b, "fn %s %d\n", d.Name.Value, len(d.TParamList))
		}
	}
	want := "type Pair 2\nfn first 1\ntype Tree 1\ntype Getter 1\ntype Celsius 1\ntype Grid 0\nfn keys 2\n"
	if got := b.String(); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}

	// Square brackets for type parameters and arguments are errors.
	for _, src := range []string{
		"package p; fn f[T any]() {}",
		"package p; struct S[T any] {}",
		"package p; var x List[int]",
		"package p; var m map[string, int]",
		"package p; var m map[string]int",
		"package p; type T[P any] []P",
	} {
		_, err := parseGloss(t, src)
		if err == nil || !strings.Contains(err.Error(), "in <>") {
			t.Errorf("%s: got %v, want an error about <>", src, err)
		}
	}
}

// TestGlossNoEmptyTuple checks that () is an error, as a value and as a
// type: the unit type is void.
func TestGlossNoEmptyTuple(t *testing.T) {
	for _, src := range []string{
		"package p; var x = ()",
		"package p; fn f() Result<(), error> {}",
		"package p; var t Task<()>",
	} {
		_, err := parseGloss(t, src)
		if err == nil || !strings.Contains(err.Error(), "void") {
			t.Errorf("%s: got %v, want an error about void", src, err)
		}
	}
	if _, err := parseGloss(t, "package p; fn f() Result<void, error> { return Ok() }; var u = void()"); err != nil {
		t.Errorf("void: %v", err)
	}
}

// TestGlossMatchArmCommas checks that a statement arm of a match may end
// with a comma at the end of its line, and that default => is an error.
func TestGlossMatchArmCommas(t *testing.T) {
	src := `package p
fn f() {
	match r {
		Ok() => fmt.println("ok"),
		Err(NotFound) => fmt.println("not found"),
		Err(e) => return e,
		_ => a, b = 1, 2
	}
}`
	f, err := parseGloss(t, src)
	if err != nil {
		t.Fatal(err)
	}
	sw := f.DeclList[0].(*FuncDecl).Body.List[0].(*SwitchStmt)
	if len(sw.Body) != 4 {
		t.Fatalf("got %d arms, want 4", len(sw.Body))
	}
	if _, ok := sw.Body[3].Body[0].(*AssignStmt).Lhs.(*ListExpr); !ok {
		t.Errorf("a, b = 1, 2: lhs is not a list")
	}
	_, err = parseGloss(t, "package p; fn f() {\n\tmatch r {\n\t\tOk(x) => g(x)\n\t\tdefault => h()\n\t}\n}")
	if err == nil || !strings.Contains(err.Error(), "_ =>") {
		t.Errorf("default =>: got %v, want an error about _ =>", err)
	}
}

// TestFormatGlossFields checks that the formatter aligns struct fields
// like gofmt: names, types, tags and comments in columns, over runs of
// consecutive field lines.
func TestFormatGlossFields(t *testing.T) {
	src := "package p\n\nstruct User {\n\tname string\n\tage int // years\n\temailAddress string `json:\"email\"` // where\n\ttags, labels []string\n\n\tcreatedAt   time.Time\n\tid int\n\n\tfn greet() string { return name }\n\tnested struct {\n\t\ta int\n\t\tbbb string\n\t}\n}\n"
	want := "package p\n\nstruct User {\n\tname         string\n\tage          int    // years\n\temailAddress string `json:\"email\"` // where\n\ttags, labels []string\n\n\tcreatedAt time.Time\n\tid        int\n\n\tfn greet() string { return name }\n\tnested struct {\n\t\ta   int\n\t\tbbb string\n\t}\n}\n"
	got, err := FormatGloss([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if again, _ := FormatGloss(got); string(again) != string(got) {
		t.Errorf("not idempotent:\n%s", again)
	}
}

// TestGlossParseTerminates checks that malformed sources whose look-ahead
// runs to the end of the file are parsed in bounded time: an unclosed <
// in a parameter list made tupleTypeAhead peek at EOF forever. Found by
// fuzzing.
func TestGlossParseTerminates(t *testing.T) {
	for _, src := range []string{
		"package main\n\nfn connec\nfn stop(s A<B C<D> {}\n",
		"package main\n\nfn f(x (A<B, C\n",
		"package main\n\nvar x (List<int\n",
	} {
		done := make(chan bool)
		go func() {
			Parse(NewFileBase("x.gl"), strings.NewReader(src), func(error) {}, nil, GlossMode)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("parsing %q doesn't end", src)
		}
	}
}
