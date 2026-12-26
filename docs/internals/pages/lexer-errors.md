title: Errors
tab: Lexer errors
need: For exactness. A first lexer may stop at the first error; one that serves an editor may not.
search: The two ways in which the Gloss lexer shows that something is wrong, error tokens and messages. It lists every error token with the exact bytes it covers and who reports it, says where each message is, and explains why the lexer always makes progress.

```lex tape errors point=Error | A character that Gloss does not use, and a string that is never closed. The lexer goes on after the first and reaches the end of the file with the second. Only the second has a message from the lexer.
val price = 5 $ + "euro;
```

A person who types is in the middle of something most of the time. An editor asks for the tokens of the file at every key, and most of these files are broken. A lexer that stopped at the first mistake would be of no use there.

So this one never stops. It shows in two ways that something is wrong, and they are independent of each other.

- **An `Error` token** stands for bytes that are no token of the language, or marks a place where something is missing. The next turn of the loop goes on behind it.
- **A message** says what is wrong with the text of a token, and where. Some belong to an `Error` token, and some to an `Int`, a `String` or a name that is wrong in itself but whose kind is plain.

Where there is an `Error` token without a message, the parser gives one. It meets the token where it expected something else, and says what it expected.

## The list of messages

{{code compiler/lib/syntax/syntax.gl LexError}}

`scan` returns the messages beside the tokens. These rules hold for the list:

1. A token has at most one message, and the message's place is inside the token. So no two messages have the same place.
2. The list is in the order of the text.
3. The place is the first byte of the token, with one exception. In a name it is the first byte of the character that does not belong there.
4. White space with a message is one blank character of Unicode, and never a run.

A message has no length. What it is about follows from the third rule: in an `Ident` or a `TypeIdent` it is the one character at the place, and in any other token the whole token. The column "The error covers" in the tables of messages shows that text.

These are all messages, each with its exact words on the page of what it is about:

