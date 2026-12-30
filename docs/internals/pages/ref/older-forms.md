title: Older forms, and words out of place
tab: Older forms
chapter: R.5
place: 3
need: Optional. No program needs it. Without it, a mut, a type without its colon or a method in the braces of a struct is accepted in silence, or refused by the parser.
search: The part of the Gloss checker that refuses what the parser still reads - statements that end with a line break, mut, a type without a colon, names that share a type, groups of declarations in a function, methods in a struct's braces, extend, and modifiers in the wrong place. For each it gives the rule as pseudocode, the message to the letter and the place, with the order of the messages of one place.

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `struct Shape {\n  r f64,\n  fn area(self) f64 { self.r }\n}` | `a.gl:2:3: write a name's type after a colon, name: Type (glosstool colons -w rewrites the older name Type)` `a.gl:3:3: a method goes in an impl block after its type: impl T { ... } (glosstool impl -w moves it)` |

Until the end of 2026 this was how a struct was written in Gloss: a type stood behind the name with only a space between, and methods stood in the braces. The parser can still read it. It has to, for the tools that rewrite old files work on trees. So a program with these forms has a tree like any other, and the checker understood them when they were right.

Today they are errors, and somebody has to say so. The parser could, but then the rewriting tools would get a list of errors with each file. So it is the checker that goes over the tree and refuses what it finds. Each message says how the thing is written now, and many name the command that rewrites it.

The same walk refuses a few things that never were right but that the parser lets through: `extern` before a function, `pub` before an import, `pub pub`. For the parser they are modifiers before a declaration, and it does not ask which go together.

