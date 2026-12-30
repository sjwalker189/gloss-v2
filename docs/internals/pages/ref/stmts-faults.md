title: What the compiler does wrongly in statements
tab: Faults in statements
chapter: R.5
place: 8
need: Reference. Whoever compares a checker with the compiler of today needs the list, since the pseudocode of these chapters does what is right.
search: Programs that the Gloss compiler of today accepts and should not, or refuses and should not, in functions, loops, blocks as values, definite assignment, narrowing and the order of initialization. Some return what nobody has set, some follow a pointer to nothing.

The pseudocode of the pages on [statements](../stmts/functions.md), [values of blocks](../stmts/values.md) and [flow](../stmts/narrowing.md) does what is right. The compiler of today does something else for the programs of this page. Each table is held to both, so a row fails as soon as the compiler is put right. A message that is cut short ends with …

Many of these faults let a program run into something that is not there. Functions made at random that the pseudocode accepts never do, and it refuses no function of the tree. So the right rules cost nothing but their writing.

## The end of a body

The end of each of these bodies is reached, unless the last call stops the program, and the function gives no result there:

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn next() ?int { None } fn f() int { for val Some(x) = next() { return x; } }` | accepted | `missing return` |
| `fn f(c: bool) int { for { val y = if c { break; } else { 3 }; _ = y; } }` | accepted | `missing return` |
| `fn f(n: int) int { for { val y = match n { 9 => break, _ => 3 }; _ = y; } }` | accepted | `missing return` |
| `fn f(c: bool) int { for { L: { if c { break; } } } }` | accepted | `missing return` |
| `fn todos(n: int) {} fn f(n: int) int { todos(n); }` | accepted | `missing return` |
| `fn f() int { val panic = (s: string) => {}; panic("x"); }` | accepted | `missing return` |
| `struct O { n: int } impl O { fn exit(self, n: int) {} } fn f() int { val os = O(n: 1); os.exit(1); }` | accepted | `missing return` |

- **`for val` counts as a loop without a condition.** Such a function returns 0, or a pointer that is `nil`, as soon as the pattern does not match.
- **The compiler looks for the `break` in the statements of the loop only**, and not in operands or below a label.
- **It compares the text of a statement with `panic(`, `todo` and `os.exit(`.** Behind such a call the back end stops the program with "unreachable", so here nothing false is returned.

The other way round it is too strict in one case. An arm that ends in `return` and has a `break` of an outer loop before it does not count as left.

## Loops, yield, and functions without a name

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn g() fn(fn(int, string) bool) { yield "a", 1; }` | accepted | `cannot use "a" (untyped string constant) as int value in yield` `cannot use 1 (untyped int constant) as string value in yield` |
| `fn main() { val z = loop { defer { break 4; } break 3; }; _ = z; }` | accepted | `break with a value is only allowed in a loop used as a value (val x = loop { ... })` |
| `fn main() { val z = loop { defer { break; } break 3; }; _ = z; }` | `break without a value from a loop with one: break value` `break is not in a loop` | `break is not in a loop` |
| `fn f() int { defer { return 5; } return 1; }` | accepted | `too many return values: want 0` |
| `fn f() int { defer { return; } return 1; }` | `not enough return values: want 1` | accepted |
| `fn g() Iterator<int> { defer { yield 7; } yield 1; }` | accepted | `yield gives the next value of an iterator: it …` |
| `fn main() { val z = loop { val f = (x: int) => if x > 1 { break 1; } else { 2 }; _ = f; break 3; }; _ = z; }` | accepted | `break with a value is only allowed in a …` |

The first is refused by the back end only, with the older words "cannot convert". Behind the second, the fourth, the sixth and the last the front end stops with an internal error. The cause of the second and the third is that `here.loops` is not emptied for the block of a `defer`, and that of the last is the same for an arrow function without a block.

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn main() { val f = fn(x: int) int { if x > 0 { return 1; } }; _ = f; }` | accepted | `missing return` |
| `fn main() { val f: fn() Iterator<int> = () => { yield 1; }; _ = f; }` | `missing return` | accepted |
| `var f = () => { val z = 1; };` | accepted | `declared and not used: z` |

The first is accepted by the checker only: the back end stops with an internal error. In the second the message for a `yield` in an arrow function gives an advice that does not help, for the compiler does not see that the function is a generator. And of an arrow function that stands outside of every function, the names are never asked about at the end, and neither are [the variables without a value](#variables-without-a-value).

## Declarations and assignments

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn main() { var a, b: *int; _ = (a, b); }` | accepted | `*int has no zero value: give a a value` `*int has no zero value: give b a value` |
| `fn main() { val n = 1; var a, b: *int = &n; _ = (a, b); }` | accepted | `assignment mismatch: 2 variables but 1 values` |
| `fn main() { var a, b = 1, 2; a, b = 5; _ = (a, b); }` | accepted | `assignment mismatch: 2 variables but 1 values` |
| `fn main() { val m = {"a": 1}; var v = ""; var ok = 2; v, ok = m["a"]; _ = (v, ok); }` | accepted | `cannot use value of type int as string value in assignment` `cannot use value of type bool as int value in assignment` |

## Arms without a value

The compiler [puts nothing aside](../stmts/values.md#a-branch). If one arm gives a value, the arms that give none pass in silence:

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `struct P { n: int } fn save() {} fn f(n: int) *P { match n { 1 => &P(n: 1), _ => { save(); } } }` | accepted | `this block has no value: the match arm's value is the last expression of each of its blocks, without a ;` |
| `fn save() {} fn f(n: int) int { val z = match n { 1 => 1, _ => save() }; z }` | accepted | `save() (no value) used as the match arm's value` |
| `fn save() {} fn f(n: int) *int { match n { 1 => &n, _ => if n > 3 { save(); } } }` | accepted | `if n > 3 { save(); } (no value) used as the match arm's value` |
| `fn save() {} fn main() { val f = (c: bool) => { if c { 1 } else { save(); } }; _ = f; }` | accepted | `missing return` |
| `fn main() { val c = true; L: for c { val z = loop { if c { break L; } break 3; }; _ = z; } }` | `break without a value from a loop with one: break value` | accepted |

The first three are holes. The function in the first row returns a pointer that nobody has set, and its caller crashes. Run it with `f(2).n`.

## Variables without a value

In each of these programs `r` is read without a value, and it reads as `Ok(0)`:

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn next() ?int { None } fn f() Result<int, string> { var r: Result<int, string>; for val Some(x) = next() { _ = x; } r }` | accepted | `r may be read before it is assigned: …` |
| `fn f(c: bool) Result<int, string> { var r: Result<int, string>; for { L: { if c { break; } } r = Ok(1); break; } r }` | accepted | `r may be read before it is assigned: …` |
| `fn f(n: int) Result<int, string> { var r: Result<int, string>; for { val y = match n { 9 => break, _ => 3 }; _ = y; r = Ok(1); break; } r }` | accepted | `r may be read before it is assigned: …` |
| `fn f(n: int) Result<int, string> { var r: Result<int, string>; L: match n { 1 => { break L; }, _ => { r = Ok(1); } } r }` | accepted | `r may be read before it is assigned: …` |
| `fn f() Result<int, string> { var r: Result<int, string>; val x = loop { break r; }; x }` | accepted | `r may be read before it is assigned: …` |
| `var f = () => { var r: Result<int, string>; r };` | accepted | `r may be read before it is assigned: …` |
| `fn show(r: Result<int, string>) {} fn f(c: bool) { var r: Result<int, string>; if show(r); c { } }` | accepted | `r may be read before it is assigned: …` |
| `fn show(r: Result<int, string>) {} fn f(c: bool) { var r: Result<int, string>; for show(r); c; { } }` | accepted | `r may be read before it is assigned: …` |
| `fn f() (r: Result<int, string>) { return; }` | accepted | `named result r: Result<int, string> has no zero value` |
| `fn main() { val f: fn() (p: *int) = () => { return; }; _ = f; }` | accepted | `not enough return values: want 1` |

1. `for val` is taken for [a loop without a condition](#the-end-of-a-body), left by `break` only.
2. A `break` without a label is counted for the innermost record. Below a label that is the label's, and the loop never hears of it.
3. A `break` that is the arm of a `match` in an operand is not seen as a statement.
4. A label is followed only if a block stands behind it.
5. The value of `break r` is not looked at.
6. Nobody goes through an arrow function that stands outside of every function.
7. (And 8.) What stands before the first `;` of a head is not looked at, if it is an expression.
9. A result with a name counts as set from the start.
10. The names that a function type gives its results let an arrow function say `return` alone. It has no variables of these names, and gives a pointer to nothing.

One more needs more room than a row has: of 65 variables like `r` in one function, the last is not followed.

## Pointers to nothing

The compiler of today ends narrowing in fewer places. Each of these programs is accepted, and follows a pointer that is `nil`:

{{check stmts-crashes}}
| Program | What it misses |
| --- | --- |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val q = &p; if p != None { *q = None; _ = p.v; } }` | the address of `p` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); if p != None && { p = None; true } { _ = p.v; } }` | an assignment in the condition |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); if a.next != None { a \|> cut; _ = a.next.v; } }` | a call by `\|>` |
| `` fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); val w = W(n: a); if a.next != None { val s = `${w}`; _ = (s, a.next.v); } } `` | the method `string` in a template |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); val w = W(n: a); if a.next != None { echo w; _ = a.next.v; } }` | the same in `echo` |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); val w = W(n: a); if a.next != None { val z = echo w; _ = (z, a.next.v); } }` | and in an `echo` that is a value |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); for x in gives(a) { a.next = None; _ = x; } }` | what runs at a `yield` in `gives` |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); val it = cuts(a); var t = 0; if a.next != None { for x in it { t += x + a.next.v; } } }` | what an iterator does |
| `fn main() { G = Some(&N(v: 1)); if G != None { drop(); _ = G.v; } }` | that every function reaches `G` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var g = () => {}; for i in 2 { if p != None { g(); _ = p.v; } g = () => { p = None; }; } }` | a function further down in the loop |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val f = () => { if p != None { val g = () => { p = None; }; g(); _ = p.v; } }; f(); }` | a function inside a function |
| `fn main() { var p: ?*N = Some(&N(v: 1)); if p != None { defer { _ = p.v; } p = None; } }` | that a `defer` runs later |
| `fn at(p: ?*N) int { if p == None { for { L: { break; } } } return p.v; } fn main() { _ = at(None); }` | [the `break` below a label](#the-end-of-a-body) |
| `fn past(p: ?*N, c: bool) int { if c { } else if p == None { return 0; } return p.v; } fn main() { _ = past(None, true); }` | that `c` goes around the guard |
| `fn arm(p: ?*N, n: int) int { match n { 1 => if p == None { return 0; }, _ => {} } return p.v; } fn main() { _ = arm(None, 2); }` | that another arm does |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val g = () => { (p) = None; }; if p != None { g(); _ = p.v; } }` | parentheses around a target |
| `fn main() { var p: ?*N = Some(&N(v: 1)); if p != None { val z: **N = &(p); p = None; _ = (*z).v; } }` | parentheses behind `&` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var g = () => {}; val f = () => { if p != None { g(); _ = p.v; } }; g = () => { p = None; }; f(); }` | that `g` is another function by the time `f` runs |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var g = () => {}; defer { if p != None { g(); _ = p.v; } } g = () => { p = None; }; }` | the same for a `defer` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val it = (y: fn(int) bool) => { if p != None { _ = y(1); _ = p.v; } }; for x in it { p = None; _ = x; } }` | that the body of a loop is a function |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var keep = (n: int) => true; val it = (y: fn(int) bool) => { keep = y; }; for x in it { p = None; _ = x; } if p != None { _ = keep(1); _ = p.v; } }` | that it can be kept, and run when the loop is over |
| `fn main() { G = Some(&N(v: 1)); if G != None { _ = D(); _ = G.v; } }` | the default value of a field |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val g = () => { p.wipe(); }; if p != None { g(); _ = p.v; } }` | a method with `&self` on an `Option` |
| `fn main() { var u: *N \| string = &N(v: 1); val g = () => { u = "s"; true }; if u is *N && g() { val q: *N = u; _ = q.v; } }` | that a union can change between the test and the copy |
| `fn make() { var p: ?*N = Some(&N(v: 1)); work.send(() => { if p != None { ready.send(1); _ = pass.receive(); _ = p.v; } }); _ = ready.receive(); p = None; pass.send(1); } fn main() { _ = sync.spawnVoid(make); if val Some(f) = work.receive() { f(); } }` | that a function can wait in another task |
| `fn main() { G = Some(&N(v: 1)); _ = sync.spawnVoid(() => { ready.send(0); drop(); ready.send(1); }); if G != None { for v in ready { if v == 1 { _ = G.v; } } } }` | that another task runs while a loop waits for a channel |

