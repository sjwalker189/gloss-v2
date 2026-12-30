title: What the compiler does wrongly in statements
tab: Faults in statements
chapter: R.5
place: 5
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

The first is refused by the back end only, with the older words "cannot convert". Behind the second the front end stops with an internal error. The cause of the second and the third is that `here.loops` is not emptied for the block of a `defer`.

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

1. `for val` is taken for [a loop without a condition](#the-end-of-a-body), left by `break` only.
2. A `break` without a label is counted for the innermost record. Below a label that is the label's, and the loop never hears of it.
3. A `break` that is the arm of a `match` in an operand is not seen as a statement.
4. A label is followed only if a block stands behind it.
5. The value of `break r` is not looked at.
6. Nobody goes through an arrow function that stands outside of every function.

A seventh needs more room than a row has: of 65 variables like `r` in one function, the last is not followed.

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
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); for x in gives(a) { a.next = None; _ = x; } }` | what runs at a `yield` in `gives` |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); val it = cuts(a); var t = 0; if a.next != None { for x in it { t += x + a.next.v; } } }` | what an iterator does |
| `fn main() { G = Some(&N(v: 1)); if G != None { drop(); _ = G.v; } }` | that every function reaches `G` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var g = () => {}; for i in 2 { if p != None { g(); _ = p.v; } g = () => { p = None; }; } }` | a function further down in the loop |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val f = () => { if p != None { val g = () => { p = None; }; g(); _ = p.v; } }; f(); }` | a function inside a function |
| `fn main() { var p: ?*N = Some(&N(v: 1)); if p != None { defer { _ = p.v; } p = None; } }` | that a `defer` runs later |
| `fn at(p: ?*N) int { if p == None { for { L: { break; } } } return p.v; } fn main() { _ = at(None); }` | [the `break` below a label](#the-end-of-a-body) |

`N` has the fields `v: int` and `next: ?*N`, and `G` is a variable of the package. The others do harm, as their names say:

{{code docs/internals/running/stmtscrash.gl cut}}

{{code docs/internals/running/stmtscrash.gl cuts}}

{{code docs/internals/running/stmtscrash.gl gives}}

`W` holds the node `n`, and its method `string` calls `cut(self.n)`. `drop()` sets `G` to `None`.

## Variables that are set too late

There is more that the compiler of today does not see, and could:

{{check stmts-unset}}
| Program | What is read as 0 |
| --- | --- |
| `var a = f(); var b = say(10); fn f(n: int = b) int { n }` | `b` in a default value |
| `struct S { n: int = b } var a = S().n; var b = say(10);` | `b` in the default value of a field |
| `struct G<T> { x: T } impl G<T> { fn m(self) int { b } } var a = G<int>(x: 1).m(); var b = say(10);` | `b` in a method of a generic type |
| `interface I { fn k(self) int { b } } struct S { n: int } impl I for S {} var a = S(n: 1).k(); var b = say(10);` | `b` in a method that a type got from an interface |

In all four `a` becomes 0. With a pointer in the place of the `int` the program stops. `say` prints its argument and returns it, for a reason: if the value of `b` were a plain 10, the back end would [[put it into the file => 3.27]], and `b` would have it before anything runs. So the same mistake shows or hides by the form of another line.

## Behind the checker

Four faults showed up beside these, in later stages. The checker is right to accept the programs.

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
- `L: if c { break L; }` stops the compiler with an internal error. In front of a block, a loop or a `match` the label works.
- `var a, b = same((1, 2));` of a package, with a generic `same`, is refused by the back end: "assignment mismatch: 2 variables but same returns 1 value".
- `if u is int { u = 5; }` changes only [the copy](../stmts/narrowing.md#a-member-of-a-union), which is no fault of the checker's steps, and still hardly what the author wants.
