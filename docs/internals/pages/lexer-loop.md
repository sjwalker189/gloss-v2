title: The main loop
tab: The main loop
need: Required.
search: The state of the Gloss lexer and its main loop. It gives the complete table from the first byte of a token to the rule that reads it, for all 256 byte values, and the small helper functions that read ahead.

{{tape Shape.Rect(3.0, 4.0) | | Each block is one turn of the loop: look at a byte, choose a rule, let the rule take its token.}}

The lexer stands at some offset in the source, with everything before it already cut. It must decide two things: which kind of token starts here, and where it ends. For nearly every token the first byte decides the first question, and a rule for that kind of token answers the second.

## The state

{{code compiler/lib/syntax/syntax.gl Lexer}}

{{check fields compiler/lib/syntax/syntax.gl Lexer}}
| Field | At the start | What it holds |
|---|---|---|
| `src` | the file | the source; never changed |
| `pos` | 0 | the offset of the first byte that is in no token yet |
| `tokens` | empty | the tokens so far |
| `errors` | empty | what is wrong with the text of tokens so far, [each with its place](lexer-errors.md) |
| `prev` | `Whitespace` | the kind of the last token that is not trivia; it decides what `<`, `.` and a digit mean |
| `before` | `Whitespace` | the kind of the one before that; it tells whether a reserved word in `prev` is used as a name |
| `braceDepth` | 0 | how many `{` are open |
| `elements` | empty | a stack of the open [elements](lexer-modes.md) |
| `templates` | empty | a stack for the open `${` of [templates](lexer-templates.md) |

