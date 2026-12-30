title: Names of the prelude that a first reader can pass over
tab: Rest of the prelude
chapter: R.4
place: 3
need: Reference. The types that hold methods are required for the methods of strings, numbers and bool. The functions below them are required for the standard library as it is written, and for nothing else.
search: The types of the prelude that hold the methods of string, bool and every type of number, and the functions of the prelude whose names begin with Gloss_ and that the compiler does not call - those that packages of std use, and those of the prelude alone.

[What the compiler takes from the prelude](../package/prelude.md) has the names that it asks for, and [the page after it](../package/hooks.md) the functions that it calls. This page has the rest of both tables.

## The types that hold methods

`"abc".trim()` is found in a type `Text` of the prelude, and `n.max(3)` in `IntType`. [How they are found](../package/prelude.md#the-names-that-the-compiler-knows) is the same for all of them. Each is declared as `type NAME T;` with the type `T` whose methods it holds.

{{table prelude-names | Where the methods of the language's own types are}}

## Functions that the compiler does not call

Packages of `std`, such as `fmt` and the readers of JSON, need to look into a value of any enum, and use the first group. A `pub` function of the second is used by the prelude's own files only, or by nobody.

{{table prelude-hooks | Called by packages of std | Of the prelude alone}}
