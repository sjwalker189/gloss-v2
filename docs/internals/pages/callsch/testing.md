title: Faults with calls, and how to test
tab: Testing calls
chapter: 2.12
place: 4
need: Required for whoever compares a rebuild with the compiler.
search: What the Gloss compiler of today does wrongly with calls, construction, builtins, inference and pipelines, each with a program, what it says and what is right, and how to test your own checker of calls against the compiler's record of types and instances.

The pseudocode of these two chapters does what is right. The compiler of today does something else in the places below, so a comparison finds these differences. The site's check has found no others.

## What the compiler does wrongly

The tables have a program for each cause, and other programs show the same. The site's check holds both columns: the second is what the compiler says, the third what the pseudocode says. It also takes each cause back by itself and looks whether some row notices.

**Calls.** A function in a list or a tuple keeps the defaults of the one it was. An `Option` can be called without `?.`. What has no value is said to be no function. After some messages the arguments are not looked at, so a variable that is used only there is reported as unused besides. Whether an argument is `xs...` is seen from the last bytes of the call. After a tuple nobody counts what is too much. Whether the function given to `sync.spawn` has a value is asked of its text: the compiler looks for a line that begins with `return `, so neither a last expression counts nor a `return` behind an `if` on one line.

{{check callsch-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `val hs = [greet]; _ = hs[0]("a");` | accepted | `not enough arguments in call to hs[0]: have 1, want 3` |
| `_ = maybe(1);` | accepted | `cannot call Option<fn(int) int>: not a function` |
| `home()();` | `cannot call invalid type: not a function` | `home() has no value` |
| `_ = n(unknown);` | `cannot call int: not a function` | `cannot call int: not a function` `undefined: unknown` |
| `_ = add(1, b: unknown);` | `cannot mix positional and labeled arguments: a call is all positional or all labeled` | `undefined: unknown` `cannot mix positional and labeled arguments: a call is all positional or all labeled` |
| `struct P { x: int } fn g() { _ = zork(:nowhere); }` | `undefined: zork` | `undefined: zork` `undefined: nowhere` |
| `val c = xs.iter(); _ = c((x => x > 0));` | `Iterator<int> is opaque: a generator makes one (a function returning Iterator<int> whose body yields), so it can't be called here: a for loop runs it` `cannot infer the type of the arrow function's parameter: write it` | `Iterator<int> is opaque: a generator makes one (a function returning Iterator<int> whose body yields), so it can't be called here: a for loop runs it` |
| `_ = sum(1, xs... );` | `cannot use xs... (variable of type List<int>) as int value in argument to sum` | accepted |
| `_ = add(...t, 3);` | accepted | `too many arguments in call: want 2` |
| `_ = add(triple());` | `not enough arguments in call: have 3, want 2` | `too many arguments in call: want 2` |
| `val z: sync.Task<int> = sync.spawn(() => { 3 }); _ = z;` | `cannot use sync.spawn(() => { 3 }) (value of type sync.Task<struct {}>) as sync.Task<int> value in declaration` | accepted |

**Inference.** Named arguments are taken in the order in which they are written, `:name` and all variadic arguments but the first say nothing, and those after a spread tuple are taken for earlier ones. The results of a call as arguments do not make the constraints or the expected type speak. A type parameter may be left over. An arrow function in parentheses is taken for an ordinary argument. One that has been looked at is never compared with its parameter.

{{check callsch-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `_ = both(b: 1, a: "a");` | `cannot use 1 (untyped int constant) as string value in argument to both` `cannot use "a" (untyped string constant) as int value in argument to both` | accepted |
| `_ = each(f: x => x + 1, xs: xs);` | `cannot infer the type of the arrow function's parameter: write it` `cannot infer T from the arguments: write the type arguments` | accepted |
| `_ = xs.map(f: x => x);` | `cannot infer U from the arguments: write the type arguments` | accepted |
| `_ = each(:xs, :f);` | `cannot infer T from the arguments: write the type arguments` | accepted |
| `const k = 1; struct Pair<T any> { k: T, w: T } fn g(w: i64) { _ = Pair(:k, :w); }` | `cannot infer the type arguments of Pair: write them, Pair<...>(...)` | accepted |
| `_ = all(1, w);` | `cannot use w (variable of type i64) as int value in argument to all` | accepted |
| `fn three<A, B, C any>(a: A, b: B, c: C) C { c } fn g(t: (int, int)) { _ = three(...t, "a"); }` | `cannot infer C from the arguments: write the type arguments` | accepted |
| `fn rest<A, B any>(a: A, bs: ...B) B { bs[0] } fn two() (int, string) { (1, "a") } fn g() { _ = rest(two()); }` | `cannot infer B from the arguments: write the type arguments` | accepted |
| `fn head<S ~List<E>, E any>(s: S, n: int) E { s[n] } fn two() (List<int>, int) { ([1], 0) } fn g() { val z: int = head(two()); _ = z; }` | `cannot use head(two()) (value of type E) as int value in declaration` | accepted |
| `_ = size(1);` | accepted | `cannot infer E: nothing here says what it is; write the type arguments` |
| `_ = back<int>(1);` | accepted | `cannot infer B: nothing here says what it is; write the type arguments` |
| `_ = Box(nil);` | accepted | `nil doesn't say what T is: write the type arguments` |
| `blank(x => 1);` | accepted | `cannot infer T from the arguments: write the type arguments` |
| `fn two<T, U any>(x: T, f: fn(T, U) int) {} fn g() { two(1, x => 1); }` | accepted | `cannot infer U from the arguments: write the type arguments` |
| `_ = each(xs, (x => x + 1));` | `cannot use x + 1 (value of type int) as struct {} value in arrow function result` | accepted |
| `_ = each(xs, (x => zork));` | `cannot use (x => zork) (value of type fn(x: int)) as fn(int) struct {} value in argument to each` `undefined: zork` | `undefined: zork` |
| `_ = each(xs, (x: string) => "a");` | accepted | `cannot use (x: string) => "a" (value of type fn(x: string) string) as fn(int) string value in argument to each` |
| `_ = each(xs, (x, y) => "a");` | accepted | `cannot use (x, y) => "a" (value of type fn(x: int, y: invalid type) string) as fn(int) string value in argument to each` |
| `_ = most(1, (x: int) => x);` | accepted | `cannot use (x: int) => x (value of type fn(x: int) int) as int value in argument to most` |
| `val z: fn(List<int>) int = size; _ = z;` | `cannot infer E from fn(List<int>) int: write the type arguments` | accepted |
| `_ = xs.filter(both);` | `cannot use both (value of type fn(a: int, b: B) (int, B)) as fn(int) bool value in argument to xs.filter` | `cannot infer B from fn(int) bool: write the type arguments` |
| `_ = Ok<int, string, bool>(1);` | accepted | `3 type arguments for 2 type parameters` |
| `struct box<T any> { v: T } fn g() { _ = box<int, int>(1); }` | accepted | `box takes 1 type argument, not 2` |

**Construction and conversion.**

{{check callsch-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `_ = Single(one);` | `cannot use one (variable of type One) as int value in argument` | accepted |
| `_ = Point(x: 1, x: 2);` | accepted | `duplicate field x` |
| `_ = Point(1, 2, unknown);` | `too many values in Point(...): it has 2 fields` | `undefined: unknown` `too many values in Point(...): it has 2 fields` |
| `_ = int(1, unknown);` | `conversion to int takes one value` | `undefined: unknown` `conversion to int takes one value` |
| `import std.crypto.tls; struct P { s: tls.SessionStore } fn g() { _ = P(); }` | accepted | `missing field s: tls.SessionStore is opaque: only package tls can make one, so it has no zero value here` |
| `import std.crypto.tls; struct In { s: tls.SessionStore } struct P { x: int, a: In } fn g() { _ = P(x: 1); }` | `missing field a: In is opaque: only package tls can make one, so it has no zero value here` | `missing field a: tls.SessionStore is opaque: only package tls can make one, so it has no zero value here` |
| `_ = same(Point("a", 1));` | `cannot use "a" (untyped string constant) as f64 value in argument to same` | `cannot use "a" (untyped string constant) as f64 value in argument` |
| `_ = same(Point(x: "a"));` | `cannot use "a" (untyped string constant) as f64 value in argument to same` | `cannot use "a" (untyped string constant) as f64 value in argument` |
| `_ = sync.Channel<int>(1, 2);` | accepted | `too many arguments in call: have 2, want 1` |
| `val z: string = List(xs); _ = z;` | `cannot use List(xs) (value of type List<int>) as string value in declaration` `write xs, not List(xs): every list has List's methods` | `write xs, not List(xs): every list has List's methods` |
| `_ = Map(n);` | `cannot convert int to Map<K, V>` `write n, not Map(n): every map has Map's methods` | `write n, not Map(n): every map has Map's methods` |
| `_ = Array(xs);` | `Array needs type arguments: Array<T, N>` `cannot convert List<int> to Array<T, _>` | `Array needs type arguments: Array<T, N>` |
| `_ = Option(n);` | `Option needs type arguments: Array<T, N>` `cannot convert int to Option<T>` | `Option needs type arguments: Option<T>` |
| `type Pairs<T any> = List<(T, T)>; fn g(p: Pairs<int>) { _ = Pairs(p); }` | `Pairs needs type arguments: Array<T, N>` | `Pairs needs type arguments: Pairs<T>` |
| `type Row<T any> List<T>; fn g() { _ = Row(1); }` | `cannot convert untyped int to Row<T>` | `cannot infer the type arguments of Row: write them, Row<...>(...)` |
| `fn f<T ~u16 \| ~u8>() T { T(300) }` | accepted | `cannot convert 300 to T: overflows T` |

**Functions of the language.**

{{check callsch-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `_ = append(xs, ...word);` | accepted | `cannot use ...word (variable of type string) as List<int> value in append` |
| `_ = copy(xs, two);` | accepted | `copy takes a list of int to copy from: two (variable of type L) is not one` |
| `_ = make(xs, 3);` | accepted | `make takes the type of a list or a map, and xs is not one` |
| `_ = make(L, 3);` | accepted | `make takes the type of a list or a map, and L is not one` |
| `_ = make(T, 1, 300);` | `too many arguments in call to make: only a list has a capacity (make(List<T>, n, capacity))` | `make takes the type of a list or a map, and T is not one` |
| `_ = make(Zork, 1, 2);` | `undefined: Zork` `too many arguments in call to make: only a list has a capacity (make(List<T>, n, capacity))` | `undefined: Zork` |
| `_ = matches(b, 300);` | accepted | `cannot use 300 (300 overflows u8) as u8 value in argument to matches` |
| `val z: string = max(1 << n, 2.5); _ = z;` | `cannot use max(1 << n, 2.5) (value of type int) as string value in declaration` | `cannot use max(1 << n, 2.5) (value of type f64) as string value in declaration` |
| `_ = unsafe.sizeof(x: n);` | `the arguments of Sizeof have no names: write them in order` | `the arguments of sizeof have no names: write them in order` |
| `_ = unsafe.offsetof(p.zork);` | `unsafe.offsetof takes a field of a struct value, x.f, and p.zork is not one` `p.zork undefined (type Point has no field or method zork)` | `p.zork undefined (type Point has no field or method zork)` |

**Pipelines.** They have a second copy of the matching and the inference, which knows less than the first. It takes the type arguments from the piped value, then from the others, then from the expected type, with constants at once; it compares the piped value by its type alone; it knows no variadic parameter but for the piped value; and it does not ask whether a function is opaque, foreign or in an `Option`. Some texts are other ones as well.

{{check callsch-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `_ = 300 \|> small;` | accepted | `cannot use 300 (300 overflows u8) as u8 value in pipeline` |
| `_ = 2.0 \|> f;` | `cannot use untyped float constant as int value in pipeline` | accepted |
| `_ = "a" \|> f;` | `cannot use untyped string constant as int value in pipeline` | `cannot use "a" (untyped string constant) as int value in pipeline` |
| `_ = 1 \|> add("a");` | `cannot use "a" (untyped string constant) as int value in argument` | `cannot use "a" (untyped string constant) as int value in argument to add` |
| `_ = xs \|> run;` | `cannot use value of type List<int> as Iterator<int> value in pipeline` | accepted |
| `val z: f64 = 1 \|> same; _ = z;` | `cannot use 1 \|> same (value of type int) as f64 value in declaration` | accepted |
| `_ = 1 \|> most(w);` | `cannot use w (variable of type i64) as int value in argument` | accepted |
| `_ = back(1) \|> inside("a");` | `cannot infer T from the arguments: write the type arguments` `cannot infer B: nothing here says what it is; write the type arguments` | `cannot infer B: nothing here says what it is; write the type arguments` |
| `_ = xs \|> each(same);` | accepted | `cannot infer U from the arguments: write the type arguments` |
| `_ = 3 \|> add(_, _);` | accepted | `cannot use _ as a value` |
| `_ = 3 \|> sum(1, 2, 3);` | `cannot use 1 (untyped int constant) as List<int> value in argument` | accepted |
| `_ = "a" \|> sum(1, 2, _);` | `cannot use 2 (untyped int constant) as List<int> value in argument` | `cannot use "a" (untyped string constant) as int value in pipeline` |
| `fn g(a: int, b: int = 2, rest: ...int) int { a + b } fn h() { _ = 1 \|> g; }` | `not enough arguments in pipeline into g: have 1 with the value piped, want 2` | accepted |
| `_ = 1 \|> sum(xs...);` | accepted | `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` |
| `_ = 1 \|> greet(greeting: 2, times: "a");` | `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` `cannot use 2 (untyped int constant) as string value in argument` `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` `cannot use "a" (untyped string constant) as int value in argument` `cannot use untyped int constant as string value in pipeline` | `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` |
| `val h = greet; _ = "a" \|> h;` | accepted | `not enough arguments in pipeline into h: have 1 with the value piped, want 3` |
| `val c = xs.iter(); val g = (x: int) => x > 0; g \|> c;` | accepted | `Iterator<int> is opaque: a generator makes one (a function returning Iterator<int> whose body yields), so it can't be called here: a for loop runs it` |
| `import std.c; import std.unsafe; foreign import libc "system:c"; foreign libc { fn abs(n: c.int) c.int; } fn g(n: c.int) { _ = n \|> abs; }` | accepted | `calling foreign function abs must be inside an unsafe { } block` |
| `_ = 1 \|> near?.mix(x => x);` | `cannot pipe into Option<fn<T>(x: T, f: fn(T) T) T>: not a function` | accepted |
| `_ = near \|> _?.left();` | `cannot use _ as a value` | accepted |
| `val z: Shape = 1.0 \|> .Circle; _ = z;` | `.Circle: no enum type is expected here` | `.Circle is a variant with values, not a function: write .Circle(...), or x => .Circle(x) for a function that makes one` |
| `_ = (() => { home(); }) \|> sync.spawn;` | `cannot use value of type fn() as fn() struct {} value in pipeline` | accepted |
| `_ = unknown \|> add(1);` | `not enough arguments in call to add: have 1, want 2` `undefined: unknown` | `undefined: unknown` |
| `_ = 1 \|> n(unknown);` | `cannot pipe into int: not a function` | `cannot pipe into int: not a function` `undefined: unknown` |
| `_ = 1 \|> fmt;` | `cannot pipe into invalid type: not a function` | `use of package fmt without a selector` |
| `_ = 1 \|> back<int>;` | `cannot infer B: nothing here says what it is; write the call out with its type arguments` | `cannot infer B: nothing here says what it is; write the type arguments` |
| `val z: string = xs \|> List; _ = z;` | `cannot use xs \|> List (value of type List<int>) as string value in declaration` `drop \|> List: every list has List's methods` | `drop \|> List: every list has List's methods` |
| `_ = n \|> Option;` | `drop \|> Option: Option needs type arguments: Array<T, N>` | `cannot infer the type arguments of Option from the value piped: write them, Option<...>` |
| `type Two<T any> (T, int); fn g() { _ = ("a", "b") \|> Two; }` | accepted | `cannot convert ("a", "b") ((string, string)) to Two<string> in pipeline` |

What becomes of the programs that are accepted:

- **A constant that does not fit is changed.** `300 |> small` passes 44, `T(300)` is 44 for a `u8`, `matches(b, 300)` is true for a `b` of 44, and `max(1 << n, 2.5)` is 2.
- **Some stop the compiler**, with "internal compiler error": a default of a function in a variable or a list, a call of an `Option`, one argument too many after a tuple, a type argument too many, `Box(nil)`, `xs...` in a pipeline, an arrow function with too many parameters. A type parameter that is left over does so as soon as the function makes use of it.
- **Some are refused by the back end**, with words that do not help: an arrow function of another type, a string spread into an `int` list, a second size of a channel, a tuple of other types in a generic type. `make(L, 3)`, `copy(xs, two)` and `size(1)` are refused for each type argument for which they mean nothing.
- **The others run.** `Point(x: 1, x: 2)` takes the last `x`. `P()` makes the opaque value that its package wanted to make alone, and `g |> c` calls an opaque function. `make(xs, 3)` takes the type of `xs`. `3 |> add(_, _)` gives 3 to both. `n |> abs` calls a foreign function without an `unsafe` block.

One right program passes the checker and is refused by the back end: `show(pair())` for a `show(v: any, u: int | string)`. The results of a call, and the elements of a spread tuple, have no nodes where the checker could note that an `int` becomes an `int | string` or a `*T` a `?*T`, and the later stage does not make the conversion by itself.

Five differences have no row:

- `T(1)` for a type `T` that is wrong gives a constant of an invalid type. Nobody sees it.
- `unsafe.offsetof(s.memsz)` for a field that is declared as `Memsz` is no constant. Only the packages that keep Go's names may write it so.
- The exchange for `sync.spawn` is made for the method `spawn` of a `Scope` and for `sync.spawn<int>` too, where the other function does not fit.
- After a mistake in the type arguments, the arguments are looked at once more with the types of other parameters, in the order in which they stand. That can add a second message.
- While a call is peeked at, `x |> Shape.Circle` is taken for right.

## How to test your own

Compare three things with [the record of the compiler](../operands/messages.md#how-to-test-your-own): the operand of each node, the conversions, and the table `Info.instances`, which has the type arguments by the node of the call. The types of all nodes for the running program:

{{dump types :: 129     match s :: 184     w * h +2 | r * r | The calls of `main` are in the same list. An instance shows in the type of a call.}}

Six sorts of input find most mistakes:

1. **Real packages.** Everything is right in them, and nearly every call of a method is generic. A wrong type argument shows at once, as the type of the call.
2. **Each function with each form of arguments**: in order, by name, with a spread tuple, a spread list, the results of a call, with one too many and one too few. A function with defaults, one with a variadic parameter and one with type parameters each need all of them.
3. **Two candidates for each type parameter**, in both orders: `most(1, w)` and `most(w, 1)`, a literal and an expected type, an arrow function before and after the argument that it needs. With one candidate the order cannot be wrong.
4. **Each builtin and each conversion with a value of every type**, a type parameter with two types among them, and constants at the end of each range.
5. **Calls inside calls**, with a mistake in the inner one. The outer one must not add a message about it, unless a type argument is missing for that reason.

6. **Each pipeline beside the call that it stands for**, with a value on the left that needs no expected type. Both are right or both are wrong, and the type is the same.

The site's check does this. It runs the pseudocode on eleven packages of the tree and on 24,000 calls that are made at random, half of them from arguments that fit, and compares operands, constants, conversions, type arguments and messages with the compiler's. For this it changes the pseudocode at the places of the tables. Unchanged, it finds nothing wrong in the eleven packages either, and gives 6,000 pipelines the type that the compiler gives the same calls written out. Not compared are the statements around the calls, and the bodies of arrow functions are looked at with the types that the pseudocode has found.
