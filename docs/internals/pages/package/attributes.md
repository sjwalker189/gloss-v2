title: Attributes, # forms and opaque types
tab: Reading attributes
chapter: 2.6
place: 3
need: Required for the runtime, whose files have hundreds of attributes. For programs alone you can accept @noinline, @open and @deprecated, and do nothing with them.
search: What the Gloss checker asks each file by itself before it looks at any name. It gives the steps that judge every attribute, with the declarations it may stand on and what it takes, where a deprecated name is noted down, the steps for lines that begin with a # sign, and the rule for the word opaque.

```gloss-part
@noinline
fn area(s: Shape) f64 {
	...
}
```

`@noinline` is a wish: `area` is not to be copied into the functions that call it. To the parser an [[attribute]] is an `@`, a name, and perhaps something in parentheses. It takes any name before any declaration. So `@noinlin` is read without a word, and if nobody looked further the wish would be lost, and nobody would be told. Somebody has to know all the names, and what each may stand on.

That is asked in the first step of [checking a package](passes.md#the-steps), of one file at a time and before any name of the program is known. It asks three things, in this order: what the attributes are, what the lines are that begin with a `#`, and where the word `opaque` stands. A fourth, about forms of older Gloss, has [a page of its own](../ref/older-forms.md) among the references.

What comes in is the file's text and its [tree](../tree/tree.md). What goes out is messages, and three tables of the package: the names that are deprecated, open and opaque.

[The reference page](../ref/attributes.md) has the list of all attributes with their meaning, and that of the forms.

## Every attribute of the file

An attribute is a node [[node-kinds:DeclAttribute]], a child of the declaration that it stands before. Its name is the first token of the kind `Ident` in it. What it takes, its *arguments*, are those of its children that are [expressions](../ref/node-kinds.md). The parser makes one for each value between the parentheses.

```pseudo | All attributes below the node n. It begins with the root of the tree.
attributes(n):
    for each child node c of n that is no
            DeclAttribute:
        attributes(c)
    seen <- an empty list
    for each child a of n that is a
            DeclAttribute, in order:
        name <- the text of a's first
            Ident, or "" if it has none
        if name is in seen, and the
                package is not of the
                base layer:
            say at a: "@NAME is written
                twice: take one out"
        else:
            append name to seen
            judge(n, a, name)
```

To say something *at a* is to say it at the first byte of the attribute, which is the `@`. A third `@noinline` is reported like the second, for the name is still in `seen`. After an `@` without a name the parser has reported that, and the name is empty here. It gives `unknown attribute @` all the same.

It does not matter that the inner declarations are judged first. The messages are sorted, and no two attributes begin at one place.

### Judging one

`judge` has a case for each of five names, one for the thirteen that only functions have, and one for all others. The declaration `n` counts by its [[kind => 1.4]]. In a case the lines are tried from the top, and the first that applies is the only one that is said, but for the attributes of functions, where both lines may be.

{{check package-judges}}
| Attribute | If | The message |
| --- | --- | --- |
| `@linkname`, `@linknamestd` | `n` is neither an `FnDecl` nor a `VarDecl` | `@NAME names a function or a variable's symbol` |
| | it is an `FnDecl` that is a member, see below, and the package is not in the [runtime layer](../ref/path-rules.md#kinds-of-packages) | `@NAME names the symbol of a function of the package, and this is a type's: declare a function, and call it from here` |
| | there are two arguments or more | `@NAME takes the symbol's name, a string, or nothing (the package's own)` |
| | there is one, and its text does not begin with a `"` | `@NAME takes the symbol's name as a string` |
| `@default` | `n` is a `Variant` with an argument | `@default on a variant takes no value: the variant is the enum's default` |
| | it is a `TypeDecl`, and the arguments are not exactly one | `@default on a type takes its default value: @default(value)` |
| | it is a `StructDecl` | `a struct's default, T(), is its fields' default values: write them field Type = value` |
| | it is anything else but a `Variant` and a `TypeDecl` | `@default goes on an enum's variant, or on a type with its value` |
| `@deprecated` | the arguments are not exactly one, or `stringOf` gives none for it | `@deprecated takes what to use instead, as a string: @deprecated("use parse")` |
| | `n` declares no name that is kept, see below | `@deprecated goes on a function, a method, a type, a constant or a variable` |
| `@open` | `n` is neither a `StructDecl` nor an `EnumDecl` | `@open goes on a struct, which may then gain fields, or an enum, which may gain variants` |
| | there is an argument | `@open takes nothing` |
| one of the thirteen | `n` is no `FnDecl` | `@NAME is an attribute of a function` |
| | there is an argument | `@NAME takes no arguments` |
| anything else | always | `unknown attribute @NAME` |

NAME is the name as it was written. The thirteen are

{{check package-functions}}

| The attributes of functions |
| --- |
| `noinline` `nosplit` `noescape` `norace` `nocheckptr` `systemstack` `nowritebarrier` `nowritebarrierrec` `yeswritebarrierrec` `uintptrkeepalive` `uintptrescapes` `cgo_unsafe_args` `registerparams` |

A **member** is a function whose parent in the tree is one of these: `StructDecl`, `EnumDecl`, `TypeDecl`, `InterfaceDecl`, `InterfaceType`, `ExtendDecl`. The last is an `impl` block. So a static function is a member too.

Empty parentheses are no argument: `@nosplit()` is accepted. An argument is not worked out. `@linkname("a" + "b")` begins with a quote and passes, and `@default(f())` passes here, for the value of a `@default` is looked at with the bodies, in step 18.

Only the string of a `@deprecated` is needed now. It is made from the text of the argument, without the white space and the comments around it:

```pseudo | The string that a @deprecated keeps, or none. T is the text of its argument.
stringOf(T):
    if T has less than two bytes, or its
            first is not its last:
        return none
    S <- T without these two bytes
    if T begins with a backquote:
        put "${" in the place of each
            "\${" in S, and then take out
            all carriage returns
        return S
    if T does not begin with a '"', or S
            has a '"' with no '\' before
            it that begins an escape, or
            an escape that is none:
        return none
    return S with its escapes replaced
```

[The page on strings](../lexer-strings.md) has the escapes. `stringOf` looks at a text and not at a token, and that is a small mistake of the compiler. The template `` `use ${x}` `` is taken for the string `use ${x}`, and `` `a` + `b` `` for the string `` a` + `b ``. With double quotes the same is refused. A rebuild should ask for a literal with a single token.

An `OverloadDecl`, `fn show = { a, b };`, is no `FnDecl`. No attribute may stand on it.

### Why the argument of @linkname is a text

`@linkname` ties a function to a symbol of another package, and the linker does what it says without a question. So the checker asks once more, in step 23, when the imports are known. A file that uses it has to say so by importing `std.unsafe`:

```pseudo | Step 23. The declarations at the top of a file are looked at, and none inside of them.
linknames():
    if the package keeps Go's features, or
            is in the runtime layer:
        return
    for each file f, in order, that does
            not import std.unsafe:
        for each declaration d of f:
            for each attribute a of d, if
                    its name begins with
                    "linkname":
                say at a: "@NAME is for a
                    file with import
                    std.unsafe;, since
                    nothing checks that
                    the symbol is what the
                    declaration says"
```

The test is on the beginning of the name, so that it catches `@linknamestd`. It also catches `@linknames`, which is unknown and has been reported as that. Then two messages stand at one place.

## Where a deprecated name is kept

`@deprecated("use parse")` does nothing to the package itself. Whoever uses the name in *another* package is warned. So the name has to be written down in a way that a use can look up. The package has a table for it, from a key to the text. For a method the key is the name of the type, a `·` and the name of the method, so that a method `size` and a function `size` are two things.

```pseudo | The keys for the declaration n, none if it cannot be deprecated.
nameOf(n):
    the first direct token of n that is an
        Ident or a TypeIdent, or none

keys(n):
    if n is a ConstDecl or VarDecl:
        return each name that it declares
    if n is a StructDecl, EnumDecl,
            TypeDecl or InterfaceDecl:
        return nameOf(n), if there is one
    if n is no FnDecl, or nameOf(n) is
            none:
        return nothing
    p <- the parent of n
    while p is there:
        if p is a StructDecl, EnumDecl,
                TypeDecl or InterfaceDecl:
            if nameOf(p) is none:
                return nothing
            return nameOf(p) + "·" +
                nameOf(n)
        if p is an ExtendDecl:
            T <- the type that it is for
            if T is a NameType with one
                    word:
                return T + "·" + nameOf(n)
            return nothing
        p <- the parent of p
    return nameOf(n)
```

[The views](../ref/node-views.md#the-functions) give the names that a constant or a variable declares, `ValueDecl.names`, and the type that a block is for, `ExtendDecl.typ`. A word of a `NameType` is a token `Ident` or `TypeIdent`, so `kit.S` has two. The arguments in `Stack<T>` are nodes, and do not count.

`nameOf` is not `FnDecl.name`. A function may be named by a word of the language, `fn default()`, and then its token is no `Ident`. So such a function has no key, and the compiler refuses its `@deprecated` as if it stood on something else. That is a mistake too: a rebuild should take [the name that the view gives](../tree/views.md#how-a-part-is-found).

If `keys` gives something, each key gets the text, and a later text for the same key takes the place of the older one. `const ( A = 1; B = 2; )` is a node that holds two `ConstDecl`s. It declares no name itself, so an attribute before it is refused, and one before each constant in it is not.

`@open` puts the name of the struct or enum into the package's table of open types. Both tables go [into the export data](../ref/carriers.md) with the rest of the package.

## Lines with a number sign

`#build linux` is a comment to [the lexer](../lexer-comments.md#lines-that-start-with-a-hash), and so is `#buidl linux`. The build command has read the first before the compiler was started. The second it has passed over like any comment, and compiled the file for every system. So the checker goes through the comments, and refuses what looks like a form and is none.

It is stricter about where a `#build` may stand, too. The build command looks for the line at the top of the file only. One that stands further down would mean nothing.

And it looks for a third thing. In Go such lines are comments, `//go:build linux` and `//go:nosplit`. Someone who brings a file from there has to be told that Gloss does not read them.

```pseudo | The comments of the file with the text src. T is the text of the token t.
forms(src):
    code <- no
    for each token t that the lexer cuts
            from src, in order:
        if t is no Comment:
            if t is neither Whitespace nor
                    EOF:
                code <- yes
        else if T begins with
                "//go:build", and t starts
                at 0 or the byte before it
                is a line feed:
            E <- T behind these ten bytes,
                without white space at
                its two ends, by Unicode
            say at t: "a build constraint
                is written #build E, not
                //go:build"
        else if T begins with "//go:" or
                "//gloss:", and
                startsLine(t):
            directive(t)
        else if T has a '#' first and an
                ASCII letter behind it:
            form(t)

form(t):
    name <- the letters, digits and '_'
        behind the '#', as many as follow
    if name is one of the six below:
        return
    if name is not "build":
        say at t: "unknown #NAME"
    else if code:
        say at t: "#build must come before
            the file's code"
    else if not startsLine(t):
        say at t: "#build must start its
            line"

directive(t):
    v <- the letters a to z and '_'
        behind the first ':', as many as
        follow
    if v is empty: return
    say at t: "a //go:V directive is
        written W"

startsLine(t):
    i <- the byte before t
    go back with i over spaces, tabs,
        carriage returns, form feeds and
        vertical tabs
    return whether i is a line feed, or
        before the first byte of the file
        that is no byte order mark
```

The six forms are for packages that link with a library of the system. They are passed on to the linker:

{{check package-links}}

| Forms for the linker |
| --- |
| `cgo_import_dynamic` `cgo_import_static` `cgo_export_dynamic` `cgo_export_static` `cgo_ldflag` `cgo_dynamic_linker` |

W, what should have been written, is `#V ...` if V is one of the six, `@V("sym") on the declaration` for `linkname` and `linknamestd`, and else `@V`. Nobody asks whether there is an attribute V.

- `code` is set by every token but white space and comments, so a lone `;` counts.
- A block comment is a comment, and its text begins with `/*`. So nothing in it is a form.
- `T` goes to the end of the line, without the line feed. A carriage return before the line feed belongs to it, and is taken off as white space.
- White space of E is that of [the messages](messages.md#sorted-and-on-one-line), so a no-break space goes too. That of `startsLine` is the five bytes in the box.
- The six may stand anywhere in the file. An `#embed(` is no comment, and never comes here. With a space before the parenthesis it is one, and gives `unknown #embed`.

The test for `//go:build` is not `startsLine`. It wants the very first byte of the line. So an indented one falls to the next case, whose message proposes an attribute `@build`, which does not exist. A `//go:builder` is taken for a build constraint `er`. Both are small mistakes of the compiler. The better test is `startsLine`, and a white space or the end behind the word.

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `#build linux\n@nosplit() fn f() {}\n#cgo_ldflag "-lm"\n` | accepted |
| `kit` | `/* a */ #build linux\n;\n#build linux` | `a.gl:1:9: #build must start its line` `a.gl:3:1: #build must come before the file's code` |
| `kit` | `  //go:build linux\n//go:builder\nfn f() {} //go:nosplit` | `a.gl:1:3: a //go:build directive is written @build` `a.gl:2:1: a build constraint is written #build er, not //go:build` |
| `kit` | `//go:linkname f g\n// go:nosplit\n//go:Up\nfn f() {} #odd one` | `a.gl:1:1: a //go:linkname directive is written @linkname("sym") on the declaration` `a.gl:4:11: unknown #odd` |
| `kit` | `@noinline @noinline("a") @odd fn f() {}` | `a.gl:1:11: @noinline is written twice: take one out` `a.gl:1:26: unknown attribute @odd` |
| `kit` | `@nosplit("a") struct S {}` | `a.gl:1:1: @nosplit is an attribute of a function` `a.gl:1:1: @nosplit takes no arguments` |
| `kit` | `@linknames fn f() {}` | `a.gl:1:1: unknown attribute @linknames` `a.gl:1:1: @linknames is for a file with import std.unsafe;, since nothing checks that the symbol is what the declaration says` |
| `kit` | `@deprecated("a") fn default() {}` | `a.gl:1:1: @deprecated goes on a function, a method, a type, a constant or a variable` |
| `kit` | `@deprecated("a") const (\nA = 1;\n)` | `a.gl:1:1: @deprecated goes on a function, a method, a type, a constant or a variable` |
| `runtime` | `package runtime; @nosplit @nosplit fn f() {}` | accepted |

## Opaque types

`pub opaque struct Key { ... }` is a type that others may hold and hand around, and only its own package can make. The parser leaves the word as a token `Opaque` in the declaration. The checker asks it to make sense, and writes the name down.

```pseudo | The declarations at the top of a file.
opaques(root):
    for each child d of root that is a
            StructDecl, EnumDecl or
            TypeDecl, and has a direct
            token Opaque:
        if d has no direct token Pub:
            say at d: "opaque goes on a
                pub type: one that isn't
                pub is closed to other
                packages already"
        else if d is a TypeDecl with a
                direct token Assign:
            say at d: "an alias can't be
                opaque: it is the type it
                names; declare a new type,
                type T U"
        else if d has a name:
            add it to the package's opaque
                types
```

To say it *at d* is to say it at its first byte, and an attribute before the type is a part of `d`. So `@odd opaque struct Key {}` gets two messages at one place. The one about the attribute comes first, since the attributes were looked at first:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `@odd opaque struct Key {}` | `a.gl:1:1: unknown attribute @odd` `a.gl:1:1: opaque goes on a pub type: one that isn't pub is closed to other packages already` |
| `kit` | `pub opaque type Id = int;` | `a.gl:1:1: an alias can't be opaque: it is the type it names; declare a new type, type T U` |
| `kit` | `pub opaque type Id int;` | accepted |

## Cost

Most files have no `@`, no `#`, no `//go:` and no `//gloss:` in them. The compiler searches the text for these first, and spares itself the walk and the second run of the lexer if they are not there. The result is the same without this.

## Why it is done first, and apart

Each of these questions is about the *text* of one file. They could be asked at any time, by whoever comes past the declaration. In the compiler they stand together at the start for one reason that matters: the tables of deprecated, open and opaque names have to be complete before a body is looked at, and the declarations are in no useful order.

An attribute that is not known is an error and not a warning. A misspelled `@nosplit` in the runtime makes a program that crashes once a week.

## How to test your own

For each attribute, put it before each kind of declaration, without an argument, with a string and with a number. Compare with [the table of attributes](../ref/attributes.md#attributes). Then draw files from pieces: an attribute or two, a modifier, a declaration, a comment with a form, white space of all sorts, a byte order mark at the start. Compare the messages with those that the compiler gives when you call it by hand, and compare the three tables through what an importing package is told.

The site's check does so. It has the steps of this page and of [the one on older forms](../ref/older-forms.md) as a program, and compares it with the checker on four thousand such files and on the files of the tree that have an attribute or a form.
