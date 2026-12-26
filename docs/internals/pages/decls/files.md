title: Files, imports and values
tab: Parsing a file
chapter: 1.5
place: 2
need: Required. What is marked `old` can be left out, and what is marked `base` is needed only to compile [some packages](#what-can-be-left-out) of the Gloss tree as they are written.
search: How the Gloss parser reads a whole file. It covers the package clause, the semicolon after a declaration, modifiers and attributes, the choice of the kind of declaration, dotted imports, constants, variables and types, and groups in parentheses, each as a procedure in pseudocode.

```decls-tree SourceFile | A small file, and its tree. Each declaration is a child of the file, and so is the `;` behind it.
import std.math.{sqrt};
pub const Limit: int = 3;
type ID = int;
```

A file is a package clause, which may be missing, then imports, then the other declarations. Two things have to be decided for each declaration: what kind it is, and where it ends. The first is not always seen at the first token, because words such as `pub` may stand before it. The second depends on the last token.

## The file

```pseudo | A file, from its first byte to its last.
sourceFile():
    b.startNode(SourceFile)
    if at "package":
        packageClause()
        expect ";"
    while not at EOF:
        if not eat ";":
            declaration()
            declarationEnd()
    flushTrivia()
    finish()

packageClause():
    start(PackageClause)
    bump()               -- package
    if at "unsafe":
        remap(Ident)
    expect IDENT
    finish()
```

A `;` alone is nothing, so any number of them may stand between two declarations. The name of a package has to be an `Ident`, a name that starts with a small letter: `package Shapes;` is an error. The one keyword that may stand there is `unsafe`, and becomes an `Ident`. The package clause needs its `;` even if the file ends there.

After the last declaration the file may end in white space and comments, and `flushTrivia` puts these into the root before it is closed.

## Where a declaration ends

A declaration ends with a `;`, unless it ends with a `}`, with the `)` of a group, or with the file.

```pseudo | After each declaration.
declarationEnd():
    if eat ";" or at EOF or afterBrace():
        return
    if groupEnd = pos:
        return
    error()

afterBrace():
    return pos - 1 is "}"
```

`afterBrace` asks only what the last token was, and not what it closed. So `const p = {a: 1}` needs no `;`, although its `}` ends an object and not a block. A parser that asked for a block would refuse files that the compiler takes.

A `)` ends most things that need a `;`, such as `const a = f()`. Only the one that closes a group stands for itself. The procedure that reads a group notes the place behind its `)` in `groupEnd`. If the parser is still there, the declaration was a group.

{{check decls-files}}
| File | The parser | Why |
| --- | --- | --- |
| `fn f() {} fn g() {}` | taken | after a `}` nothing is needed |
| `const p = {a: 1} const q = 2` | taken | whatever the `}` closed, and at the end of the file |
| `const ( a = 1 ) const b = 2;` | taken | the `)` of a group |
| `const a = (1) const b = 2;` | refused | this `)` is of an expression |
| `const a = 1 const b = 2;` | refused | a `;` is missing |
| `val a = 1;` | refused | `val` belongs in functions, and no branch of [`declaration`](#which-declaration) takes it |
| `;; const a = 1;; ;` | taken | each `;` alone is nothing |
| `const a = 1, ;` | refused | a value has to follow the `,` |

### Where a member ends

The declarations of types and the [`impl` blocks](functions.md#methods) have **members** in braces: the fields of a struct, the variants of an enum, methods. These end by a rule of their own, which the next two pages use.

```pseudo | After each member.
memberEnd():
    if eat ( ";" | "," ) or afterBrace():
        return
    if not at ( "}" | EOF ):
        error()
```

A `,` does what a `;` does here. After a `}` nothing is needed, as after a declaration, and before the `}` of the block nothing is needed either. The loops that read members take any number of `;` before each, but no `,`. So `{ a: int;; b: int }` is read, and `{ a: int,, b: int }` is an error.

## Modifiers and attributes

Before a declaration there may be **modifiers**, the words `pub`, `mut`, `extern`, `foreign` and `opaque` ([[Modifier => rule:Modifier]] in the pseudocode), and attributes such as `@noinline` or `@deprecated("use g")`, in any order and number. Which declaration it is shows only behind them.

The node of the declaration has to hold them too, and its kind is needed when it is opened. So the parser looks past them first, without reading, and counts. This is [[look-ahead rule 2 => look:2]] of the grammar as steps.

```pseudo | How many of the next tokens are modifiers and parts of attributes. attributeEnd gives the number of the first token behind the attribute whose @ has the number i.
modifierCount():
    i <- 0
    while at(i) ( "@" | Modifier ):
        if at(i) "@":
            i <- attributeEnd(i)
        else:
            i <- i + 1
    return i

attributeEnd(i):         -- from its @
    i <- i + 1
    if at(i) Word:
        i <- i + 1
    if not at(i) "(":
        return i
    depth <- 0
    repeat:
        if at(i) EOF:
            return i
        if at(i) "(":
            depth <- depth + 1
        if at(i) ")":
            depth <- depth - 1
        i <- i + 1
        if depth = 0:
            return i
```

Here `i` is not a place in the list, but the number of a token from here, as in `place(i)`. `at(m)` then asks about the first token behind all of them.

In the arguments of an attribute only round brackets are counted. That is enough, because in a correct file every other bracket is closed before the `)`. At the end of the file `attributeEnd` stops, or a missing `)` would make it look for ever.

This looking could be saved: with a checkpoint before the modifiers, the node could be opened behind them. The compiler counts, and it needs the number for members of a struct [in any case](members.md#the-members-of-a-struct).

When the kind is known, the same tokens are read.

```pseudo | Reading modifiers and attributes.
modifiers():
    while at ( "@" | Modifier ):
        if at "@":
            declAttribute()
        else:
            bump()

declAttribute():
    start(DeclAttribute)
    bump()               -- @
    if at Word:
        remap(Ident)
    expect IDENT
    if eat "(":
        while not at ( ")" | EOF ):
            expr()
            if not eat ",":
                break
        expect ")"
    finish()
```

The name of an attribute may be a keyword, and becomes an `Ident`. It may also start with a capital letter, whose kind is changed in the same way. The arguments may end in a comma. Whether there is such an attribute, and whether a modifier makes sense where it stands, is a question for [the checker](../ref/attributes.md): `pub import std.fmt;` is read without an error here.

## Which declaration

```pseudo | One declaration.
declaration():
    m <- modifierCount()
    if at(m) "import":
        if declared:
            error()
        importDecl()
        return
    declared <- yes
    if at(m) "fn":
        fnDecl()
    else if at(m) "struct":
        structDecl()
    else if at(m) "enum":
        enumDecl()
    else if at(m) "interface":
        interfaceDecl()
    else if at(m)
            ( "type" | "const" | "var" ):
        valueOrType(m)
    else if at ( 'impl' | 'extend' )
            ( Name | "<" ):
        extendDecl()
    else:
        error()
```

`impl` is no keyword, and neither is `extend`, the word of older Gloss for it. It starts a declaration if a name or a `<` follows it, and it takes no modifiers: the test is made at the next token, and not behind the modifiers.

An import after another declaration is an error. The build command reads the imports [from the beginning of the file](../lexer-parser.md#what-comes-between), and stops at the first declaration. It would not have seen this one.

## Imports

```decls-steps | The three forms that name something behind the path. Only the names in braces have a node of their own.
import std.text as t;
import std.math.{sqrt, Pi};
import std.slices.*;
```

```pseudo | One import. The path is a node, and what follows it stands beside that node.
importDecl():
    if at "import" "(":      -- old
        importGroup()
        return
    start(ImportDecl)
    modifiers()
    bump()               -- import
    importSpec()
    finish()

importSpec():
    if at STRING:            -- old
        importText()
        return
    if not at Name:
        error()
    start(ImportPath)
    bump()
    while at "." Word:
        bump()
        bump()
    finish()
    if at "." "*":
        bump()
        bump()
    else if at "." "{":
        bump()
        importNames()
    else if eat "as":
        expect Name

importNames():
    start(ImportNames)
    bump()               -- {
    while not at ( "}" | EOF ):
        if not eat ( "," | ";" ):
            expect Name
    expect "}"
    finish()
```

The path goes on as long as a `.` and a word follow. A word in it may be a keyword: `std.unsafe` has one. A `.` before a `*` or a `{` is no part of the path, and stands in the `ImportDecl`. The first name of a path cannot be a keyword.

Names in braces may be separated by any number of `,` and `;`. `{sqrt,, Pi;}` is taken. That is more than anyone needs. A rebuild may be stricter, and will then refuse files that the compiler takes.

Gloss before 1.0 wrote a path as a string, and could put several imports in parentheses. The parser still reads both, so that the tools which rewrite old files can use its tree. The checker refuses them.

```pseudo | The older imports. Leave them out, and the lines that call them.
importText():
    bump()
    if eat "as":
        if at "{":
            importNames()
        else:
            expect ( Name | "*" )

importGroup():
    start(ImportGroup)
    bump()               -- import
    bump()               -- (
    while not at ( ")" | EOF ):
        if not eat ";":
            start(ImportDecl)
            importSpec()
            finish()
    expect ")"
    groupEnd <- pos
    finish()
```

## Constants, variables and types

These three declarations differ in a word and in what comes behind it, and share the rest.

```pseudo | m is the number of modifiers before the keyword.
valueOrType(m):
    kind <- VarDecl
    if at(m) "const":
        kind <- ConstDecl
    if at(m) "type":
        kind <- TypeDecl
    if at(m + 1) "(":
        group(kind)
        return
    start(kind)
    modifiers()
    bump()               -- the keyword
    spec(kind)
    finish()

group(kind):
    start(DeclGroup)
    modifiers()
    bump()               -- the keyword
    bump()               -- (
    while not at ( ")" | EOF ):
        if not eat ";":
            start(kind)
            spec(kind)
            finish()
            if not at ( ")" | ";" ):
                error()
    expect ")"
    groupEnd <- pos
    finish()

spec(kind):
    if kind = TypeDecl:
        typeSpec()
    else:
        valueSpec()
```

### A group of declarations

`const ( A = 1; B = 2 )` declares two constants. The group is a `DeclGroup`, and each entry in it a `ConstDecl` like one that stands alone, but without the keyword. A later stage that wants to know whether something is a constant looks at the kind of the node, and never at the keyword.

```decls-tree DeclGroup | A group. The modifiers stand once, before the keyword, and hold for all entries.
pub const ( A = 1; B, C = 2, 3 )
```

Inside, a `;` is needed between two entries, even after a `}`. The rule for the end of a declaration does not hold here. Only the last entry may leave its `;` out.

### Values

```pseudo | What is behind const or var: names, a type, values. Each of the last two may be missing.
valueSpec():
    if at ( "mut" | "pub" ): -- old
        remap(Ident)
    expect Word
    while at "," Word:
        bump()
        bump()
    if eat ":":
        typeRef()
    else if at TypeStart:    -- old
        typeRef()
    if eat "=":
        expr()
        while eat ",":
            expr()
```

There may be several names and several values. That their numbers agree is not looked at here. A name may be a keyword to the parser, `var type: int;`, and the [[checker]], the stage after the parser, then says that it is reserved.

`const` and `var` also stand in functions. Those are statements with rules of their own, and [[1.8]] reads them; it uses `valueSpec` and `group` for some.

### Types

```pseudo | What is behind type.
typeSpec():
    expect Name
    if at "<":
        genericParams()
    eat "="
    typeRef()
    if at "{":
        methodBlock()
```

`type ID = int` gives a second name to a type, and `type ID int` makes a new type. The two trees differ in one token, the `=`. The checker looks for it.

A type that is no struct or enum may have [methods](functions.md#methods) in braces right behind it. In `type T struct { a: int }` the braces are read by [`typeRef`](types.md), as a part of the type, so `typeSpec` sees them only if the type before them has none of its own.

## What can be left out

A line of the pseudocode that ends in `-- old` is for a form of older Gloss, or of other languages. The checker refuses it in every program. (Two of them it lets through in the lowest packages, where no file has them: `mut` or `pub` as the name of a variable or a parameter, and a type alone, `Base,`, at the end of a line of a struct.) The parser reads it so that the message can say what to write, and so that a tool can rewrite the file. A line that ends in `-- base` is for a form that the checker allows only in the packages below the standard library and in a few others. There are three such forms: channels, `chan int`, the type `unsafe.Pointer`, and fields that are only a type. These directories of the Gloss tree have them, and no others do:

{{check decls-base}}
| Directory | Channels | Unsafe pointers | Unnamed fields |
| --- | --- | --- | --- |
| `runtime` | yes | yes | yes |
| `compiler/lib/backend`, `compiler/lib/internal` | yes | no | yes |
| `prelude` | yes | yes | no |
| `sys` | yes | yes | no |
| `std/lib/io`, `std/lib/process`, `std/lib/sync`, `std/lib/testing` | yes | no | no |
| `std/lib/c` | no | yes | no |

To leave a marked line out, leave out what is indented under it as well. If it is an `if` with an `else if` after it, that one becomes the `if`. If it goes on over several lines, the comment is on the last of them, and all go. A procedure that is then called by none goes too.

Without the lines marked `old` the parser gives the same trees for all files of the Gloss tree, except for the compiler's tests of the messages about such forms, whose names have `_err` in them. Without those marked `base` as well, it still gives the same for every file of the tools, the user interface library and the documentation, and for [the sentences](members.md#how-to-test-your-own) that the grammar's program makes. The site's check runs all of them both ways.

A parser without these lines refuses more than the compiler does. In a few places it takes more, or reads a member of a struct as something else:

{{check decls-without}}
| File | The compiler | Without `old` | Without both |
| --- | --- | --- | --- |
| `struct A { a int }` | taken | refused | refused |
| `struct A { foreign a: int }` | refused | taken | taken |
| `struct A { B,; }` | refused | taken | refused |
| `struct A { pub fn(int) int }` | refused | taken | refused |
| `struct A { pub List<int> }` | taken | another tree | refused |
| `fn f(c: chan int) {}` | taken | taken | refused |

In the second row the compiler takes `foreign` for a field's name without a colon, and then finds one. Without the marked lines it is a field `a`, with a modifier that means nothing there. In the next three rows there is no colon. Without `old`, every such member is a type without a name, as in the runtime.
