title: From bytes to tokens
tab: The lexer
need: Required. Everything after it reads tokens, not bytes.
search: What a lexer is and what the Gloss lexer produces. It defines the token as a kind, a start and a length, says why the text is not stored and why white space and comments are kept, and gives the rules every list of tokens obeys.

{{tape total += area(s); | | Part of the running program, as the lexer cuts it. The number under each block is the offset of its first byte in the file.}}

The compiler is given a file, and a file is a row of bytes. The program's meaning is in larger pieces: names, numbers, operators. If the parser had to find those pieces itself, every rule of the grammar would also have to say where spaces may stand and where a name ends. So the work is split. A first stage, the **lexer**, cuts the bytes into pieces, and the parser reads only the pieces.

A piece is a **token**: a run of bytes that the grammar treats as one thing, with a **kind** that says which sort of thing it is. In the line above, `+=` is one token of the kind `PlusAssign`, and `area` one of the kind `Ident`, a name.

## The input

The input is the whole file in memory, as one string of bytes, which should be UTF-8. All the punctuation and keywords of Gloss are ASCII, and in UTF-8 every byte of a character outside ASCII is `0x80` or more, so such a character can never be mistaken for one of them. The lexer therefore works on bytes, and decodes a character only where it meets a byte from `0x80` up in code or in a tag, to see [whether it is a letter](lexer-names.md#characters-outside-ascii), and between [single quotes](lexer-strings.md#characters), to see whether it is one. Inside strings, comments and the text of elements such bytes are passed over as they are, valid or not.

Some editors put a byte order mark, the bytes `ef bb bf`, at the start of a file. It says only that the file is UTF-8. If the file starts with these three bytes they become a `Whitespace` token of their own, before anything else is read. Nothing else is skipped, and the mark is an error in any other place in code.

## The token

{{code compiler/lib/syntax/token.gl Token}}

A token does not hold its text. It says where the text is: `len` bytes of the source from the offset `start`. Whoever wants the text cuts it from the source, which stays in memory anyway.

{{check fields compiler/lib/syntax/token.gl Token}}
| Field | Type | Meaning |
|---|---|---|
| `kind` | `TokenKind` | which sort of token: an enum whose variants have no fields |
| `start` | `u32` | the offset of its first byte in the source |
| `len` | `u32` | how many bytes it covers |

A token takes {{m token.size}} bytes: {{m token.kindSize}} for the kind and four for each number, with the rest unused so that the numbers stand at multiples of four. There is no line number either. A line is found, when an error needs one, by searching a list of the offsets where lines begin.

Offsets of 32 bits reach 4 GiB. The lexer does not check for a larger file, whose offsets would wrap round to 0.

## White space and comments are tokens

Most lexers drop spaces and comments. This one keeps them, as tokens of the kinds `Whitespace` and `Comment`. The two are called **trivia**: they are in the list, and the grammar ignores them.

{{code compiler/lib/syntax/token.gl isTrivia}}

Keeping them lets one lexer serve every tool. The formatter must give comments back. The documentation tool reads the comment above a declaration. The language server edits text in place. All three work on the same tokens as the compiler, so they cannot disagree with it about where a string ends.

The parser pays for this with a test on each token it passes.

## The rules a list of tokens obeys

For every input, valid or not:

1. The first token starts at 0, and each token starts where the one before it ended. Nothing is left out and nothing overlaps, so the texts of the tokens, put end to end, are the file.
2. The last token has the kind `EOF`, the end of the file. It starts at the length of the source and has no bytes. There is exactly one.
3. Every other token has at least one byte, with one exception: an `Error` token that marks where something is missing has none.
4. The lexer always finishes, and gives a list. What it cannot read becomes a token of the kind `Error`.

Beside the tokens the lexer gives a second list, usually empty: what is wrong with the text of a token, each with the place and a message. A malformed number has its place in both lists. It is an `Int` or a `Float` among the tokens, so that the parser goes on as if it were a good one, and a message among the errors. The page on [errors](lexer-errors.md) describes the list; the messages are on the pages of the tokens they belong to.

The first rule makes a strong and cheap test, and it is the first test to write. The site's check applies all four to every source file of the tree and to a large number of generated inputs.

## A function, cut

Here is a one-line function with all its tokens, trivia and `EOF` among them.

```lex table | Tokens of a small function. Offsets are from the start of the sample.
fn sq(r: f64) f64 { r * r }
```

`f64` is an `Ident`. To the lexer the names of types that the language provides are names like any other; the checker knows what they mean. `fn` is a keyword and has a kind of its own.

## What the section covers

The pages that follow take the lexer apart, one idea on each. Read in order they are complete: a lexer written from them gives the same tokens and the same errors as the real one for every input.

- [Every token kind](lexer-kinds.md) is the full list, for reference.
- [The main loop](lexer-loop.md) is the state and the choice made at each token.
- [Operators](lexer-operators.md), [names](lexer-names.md), [numbers](lexer-numbers.md), [strings](lexer-strings.md) and [templates](lexer-templates.md) are the ordinary tokens.
- [When < opens an element](lexer-elements.md) and [inside an element](lexer-modes.md) are the part of the language that looks like HTML.
- [Comments and # forms](lexer-comments.md) and [errors](lexer-errors.md) complete the loop.
- [After the loop](lexer-after.md) has the pass that finishes the list, and the check for files of older Gloss.
- [What the parser is left with](lexer-parser.md) and [cost and tests](lexer-cost.md) end the section.

## Why a list, and why all at once

The lexer reads the whole file and returns a finished list. Many lexers instead give one token each time the parser asks, which needs less memory. The list is simpler to use: the parser looks as far ahead as it likes by adding to an index, and goes back by subtracting. It also lets one pass run over the tokens after another, which the [word `opaque`](lexer-after.md#the-word-opaque) needs. A source file is small next to what the later stages build from it, so the memory is not missed.
