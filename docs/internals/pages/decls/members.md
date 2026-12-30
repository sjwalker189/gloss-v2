title: Structs, enums and interfaces
tab: Parsing members
chapter: 1.5
place: 4
need: Required. What is marked `old` can be left out, and what is marked `base` is needed only to compile [some packages](files.md#what-can-be-left-out) of the Gloss tree.
search: How the Gloss parser reads the members of a struct, an enum and an interface, how it decides whether a word such as pub is a modifier or the name of a field, and how to test a parser of declarations against the compiler's.

```decls-tree EnumDecl | The enum of the running program. What stands in the parentheses of a variant are parameters, as those of a function.
enum Shape {
	Circle(r: f64),
	Rect(w: f64, h: f64),
}
```

These three declarations have a name, maybe type parameters, and members in braces. They differ in what a member can be: a field, a variant with what it carries, or a method and a set of types.

## A struct

```pseudo | A struct. Its body is a procedure of its own, since a type can have one without a name.
structDecl():
    start(StructDecl)
    modifiers()
    bump()               -- struct
    expect Name
    if at "<":
        genericParams()
    structBody()
    finish()

structBody():
    expect "{"
    while not at ( "}" | EOF ):
        if not eat ";":
            structMember()
            memberEnd()
    expect "}"
```

## The members of a struct

A field is a name, a `:` and a type. The one difficulty is the name. A field may be called `type` or `match`, because the `:` behind it leaves no doubt. It may even be called `pub`, which is also the modifier before a field:

```decls-tree StructDecl | Three fields: `x`, which is public, `pub`, and `mut`, which is public as well.
struct Point { pub x: i32, pub: i32, pub mut: bool }
```

What decides is the token behind the modifiers. If it is a `:`, there is no other name, and the last modifier is the name.

{{decls-today structMember | One member of a struct, without what older Gloss had. The last branch but one is needed only for packages that [the files page](files.md#what-can-be-left-out) lists.}}

```pseudo | Whether the last of the m tokens before a member is a modifier, and not a part of an attribute.
lastIsModifier(m):
    i <- 0
    word <- no
    while i < m:
        word <- not at(i) "@"
        if word:
            i <- i + 1
        else:
            i <- attributeEnd(i)
    return word
```

`m` is the number of [modifiers and tokens of attributes](files.md#modifiers-and-attributes) before the member, so `at(m)` is the token behind them. The order of the questions matters, and the first that says yes decides. The `x` of `x: int` could start a type as well, so the question about types comes last.

`lastIsModifier` is needed for `@a(1): int` and `@extern: int`. The last of the `m` tokens belongs to an attribute there, and cannot be the field's name. The answer for `m` = 0 is no.

```pseudo | A field that is named by the last of its modifiers.
wordField(m):
    start(FieldDecl)
    while m > 1:
        if at "@":
            m <- m - attributeEnd(0)
            declAttribute()
        else:
            m <- m - 1
            bump()
    remap(Ident)
    bump()               -- the name
    if eat ":":
        typeRef()
        if eat "=":
            expr()
    else:                    -- old
        typeRef()
    finish()
```

It reads all but the last of the `m` tokens as they are, a whole attribute at a time, and `m` says how many are left. Then it makes the last one an `Ident`.

```pseudo | An ordinary field, and a type without a name.
fieldDecl():
    start(FieldDecl)
    modifiers()
    bump()               -- the name
    while at "," Word:       -- old
        bump()
        bump()
    eat ":"
    typeRef()
    eat STRING           -- the tag
    if eat "=":
        expr()
    finish()

embeddedField():
    start(FieldDecl)
    modifiers()
    typeRef()
    finish()
```

A string after the type is a **tag**, a text for libraries that read the fields of a struct while the program runs: `` count: int `json:"n"` ``. A default may follow it.

A type alone, `*Node`, is an **embedded** field, whose own fields can be used as if they were the outer struct's. Gloss does not have it any more. The runtime and the compiler's back end do, and their files need the line that is marked `base`.

### The older forms

A rebuild that reads only today's language needs nothing of this section, and `structMember` is then the short one above. The compiler's parser also reads fields without a colon, several names with one type, `nil`, `true` and `false` as names, and functions in a struct:

```pseudo | One member of a struct with the older forms, as the site's check runs it.
structMember():
    m <- modifierCount()
    word <- lastIsModifier(m)
    if at(m) "fn":           -- old
        fnDecl()
    else if word and at(m) ":":
        wordField(m)
    else if word and oldWord(m): -- old
        wordField(m)
    else if at(m)
            ( "nil" | "true" | "false" )
            ( ":" | TypeStart ): -- old
        fieldDecl()
    else if atEmbedded(m):   -- old
        embeddedField()
    else if at(m) Word ":":
        fieldDecl()
    else if at(m) Word
            ( "," | TypeStart ): -- old
        fieldDecl()
    else if at(m) TypeStart: -- base
        embeddedField()
    else:
        error()
```

Without a colon, a member such as `pub List<int>` can be a public field without a name, or a field that is called `pub`. The compiler decides for the second. `oldWord` has its rule, and `atEmbedded` the one for a word before a `,`, which is [[look-ahead rule 4 => look:4]].

```pseudo | Whether a modifier names a field that has no colon, and whether a word is an embedded type and not the first of several names.
oldWord(m):
    i <- 0
    while i < m:
        if at(i) "@":
            return no
        i <- i + 1
    if at(m - 1) ( "extern" | "foreign" ):
        return at(m) TypeStart
    if not at(m - 1) "pub":
        return no
    if at(m) ( "nil" | "true" | "false" )
            ( ":" | TypeStart ):
        return no
    if at(m) Word:
        return at(m) Word "<"
    return at(m) TypeStart

atEmbedded(m):
    if not at(m) Word ",":
        return no
    if at(m + 2) "}":
        return yes
    i <- place(m + 2) - 1
    while isTrivia(i):
        if hasLineFeed(i):
            return yes
        i <- i - 1
    return no
```

`hasLineFeed(i)` says whether the text of the token at the place `i` has a line break in it. In `Base,` with the next member on a new line, `Base` is a type. In `a, b int` on one line it is the first of two names. This is the only place in these two chapters where a line break matters. All it decides is what the checker will say.

## An enum

```pseudo | An enum and its variants.
enumDecl():
    start(EnumDecl)
    modifiers()
    bump()               -- enum
    expect Name
    if at "<":
        genericParams()
    expect "{"
    while not at ( "}" | EOF ):
        if not eat ";":
            m <- modifierCount()
            if at(m) "fn":   -- old
                fnDecl()
            else if at
                    ( TYPEIDENT | "@" ):
                variant()
            else:
                error()
            memberEnd()
    expect "}"
    finish()

variant():
    start(Variant)
    while at "@":
        declAttribute()
    expect TYPEIDENT
    if at "(":
        typeEntries(no)
    if eat "=":              -- old
        expr()
    finish()
```

A variant's name starts with a capital letter, so it is a `TypeIdent`. That is a rule of the parser: `enum E { dot }` is an error here, and not in the checker. A variant can have attributes, `@default Red`, but no modifiers.

What a variant carries is read by `typeEntries`, the procedure for [lists in types](types.md#tuples-and-function-types). `Circle(r: f64)` names its part, and `Pair(int, int)` has two without names. One answer of [`paramsNamed`](functions.md#names-or-only-types) holds for the list. The argument `no` means that a `...` cannot start an entry without a name. The parentheses are tokens of the `Variant` itself, and there is no `ParamList` around them.

```decls-steps | Both kinds of variants.
enum Shape { Circle(r: f64), Pair(int, int), Dot }
```

## An interface

```pseudo | An interface.
interfaceDecl():
    start(InterfaceDecl)
    modifiers()
    bump()               -- interface
    expect Name
    if at "<":
        genericParams()
    interfaceBody()
    finish()

interfaceBody():
    expect "{"
    while not at ( "}" | EOF ):
        if not eat ";":
            if atMethod(modifierCount()):
                fnDecl()
            else:
                modifiers()
                typeRef()
            memberEnd()
    expect "}"

atMethod(m):
    return at(m) "fn" or at(m) Word "("
            or at(m) LowerWord "<"
```

A member is a method, or else a type. The methods are read by [`fnDecl`](functions.md#the-function), with the `fn` or without it. A type names another interface, whose methods are then wanted too, or lists types, as `~int | ~f64` does for a constraint.

Which it is shows in the token after the word. A `(` makes it a method. A `<` does so only after a word with a small letter: [[rule:LowerWord]] is [[rule:Word]] without `TypeIdent`. `Container<int>` is therefore the type, and `map<T>(f: int)` a method.

{{check decls-files}}
| File | The parser | Why |
| --- | --- | --- |
| `struct S { pub: int, pub mut: bool }` | taken | a field may be called like a modifier |
| `struct S { @pub: int }` | refused | `pub` is the attribute's name, and the field has none |
| `struct S { fn: int }` | refused | `fn` starts a function |
| `struct S { a: int b: int }` | refused | nothing separates the fields |
| `struct S { a: int,, b: int }` | refused | a `,` belongs to the member before it |
| `struct S { a: int;; b: int }` | taken | a `;` may stand alone |
| `enum E { dot }` | refused | a variant starts with a capital letter |
| `enum E { A(int, b: f64) }` | taken | `int` is now the name of a field |
| `enum E { A(...int) }` | refused | the argument `no` of `typeEntries` |
| `interface I { a() b() int }` | refused | `b` is the result of `a` |
| `interface I { a(); b() int }` | taken | |
| `interface I { List<int>; ~int \| nil }` | taken | types |
| `interface I { list<int>; }` | refused | a small letter: a method, whose parentheses are missing |

## What is left to the checker

The parser takes much that has no meaning. What the compiler says of these comes from the [[checker]]. Some it takes as well.

{{check diagnostics}}
| File | What the compiler says |
| --- | --- |
| `fn f();` | `fn f has no body` |
| `fn f(self) {}` | `self is a method's: write fn f(self) in an impl block, impl T { ... }, or give the parameter a type` |
| `fn f(int, b: string) {}` | accepted: `int` is a parameter's name, and its type `string` |
| `fn f(t: (a: int, b: int)) { _ = t.0; }` | `the elements of a tuple have no names` |
| `fn a() {} fn s = { a, () => {} };` | `() => {} is not a function of this package` |
| `fn f<N const string>() {}` | `a constant parameter is an int or a bool, not string` |
| `fn f(a: *nil) {}` | `nil is not a type` |
| `fn f(a: List<int, int>) {}` | `List takes 1 arguments, not 2` |
| `struct S { int }` | `Gloss has no struct embedding` |
| `var a, b, type = 1, 2;` | `type is a reserved word` |

## How to test your own

Print your tree in the form of the figures on these pages: for each node its kind, start and end, two spaces deeper than its parent, and for each token that is no trivia its kind and its text in quotes. In the text `"` and `\` get a `\` before them. A line break is `\n`, a tab `\t`, a byte that is no UTF-8 `\xff`, and any other character that cannot be printed `\x01` below 128 and `\u200b` above. That is the format of the compiler's own `cst.dump`, which [[1.4]] describes. In `docs/internals`,

```text
gloss run ./grammar -tree FILE
```

prints it for a file. Then compare, in this order:

1. **The text.** Put the texts of all leaves of your tree together, trivia among them. It has to be the source again. This finds tokens that were lost or read twice, and needs no second parser.
2. **The files of the Gloss tree.** There are about {{m decls.files}}, with {{m decls.declarations}} declarations. If you have no expressions yet, close every node of an expression and every `Block` in both trees.
3. **Sentences made from the grammar**, `gloss run ./grammar -sentences 1000`. They have forms next to each other that no program has.
4. **What is refused.** Take a declaration out of a file, and leave out a token, double it, or put another in its place. `glossc parse FILE` prints nothing if the compiler takes the result. About six of seven are refused. Your parser has to refuse the same ones, and give the same tree for the others.

The last of these is worth the most. No file has a field that is declared as `pub nil: *byte`, so a parser that reads it wrongly still gets every file right. The site's check does all of this on the pages: for every file, for 60,000 declarations with something changed or made from pieces, and for as many cases of [the question of the `<`](angles.md).