This is the last part of [the first step](../package/passes.md#the-steps). What comes in is the tree of one file. Nothing but messages comes out, and the tree stays as it is. The later steps meet the older forms again, and work with them as if nothing had been said. So a method in a struct's braces is still a method, and nobody is told that it does not exist. It is added to its type in step 8, with the fields, and its body is looked at in step 18, after the default values of the fields.

## The walk

```pseudo | A file, by its tree.
older(tree):
    if the file ends its statements with
            line breaks:
        at <- where its first such line
            ends
        if there is one:
            say at at: "this file ends its
                statements with line
                breaks: Gloss ends them
                with ; (glosstool semis -w
                adds them)"
            return
    for each node n of the tree, in the
            order of their numbers:
        mutWord(n)
        foreignWord(n)
        twice(n)
        ownForm(n)
```

[The page on the lexer's last pass](../lexer-after.md#files-of-older-gloss) has the two questions at the start: which kind of file it is, and where the first bare line ends. A file of the older kind gets this message and no other of this page. It is full of older forms, and the one command mends the first thing that has to be mended.

A node's [number](../tree/tree.md#three-lists) is its place in the order in which nodes are finished: what is inside comes before what it is in. The order shows only if two messages have one place. In `struct S { pub pub fn f(self) {} }` the function is finished before the struct, so the double `pub` is reported before the method that is in the wrong place.

The four functions look at the direct tokens of a node, those that are its children, without white space and comments. **Declaration** means one of these nine kinds here: `FnDecl`, `StructDecl`, `EnumDecl`, `InterfaceDecl`, `TypeDecl`, `VarDecl`, `ConstDecl`, `OverloadDecl` and `DeclGroup`, the last being a `const ( ... )`.

## mut

A method that changes its value was a `mut fn`, and a parameter that could be assigned was `mut x`. Today such a method has [`&self`](node-kinds.md), and there is no `mut` any more.

```pseudo | n is any node.
mutWord(n):
    if n is a SelfParam:
        if it has a token Mut:
            say at n: "TEXT is written
                &self: self is a pointer
                to the value there, so the
                method can change it"
        return
    if n is neither a declaration nor a
            Param nor a FieldDecl:
        return
    for each direct token t of n:
        if t is a Mut:
            sayMut(n, t)
            return

sayMut(n, t):
    if n is an FnDecl whose parameters
            begin with a SelfParam:
        F <- FnDecl.name of n, or "f"
        S <- the text of the SelfParam,
            without each "mut " in it
        R <- ", ..." if there are more
            parameters, or ""
        say at t: "mut fn F(SR) is written
            fn F(&selfR): self is a
            pointer to the value there, so
            F can change it"
    else:
        say at t: "Gloss has no mut: take
            it out (a var can be assigned,
            and a method with &self
            changes its value)"
```

TEXT is the text of the `SelfParam` as it stands. The capital letters F, S and R in the message are to be filled in, so that for `mut fn grow(self, n: int)` it says `mut fn grow(self, ...) is written fn grow(&self, ...)`. `FnDecl.name` is [the view's](node-views.md#the-functions), which a word of the language can be. A `mut` before a parameter belongs to the `Param`, which is a node of its own.

## extern and foreign

`extern` has one place, before a struct. `foreign` has two, and both are [gone before the parser starts](../errors/foreign.md). So a `foreign` that is still in the tree is in the wrong place.

```pseudo | n is any node.
foreignWord(n):
    if n is neither a declaration nor an
            InterfaceType:
        return
    for each direct token t of n:
        if t is an Extern and n is no
                StructDecl:
            say at t the first or the
                second message
            return
        if t is a Foreign:
            say at t the third message
            return
```

The first is for an `FnDecl`, the second for all others:

- `extern goes before a struct, which has C's layout then: C's functions are declared in a foreign block, foreign libc { fn ...; }, and one that C calls is an export fn`
- `extern goes before a struct, which has C's layout then: take it out`
- `foreign goes before the import of a library, foreign import libc "system:c";, or its functions, foreign libc { fn ...; }: take it out`

## The same word twice

```pseudo | n is any node. Attributes are nodes, so they are not among its tokens.
twice(n):
    if n is neither a declaration nor a
            FieldDecl:
        return
    seen <- an empty list
    for each direct token t of n:
        if t is no Pub, Extern or Opaque:
            return
        if t's kind is in seen:
            say at n: "WORD is written
                twice: take one out"
            return
        append t's kind to seen
```

WORD is `pub`, `extern` or `opaque`. The last can never be said. The lexer makes [`opaque` a keyword](../lexer-after.md#the-word-opaque) only directly before `struct`, `enum` or `type`, so there is one at most.

The message is at the first byte of the node, and not at the second word. An attribute before the declaration is a part of the node, so with one the message is at the attribute.

## Forms of one kind of node

The rest depends on the kind of the node alone:

{{check package-older}}
| Node | If | Where | The message |
| --- | --- | --- | --- |
| `StructDecl`, `EnumDecl` | for each child that is an `FnDecl` | the child | `a method goes in an impl block after its type: impl T { ... } (glosstool impl -w moves it)` |
| `ExtendDecl` | its first direct token `Ident` is not the word `impl`, or there is none | the node | `extend T { ... } is written impl T { ... }, and extend T: I as impl I for T (glosstool impl -w rewrites them)` |
| `ExtendDecl` | otherwise, if it has a direct token `Colon` | the node | `impl T: I { ... } is written impl I for T { ... }, a block for each interface` |
| `OverloadDecl` | its parent is a `StructDecl`, `StructType`, `EnumDecl`, `InterfaceDecl`, `InterfaceType`, `ExtendDecl` or `TypeDecl` | the node | `fn F = { ... } names a set of functions at package level: a type has no such member` |
| `ImportDecl` | its first token is `Extern`, `Foreign`, `Pub`, `Mut` or `Opaque` | the token | `WORD means nothing before an import: take it out` |
| `Param`, `FieldDecl`, `VarDecl`, `ConstDecl` | see below | the node | |
| `ParamList`, `FnType`, `TupleType` | names share a type: see below | the first of these names | |
| `DeclGroup` | its parent is a `Block` | the node | `a group of declarations is for package level: in a function write each by itself, SPECS` |

F is the text of the node's first token `Ident`, or `f` without one. The first token of an import is its first direct token that is no white space and no comment, so an attribute before it does not count. WORD is its text.

SPECS is what to write: for each child of the group, the group's first word, a space, the child's text and a `;`, with a blank between two of them. For the word `const` it is `val`, since a function has no constants. Of a text with several lines it is the first line and ` ...`. After two children comes ` ...` if there are more, and a group without any gives `WORD a = 1;`.

An interface's methods stand in its braces, and those of a `type T int { ... }` are passed over too, though such a type is written with an `impl` block today.

## A name and its type

`x int` was written where `x: int` is now, and `a, b int` gave both names one type. The parser makes the same node of the older and the newer form. Only the token `:` is there or not. So the direct children of the node are read from left to right:

```pseudo | n is a Param, a FieldDecl, a VarDecl or a ConstDecl.
typedName(n):
    names <- 0; colon <- no; typed <- no
    for each child c of n, in order,
            tokens and nodes:
        if c is a node of a type:
            typed <- yes
            stop the loop
        if c is an Ident or a TypeIdent:
            names <- names + 1
        if c is a Colon:
            colon <- yes
        if c is a Nil, True or False, and
                n is a FieldDecl:
            say at n: "nil, true and false
                are literals, and cannot
                name a field"
            return
        if c is an Assign:
            stop the loop
    if n is a VarDecl, and its first
            direct token is an Ident with
            the text "val":
        names <- names - 1
    if not typed, or names = 0:
        return
    if not colon:
        say at n: "write a name's type
            after a colon, name: Type
            (glosstool colons -w rewrites
            the older name Type)"
    else if names > 1, and n is a Param
            or a FieldDecl:
        say at n: "each name has its own
            type: a: int, b: int
            (glosstool colons -w rewrites
            a, b int)"
```

A node *of a type* is one whose kind is in [the sum](node-kinds.md) `TypeRef`. A child that is another node, such as an attribute, is passed over. The loop ends at the type, so what stands behind it does not count. `var a, b: int;` is right, for a `var` may give several names one type.

The step with `"val"` is meant for a `val` that begins a declaration. But the parser gives that word [a kind of its own](../tree/views.md#constants-and-variables), and `names` never counts it. What is left is a variable of the name `val` that stands first in a group, `var ( val int; )`. It has one name less than it should, and its missing colon is not reported. A rebuild can leave the step out.

A parameter without a name, as in `fn(int) int`, has a type and no name. That is the reason for the test of `names`.

## Names that share a type

In a list of a function's parameters each name was allowed to stand without a type if one after it had one: in `fn f(a, b: int)` both were an `int`. A list is a node with `Param`s as children. The same list stands in the type of a function, in an arrow function, and in the results if they have names.

```pseudo | n is a ParamList, an FnType, or a TupleType whose parent is an FnDecl or an FnType.
sharedType(n):
    bare <- an empty list
    for each child p of n that is a Param:
        if p has no direct token Colon:
            append p to bare
        else if bare is not empty:
            T <- the text of p's type
            EACH <- for each b in bare the
                text of b, ": " and T,
                with ", " between them
            say at the first of bare:
                "each name has its own
                type: write EACH, P"
            return
```

P is the text of `p`, with its default value if it has one. A list in which no entry has a colon is right: there the entries are types, or the names of an arrow function whose types are known from where it stands. So is one with bare entries behind the last colon, for this function. Of a declared function the later steps want a type for them.

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `fn f(a, b: int) {} type F fn(int, string); fn g(x: int, y, z: List<int> = []) {}` | `a.gl:1:6: each name has its own type: write a: int, b: int` `a.gl:1:61: each name has its own type: write y: List<int>, z: List<int> = []` |
| `kit` | `fn f() { val ( a = 1; b: int = 2 ); _ = a + b; }` | `a.gl:1:10: a group of declarations is for package level: in a function write each by itself, val a = 1; val b: int = 2;` |
| `kit` | `fn f() { val g: fn(int, int) int = (a, b) => a + b; _ = g; }` | accepted |
| `kit` | `struct S { a, b: int, c, d int }` | `a.gl:1:12: each name has its own type: a: int, b: int (glosstool colons -w rewrites a, b int)` `a.gl:1:23: write a name's type after a colon, name: Type (glosstool colons -w rewrites the older name Type)` |
| `kit` | `fn f(g: fn(int) int, var_: int) { val x, y: int = 1, 2; _ = x + y; }` | accepted |
| `kit` | `var (\nval int;\nx int;\n)` | `a.gl:3:1: write a name's type after a colon, name: Type (glosstool colons -w rewrites the older name Type)` |
| `kit` | `struct S { nil: int }` | `a.gl:1:12: nil, true and false are literals, and cannot name a field` |
| `kit` | `struct S {} impl S { mut fn grow(self, n: int) {} fn f(mut self) {} fn g(self, mut n: int) {} }` | `a.gl:1:22: mut fn grow(self, ...) is written fn grow(&self, ...): self is a pointer to the value there, so grow can change it` `a.gl:1:56: mut self is written &self: self is a pointer to the value there, so the method can change it` `a.gl:1:80: Gloss has no mut: take it out (a var can be assigned, and a method with &self changes its value)` |
| `kit` | `struct S { pub pub fn f(self) {} }` | `a.gl:1:12: pub is written twice: take one out` `a.gl:1:12: a method goes in an impl block after its type: impl T { ... } (glosstool impl -w moves it)` |
| `kit` | `pub import std.fmt; extern fn f() {} extern enum E { A }` | `a.gl:1:1: pub means nothing before an import: take it out` `a.gl:1:21: extern goes before a struct, which has C's layout then: C's functions are declared in a foreign block, foreign libc { fn ...; }, and one that C calls is an export fn` `a.gl:1:38: extern goes before a struct, which has C's layout then: take it out` |
| `kit` | `struct S {}\nextend S { fn f(self) {} }\nimpl S { fn g = { f } }` | `a.gl:2:1: extend T { ... } is written impl T { ... }, and extend T: I as impl I for T (glosstool impl -w rewrites them)` `a.gl:3:10: fn g = { ... } names a set of functions at package level: a type has no such member` |
| `kit` | `fn f() {\n  val x int = 1\n  g(x)\n}\n` | `a.gl:2:16: this file ends its statements with line breaks: Gloss ends them with ; (glosstool semis -w adds them)` `a.gl:3:3: undefined: g` |

## What is refused elsewhere

Not all older forms are found here. `switch` is refused with the bodies, in step 18, when its cases are looked at: `Gloss has no switch: use match (match x { 1 | 2 => ..., _ => ... }), or if/else if for conditions`. The parser itself refuses those that have no node of their own. [The list of diagnostics](diagnostics.md) names the function that reports each.

## Why it is one walk, and not a rule here and there

A check of `mut` could stand where parameters are read, and one of the colon where fields are. Then each of these places would know two languages. As it is, the rest of the checker reads trees without asking which form they came from, and when nobody has old files any more, one file of the compiler is thrown away.

That is also what a rebuild can do from the start. A new parser need not read the older forms at all. What remains is `foreignWord`, `twice`, the rows for `ImportDecl` and `OverloadDecl` and the one about `nil`, since these are mistakes that people still make.

## How to test your own

Compare with the compiler as for [the attributes](../package/attributes.md#how-to-test-your-own), with the pieces of this page: each modifier before each declaration, fields and parameters with and without a colon, methods in braces. The walk needs only a file, so no imports have to be there. The trees must be the parser's own, for a test with a tree that you have built by hand shows only what you had in mind.
