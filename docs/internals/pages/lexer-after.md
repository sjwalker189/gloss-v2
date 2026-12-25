title: After the loop
tab: After the loop
need: The pass for opaque is required. The checks for older Gloss are optional: a new implementation has no older code to report.
search: The passes that run over the finished list of tokens in the Gloss compiler. One makes the word opaque a keyword before struct, enum or type. The others tell a file of today's Gloss from one that ends its statements with line breaks, by the line breaks that only the older kind can have.

```lex tape point=opaque | The same word twice. Before `struct` it is a keyword, elsewhere a name.
pub opaque struct Key { opaque: int }
```

Some questions are easier to answer when all the tokens are there. Three functions go over the finished list. One is a part of the lexer and changes a kind. The other two change nothing: they answer whether the file is of an older Gloss, and where the first sign of it is.

## The word opaque

`pub opaque struct Key` declares a type whose values only its own package can make. `opaque` was a possible name before it had this meaning, so it is a keyword only directly before `struct`, `enum` or `type`.

In the loop, the lexer would have to look past the spaces and comments after the word and read the word that comes next. With the list made, the next tokens are simply there.

{{code compiler/lib/syntax/syntax.gl scan}}

`scan` is the function that the parser calls. It makes the lexer, runs the loop, then makes the pass, and returns the tokens with [the messages](lexer-errors.md#the-list-of-messages). Most tools want only the tokens, and call `tokenize`, which drops the messages.

{{code compiler/lib/syntax/syntax.gl tokenize}}

```pseudo | The pass.
for each Ident with the text 'opaque':
    find the next token that is no trivia
    if its kind is Struct, Enum or Type:
        change the Ident's kind to Opaque
```

The pass does not look at what is before the word. `a.opaque struct` changes too, which can only stand in a program that is wrong anyway.

Changing a kind in place moves nothing, since the lengths stay the same.

## Files of older Gloss

Until December 2026 a line break ended a statement in Gloss, as in Go. Now a `;` does, and line breaks are white space. The parser can still read the older form. It is an error, but the tool that rewrites old files needs the tree, and the compiler wants to say one clear thing about such a file and not a hundred.

So before parsing, the compiler asks which of the two kinds of file it has. No mark in the file says it. The line breaks do.

## The bare line break

In today's Gloss a line break may stand between any two tokens. But some pairs of tokens never stand side by side in a correct file, with a line break or without one. In `x = 1` and on the next line `y = 2`, the `1` is followed by `y`. Today's Gloss would have a `;` there.

A line break is **bare** if it stands between a token that ends an operand and one that starts a statement or another operand, where today's Gloss has a `;` or nothing that makes sense. A correct file of today's has no bare line break, however its lines are broken. An older one has one after nearly every statement.

The last statement of a block needs no `;`, so a line break before a `}` says nothing.

The decision is made at each token that follows a line break. It needs the token before the break, the token after it, and some knowledge of what the break is in: the head of a function may be broken after its parameters, and there `)` and a type stand side by side in a correct file.

## Going through the lines

One function goes over the tokens, and calls a given function for each line's end with two things: the last token before it, and whether the break is bare. The end of a line is a `Whitespace` token with a line feed in it that comes after some token that is not trivia. It is judged when the next token that is no trivia is reached, `EOF` included. So these follow:

- Blank lines, and lines that hold only a comment, are not lines of their own.
- A line break inside a block comment is not seen.
- The last line of a file counts only if a line break follows it.
- Brackets make no difference: a line inside parentheses is a line.

{{code compiler/lib/syntax/semis.gl eachLine}}

On its way the function keeps what the decision needs:

| Kept | What it is |
|---|---|
| `last` | the place in the list of the last token that is not trivia |
| `stmt` | the place of the token that the present statement or declaration starts with: the first token of the file, and each token that follows a `;`, a `{`, a `}`, a bare line break, or one of the two parentheses of a group |
| `parens` | a stack with an entry for each open parenthesis: that of a function's *parameters*, that of a *group*, or another |
| `groupStart` `groupEnd` | the places of the latest group's parentheses. A **group** is what stands in `const ( ... )`: its `(` follows `const`, `var`, `type` or `import` directly |
| `paramsEnd` | the place of the `)` of the latest parameters. The `(` of parameters is the first one after an `fn`, so that type parameters may stand between |
| `braces` | how many braces are open |
| `methods` | the depth of braces inside the interface that is being read, or -1. An interface's `{` is the first one after the word `interface` |

A `)` without its `(` finds the stack empty and changes nothing. A `}` without its `{` takes `braces` below 0. At exactly -1 the number is equal to the first value of `methods`, and the lines there are judged as an interface's. This is an accident of the source, which only a file with a `}` too many can show. A rebuild that wants the same answer for every input has to copy it.

## Whether a line break is bare

It is not bare if the token before it is the `)` that ends a group, since a group needs no `;`. Nor is it if that token ends no operand. These kinds do, and the function `endsOlder` tests for them:

{{check bare}}
| Kinds before the break | Example |
|---|---|
| `Ident`, `TypeIdent` | `x = y` |
| `Int`, `Float`, `String`, `Char`, `TemplateTail`, `True`, `False`, `Nil` | `x = 1` |
| `RParen`, `RBracket` | `f()` |
| `Inc`, `Dec` | `i++` |

The list is not [the one for `<`](lexer-elements.md#what-can-end-an-operand). `return` is missing, since today's Gloss may go on with the value on the next line, and `++` is there, since nothing can follow it.

The token after the break is asked next. It has to start something.

{{check bare-operand}}
| Kinds that start an operand or a type | |
|---|---|
| `Ident` | but not if its text is `in`: then the break is not bare |
| `TypeIdent`, `True`, `False`, `Nil`, `Int`, `Float`, `Char`, `TemplateHead`, `Unsafe`, `Echo`, `Clone`, `Default` | |

{{check bare-statement}}
| Kinds that start a statement or a declaration | |
|---|---|
| `Import`, `Pub`, `Mut`, `Var`, `Const`, `Enum`, `Type`, `Extern`, `Foreign`, `Opaque` | declarations |
| `For`, `Break`, `Continue`, `Yield`, `Return`, `Switch`, `Match`, `Case`, `Defer` | statements |
| `At` | an attribute |

Four kinds depend on more:

- `Fn` starts a type if a `(` follows it, `fn(int) int`, and a declaration if not.
- `Struct` and `Interface` start a type if a `{` follows, and a declaration if not.
- `If` starts a statement, unless it is the guard of a match's arm, which `isGuard`, below, finds out. It looks for a `=>` from the `if` on, and gives up at a `{`, a `}`, a `;` or the end of the file. A `=>` counts only where the depth of brackets is exactly 0. Parentheses and square brackets share that one number, so a `)` or a `]` without its opening takes it below 0, and a `=>` after it does not count. Before a guard the break is not bare.
- `EOF` makes the break bare if the present statement starts with `package`, and not bare if it does not. A package clause is the one thing that needs its `;` at the end of a file too.

After any other kind the break is not bare. Those are the operators, the brackets, the `;`, and the words that go on with what stands before, such as `else`. A `String` is among them, although it is an operand: a string under a field of a struct is the field's tags.

Now the token after the break either starts an operand or a type, or it starts a statement. The rest depends on what stands around the token before the break. `before` is the token before that one.

```pseudo | Whether the break is bare, after the lists above. The first line that applies decides.
if the token before the break is
        the name val, in, impl, extend,
        export, spawn or todo:
    not bare
if it is a ')':
    p <- the token before its '('
    if an operand follows, and the ')'
            ends the parameters or
            p is the name transmute:
        not bare
    before <- the token before p
if before is '@' or '<':
    not bare
if the break is not among the methods of
        an interface nor in a header:
    bare
if it is among methods, an operand
        follows that is no fn, and after
        that a '(':
    bare
if an operand follows, or 'for', or if
        'const' follows and before is ',':
    not bare
bare
```

The two uses of `before` are attributes and type parameters. In `@open` and `@deprecated("x")`, before the name stands an `@`, and a declaration may follow on the next line. In `<T any` the name after a `<` is followed by a type.

The `(` that belongs to a `)` is looked for from the `)` backwards. Each `)` on the way adds one, the first included, and each `(` takes one away, until none is open. Other brackets are not looked at. The first token of the statement is the last one that is tried. If the `(` is not found, there is no `p` and no `before`.

A break is **in a header** if the statement it is in is a declaration that has not come to its braces. The function looks at the statement's tokens from the first, up to the one before the break. It steps over `pub`, `mut`, `extern`, `opaque`, the name `export`, and attributes: `@`, a name, and if a `(` follows, everything up to the next `)`. If the first token after these is `fn`, `struct`, `enum`, `type`, `interface`, `foreign`, or the name `impl` or `extend`, the break is in a header. If it is anything else, or if none is left, it is not.

{{code compiler/lib/syntax/semis.gl LineBreak.isBare}}

{{code compiler/lib/syntax/semis.gl LineBreak.isGuard}}

{{code compiler/lib/syntax/semis.gl LineBreak.opening}}

{{code compiler/lib/syntax/semis.gl LineBreak.inHeader}}

In these functions a token is given by its place in the list. `kind(i)` is its kind, or `EOF` for a place below 0, and `text(i)` its text. `after(i)` is the place of the next token that is not trivia, and never past the last one. The method `before(i)` is the place of the one before, or a number below 0 if there is none; so it is for an `i` below 0 too, such as the -1 that `opening()` gives if it finds no `(`.

## Which kind of file it is

`usesSemicolons` counts two sorts of lines: the bare ones, in `bare`, and of the others those that end in a `;`, in `semis`. Lines inside brackets count like all others.

```pseudo | Whether the file ends its statements with semicolons.
bare = 0
    or (semis > 0 and semis * 8 >= bare)
```

{{code compiler/lib/syntax/semis.gl usesSemicolons}}

A file without a bare line break is today's. That is so for a file with nothing to go by, such as an empty one or a single function on one line.

The second half is for a file of today's with mistakes in it, such as a forgotten `;`. The parser reports each of those, and should not take the file for an older one because of them. Eight bare lines to each `;` are allowed. A file of the older form has almost no `;` at all, so the limit does not have to be exact.

## Where the first bare line is

If the answer is no, the parser reads the file by the older rules, and the compiler reports one error about its form. `firstBareLine` says where. It goes through the lines in the same way, and stops at the first break that is bare. What it returns is **the offset just past the last token before the break** that is not trivia. In `x = 1 // one` that is the offset after the `1`, where the `;` belongs, and not the end of the comment or of the line. If no break is bare it returns nothing.

{{code compiler/lib/syntax/semis.gl firstBareLine}}

It does not ask what kind of file it is. For a file of today's with a `;` missing it returns a place too, but there no one calls it.

The message says what to do: "this file ends its statements with line breaks: Gloss ends them with ;", with the name of the tool that adds them.

## Edge cases

{{check semis}}
| File | Counts as | First bare line ends at | Why |
|---|---|---|---|
| empty | today's | none | nothing is bare |
| the bytes `fn f() int { g() }\n` | today's | none | the line ends in `}` |
| the bytes `x = 1\n` | today's | none | the file ends after the break, and needs no `;` there |
| the bytes `x = 1 // one\ny = 2\n` | older | 5 | one bare line break, and no `;` |
| the bytes `package main\n` | older | 12 | a package clause needs its `;` |
| the bytes `package main` | today's | none | no line break |
| the bytes `a\nb\nc\nd\ne\nf\ng\nh\ni;\n` | today's | 1 | 8 bare lines to one `;`: the limit is included |
| the bytes `a\nb\nc\nd\ne\nf\ng\nh\ni\nj;\n` | older | 1 | 9 are too many |
| the bytes `x = f()\n\t.a()\n\t.b()` | today's | none | a chain of calls: no operand and no statement starts with a dot |
| the bytes `const (\na = 1\nb = 2\n)\nfn f() {}` | older | 13 | the lines of a group are lines; the one after its `)` is not bare |
| the bytes `f(\na\nb\n)` | older | 4 | parentheses do not protect a line |
| the bytes `fn f(\na: int\n) int { a }` | today's | none | no operand follows `int` |
| the bytes `fn f()\nint { 1 }` | today's | none | a result may follow the parameters |
| the bytes `fn f() int\nfn g() int\n` | older | 10 | a declaration may not follow a header |
| the bytes `@open\nstruct S {}\n` | today's | none | the attribute's name has an `@` before it |
| the bytes `interface I {\na()\nb() int\n}` | older | 17 | the name after the break is followed by a `(`: the next method |
| the bytes `interface I {\na()\nint;\n}` | today's | none | the method's result |
| the bytes `match x {\nA\nif b => 1,\n}` | today's | none | the `if` is a guard |
| the bytes `match x {\nA\nif b { }\n}` | older | 11 | this `if` is a statement |
| the bytes `x\nif b) => 1;` | older | 1 | after a `)` without its `(` the depth is -1, and the `=>` does not count |
| the bytes `@a(b(c))\nfn f() {}` | today's | none | the `(` of the last `)` is the first one, with the attribute's name before it |
| the bytes `@a([)\nfn f() {}` | today's | none | a square bracket is not looked at on the way back |
| the bytes `@{(x)\nfn f() {}` | today's | none | the statement starts at the `(`, which is still looked at |
| the bytes `return\nx\n` | today's | none | the value may be on the next line |
| the bytes `` x = `a\nb`\n `` | today's | none | a line break in a string is in no `Whitespace` |
| the bytes `}\nx = 1\ny = 2\n` | today's | none | the accident above: at depth -1 an operand after the break does not count |

## Why it is done on tokens

Looking for line ends in the text would be fooled by strings, comments and templates with line breaks in them. On tokens it is a loop and a few questions about neighbours. The parser cannot answer it, since it has to know before it starts. And it is not enough to look at how lines end: today's Gloss lets any line end anywhere, and a function whose last line is its value has a line without a `;` that is as it should be.
