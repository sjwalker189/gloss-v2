title: Errors
tab: Lexer errors
need: For exactness. A first lexer may stop at the first error; one that serves an editor may not.
search: Every way in which the Gloss lexer produces an error token, with the exact bytes each covers. It explains why the lexer never fails, how it always makes progress, and what happens when a file ends too early.

```lex tape point=Error | A character that Gloss does not use, and a string that is never closed. The lexer goes on after the first and reaches the end of the file with the second.
val price = 5 $ + "euro;
```

A person who types is in the middle of something most of the time. An editor asks for the tokens of the file at every key, and most of these files are broken. A lexer that stopped at the first mistake would be of no use there.

So this one never fails. What it cannot read becomes a token of the kind `Error`, and the next turn of the loop goes on behind it. It gives no message. The parser meets the token where it expected something, and says what it expected.

## Every error token

This list is complete: the functions named are all those of the lexer that push an `Error`.

{{check errors}}
| Where | What is wrong | Read by | Sample | The token |
|---|---|---|---|---|
| code | a byte that starts no token: `$`, `\` or a control character | `tokenize` | `5 $ 6` | `$` |
| code | a `#` without a letter after it | `tokenize` | `#1` | `#` |
| code | `0x`, `0o` or `0b` without a digit | `readNumber` | `0xg` | `0x` |
| code or tag | a `"` that is not closed: from the quote to the end of the file | `readString` | `f("a);` | `"a);` |
| code | a template's text that is not closed: from the backquote to the end of the file | `readTemplatePart` | `` `a; b `` | `` `a; b `` |
| code | the same after an insertion: from the `}` to the end of the file | `readTemplatePart` | `` `${a}b; c `` | `}b; c` |
| code | a `'` that is not closed on its line: up to the line break, or to the end of the file | `readChar` | `'a` and a line break | `'a` |
| code | a `/*` that is not closed: to the end of the file | `readBlockComment` | `a /* b` | `/* b` |
| content | a `<` that starts no tag | `readTagInContent` | `<a>1 < 2</a>` | `<` |
| content | `</` without a name after it | `readCloseTag` | `<a></1>` | no bytes |
| content | a closing tag's name without a `>` | `readCloseTag` | `<a></a b>` | no bytes |
| tag | a character that starts no part of a tag | `readTagPart` | `<a *>` | `*` |

A token without bytes marks the place where something is missing.

## How long a character is

Every stray character is taken by `consume`, one character long. In code and in content it is always ASCII, and the token has one byte. In a tag, a character outside ASCII is an error too, and the token should cover all of it. `utf8_len` gives the length from the first byte, as UTF-8 defines it.

{{code compiler/lib/syntax/syntax.gl utf8_len}}

{{code compiler/lib/syntax/syntax.gl Lexer.consume}}

A byte from `0x80` to `0xbf` cannot start a character. The function gives 4 for it, so in a tag such a byte takes the three bytes after it along, whatever they are. The `>` of the tag may be among them. This happens only in files that are not UTF-8.

```lex bytes table | A lone byte 0x80 in a tag. Its token covers four bytes, the end of the tag among them.
<a \x80>b</a>
```

## Why the loop always ends

Each turn has to take at least one byte, or a broken file could hold the lexer for ever. Each rule does. A name, a number or a run of spaces has at least the byte that chose the rule. The text of an element is read only at a byte that is neither `<` nor `{`. The `Error` token without bytes comes only after a `</` has been taken in the same turn.

A rebuild can check this while it is being written: if `pos` is the same after a turn as before it, stop and say so.

## Files that end too early

Every place where a file can end is safe, because `at` gives 0 past the end. At the end the loop pushes `EOF`, and does not look at the stacks. An open brace, element or template is not an error to the lexer: it cannot say where the missing end belongs, and the parser can.

| The file ends | Last tokens before `EOF` |
|---|---|
| in a string, a template's text or a block comment | one `Error` |
| after a backslash in a string | one `Error`, not a byte longer than the file |
| in a line comment | the `Comment` |
| in an opening tag | the parts read so far |
| in the text of an element | the `ElementText` |
| after `</` | `ElementCloseStart`, and an `Error` of no bytes |

## Trouble that spreads

A missing quote or `*/` hides the rest of the file in one token. The parser then reports what is missing at the start of that token, which is the right place, and little else.

A missing `"` can do worse if the file has another string further on. The two quotes pair up wrongly, and all code up to the end is read inside out. A lexer could limit this by ending a string at a line break. Gloss allows strings to span lines, so it cannot.

## Why there are no messages

A list of messages beside the list of tokens would let the lexer say "this string is not closed". It says only `Error`, and today's compiler reports `expected an expression` at the opening quote. The place is right and the words could be better.

A rebuild that wants better ones can tell the cases apart without a list. In code the first byte of the `Error` token is enough: a quote of one of the three kinds, a `}`, a `/`, a `0`, a `#`, or a stray byte. Inside an element the same bytes mean something else. In a tag only `"` is an unclosed string, and a `'` or a `/` is a stray character; in the content the token is a `<` or has no bytes. So the mode has to be known too. It follows from the element tokens before the error, or the lexer can note it as it pushes one.
