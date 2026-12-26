title: Functions and their parameters
tab: Parsing functions
chapter: 1.5
place: 3
need: Required. What is marked `old` can be left out.
search: How the Gloss parser reads the head of a function, its type parameters, the receiver self, parameters with names and lists that hold only types, sets of functions, and impl blocks. It shows how a look through the list decides whether the parameters have names.

```decls-tree FnDecl | A function with everything that its head can have.
pub fn fill<T any>(xs: List<T>, by: ...T = zero) int { n }
```

The head of a function has up to six parts, and only the word `fn`, the name and the parentheses are always there. Each part starts with a token of its own: `<` starts type parameters, `(` parameters, `{` the body. The result has no sign before it. It is there if the token after the `)` can start a type.

## The function

```pseudo | A function, with a body or without. The argument no says that this is not the head of an arrow function.
fnDecl():
    m <- modifierCount()
    if at(m + 2) "=":
        overloadDecl()
        return
    start(FnDecl)
    modifiers()
    eat "fn"
    if at ( "extern" | "foreign" ):
        remap(Ident)
    if at FnWord ( "(" | "<" ):
        remap(Ident)
    expect Word
    if at "<":
        genericParams()
    paramList(no)
    if at TypeStart:
        typeRef()
    if at "{":
        block()
    finish()
```

**Without a body** a function is as good to the parser as with one. In an interface it is a method that others have, and in the runtime a function that is written in assembly. Elsewhere the [[checker]], the stage after the parser, reports it.

**Without `fn`** it is a method in an interface, `area(self) f64`. The procedure is called for these too, and then asks for a word with a `(` or a `<` behind it.

**The name** may be a keyword, since it is always clear from its place: `pub fn match(...)`. The words of the set `Word` keep their kind. `fn`, `struct`, `interface`, `pub` and `mut` are not in that set. They are taken as a name only if a `(` or a `<` follows, and then they become an `Ident`, for elsewhere they start a type or a declaration. `extern` and `foreign` are in `Word`, but are modifiers elsewhere, so they become an `Ident` too. If you leave out this change, a later stage finds a second modifier in `fn extern()`.