An **operand** is a piece of code that stands for a value and that an operator can be applied to: in `a + f(2)` the operands of `+` are `a` and `f(2)`. The last token of an operand can be a name, a literal or a closing bracket, and never an operator or a word such as `return`. Two rules, the one for `<` and the one for `.`, [ask whether the token before them can end one](lexer-elements.md#what-can-end-an-operand). That is what `prev` and `before` are for.

`Whitespace` as the first value of the two is the value that an unset field has, since it is the first variant of the enum. Any kind that cannot end an operand would do, and before the first token none has been seen.

A lexer for a language without templates and elements needs only the first six.

## The loop

```pseudo | The loop. Each turn takes at least one byte, so it ends.
if src starts with a byte order mark:
    push Whitespace, with length 3
while pos < length of src:
    c <- src[pos]
    if c is not '{' and we are
            in the content of an element:
        read text, or a tag at a '<'
    else if c is not '{' and we are
            in an opening tag:
        read one part of the tag
    else:
        -- by the table of first bytes
        read the token that c starts
push EOF at pos, with length 0
```

The byte order mark is the character U+FEFF, the bytes `ef bb bf`. White space after it is a token of its own.

The first two branches matter only inside [elements](lexer-modes.md). In ordinary code every turn takes the third.

## Classes of bytes

The rules on all pages speak of these classes. A byte is in a class by its value alone.

{{check classes}}
| Class | Bytes | In the source |
|---|---|---|
| white space | `0x09`-`0x0d` `0x20` | `isWhitespace` |
| digit | `0`-`9` | `isDigit` |
| hexadecimal digit | `0`-`9` `a`-`f` `A`-`F` | `isHexDigit` |
| letter | `a`-`z` `A`-`Z` | `isLetter`; `isLowerCase` and `isUpperCase` are its halves |
| name byte | `a`-`z` `A`-`Z` `0`-`9` `_` | `isIdentChar` |
| tag name byte | `a`-`z` `A`-`Z` `0`-`9` `.` | in `readElementIdent` |
| attribute byte | `a`-`z` `A`-`Z` `0`-`9` `-` | in `readAttributeName` |

On these pages a letter is an ASCII letter, unless it is called a letter of Unicode. `_` is not one, and neither is `é`. Both may start a name, but the rules that ask for a letter, those for `<`, `#` and tags, do not take them.

## The first byte

This table is complete: each of the 256 byte values is in one row.

{{check first-byte}}
| First byte | Rule | Where it is described |
|---|---|---|
| `0x09`-`0x0d` `0x20` | white space | below |
| `A`-`Z` | type name | [names](lexer-names.md) |
| `a`-`z` `_` | name | [names](lexer-names.md) |
| `0x80`-`0xff` | not ASCII | a [character outside ASCII](lexer-names.md#characters-outside-ascii): a name, or an error |
| `0`-`9` | number | [numbers](lexer-numbers.md) |
| `.` | dot | [numbers](lexer-numbers.md#dots-and-numbers), if a digit follows and no value stands before; else [operators](lexer-operators.md) |
| `"` | string | [strings](lexer-strings.md) |
| `'` | character | [strings](lexer-strings.md#characters) |
| `` ` `` | template | [templates](lexer-templates.md) |
| `{` | open brace | [templates](lexer-templates.md#the-two-braces) |
| `}` | close brace | [templates](lexer-templates.md#the-two-braces) |
| `/` | slash | [comments](lexer-comments.md), or operators |
| `#` | hash | [comments](lexer-comments.md#lines-that-start-with-a-hash) |
| `<` | less-than | [elements](lexer-elements.md), or operators |
| `!` `%` `&` `(` `)` `*` `+` `,` `-` `:` `;` `=` `>` `?` `@` `[` `]` `^` `\|` `~` | operator | [operators](lexer-operators.md) |
| `0x00`-`0x08` `0x0e`-`0x1f` `$` `\` `0x7f` | error | an `Error` token of the one byte; see [errors](lexer-errors.md) |

{{bytes The same table as a picture. Rows are the high digit of the byte, columns the low one. The lower half, every byte that is not ASCII, is decoded first.}}

In the source the first rows are tests in an `if` chain and the rest are the arms of one `match`. The order of the tests makes no difference, since no byte is in two rows.

## White space

A run of white space is one token, however long, and may hold line breaks. The six bytes of the class are the space, the tab (`0x09`), the line feed (`0x0a`), the vertical tab (`0x0b`), the form feed (`0x0c`) and the carriage return (`0x0d`). No other space counts. A no-break space, or another of the blanks that Unicode has, becomes a `Whitespace` token too, one for each character, but [with an error](lexer-names.md#blank-characters).

The build command, which reads the imports of a file with a [scanner of its own](lexer-parser.md#what-comes-between), uses the same function, `isWhitespace`.

{{code compiler/lib/syntax/syntax.gl Lexer.readWhitespace}}

The pattern of this function returns in most rules: remember the start, step while a condition holds, push a token for what was passed.

{{code compiler/lib/syntax/syntax.gl Lexer.advanceWhile}}

{{code compiler/lib/syntax/syntax.gl Lexer.push}}

`push` is the only function that adds a token, so it is the one place that keeps `prev` and `before`.

## Looking ahead

Most rules look at most two bytes past the one they are at. `#embed(` compares seven, an escape has up to ten, and the dot in a hexadecimal number looks as far as [digits go on](lexer-numbers.md#numbers-with-a-prefix). Two functions do it, and neither can run off the end.

{{code compiler/lib/syntax/syntax.gl Lexer.at}}

{{code compiler/lib/syntax/syntax.gl Lexer.peek}}

Past the end they give 0. A real zero byte in the source also gives 0, and no rule asks whether the next byte *is* 0, so the two are never confused.

The small functions that take a token of a known length are on the page on [operators](lexer-operators.md#in-the-source): `consumeN` and `consumeOr`. `consume` takes one character, and is on the page on [errors](lexer-errors.md#how-long-a-character-is).

## A trace

The columns are the offset where each turn began, the rule from the table, and what the rule pushed.

```lex trace depth | The loop over one line. The brace changes the depth; nothing else changes the state.
fn main() { var total = 0.0; }
```

## Edge cases

{{check cases}}
| Input | Tokens | Why |
|---|---|---|
| an empty file | `EOF` alone | the loop does not run |
| nothing and a line break | `Whitespace`, `EOF` | trivia is kept |
| the bytes `a\x00b` | `Ident` `Error` `Ident` | no rule starts with a zero byte, and it does not end the file |
| the bytes `\r\n` | one `Whitespace` | both are white space |
| the bytes `\xef\xbb\xbfimport` | `Whitespace` `Import` | a byte order mark at the start is white space |
| the bytes `\xef\xbb\xbf\n` | `Whitespace` `Whitespace` | the mark is a token of its own |
| the bytes `a \xef\xbb\xbfb` | `Ident` `Ident` | elsewhere it is white space too, but with an error |

## Why it is written by hand

Tools exist that turn a list of regular expressions into a lexer. Two things in Gloss do not fit them. Whether a `}` ends a block or continues a template depends on a stack, and whether `<` opens an element depends on the token before it. By hand both are a few lines, and the rest is short enough not to need a tool.
