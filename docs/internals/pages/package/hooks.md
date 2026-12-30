title: The functions that the compiler calls
tab: Functions for the compiler
chapter: P.1
place: 2
need: Required, each for the form of the language that it serves. A program that uses no template needs none of those for templates.
search: Every function of the prelude whose name begins with Gloss_, with its signature, the form of the language for which the front end calls it, and what it has to do. It gives the choice of the function for a value in a template, how clone and matches are done, the steps of the implicit context, and the calls for iterators, echo and todo.

{{check package-calls}}
| A file | It calls |
| --- | --- |
| `` fn f(total: f64) string { `total ${total}` } `` | `Gloss_strFloat64` |

The last line of the running program prints `` `total ${total}` ``. A string is a row of bytes, and `total` is a number. Somebody has to work out the digits `15.14`. That takes a few hundred lines, and nobody wants them in the code generator. They are a function of the prelude, written in Gloss, and the front end writes the template as a sum of two strings:

```gloss-part
"total " + Gloss_strFloat64(total)
```

There are many such places. The function has a name that begins with `Gloss_`, which marks it as a part of the compiler's agreement with the prelude, and not of the language. A program could call it, for nothing forbids that, but nobody promises that it will be there.

## All of them

The table is made from the prelude's scope. The first group is the agreement: the front end calls these. Every signature has to be exactly so, since the front end converts the arguments to the types of the parameters, and gives the type arguments in the order of the type parameters. *A program that calls it* was given to the front end, and its unit has the call.