**The result** is a whole type, [a union](types.md#a-type-and-a-union) among them. In `fn f() int | nil { ... }` all of `int | nil` is the result. If no type can start at the next token, there is no result.

Two things follow from this last rule. In an interface, `a() b() int` is not two methods: `b` is read as the result of `a`, and then the `(` is an error. And a result that is a struct written out, `fn f() struct { a: int } { ... }`, has two pairs of braces, of which the first belongs to the type.

## A set of functions

`fn show = { showInt, showText };` gives one name to several functions, and a call picks one by its arguments. It starts like a function, and the `=` comes two tokens after the `fn`. That is why `fnDecl` looks there first.

```pseudo | A set of functions. The entries are expressions.
overloadDecl():
    start(OverloadDecl)
    modifiers()
    bump()               -- fn
    expect Word
    bump()               -- =
    expect "{"
    while not at ( "}" | EOF ):
        if not eat ( "," | ";" ):
            expr()
    expect "}"
    finish()
```

The test in `fnDecl` does not look at the token between. If it is no word, `overloadDecl` finds the error. An entry is any expression, so an arrow function is one as well. The checker wants names.

## Type parameters

```pseudo | It reads a list such as <T, U Constraint, N const int>.
genericParams():
    start(GenericParamList)
    remap(LAngle)
    bump()               -- <
    while not atAngle() and not at EOF:
        start(GenericParam)
        expect Name
        if eat "const" or at TypeStart:
            typeRef()
        finish()
        if not eat ",":
            break
    closeAngle()
    finish()
```

A `<` after the name of a declaration always starts type parameters, so no question has to be asked, unlike [in an expression](angles.md). The `<` gets the kind `LAngle`, and the `>` that closes the list `RAngle`, so that later stages can tell them from comparisons.

A [[type parameter]] is a name, and after it may stand a type, its [[constraint]]. A **constant parameter**, `N const int`, stands for a number or a truth value, and has the word `const` between the name and the type. That the type is `int` or `bool` is the checker's to say.

The last constraint may end in type arguments itself, as in `<T Set<int>>`. The two `>` are then one token, and `closeAngle` [cuts it](types.md#the-closing-angle). `atAngle` asks whether some token that begins with `>` is next.

`<>`, a list with nothing in it, is read. So is a comma after the last parameter.

## The list of parameters

```pseudo | It reads a list such as (self, a: int, b: ...T = c). Arrow functions have no self, and their parameters always have names.
paramList(arrow):
    start(ParamList)
    open <- place(0)
    expect "("
    if not arrow and atSelf():
        start(SelfParam)
        eat "&"
        eat "mut"            -- old
        bump()           -- self
        finish()
        open <- place(0)
        if not eat ",":
            expect ")"
            finish()
            return
    named <- arrow or paramsNamed(open)
    while not at ( ")" | EOF ):
        param(named)
        if not eat ",":
            break
    expect ")"
    finish()

atSelf():
    i <- 0
    if at "&":
        i <- 1
    if at(i) "mut":          -- old
        i <- i + 1
    return at(i) 'self' ( "," | ")" )
```

`self` is no keyword. It is the receiver of a method if it is alone in its entry: `self`, or `&self` for a method that changes its receiver. In `fn f(self: int)` a `:` follows, and it is a parameter like any other. The compiler reads `mut self` too, which older Gloss had.

The parser does not ask whether the function is a method. `fn f(self) {}` outside of an `impl` is read without an error, and the checker refuses it.

`paramList(yes)` is for the parameters of an arrow function, which [[1.7]] reads.

## Names, or only types

Every parameter of a function that a program declares has a name. A type need not: in `fn(int, string) bool` both entries are types, and in `fn(a: int, b: string) bool` both have names. The two look alike up to the second token of an entry. The kinds of the nodes differ, though. An entry without a name is read as a type, and may start with `*` or `(`.

Older Gloss had no colon, `fn f(a int, b string)`, and even let several names share a type, `(a, b int)`. There `(a, b)` could be two types or two names whose type is still to come. So one answer is found for the whole list, before its first entry is read, and `paramsNamed` looks through the list for an entry that shows a name.

```pseudo | Whether some entry of the list has a name. open is the place of the ( or, after a receiver, of the , behind it.
paramsNamed(open):
    i <- open
    depth <- 0
    first <- yes
    repeat:
        i <- after(i)
        if first:
            first <- no
            if startsNamed(i):
                return yes
        if i is EOF:
            return no
        if i is ")" and depth = 0:
            return no
        if i is "," and depth = 0:
            first <- yes
        if i is ( "(" | "[" | "{" | "<" ):
            depth <- depth + 1
        if i is ( ")" | "]" | "}" | ">" ):
            depth <- depth - 1
        if i is ">>":
            depth <- depth - 2

startsNamed(i):
    if i is "mut":           -- old
        return yes
    if i is 'chan':
        return no
    if i is Word ( ":" | "..." | "=" ):
        return yes
    if i is Word TypeStart:  -- old
        return not i is 'map'
    return no
```

An entry begins after the `(` and after each `,` that stands outside of all inner brackets. `depth` counts the brackets that are open. Angles count as brackets here, and a `>>` closes two.

```decls-scan paramsNamed depth first | The look through a list whose first entry has no name. Each row is a token, with the variables after it. The second entry is a word with a `:` behind it, and the answer is there.
type F = fn§(List<List<int>>, b: string);
```

The first entry of nearly every list has a name, and the look ends at the second token. If only types are there, it goes to the end of the list.

Two details matter if you want the same trees for all input.

- **A comparison in a default.** In `(*int = a > b, c: int)` the `>` is no bracket, but takes one from `depth` all the same. The count is then -1 at the `,`, no entry begins there, and the answer is no. The second parameter is read by the same rules as an entry without a name. It has a `:`, and `param` looks for that first, so it gets its name anyway.
- **`chan` and `map`.** `chan int` is an old type of two words, and no parameter with the name `chan`.

A rebuild that reads only today's language can ask less: whether a word and then a `:` stand at the start of any entry. That is what is left of `startsNamed` without the marked lines, with the two old signs `...` and `=` beside the `:`.

{{check decls-answers paramsNamed}}
| List | Named? | Why |
| --- | --- | --- |
| `fn f§(a: int) {}` | yes | |
| `fn f§() {}` | no | nothing shows a name, and there is nothing to read |
| `type F = fn§(int, List<string>);` | no | |
| `type F = fn§(int, b: string);` | yes | one is enough. `int` is then a name without a type, which the checker refuses |
| `type F = fn§((a: int));` | no | the `:` is in inner brackets |
| `type F = fn§(fn(a: int) int, int);` | no | the same |
| `type F = fn§(int, ...string);` | no | a `...` before a type is no name |
| `fn f§(*int = a > b, c: int) {}` | no | the `>` puts the count at -1, so the `,` does not count |
| `type F = fn§(chan int);` | no | an old type |
| `fn f§(a int) {}` | yes | the old form without a colon |

## One parameter

```pseudo | One entry of a list. named is the answer for the list.
param(named):
    start(Param)
    if at ( "true" | "false" | "nil" )
            TypeStart:       -- old
        if not at(1) "nil":
            remap(Ident)
    if at "mut" Word ( "," | ")" )
            or at "mut" ":": -- old
        remap(Ident)
    eat "mut"                -- old
    if at Word ":":
        bump()
        bump()
        eat "..."
        typeRef()
    else:
        if named:
            expect Word
        if eat "...":
            typeRef()
        else if not named or at TypeStart:
            typeRef()
    if eat "=":
        expr()
    finish()
```

The first `if` that matters is `at Word ":"`. A parameter with a colon is read there, whatever the answer for the list was. So `...T` stands behind the colon, and says that any number of arguments may follow.

In the other branch a named entry is a name, and a type if one follows. An arrow function's parameters are read here, `(a, b) => a + b`, and the older form `a int`. An entry without a name is a type.

A default is one expression. It ends at a `,` or at the `)`.

## Methods

Methods stand in a block of their own, outside of the type:

```decls-tree ExtendDecl | An `impl` block. The kind of the node is `ExtendDecl`, from the word that older Gloss had for it.
impl<T Number> Shape for Ring<T> { fn area(self) f64 { a } }
```

```pseudo | An impl block. With for, the first type is an interface, and the second the type that has it.
extendDecl():
    start(ExtendDecl)
    bump()               -- impl
    if at "<":
        genericParams()
    typeRef()
    if eat "for":
        typeRef()
    else if eat ":":         -- old
        typeRef()
        while eat ",":
            typeRef()
    methodBlock()
    finish()

methodBlock():
    expect "{"
    while not at ( "}" | EOF ):
        if not eat ";":
            m <- modifierCount()
            if not at(m) "fn":
                error()
            fnDecl()
            memberEnd()
    expect "}"
```

The type is read by [`typeRef`](types.md), so the parser takes any type here, `impl *T | nil {}` among them. After `impl` a `<` starts type parameters. The type has a name in front of its own `<`, so the two cannot be mixed up.

A `for` ends no type and starts none, so it needs no question either.

## The end of a member

Methods in a block, fields of a struct and variants of an enum are all **members**, and end in the same way.

```pseudo | After each member.
memberEnd():
    if eat ( ";" | "," ) or afterBrace():
        return
    if not at ( "}" | EOF ):
        error()
```

A `,` does what a `;` does. After a `}` nothing is needed, as after a declaration, and before the `}` of the block nothing is needed either. The loops take any number of `;` before a member, but no `,`. So `{ a: int;; b: int }` is read, and `{ a: int,, b: int }` is an error.