`N` has the fields `v: int` and `next: ?*N`, and `G` is a variable of the package. `ready`, `pass` and `work` are channels. The others do harm, as their names say:

{{code docs/internals/running/stmtscrash.gl cut}}

{{code docs/internals/running/stmtscrash.gl cuts}}

{{code docs/internals/running/stmtscrash.gl gives}}

`W` holds the node `n`, and its method `string` calls `cut(self.n)`. `drop()` sets `G` to `None`, and so does making a `D`.

One more is accepted by the checker only, for behind it the compiler stops with an internal error:

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `struct N { v: int } fn f(p: ?*N) int { L: if p == None { break L; } return p.v; }` | accepted | `p.v undefined …` |

## Refused though right

The other side of the same rule. What one branch ends stays ended in the next, a guard has to be an `if` without an else, and a test that is needless is an error:

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `struct N { v: int, next: ?*N } fn save() {} fn f(a: *N) int { if a.next == None { return 0; } if a.v > 1 { save(); return 1; } return a.next.v; }` | `a.next.v undefined …` | accepted |
| `struct N { v: int, next: ?*N } fn save() {} fn f(a: *N, c: bool) int { if a.next != None { if c { save(); } else { return a.next.v; } } return 0; }` | `a.next.v undefined …` | accepted |
| `struct N { v: int } fn c() bool { true } fn f(p: ?*N) int { if p != None { _ = c(); } else { return 0; } return p.v; }` | `p.v undefined …` | accepted |
| `struct N { v: int } fn f(p: ?*N) int { if !(p == None) { return p.v; } return 0; }` | `p.v undefined …` | accepted |
| `struct N { v: int, next: ?*N } fn c() bool { true } fn f(a: *N) int { if c() && a.next != None { return a.next.v; } return 0; }` | `a.next.v undefined …` | accepted |
| `struct N { v: int } fn mk() ?*N { None } fn f(q: ?*N) int { var p = q; for p == None { p = mk(); } return p.v; }` | `p.v undefined …` | accepted |
| `struct N { v: int } fn f(p: ?*N, n: int) int { match n { 1 if p != None => p.v, _ => 0 } }` | `p.v undefined …` | accepted |
| `struct N { v: int } fn f(p: ?*N) int { if p != None { if p != None { return p.v; } } return 0; }` | `undefined: None` | accepted |
| `struct N { v: int } fn f(q: ?*N) int { var p = q; if p != None { (p) = None; } return 0; }` | `undefined: None` | accepted |
| `fn c() bool { true } fn save() {} fn f() Result<int, string> { var r: Result<int, string>; for { L: { if c() { break L; } save(); } r = Ok(1); break; } r }` | `r may be read before it is assigned: …` | accepted |

