title: The prelude as the compiler sees it
tab: Names of the prelude
chapter: P.1
place: 1
need: Required. A program needs only the names that it uses, so the first prelude can be a few lines long.
search: What the Gloss compiler takes for granted about the package that every file imports without saying so. It gives the four ways in which the compiler reaches a name of the prelude, the table of the names it knows with what each is for, what happens if one is missing, and the smaller prelude of the runtime's packages.

```gloss-part
fn half(n: int) ?int {
	if n % 2 == 0 { Some(n / 2) } else { None }
}
```

`?int` is a sign of the language, and `Some` is a function that somebody wrote in Gloss. The checker turns the first into the type `Option<int>`, and `Option` is not one of its own types. It is an enum in a file, `runtime/lib/internal/core/core.gl`, with two variants and a dozen methods. So the compiler depends on a package that it compiles. It has to find the enum by its name, and the enum has to be what the compiler expects.

The package is the [[prelude]], `gloss/prelude` by its import path. Every file has its names as if they were declared around the package. But it is more than a convenience: for many forms of the language the compiler writes code that calls a function of the prelude, or makes a value of one of its types. If you write a compiler you need a prelude at once. If you write a prelude you have to know which names are not free.

This page is about the names. [The next](hooks.md) is about the functions that the compiler calls by itself, and [the last](stub.md) builds a prelude of a few lines with which the running program compiles, and grows it.

## Four ways to a name

A name of the prelude gets into a program in one of these ways. They look in different places, and they do different things when the name is not there.

1. **The program writes it.** `Some`, `Iterator` and `context` are looked up like any name, through the [[scopes => 2.2]] of the function, the file and the package, and then those around the package. A program may declare a `Some` of its own and has that.
2. **The checker asks for it.** For `?T` it looks for `Option` in the scope of the prelude itself, and for the methods of a list for `List`. What the program declares does not matter. A program with a `struct Option` can still write `?int`.
3. **The compiler recognizes it.** It has a type, and asks whether this is an `Option`: a [[named type => 2.1]] with the name `Option` that is declared in `gloss/prelude` or in `internal/core`. An enum of the program that is called `Option` is none.
4. **The front end calls it.** The part that [[writes function bodies => 3.5]] puts a call into the code. All functions for this have names that begin with `Gloss_`. It starts in the scope around the package and goes outwards, so a name of the program is never found.

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `fn Some(a: int) int { a } fn f() ?int { Some(1) }` | `a.gl:1:41: cannot use Some(1) (value of type int) as Option<int> value in return statement` |
| `kit` | `struct Option { a: int } fn f(x: ?int) int { x ?? 1 } fn g(o: Option) int { o.a }` | accepted |
| `kit` | `enum Slot { None, Some(int) } fn f(x: Slot) int { x ?? 1 }` | `a.gl:1:51: cannot use ?? on x (variable of type kit.Slot): not an Option, which is an enum of its own, not the prelude's Option: match on the value` |

The last row has an enum with the right variants, and it is none all the same: `??`, `?.` and the postfix `?` are for the prelude's two enums. They take a type that is declared from one as well, `type Found ?int`. In most other places only the prelude's own will do.

## The names that the compiler knows

The table is made from the source: every name of the prelude's scope that stands between quotes in the front end is in it. Two sorts are elsewhere. The functions `Gloss_` are on [the next page](hooks.md), and [a reference page](../ref/prelude.md#the-types-that-hold-methods) has the types that hold the methods of `string`, of `bool` and of each type of number, such as `Text` and `IntType`.

{{table prelude-names | Types, and the functions that make their values}}

What follows says what each has to be.

**Option.** An enum with one type parameter and two variants, `None` without a field and `Some(T)`. `None` stands first, and this is no matter of taste: the first variant is the enum's zero value, so a `var x: ?int;` holds nothing. Its fields are read by number, so `Some` has exactly one. For an `Option` of a pointer the compiler has [[a form without a tag => 3.2]], which it chooses by the shape of any enum and not by this name. A value `p` of the type `?*T` counts as `*T` behind a test `p != None`, and this is done [[for the prelude's Option only => 2.16]].

**Result.** An enum with two type parameters, `Ok(T)` and `Err(E)`. Its zero value would be an `Ok`, a success that nobody had. So a variable of this type that is declared without a value has to be assigned before it is read.

**Some, Ok and Err** are variants of these enums, and functions of the prelude besides. Where an option is expected, as in a `return` of `half`, `Some(1)` would be found without the function, in the way of `None` below. In `val x = Some(1);` nothing is expected, and there the name has to be in a scope.

