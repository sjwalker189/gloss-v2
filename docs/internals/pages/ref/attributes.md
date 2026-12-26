title: Attributes and # forms
tab: Attributes and forms
chapter: R.6
place: 1
search: The table of all attributes of Gloss, on which declarations each may stand, what it takes in parentheses, what it says, and the bits it becomes for the back end; and the table of all forms that begin with a # sign, such as build and embed.
need: The attributes of functions are required for the runtime, which has hundreds of them. A first compiler can take `@noinline`, `@deprecated` and `@open` and do nothing with them.

A program speaks to the compiler beside its code in two ways. An [[attribute]] stands before a declaration and is a part of the tree, a [[node-kinds:DeclAttribute]]. A **# form** is a word after a `#`, and most are comments to the lexer. [[2.6]] says when the checker reads both.

## Attributes

The checker knows the names below and no others, and an unknown one is an error. Which declarations take an attribute, and what may stand in its parentheses, was found by giving it to the checker before each kind of declaration. *An interface's method* is one that is declared in an interface.

An attribute of a function becomes bits of one number, its [[pragma]]. The front end writes the number with the function into the unit, and the back end asks for single bits. *Read in* is the files under `compiler/lib/backend` that do. Some attributes set two bits, because the one needs the other.

{{table attributes}}

The back end has names for two bits more. `nointerface`, 1, and `goBuildPragma`, 8192, are left from Go: no attribute gives them. The front end's numbers are written a second time in `compiler/lib/unified/directives.gl`, and this page's check compares the two.

### What is refused

{{check attributes-says}}

| File | What the checker says |
| --- | --- |
| `@inline fn f() {}` | `unknown attribute @inline` |
| `@nosplit struct S {}` | `@nosplit is an attribute of a function` |
| `@noinline("x") fn f() {}` | `@noinline takes no arguments` |
| `@default struct S {}` | `a struct's default, T(), is its fields' default values` |
| `@default type T int;` | `@default on a type takes its default value` |
| `enum E { @default(1) A }` | `@default on a variant takes no value` |
| `@open type T int;` | `@open goes on a struct` |
| `@deprecated fn f() {}` | `@deprecated takes what to use instead, as a string` |
| `@linkname(a) fn f() {}` | `@linkname takes the symbol's name as a string` |
| `@linkname("a.b") const A = 1;` | `@linkname names a function or a variable's symbol` |
| `struct S {} impl S { @linkname("a.b") fn g(self); }` | `@linkname names the symbol of a function of the package, and this is a type's` |
| `@linkname("a.b") fn f() {}` | `@linkname is for a file with import std.unsafe;` |
| `@noinline @noinline fn f() {}` | `@noinline is written twice` |

## Forms with a number sign

Only `#embed(` is code. All other forms are [comments to the lexer](../lexer-comments.md), and run to the end of their line. The checker goes through the comments and refuses each that begins with a `#` and a letter and is not in this table.

{{table forms}}

### The place of a # form

{{check attributes-says}}

| File, where `\n` ends a line | What the checker says |
| --- | --- |
| `// a comment\n#build linux\n` | accepted |
| `#build linux` | accepted |
| `fn f() {}\n#build linux` | `#build must come before the file's code` |
| `;\n#build linux` | `#build must come before the file's code` |
| `/* a */ #build linux` | `#build must start its line` |
| `#if linux` | `unknown #if` |
| `# linux` | `expected a declaration` |
| `//go:build linux` | `a build constraint is written #build linux, not //go:build` |
| `//go:nosplit\nfn f() {}` | `a //go:nosplit directive is written @nosplit` |

The names in a `#build` that hold are the system, `darwin` or `linux`, the processor, `arm64` or `amd64`, `unix`, `gc`, and a few that [[B.1]] lists with their reasons. Every other name does not hold, so `#build ignore` leaves a file out.

## How to test your own

Give your checker the declarations of the tables above. For the bits, compare the number that your front end writes for a function with each attribute with the table's.