In the last row `break L` was counted for the loop around `L` as well.

## Variables that are set too late

There is more that the compiler of today does not see, and could:

{{check stmts-unset}}
| Program | What is read as 0 |
| --- | --- |
| `var a = f(); var b = say(10); fn f(n: int = b) int { n }` | `b` in a default value |
| `struct S { n: int = b } var a = S().n; var b = say(10);` | `b` in the default value of a field |
| `struct G<T> { x: T } impl G<T> { fn m(self) int { b } } var a = G<int>(x: 1).m(); var b = say(10);` | `b` in a method of a generic type |
| `interface I { fn k(self) int { b } } struct S { n: int } impl I for S {} var a = S(n: 1).k(); var b = say(10);` | `b` in a method that a type got from an interface |
| `interface I { fn k(self) int; } struct S { n: int } impl I for S { fn k(self) int { b } } fn g<T I>(t: T) int { t.k() } var a = g(S(n: 1)); var b = say(10);` | `b` in a method of a type argument |

In all five `a` becomes 0. With a pointer in the place of the `int` the program stops. `say` prints its argument and returns it, for a reason: if the value of `b` were a plain 10, the back end would [[put it into the file => 3.27]], and `b` would have it before anything runs. So the same mistake shows or hides by the form of another line.

## Behind the checker