| About | How many | Where |
|---|---|---|
| characters outside ASCII, and bytes that are not UTF-8 | 9 | [names](lexer-names.md#what-the-errors-say) |
| numbers | 11 | [numbers](lexer-numbers.md#what-the-errors-say) |
| strings and characters | 4 | [strings](lexer-strings.md#what-the-errors-say) |
| templates that do not end | 2 | [templates](lexer-templates.md#reading-the-text) |
| comments that do not end | 1 | [comments](lexer-comments.md#the-two-kinds-of-comment) |

Two small functions put them on the list.

{{code compiler/lib/syntax/syntax.gl Lexer.errorAt}}

{{code compiler/lib/syntax/syntax.gl Lexer.errorHere}}

Inside strings, templates, comments and the text of elements no byte is wrong. A byte there that is not UTF-8 is kept and not reported, except in a character between single quotes, which has to be one code point.

## Every error token

This list is complete: the functions named are all those of the lexer that push an `Error`. The last column says whose message the reader of the program gets.

{{check errors}}
| Where | What is wrong | Read by | Sample | The token | Who says what is wrong |
|---|---|---|---|---|---|
| code | a byte that starts no token: `$`, `\` or a control character | `tokenize` | `5 $ 6` | `$` | the parser |
| code | a `#` without a letter after it | `tokenize` | `#1` | `#` | the parser |
| code or tag | a byte that is not UTF-8 | `readNoText` | the bytes `a \xff b` | the bytes `\xff` | the lexer |
| code or tag | a `"` that is not closed: from the quote to the end of the file | `readString` | `f("a);` | `"a);` | the lexer |
| code | a template's text that is not closed: from the backquote to the end of the file | `readTemplatePart` | `` `a; b `` | `` `a; b `` | the lexer |
| code | the same after an insertion: from the `}` to the end of the file | `readTemplatePart` | `` `${a}b; c `` | `}b; c` | the lexer |
| code | a `'` that is not closed on its line: up to the line break, or to the end of the file | `readChar` | `'a` and a line break | `'a` | the lexer |
| code | a `/*` that is not closed: to the end of the file | `readBlockComment` | `a /* b` | `/* b` | the lexer |
| content | a `<` that starts no tag | `readTagInContent` | `<a>1 < 2</a>` | `<` | the parser |
| content | `</` without a name after it | `readCloseTag` | `<a></1>` | no bytes | the parser |
| content | a closing tag's name without a `>` | `readCloseTag` | `<a></a b>` | no bytes | the parser |
| tag | an ASCII character that starts no part of a tag | `readTagPart` | `<a *>` | `*` | the parser |
| tag | a letter outside ASCII | `readTagPart` | `<a é>` | `é` | the parser |
| tag | any other character outside ASCII that is not blank | `readTagPart` | `<a €>` | `€` | the lexer |

A token without bytes marks the place where something is missing.

## How long a character is

Every stray character is taken by `consume`, one character long. In code and in content it is always ASCII, and the token has one byte. In a tag, a character outside ASCII is an error too, and the token covers all of it. A byte that is not UTF-8 is a character of one byte, so that it takes nothing along that is sound.

{{code compiler/lib/syntax/syntax.gl charLen}}

{{code compiler/lib/syntax/syntax.gl Lexer.consume}}

```lex bytes table errors | A lone byte 0x80 in a tag. Its token has one byte, and the tag ends as it should.
<a \x80>b</a>
```

## Why the loop always ends

Each turn has to take at least one byte, or a broken file could hold the lexer for ever. Each rule does. A name, a number or a run of spaces has at least the byte that chose the rule. The text of an element is read only at a byte that is neither `<` nor `{`. The `Error` token without bytes comes only after a `</` has been taken in the same turn.

A rebuild can check this while it is being written: if `pos` is the same after a turn as before it, stop and say so.

## Files that end too early

Every place where a file can end is safe, because `at` gives 0 past the end. At the end the loop pushes `EOF`, and does not look at the stacks. An open brace, element or template is not an error to the lexer: it cannot say where the missing end belongs, and the parser can.

| The file ends | Last tokens before `EOF` |
|---|---|
| in a string, a template's text or a block comment | one `Error`, with a message |
| after a backslash in a string | the same, not a byte longer than the file |
| in a line comment | the `Comment` |
| in an opening tag | the parts read so far |
| in the text of an element | the `ElementText` |
| after `</` | `ElementCloseStart`, and an `Error` of no bytes |

## Trouble that spreads

A missing quote or `*/` hides the rest of the file in one token. The message is at the start of that token, which is the right place, and the parser adds little to it.

A missing `"` can do worse if the file has another string further on. The two quotes pair up wrongly, and all code up to the end is read inside out. A lexer could limit this by ending a string at a line break. Gloss allows strings to span lines, so it cannot.

## What the parser does with the messages

The parser puts the lexer's messages and its own into one list, by their places. It takes care that a reader does not get two for one mistake. When it is about to report something, and the token it stands at is an `Error` for which the lexer has a message, it says nothing: that message is the error there.

{{check diagnostics}}
| Statement | What the compiler says |
|---|---|
| `_ = "a;` | `the string that starts here has no closing "` |
| `_ = 5 + $;` | `expected an expression` |
| `_ = 0b12 + 1;` | `0b12 is not a number: a binary number's digits are 0 and 1` |

A wrong number or name raises no question in the parser, since its token has an ordinary kind. The checker does not report it again either. It gives a wrong number no value and no type, and asks nothing more of it.

## Why messages, and why here

The lexer could leave all of this to later stages, and give only tokens. Then each later reader of a number would have to ask whether it is one. The checker, which computes the value, would be the last to know, after the parser had made what it could of `12` and `px`. The lexer has the text at hand, knows its limits, and is the only stage that every tool runs.

The other way would be to stop at the first wrong character, which an editor cannot use. A list beside the tokens gives both: a full list of tokens for whoever wants to go on, and the exact words for whoever has to put it right.
