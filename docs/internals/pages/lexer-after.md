title: After the loop
tab: After the loop
need: The pass for opaque is required. The checks for older Gloss are optional: a new implementation has no older code to report.
search: The passes that run over the finished list of tokens in the Gloss compiler. One makes the word opaque a keyword before struct, enum or type. The others tell a file of today's Gloss from one that ends its statements with line breaks.

```lex tape point=opaque | The same word twice. Before `struct` it is a keyword, elsewhere a name.
pub opaque struct Key { opaque: int }
```

Some questions are easier to answer when all the tokens are there. Three functions go over the finished list. One is a part of the lexer and changes a kind. The other two change nothing: they answer whether the file is of an older Gloss, and where the first sign of it is.

## The word opaque

`pub opaque struct Key` declares a type whose values only its own package can make. `opaque` was a possible name before it had this meaning, so it is a keyword only directly before `struct`, `enum` or `type`.

In the loop, the lexer would have to look past the spaces and comments after the word and read the word that comes next. With the list made, the next tokens are simply there.

{{code compiler/lib/syntax/syntax.gl tokenize}}

This `tokenize` is the function that everything else calls. It makes the lexer, runs the loop, and then makes the pass.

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

So before parsing, the compiler asks which of the two kinds of file it has. No mark in the file says it. It has to be guessed from the line ends.

## Counting line ends

`usesSemicolons` goes over the tokens once, and counts how lines end outside all brackets.

- A line that ends in `;` is counted in `semis`.
- A line that ends in a token that could end a statement, but without a `;`, is a **bare line**, counted in `bare`.
- A line inside parentheses or square brackets that ends in a name or a literal is counted in `inner`. A template with an insertion does not count here, though it does for `bare`.

These are the kinds that make a line bare:

{{check bare}}
| Kinds | Example |
|---|---|
| `Ident`, `TypeIdent` | `x = y` |
| `Int`, `Float`, `String`, `Char`, `TemplateTail`, `True`, `False`, `Nil` | `x = 1` |
| `RParen`, `RBracket` | `f()` |
| `Return`, `Break`, `Continue` | `return` |
| `Inc`, `Dec` | `i++` |

Lines that end in anything else are not counted. Most of them, those that end in an operator, a comma or an opening brace, end no statement in either form. A few do, such as `x = f()?` and `x = {a: 1}` in an older file, and are missed.

The answer at the end is:

```pseudo | Whether the file ends its statements with semicolons.
(bare = 0 and inner = 0)
    or (semis > 0 and semis * 8 >= bare)
```

The first half is for a file with nothing to go by, such as a single function on one line. It counts as today's Gloss. `inner` matters only here. An older file can be nothing but a group in parentheses, `const (` and a line for each constant, and has no bare line outside them; `inner` keeps such a file from passing as today's.

The second half needs some patience with bare lines. Today's Gloss has them too: in a chain of calls each line but the last ends in `)`, and a block's value stands on a line without a `;`. Eight bare lines to each `;` are allowed. A file of the older form has almost no `;` at all, so the limit does not have to be exact.

{{code compiler/lib/syntax/semis.gl usesSemicolons}}

Some details of the function that a rebuild must keep to get the same answer:

- Braces do not count as brackets. The lines of a function's body are what is being counted.
- An attribute, from an `@` that is the first token on its line to the end of that line, is left out. It ends in no `;` in either form.
- Inside brackets, a line that ends in `;` counts in `semis`, since older files have groups such as `const ( a = 1; )`.
- Comments are passed over, so a line break inside a block comment is not seen.
- The last line of a file without a line break at its end is not counted, since only a `Whitespace` token with a line break ends a line.

## Where the first bare line is

If the answer is no, the parser reads the file by the older rules, and the compiler reports one error, at the end of the first bare line, and nothing else about the older forms. `firstBareLine` finds the place. It walks the tokens in the same way, and stops at the first line that would have been counted in `bare`.

{{code compiler/lib/syntax/semis.gl firstBareLine}}

The message says what to do: "this file ends its statements with line breaks: Gloss ends them with ;", with the name of the tool that adds them.

## A file that is misread

`inner` can be wrong. This is a file of today's Gloss, in which each function ends in a value, so that it has no `;` at all:

```gloss-part | Today's Gloss, taken for an older file: no line ends in a semicolon, and `b: int` is a line in parentheses that ends in a name.
fn pick(
	a: int,
	b: int
) int {
	if a > b { a } else { b }
}
```

The answer is "older", because of the one line in `inner`. But there is no bare line to report, so the compiler says nothing about line breaks. The parser reads the file by the older rules, in which a block's last expression is not its value, and the errors that follow do not lead to the cause. A comma after the last parameter avoids it, and so does a line that ends in `;`.

{{check diagnostics}}
| File | What the compiler says |
|---|---|
| the bytes `fn f(\na: int\n) int { a }` | `missing return` |
| the bytes `fn f(\na: int,\n) int { a }` | accepted |

A new implementation should not copy this. If it has no older files to read, it leaves out both functions. If it has, it should report an older file at the line in brackets when there is no bare one.

## Edge cases

{{check semis}}
| File | Counts as | First bare line | Why |
|---|---|---|---|
| empty | today's | | nothing is bare |
| `fn f() int { g() }` and a line break | today's | | the line ends in `}` |
| `x = 1` and a line break | older | line 1 | one bare line, no `;` |
| 9 chained lines, then one with `;` | older | line 1 | 9 is more than 8 times 1 |
| 8 chained lines, then one with `;` | today's | | the limit is included |
| the bytes `const (\na = 1\n)` | older | none | only `inner` is not 0 |
| the bytes `fn f(\na: int\n) int { a }` | older | none | the same, and wrong: this is today's Gloss |
| the bytes `fn f(\na: int,\n) int { a }` | today's | | with a comma the line is not counted |

The rows with chained lines show the weakness of a guess: a very short file that is one long chain can be taken for an older one. The other lines of a real file outweigh it.

## Why it is done on tokens

Counting line ends in the text would be fooled by strings, comments and templates with line breaks in them. On tokens the question is a loop with a few counters. The parser cannot answer it, since it has to know before it starts.
