title: Faults with calls, and how to test
tab: Testing calls
chapter: 2.12
place: 4
need: Required for whoever compares a rebuild with the compiler.
search: What the Gloss compiler of today does wrongly with calls, construction, builtins, inference and pipelines, each with a program, what it says and what is right, and how to test your own checker of calls against the compiler's record of types and instances.

The pseudocode of these two chapters does what is right. The compiler of today does something else in the places below, so a comparison finds these differences and should find no others.

## What the compiler does wrongly

{{check callsch-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `val hs = [greet]; _ = hs[0]("a");` | accepted | `not enough arguments in call to hs[0]: have 1, want 3` |
| `_ = maybe(1);` | accepted | `cannot call Option<fn(int) int>: not a function` |
| `home()();` | `cannot call invalid type: not a function` | `home() has no value` |
| `import std.sync; fn g(c: bool) { val t = sync.spawn(() => { if c { return 1; } 2 }); _ = t; }` | `cannot use 2 (untyped int constant) as void value in return statement` | accepted |
| `_ = sum(1, xs... );` | `cannot use xs... (variable of type List<int>) as int value in argument to sum` | accepted |
| `_ = add(...t, 3);` | accepted | `too many arguments in call: want 2` |
| `_ = add(triple());` | `not enough arguments in call: have 3, want 2` | `too many arguments in call: want 2` |
| `_ = both(b: 1, a: "a");` | `cannot use 1 (untyped int constant) as string value in argument to both` `cannot use "a" (untyped string constant) as int value in argument to both` | accepted |
| `_ = each(f: x => x + 1, xs: xs);` | `cannot infer T from the arguments: write the type arguments` | accepted |
| `_ = same(:x); val x = 1;` | `undefined: x` | `undefined: x` |
| `_ = all(1, w);` | `cannot use w (variable of type i64) as int value in argument to all` | accepted |
| `_ = far<int, int, int>(...t);` | accepted | accepted |
| `_ = size(1);` | accepted | `cannot infer E: nothing here says what it is; write the type arguments` |
| `_ = back<int>(1);` | accepted | `cannot infer B: nothing here says what it is; write the type arguments` |
| `blank(x => 1);` | accepted | `cannot infer T from the arguments: write the type arguments` |
| `val z: fn(List<int>) int = size; _ = z;` | `cannot infer E from fn(List<int>) int: write the type arguments` | accepted |
| `_ = Ok<int, string, bool>(1);` | accepted | `3 type arguments for 2 type parameters` |
| `struct box<T any> { v: T } fn g() { _ = box<int, int>(1); }` | accepted | `box takes 1 type argument, not 2` |
| `_ = Single(one);` | `cannot use one (variable of type One) as int value in argument` | accepted |
| `_ = Point(x: 1, x: 2);` | accepted | `duplicate field x` |
| `_ = Box(nil);` | accepted | `nil doesn't say what T is: write the type arguments` |
| `import std.crypto.tls; struct P { s: tls.SessionStore } fn g() { _ = P(); }` | accepted | `missing field s: tls.SessionStore is opaque: only package tls can make one, so it has no zero value here` |
| `_ = add(Point("a", 1).x, 2);` | `cannot use "a" (untyped string constant) as f64 value in argument to add` `cannot use Point("a", 1).x (value of type f64) as int value in argument to add` | `cannot use "a" (untyped string constant) as f64 value in argument` `cannot use Point("a", 1).x (value of type f64) as int value in argument to add` |
| `_ = sync.Channel<int>(1, 2);` | accepted | `too many arguments in call: have 2, want 1` |
| `_ = Array(xs);` | `Array needs type arguments: Array<T, N>` `cannot convert List<int> to Array<T, _>` | `Array needs type arguments: Array<T, N>` |
| `fn f<T ~u16 \| ~u8>() T { T(300) }` | accepted | `cannot convert 300 to T: overflows T` |
| `_ = append(xs, ...word);` | accepted | `cannot use ...word (variable of type string) as List<int> value in append` |
| `_ = copy(xs, two);` | accepted | `copy takes a list of int to copy from: two (variable of type L) is not one` |
| `_ = make(xs, 3);` | accepted | `make takes the type of a list or a map, and xs is not one` |
| `_ = make(L, 3);` | accepted | `make takes the type of a list or a map, and L is not one` |
| `_ = matches(b, 300);` | accepted | `cannot use 300 (300 overflows u8) as u8 value in argument to matches` |
| `val z: int = max(1 << n, 2.5); _ = z;` | accepted | `cannot use max(1 << n, 2.5) (value of type f64) as int value in declaration` |
| `_ = 300 \|> small;` | accepted | `cannot use 300 (300 overflows u8) as u8 value in pipeline` |
| `_ = xs \|> run;` | `cannot use value of type List<int> as Iterator<int> value in pipeline` | accepted |
| `_ = 3 \|> add(_, _);` | accepted | `cannot use _ as a value` |
| `_ = 1 \|> most(w);` | `cannot use w (variable of type i64) as int value in argument` | accepted |
| `_ = 3 \|> sum(1, 2, 3);` | `cannot use 1 (untyped int constant) as List<int> value in argument` | accepted |
| `val h = greet; _ = "a" \|> h;` | accepted | `not enough arguments in pipeline into h: have 1 with the value piped, want 3` |

What becomes of those that are accepted:

- **A constant that does not fit is changed.** `300 |> small` passes 44, `T(300)` is 44 for a `u8`, and `max(1 << n, 2.5)` is 2.
- **The compiler stops** with "internal compiler error" or with a message of the back end: for a default of a function in a list, a call of an `Option`, one argument too many after a tuple, a type parameter that is left over, `Box(nil)`, a string spread into an `int` list, a second size of a channel, and the wrong `make` and `copy`. The program is refused in the end, with words that do not help.
- **The rest runs**, and does something. `Point(x: 1, x: 2)` takes the last. `P()` makes the opaque value that its package wanted to make alone.

Two faults have no row, for a message cannot show them. In `add(1, "a")` within the arguments of another call the place is named rightly, but a field's message names the call around it, as the row with `Point("a", 1)` shows; the same is so for arguments in a pipeline. And after a mistake in the type arguments, the arguments are looked at once more with types of other parameters, which can add a second message.

## How to test your own

Compare three things with [the record of the compiler](../operands/messages.md#how-to-test-your-own): the operand of each node, the conversions, and the table `Info.instances`, which has the type arguments by the node of the call. The types of all nodes for the running program:

{{dump types :: 129     match s :: 184     w * h +2 | r * r | The calls of `main` are in the same list. An instance shows in the type of a call.}}

Five sorts of input find most mistakes:

1. **Real packages.** Everything is right in them, and nearly every call of a method is generic. A wrong type argument shows at once, as the type of the call.
2. **Each function with each form of arguments**: in order, by name, with a spread tuple, a spread list, the results of a call, with one too many and one too few. A function with defaults, one with a variadic parameter and one with type parameters each need all of them.
3. **Two candidates for each type parameter**, in both orders: `most(1, w)` and `most(w, 1)`, a literal and an expected type, an arrow function before and after the argument that it needs. With one candidate the order cannot be wrong.
4. **Each builtin and each conversion with a value of every type**, a type parameter with two types among them, and constants at the end of each range.
5. **Calls inside calls**, with a mistake in the inner one. The outer one must not add a message about it, unless a type argument is missing for that reason.

The site's check does this. It runs the pseudocode on eleven packages of the tree and on 24,000 calls that are made at random, most of them wrong, and compares operands, constants, conversions, type arguments and messages with the compiler's. For this it changes the pseudocode at the places of the table. Unchanged, it finds nothing wrong in the eleven packages either. Not compared are the statements around the calls, and the bodies of arrow functions are looked at with the types that the pseudocode has found.