Six faults showed up beside these, in later stages. The checker is right to accept the programs.

```run | Operands are evaluated from left to right, says the language. `p.v` is 1 when its turn comes, so the program should print 2.
cat >x.gl <<'END'
import std.fmt;

struct N {
	v: int,
}

fn grow(n: *N) int {
	n.v = 10;
	return 1;
}

fn main() {
	val p = &N(v: 1);
	fmt.println(p.v + grow(p));
}
END
gloss run x.gl
```

```output
11
```

- `a.next.v + grow(a)` follows a pointer to nothing for this reason, if `grow` cuts the list.
- `match n { 1 if { save(); c } => … }`, a guard with a block, stops the compiler with an internal error, "an expression not written yet". So does `if true && { save(); p == None } && q != None { }`, with "bad conversion to untyped", and `if u is *N && (c && { use(u.v); true }) { }`, with an index out of range.
- `L: if c { break L; }` stops it too. In front of a block, a loop or a `match` the label works.
- `var a, b = same((1, 2));` of a package, with a generic `same`, is refused by the back end: "assignment mismatch: 2 variables but same returns 1 value".
- The body of a loop over a function runs again if that function calls it once more, also while it is running, and when the loop is over. Go stops such a program with a panic. The rules of these pages [allow for it](../stmts/losing.md#functions-and-defer).
- `if u is int { u = 5; }` changes only [the copy](../stmts/narrowing.md#a-member-of-a-union), which is no fault of the checker's steps, and still hardly what the author wants.

```run | A panic is recovered, and the function has no result to return. It should panic again.
cat >y.gl <<'END'
import std.fmt;

struct N {
	v: int,
}

fn made() *N {
	defer {
		_ = recover();
	}
	panic("no");
}

fn main() {
	defer {
		fmt.println(recover());
	}
	fmt.println(made().v);
}
END
gloss run y.gl
```

```output
runtime error: invalid memory address or nil pointer dereference
```
