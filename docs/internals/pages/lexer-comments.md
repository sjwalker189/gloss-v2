title: Comments and # forms
tab: Lexing comments
need: Required. The # forms can be read as errors until the build command needs them.
search: How the Gloss lexer reads line comments, block comments and the forms that start with a hash, such as #build and #embed. It explains why a #build line is trivia and #embed is a name, and how the build command finds embedded files with the lexer.

```lex tape | A comment is a token like any other, kept in the list.
// area returns the area of s.
fn area(s: Shape) f64
```

Comments are for people, and the grammar has no place for them. The lexer finds where each ends, keeps it, and marks it as trivia, so the parser can step over it.

## The two kinds of comment

`//` starts a comment that ends before the next line break, or at the end of the file. The line break is not part of it, and belongs to the `Whitespace` after.

{{code compiler/lib/syntax/syntax.gl Lexer.readLineComment}}

`/*` starts one that ends with the first `*/` after it, on this line or a later one. Such comments do not nest: a `/*` inside means nothing.

{{code compiler/lib/syntax/syntax.gl Lexer.readBlockComment}}

If no `*/` comes, everything to the end of the file is one `Error` token, with an error at its start.

{{check messages}}
| What is wrong | Sample | The error covers | Message |
|---|---|---|---|
| a comment without its end | `a /* b` | `/* b` | `the comment that starts here has no closing */` |


A `/` that starts neither is an operator. A comment can start only in code. In strings, in templates, in the text of elements and in opening tags, `//` is not one.

## Lines that start with a hash

The byte `#` begins a few forms that are addressed to the tools and not to the program.

```pseudo | The rule at a '#'.
if the source goes on with '#embed(':
    push Ident, for the bytes '#embed'
else if a letter follows:
    read a line comment, from the '#'
else:
    push Error, for the '#'
```

{{code compiler/lib/syntax/syntax.gl Lexer.tokenize :: '#' => { :: self.consume(Error) +3}}

A letter is an [ASCII letter](lexer-loop.md#classes-of-bytes). `#_` and `#é` are each an `Error` and a name. The lexer says nothing of its own about a `#` alone: the parser does.

`#build linux` at the top of a file says for which systems the file is compiled. The build command reads this line itself, before the compiler sees the file, to choose the files of a package. For the compiler there is nothing left to do, so the lexer makes the line a `Comment`.

What the line's first word is, both ask of one function. It returns the name and the rest of the line, or nothing if the line is no such form.

{{code compiler/lib/syntax/syntax.gl form}}

The name goes on over [name bytes](lexer-loop.md#classes-of-bytes), so `#build!linux` is the form `build`, and `#builder` another one.

To the lexer a `#` line may begin anywhere: `x = 1; #todo` ends in a comment too. The checker looks through the comments afterwards, and is stricter. It reports a word it does not know, a `#build` that comes after code, and a `#build` that does not start its line. Only white space may stand before it there, and a byte order mark at the start of the file. Besides `build` it knows a few words that start with `cgo_`, which only the lowest packages use to speak to the linker. A `;` is code, even alone on its line. The build command takes a `#build` in the places that the checker allows, and in no other. The two must agree: if the build command obeyed a line that the checker refuses, the file would be left out on other systems, and nobody would hear of the mistake. The build command itself reports a `#build` that has no expression, and a second one in a file.

{{check diagnostics}}
| Program | What the compiler says |
|---|---|
| the bytes `#build linux\nfn f() {}` | accepted |
| the bytes `// a\n  #build linux\nfn f() {}` | accepted |
| the bytes `// a\n/* b */ #build linux\nfn f() {}` | `#build must start its line` |
| the bytes `fn f() {}\n#build linux` | `#build must come before the file's code` |
| the bytes `;\n#build linux\nfn f() {}` | `#build must come before the file's code` |
| `#frob x` | `unknown #frob` |

`#embed("file")` is different. It is an expression, whose value is the content of a file. So it has to be tokens that the parser can use. The lexer makes `#embed` a name, and the rest is an ordinary call: a parenthesis, a string, a parenthesis.

```lex table | A line for the build command, and a file as a value.
#build linux
val s = #embed("a.txt");
```

The seven bytes `#embed(` must stand together. With a space before the parenthesis the line is a comment to its end, and the checker reports `unknown #embed`.

## Embedded files

A program with an embedded file has to be compiled again when that file changes. The build command decides what to compile, so it must know the names of these files, and it asks the lexer. It reads the tokens and takes the value of each string inside the parentheses of an `#embed(`. The name of a file can stand wherever an expression can, in the insertion of a template or between the tags of an element, and in a comment or a string `#embed(` means nothing. The tokens have settled all that.

{{code compiler/lib/syntax/syntax.gl embeds}}

`depth` counts parentheses from the one that `#embed` is followed by, so strings in nested ones are taken too. The function takes any string there, not only one that is the whole argument. The compiler reports a wrong call, and until then a file too many does no harm.

{{check embeds}}
| Code | Files |
|---|---|
| `s = #embed("a.txt");` | `a.txt` |
| the bytes `s = #embed(\n/* b */ "a.txt",\n);` | `a.txt` |
| `` s = `x ${#embed("a")} y ${f(#embed("b"))}`; `` | `a` `b` |
| `return <P>it's {#embed("a")}</P>;` | `a` |
| `return <P>#embed("a")</P>;` | none: this is text |
| `// #embed("a")` | none: this is a comment |
| `"#embed(\"a\")"` | none: this is a string |
| `#embed("a\q")` | none: the string has no value |
| `f(#embed("a"), "b");` | `a` |

## Comments that are errors

Before Gloss had attributes, some line comments spoke to the compiler: those that begin `//go:` or `//gloss:`, such as `//go:nosplit`. To the lexer they are comments like any other. The checker finds them by their text, at the start of a line, and reports each with the form that replaced it.

{{check diagnostics}}
| Program | What the compiler says |
|---|---|
| the bytes `//go:nosplit\nfn f() {}` | `directive is written @nosplit` |
| the bytes `//go:build linux\nfn f() {}` | `a build constraint is written #build linux` |
| `// go:nosplit` | accepted: with a space it is only a comment |

Assembly files are not read by this lexer, and there `//go:build` is still the way to say for which systems a file is.

## Attributes are not comments

A line such as `@nosplit` before a function also speaks to the compiler. It is not trivia: `@` is an operator token, `At`, and the parser reads the name after it.

## Edge cases

{{check cases}}
| Input | Tokens | Why |
|---|---|---|
| `//` at the end of the file | `Comment` | two bytes |
| `/**/` | `Comment` | the shortest block comment |
| `/*/` | `Error` | the `*` of the opening mark does not count for the closing one |
| `/* a /* b */ c */` | `Comment`, then `c`, `*`, `/` | comments do not nest |
| `a /b` | `a` `Div` `b` | |
| `#` | `Error` | no letter follows |
| `#1` | `Error` `Int` | |
| `#_` | `Error` `Ident` | `_` is no letter |
| `#é` | `Error` `Ident` | nor is a character outside ASCII |
| `#embed` | `Comment` | no parenthesis |

## Why comments are kept

It would be simpler to drop them. The [first page](lexer.md#white-space-and-comments-are-tokens) of this section gives the reason: the formatter, the documentation tool and the language server read the same tokens as the compiler. The cost is small. About {{m lexer.trivia}} in 100 tokens of the toolchain's own source are trivia, mostly single spaces, and the parser passes one with a single comparison.
