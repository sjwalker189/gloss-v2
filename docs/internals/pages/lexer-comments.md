title: Comments and # forms
tab: Lexing comments
need: Required. The # forms can be read as errors until the build command needs them.
search: How the Gloss lexer reads line comments, block comments and the forms that start with a hash, such as #build and #embed. It explains why a #build line is trivia and #embed is a name.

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

If no `*/` comes, everything to the end of the file is one `Error` token.

A `/` that starts neither is an operator. A comment can start only in code. In strings, in templates, in the text of elements and in opening tags, `//` is not one.

## Lines that start with a hash

The byte `#` begins a few forms that are addressed to the tools and not to the program.

```pseudo | The rule at a '#'.
if the source goes on with '#embed(' here:
    push Ident, for the 6 bytes '#embed'
else if a letter follows:
    read a line comment, from the '#'
else:
    push Error, for the '#'
```

{{code compiler/lib/syntax/syntax.gl Lexer.tokenize :: '#' => { :: self.consume(Error) +3}}

`#build linux` at the top of a file says for which systems the file is compiled. The build command reads this line itself, before the compiler sees the file, to choose the files of a package. For the compiler there is nothing left to do, so the lexer makes the line a `Comment`. Later the checker looks through the comments, and reports a `#` line with a word it does not know, and a `#build` that comes after code. Besides `build` it knows a few words that start with `cgo_`, which only the lowest packages use to speak to the linker.

`#embed("file")` is different. It is an expression, whose value is the content of a file. So it has to be tokens that the parser can use. The lexer makes `#embed` a name, and the rest is an ordinary call: a parenthesis, a string, a parenthesis.

```lex table | A line for the build command, and a file as a value.
#build linux
val s = #embed("a.txt");
```

The seven bytes `#embed(` must stand together. With a space before the parenthesis the line is a comment to its end, and the checker reports `unknown #embed`.

A `#` line does not have to start at the margin. `x = 1; #todo` ends in a comment too.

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
| `#embed` | `Comment` | no parenthesis |

## Why comments are kept

It would be simpler to drop them. The [first page](lexer.md#white-space-and-comments-are-tokens) of this section gives the reason: the formatter, the documentation tool and the language server read the same tokens as the compiler. The cost is small. About {{m lexer.trivia}} in 100 tokens of the toolchain's own source are trivia, mostly single spaces, and the parser passes one with a single comparison.