```gloss-part
pub fn Some<T any>(v: T) Option<T> { return Some(v); }
pub fn Ok<T, E any>(v: T) Result<T, E> { return Ok(v); }
pub fn Err<T, E any>(e: E) Result<T, E> { return Err(e); }
```

`Some` seems to call itself. It does not: in the prelude and in `internal/core`, a call by a name that is also a variant of the enum that is expected makes the variant. This rule holds in these two packages only, and only for the callee of a call. Nearly every package uses these functions, with many types, and for each type a generic function would have to be compiled again. That is much for a function that puts a value into an enum. So when the front end writes a call with one plain argument of the prelude's `Some`, `Ok` or `Err`, it writes the variant and leaves the function out.

`None` has no function, and no scope has it. It is found because an `Option` is expected where it stands: a name that no scope has is looked for among the variants of the enum that is expected.

**List and Map.** `List<int>` is a type of the language, made of nothing but the compiler's own record for a list. The prelude declares another type of this name:

```gloss-part
pub type List<T any> List<T>;
impl<T> List<T> {
	pub fn first(self) Option<T> { ... }
}
```

The `List<T>` on the right is that of the language, and the one on the left is only there to have methods. When a program writes `xs.first()`, and the type of `xs` has no field or method `first` of its own, the checker takes the prelude's `List` with the element type of `xs`, and looks there. It notes that `xs` is converted. Both types have the same bytes, so nothing happens when the program runs. A type `type Names List<string>;` gets these methods too, because it is asked what is *behind* the type. For `xs[1]`, `len(xs)`, `for` and `append` the prelude is not needed. A pointer to a list or to a map has the methods too, and `p.first()` is right for a `p` of the type `*List<int>`. A pointer to a string or to a number has none.

One method is known by its name. The method `push` gets a list of its arguments and a pointer to `xs`, and both cost memory. So the front end writes the statement `xs.push(a, b);` as `xs = append(xs, a, b);`, and the prelude's `push` is not called:

{{check package-push}}
| A statement | What is written for it |
| --- | --- |
| `xs.push(1);` | `xs = append(xs, 1)` |
| `s.l.push(1, 2);` | `s.l = append(s.l, 1, 2)`, for a field of a variable, however deep |
| `ps.push(1);` | `*ps = append(*ps, 1)`, for a pointer to a list |
| `xs.push(...[1]);` | a call, since an argument is spread |
| `xs.push();` | a call, since there is no argument |
| `us[0].push(1);` | a call: what is before the dot is neither a variable nor a field of one |
| `(xs).push(1);` | a call, for the parentheses |
| `defer xs.push(1);` | a call: it is no statement of its own |

A first compiler can call the method each time.

**Text, IntType and the others** do the same for strings, numbers and `bool`. They are private types, `type IntType int;`, so that nobody uses them by mistake. An untyped constant has the methods of its default type. `int.parse("1")` finds `parse` there as well, as a static function.

**Methods of the generic types** of the prelude, of `List`, `Map`, `Option`, `Result`, `Iterator` and the rest, are called directly and never through an interface. An `Option<int>` or a list can be given to an `any`, but not to an interface that asks for one of these methods:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `interface I { fn isSome(self) bool; } fn f(x: ?int) I { x }` | `a.gl:1:57: cannot use x (variable of type Option<int>) as kit.I value in return statement: Option<int> does not implement kit.I: missing method isSome` |

So the compiler need not make all the methods for each type of element that some package uses, only those that are called. [[2.3]] and [[3.4]] go on from there. The message shows another rule for names of the prelude: a type of the prelude is written without its package, `Option<int>` beside `kit.I`.

**Iterator** is an opaque type for a function that is given a function:

```gloss-part
pub opaque type Iterator<T any> fn(fn(T) bool);
```

A function whose result is an `Iterator<T>` may `yield`. The body of a `for` over an iterator becomes the inner function, and [[3.8]] has the whole. The type must have one type parameter and be such a function, since `for` looks at what is behind it.

