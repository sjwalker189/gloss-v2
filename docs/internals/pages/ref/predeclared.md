title: Predeclared names and functions
tab: Predeclared names
chapter: R.4
place: 1
search: The tables of all names that a Gloss file has without an import, and of all predeclared functions, with what the checker makes of each, how many arguments it takes, what it gives, and which of them only the packages below the standard library may use.
need: Required. The names and their types are read from the compiler's own scopes each time the site is made, and what they are for is written by hand.

`int`, `len` and `Some` are declared in no file of a program. They come from two places. The [[universe]] is a scope that the compiler fills when it starts. The [[prelude]] is a package, `prelude/lib`, that every file has as if it imported all of its names. [[2.2]] explains the scopes and [[P.1]] the prelude.

A name is looked up in the scopes of the function, then the file, the package, `context`, the prelude, and last the universe. So a package can have a `chunks` of its own.

The packages of the [[base layer]], which the prelude stands on, have a smaller prelude in its place: `internal/core`, with `Option`, `Result` and what belongs to them.

## The names

*In a program* is what the checker says when a program uses the name. A name that is refused there is left from Go, and only [packages below the prelude](path-rules.md) use it.

The list of the prelude's names is complete, but for those that begin with `Gloss_`. The compiler writes calls of these for the forms of the language, and [[P.1]] has them.

One name is missing, for it is in no scope: `None`, an `Option` without a value. The checker knows it by its text when no scope has a `None`.

{{table predeclared}}

## The functions

These are not functions like others: each has rules of its own for its arguments, and none is a value that could be stored. `append`, `len` and the others are names, so a private function of a package may hide them. For a `pub` one see [[2.2]].

*How many* is the number of arguments, in the words of the checker's error for a wrong number. Where it is empty, the checker does not count. The examples have these variables:

```gloss-part
var xs: List<int>;      var bs: List<u8>;       var m: Map<string, int>;
var a: Array<int, 3>;   var s: string;          var n: int;
var f: f64;             var x: any;             var u: int | string;
var e: error;           var t: T;               var p = &n;
struct T { k: u8, v: i64 }
```

The type of an example is what the checker found for it.

{{table builtins}}

### Special cases

Each row was given to the checker, with the same variables.

{{check predeclared-gives}}

| Expression | Its type, or the error |
| --- | --- |
| `len("abc")` | int, the constant 3 |
| `len(s)` | int |
| `len(&a)` | int, the constant 3 |
| `len(&xs)` | refused: `len takes a string, a list, an array or a map` |
| `cap(m)` | refused: `cap takes a list or an array` |
| `append(bs, ...s)` | List<u8> |
| `append(xs, "a")` | refused: `cannot use "a"` |
| `copy(xs, bs)` | refused: `copy takes a list of int to copy from` |
| `make(List<int>)` | refused: `a list is made with its length` |
| `make(List<*int>, 3)` | refused: `*int has no zero value` |
| `make(List<*int>, 0, 3)` | List<*int> |
| `make(Map<string, int>)` | Map<string, int> |
| `make(Map<string, int>, 1, 2)` | refused: `only a list has a capacity` |
| `make(int)` | refused: `make takes the type of a list or a map` |
| `max(1, 2)` | untyped int, the constant 2 |
| `max(1.5, 2)` | untyped float, the constant 2 |
| `max(n, 2)` | int |
| `max(n, f)` | refused: `mismatched types int and f64` |
| `max("a", s)` | string |
| `max(true, false)` | refused: `max takes numbers or strings` |
| `println(t)` | refused: `println takes numbers, strings, bools` |
| `matches(xs, m)` | refused: `mismatched types List<int> and Map<string, int>` |
| `matches(a, a)` | bool |
| `unsafe.sizeof(xs)` | uintptr, the constant 24 |
| `unsafe.sizeof(u)` | uintptr |
| `unsafe.offsetof(t)` | refused: `unsafe.offsetof takes a field of a struct value` |
| `typeof(x)` | refused: `typeof(x) is only the subject of a match` |

`max(1.5, 2)` prints as 2, but it is a floating-point constant: the kind is the widest of all arguments, whichever wins. The order is `untyped int`, `untyped rune`, `untyped float`.

## Values that are none

`transmute(T) x` is the bits of `x` as a `T`. It copies `x` to memory and reads a `T` from there, so a larger `T` would take in whatever lies beside it, and a `T` with a pointer would point anywhere. The checker refuses both, and then no `unsafe` block is needed. A type whose size it does not know, an enum or a union, it refuses too.

{{check predeclared-gives}}

| Expression | Its type, or the error |
| --- | --- |
| `transmute(f64) n` | f64 |
| `transmute(f32) n` | refused: `transmute needs two types of one size` |
| `transmute(string) n` | refused: `transmute reads the bits of a value that holds no pointer` |
| `transmute(*int) n` | refused: `transmute reads the bits of a value that holds no pointer` |

### Elements without a value

A type like `*int` has no zero value, and `make(List<*int>, 3)` is refused for that reason. Two other ways to get such elements are closed as well, `clear` by the checker and the slice only when the program runs:

{{check predeclared-gives}}

| Expression | Its type, or the error |
| --- | --- |
| `clear([p])` | refused: `clear([p]) sets each element to its zero value, and *int has no zero value: write [p] = [] for an empty list` |
| `make(List<*int>, 0, 3)[:3]` | List<*int> |

`xs[:n]` may go up to the capacity for other lists. Behind the length of this one lie three pointers with the address 0, so it goes up to the length only, and the program ends with `slice bounds out of range [:3] with length 0`. In a generic function that is so for every list whose elements are of a type parameter's type, for the function does not know what they are.

## How to test your own

Let your checker print the type of each example and of each special case, and compare. The rows of the first table can be tried with a file that uses the one name, as `fn f(x: i8) {}` does.