The second group is called by code that the back end makes. The prelude has two dozen more names that begin so, most of them functions, for packages of `std` and for itself. The compiler knows none of them, and [the reference page](../ref/prelude.md#functions-that-the-compiler-does-not-call) has them.

{{table prelude-hooks | Called by the front end | Called by the back end}}

A function that is missing is noticed only when a program needs it. The front end then stops with [an internal error](prelude.md#if-a-name-is-missing).

## The text of a value

A template is cut into its pieces, and they are added from left to right. A piece of text that is empty is left out, unless there is nothing else. A value becomes a string by these steps:

```pseudo | The string for the value x in a template.
textOf(x):
    t <- the type of x; for an untyped
         constant its default type
    if t is string: x itself
    u <- what is behind t
    if t is a named type with a method:
        Gloss_str(x)
    else if u is a basic type:
        string: x converted to string
        bool:   Gloss_strBool(bool(x))
        int, i8, i16, i32 or i64:
            Gloss_strInt(i64(x))
        uint, u8, u16, u32, u64, uintptr:
            Gloss_strUint(u64(x))
        f32:    Gloss_strFloat32(f32(x))
        f64:    Gloss_strFloat64(f64(x))
    else: Gloss_str(x)
```

`Gloss_str` takes an `any`, so the value is put into an interface, and its type goes with it. The others are there for speed, for they take the number as it is. The test for a method comes first because of `string()`. A `type Celsius f64;` with a method `string` is shown by that method, and one without as a number.

{{check package-calls}}
| A file | It calls |
| --- | --- |
| `` fn f(a: int, b: u8, c: bool) string { `${a} ${b} ${c}` } `` | `Gloss_strInt` `Gloss_strUint` `Gloss_strBool` |
| `` fn f(a: string) string { `${a}!` } `` | nothing |
| `` type Name string; fn f(a: Name) string { `${a}!` } `` | nothing |
| `` type Celsius f64; fn f(a: Celsius) string { `${a}` } `` | `Gloss_strFloat64` |
| `` type Celsius f64; impl Celsius { fn warm(self) bool { self > 20.0 } } fn f(a: Celsius) string { `${a}` } `` | `Gloss_str` |
| `` fn f<T any>(a: T) string { `${a}` } `` | `Gloss_str` |
| `` fn f(a: ?int, e: error) string { `${a} ${e}` } `` | `Gloss_str` |
| `` fn f() string { `${'a'} ${2} ${2.5}` } `` | `Gloss_strInt` `Gloss_strFloat64` |

The last row prints `97 2 2.5`: a character is an `i32`.

**A piece may begin or end with a sign.** One sign is taken away at each end, and nothing behind it: at the start a backquote for the first piece and a `}` for all others, and at the end a backquote for the last piece and a `${` for all others. Only then is each `\${` replaced by `${`. To cut off each sign that happens to be there would lose a `}` or a `$` that is text:

```run | A template that begins with a } and one that ends with a \${.
cat >y.gl <<'END'
import std.fmt;

fn main() {
	val x = 1;
	fmt.println(`}a${x}`);
	fmt.println(`${x}a\${`);
}
END
gloss run y.gl
```

```output
}a1
1a${
```

What `Gloss_strFloat64` has to give is the shortest text of digits from which the same number is read again. [[P.2]] has the algorithm. A first prelude can do with less.

## Clone and matches

`clone x` is a copy of `x` with nothing in common with it, down to the elements of its lists. `matches(a, b)` compares in the same depth. Both are generic functions of the prelude, `Gloss_clone<T>` and `Gloss_cmp<T>`, and the front end calls them for every type, even for an `int`:

{{check package-calls}}
| A file | It calls |
| --- | --- |
| `fn f(x: int) int { clone x }` | `Gloss_clone` |
| `fn f(x: List<int>, y: List<int>) bool { matches(x, y) }` | `Gloss_cmp` |
| `fn f(x: int, y: any) bool { matches<any>(x, y) }` | `Gloss_cmp` |

For `matches` the type T is that of the first value, or `any` if the program says `matches<any>`. An untyped constant has its default type.

The functions in the prelude work by reflection. They ask the value for its type while the program runs, and go through its fields. That is slow. So the back end goes through all calls, after it has copied small functions into their callers. Where T is known, it puts a function in the place of the call that it makes for this one type: a loop over the elements, a comparison for each field. [[3.28]] describes it. In generic code T is not known. The call remains there, unless all types that share the code can be copied or compared by their bytes.

The two functions have the attribute `@noinline`, and need it. A small `Gloss_clone` without it would be copied into its callers, and the back end would find no call to replace.

A first compiler can leave the replacement out, and keep the reflection. Or it can leave out the reflection, refuse `clone` in generic code, and make the functions for each type.

## The context

`context` looks like a variable. Every [[task]] has one of its own, a task inherits it from the one that started it, and what a function does to it is undone when the function returns. No variable is like that. The front end writes it with two functions. The runtime keeps a pointer for each task, `Gloss_current` returns it, and `Gloss_setContext` replaces it. As long as a program has only one task, a private variable of the prelude can be this pointer. It has to lead to a context from the start, since nobody tests it.

```pseudo | The three forms. `context` here is the checker's variable, not one of the program.
a use of context:
    *Gloss_current()

an assignment, a ++ or a --, one of whose
        targets is context or a part of it:
    { c <- *Gloss_current()   -- a copy
      the statement, with c for context
      Gloss_setContext(&c) }

the body of a function that has such a
        statement in it, but not only in
        functions inside of it:
    saved <- Gloss_current()
    defer Gloss_setContext(saved)
    the body
```

A **part** of the context is reached from it by fields, by parentheses, and by an index into a list or an array. An index into a map ends it: `context.values["a"] = 1` stores into the map that all copies share, and is no assignment to the context.

The record that a pointer leads to is never changed after it was set. That is why a task can inherit the context by copying a pointer, and why `saved` is enough to undo everything. In `context.deadline = Mono(5);` the whole struct is copied for one field. A context has four, and few functions assign to it.

```gloss-part
fn slow() {
	context.deadline = monoNow() + Mono(1000);
	work();
}
```

`work`, and all that it calls, see the deadline. Whoever called `slow` does not. The copy `c` lives as long as somebody has a pointer to it, so [[escape analysis => 3.31]] puts it on the heap.

{{check package-calls}}
| A file | It calls |
| --- | --- |
| `fn f() Mono { context.deadline }` | `Gloss_current` |
| `fn f() { context.deadline = Mono(5); }` | `Gloss_current` `Gloss_setContext` |
| `fn f() { context.deadline += Mono(5); }` | `Gloss_current` `Gloss_setContext` |
| `fn f(context: int) int { context }` | nothing |
| `fn f() { context.deadline++; }` | `Gloss_current` `Gloss_setContext` |
| `fn f() { var a = 1; context.deadline, a = Mono(5), 2; _ = a; }` | `Gloss_current` `Gloss_setContext` |

**No store may be forgotten.** A `++` is another statement than an assignment, and an assignment can have several targets. If one of them were written as a mere use of `context`, the value would be stored through the pointer, into the record that others share, and would stay there when the function has returned:

```run | Nothing is left of the change when change has returned.
cat >x.gl <<'END'
import std.fmt;

fn change() {
	context.deadline++;
}

fn main() {
	change();
	fmt.println(context.deadline);
}
END
gloss run x.gl
```

```output
0
```

A pointer into the shared record would be such a store that nobody sees. So the checker refuses the address of `context` and of its parts:

{{check diagnostics}}
| Program | What the compiler says |
| --- | --- |
| `fn f() { val p = &context.deadline; _ = p; }` | `cannot take the address of context.deadline: the context is the callers' too` |

## Lists as iterators, and loops

{{check package-calls}}
| A file | It calls |
| --- | --- |
| `fn g(q: Iterator<int>) {} fn f(xs: List<int>) { g(xs); }` | `Gloss_seqOf` |
| `fn f(q: Iterator<int>) { for x in q { _ = x; } }` | nothing |
| `fn f(q: Iterator<(int, string)>) { for p in q { _ = p; } }` | nothing |
| `fn f(q: Iterator<(int, string)>) { for k, v in q { _ = k; _ = v; } }` | `Gloss_pairs` |
| `fn f() Iterator<int> { yield 1; }` | nothing |
| `fn f(q: Iterator<int>) Iterator<int> { yield ...q; }` | `Gloss_yieldAll` |
| `fn f(q: List<int>) Iterator<int> { yield ...q; }` | `Gloss_yieldList` |

Where an `Iterator<T>` is expected and a `List<T>` is given, the list goes through `Gloss_seqOf`.

A loop over an iterator is a call of the iterator with the loop's body as a function. For `for k, v in q` the body has two parameters, but an iterator of pairs gives one value, the pair. `Gloss_pairs` returns a function that takes such a body, and hands it the two parts.

`yield ...xs` gives each element of `xs`. In a generator `yield v` means: call `emit`, the function that the generator was given, with `v`, and if it returns no, return. The two functions do this for a whole sequence, and return no if `emit` did. So the front end writes `if !Gloss_yieldAll(xs, emit) { return }`.

## Echo and todo

`echo x` shows a value while somebody looks for a mistake, and `todo "later"` stands for code that is not written.

- For `echo x` the front end writes `Gloss_echo("main.gl:12", x)`. The text has the last part of the file's name and the line of the word `echo`. If the `echo` is used as a value, `val y = echo x;`, the value is put into a variable first, and that is what goes on.
- For `todo "later"` it writes `Gloss_todo("later")`, and behind it the zero value of the type that is expected, which is never reached. Without a message the text is empty, and the prelude has one for that case.

Both are functions and not instructions, since one needs to print any value and the other needs a text. A first prelude can have `panic(msg)` for the second.

## How to test your own

Two things are to be tested, and they can be tested apart.

**That your front end calls the right function.** Compile the files of the tables on this page, and look for the names that begin with `Gloss_` in the unit, or in the symbols of the archive. The tables are made so by the site's check.

**That your function does the right thing.** The prelude's own tests are in `prelude/lib`, in the files whose names end in `_test.gl`, and `gloss test gloss/prelude` runs them. For the text of numbers compare with `fmt.println` of the same value.