**Context** is a struct. If the prelude has a type of this name, the checker makes a variable `context` of it, in a scope of its own between the package and the prelude. That variable is declared nowhere. [Its uses become calls](hooks.md#the-context).

All other names of the prelude, such as `Set`, `zip` or `Stream`, are ordinary. The compiler does not know them.

## If a name is missing

The checker does not test the prelude. Each name is asked for when it is needed. So with an empty prelude a good part of the language compiles: numbers, strings, structs, enums, `match`, lists, maps, unions, tuples, interfaces and generic functions. The site's check compiles each file of this table with the prelude in the first column, by the compiler itself:

{{check package-lacks}}
| The prelude | A file | What the compiler says |
| --- | --- | --- |
| nothing in it | `fn f(xs: List<int>) int { var n = 0; for x in xs { n += x; } n + len(xs[1:]) }` | nothing |
| nothing in it | `enum E { A, B(int) } fn f(e: E, m: Map<int, string>) string { match e { A => "a", B(x) => m[x] } }` | nothing |
| nothing in it | `fn f(xs: List<int>) { xs.first(); }` | `1:26: xs.first undefined (type List<int> has no field or method first)` |
| nothing in it | `fn f() { val x = None; _ = x; }` | `1:18: undefined: None` |
| nothing in it | `fn f(x: ?int) {}` | `1:9: ?int is an Option<int>, and this prelude declares no Option` |
| `pub enum Option<T any> { None, Some(T) }` | `fn f() ?int { None }` | nothing |
| `pub enum Option<T any> { None, Some(T) }` | `fn f() ?int { Some(1) }` | nothing |
| `pub enum Option<T any> { None, Some(T) }` | `fn f() { val x = Some(1); _ = x; }` | `1:18: undefined: Some` |
| `pub enum Option<T any> { None, Some(T) }` | `fn f(x: ?int) int { x ?? 1 }` | nothing |
| nothing in it | `fn f() Iterator<int> { yield 1; }` | `1:8: undefined: Iterator` |
| `pub opaque type Iterator<T any> fn(fn(T) bool);` | `fn f() Iterator<int> { yield 1; }` | nothing |
| nothing in it | `fn f() { context.log("a"); }` | `1:10: undefined: context` |
| nothing in it | `` fn f(x: int) string { `${x}` } `` | `1:23: internal compiler error: unified: missing syntax (please report)` |

In the first and second way a missing name is an ordinary error of the program. For `?int` the checker has to ask: without an `Option` the type is `Invalid`, and [who meets it says nothing](messages.md), since somebody must have spoken before. If nobody has, the unit gets a type that does not exist, and the back end stops.

In the fourth way the front end takes for granted that the function is there, and stops with an [internal error](../tree/front.md#when-the-front-end-is-wrong) if it is not.

If the prelude cannot be read at all, that is said once, without a place: `can't import the prelude`, and why. The package is then checked with the names of the universe alone.

## Written without itself

The prelude's scope is that of an ordinary package, but there is none around it but the universe. So a form of the language that calls a function of the prelude cannot be used *in* the prelude. The front end looks for the function around the package and does not find it:

```run fails | Templates, clone, matches, echo and todo are all like this.
printf 'package prelude; fn f(x: int) string { `${x}` }\n' >prelude.gl
"$T/glossc" -p gloss/prelude -pack -o prelude.a prelude.gl 2>&1
```

```output
prelude.gl:1:40: internal compiler error: unified: missing syntax (please report)
```

The prelude's own files write `"at offset " + Gloss_str(at)` where others would use a template. Generators, `?` and `??` are free to use in it, since they need no function.

The prelude is built below the standard library, and so it cannot import `std.fmt` to print a value of any type. It leaves a variable for that, `Gloss_sprint`, which `std.fmt` fills when it is initialized. In a program without `std.fmt` a template shows a list or a struct in the plainer way of `echo`.

## The prelude of the runtime

The [[base layer]] is compiled before the prelude, so it cannot import it. The runtime wants `?T` all the same. These packages have a prelude of their own, `internal/core`, which imports nothing. This list of its `pub` names is complete:

{{check package-core}}

| Names | |
| --- | --- |
| `Option` `Result` | the enums, with all their methods. Those of the real prelude are aliases of these, so an option of the runtime and one of a program have one type |
| `Some` `Ok` `Err` | the three functions |
| `ContextError` `asError` | the error that `Result.context` makes, and any value as an error |
| `Format` `formatPayload` | the text of what an option holds, for `string()`. `Format` is a variable that the prelude sets when it is initialized |

There is no `List` in it, so a list has no methods in the runtime. There are no templates, no iterators and no `context`. Only the names that are `pub` are put around such a package, in a new scope, and around this stands one with the name `float`.

The compiler asks for `Option` in the prelude that belongs to the package at hand. It recognizes the types of both.

## How to test your own

**A new compiler with the real prelude.** Compile the prelude, then a file for each row of the tables of names. A name that you ask for in the wrong scope shows itself when the file declares the same name.

**The real compiler with a new prelude.** That is [the subject of the last page](stub.md). Take names away from it one at a time. What the compiler says should be what the table above has.

The site's check finds the names by going through the text of the compiler. If a new one is asked for, the table has no line for it, and the check fails.
