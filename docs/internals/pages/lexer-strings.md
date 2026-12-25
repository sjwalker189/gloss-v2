title: Strings and characters
tab: Lexing strings
need: Required.
search: How the Gloss lexer finds the end of a string and of a character literal. It covers escapes, line breaks inside strings, and what is left to the checker, such as whether an escape exists.

```lex tape point=String | One token. The second quote has a backslash before it, so it belongs to the text. The third ends the string.
val s = "a\"b";
```

Inside quotes the usual rules stop. Spaces count, `//` is not a comment, and a brace is only a brace. The lexer's one task is to find the quote that ends the string, and not to be fooled by a quote that belongs to the text.

This page has the strings that are a single token. One between backquotes with something inserted is several, and has [the next page](lexer-templates.md).

## Strings

A string between double quotes ends at the next `"` that is not escaped. A backslash escapes whatever byte comes after it, so the rule is to step over both.

```pseudo | Finding the end of a string.
pos <- pos + 1      -- the opening quote
while pos < length of src:
    if src[pos] = '"':
        -- with both its quotes
        push String and stop
    if src[pos] = '\\':
        pos <- pos + 2
    else:
        pos <- pos + 1
push Error, from the opening quote
    to the end of the file
```

A line break may stand in a string and is part of it. So a string whose closing quote was forgotten runs on to the next `"` in the file, however far away.

The function takes the quote as an argument, from a time when it read strings between backquotes too. It is always called with `"`.

{{code compiler/lib/syntax/syntax.gl Lexer.readString}}

The test before the last push is there for a file that ends in a backslash inside a string: stepping two bytes would end one past the end.

The value of an attribute in an [element](lexer-modes.md) is read by the same function, so it has escapes too, unlike in HTML.

## Characters

A character stands between single quotes: `'a'`, `'\n'`, `'é'`. The rule is the same but for line breaks.

{{code compiler/lib/syntax/syntax.gl Lexer.readChar}}

A character ends at a line break if its quote has not come, and what was read is an `Error` token without the line break. This matters because a lone `'` is a common slip, and it should not swallow the rest of the file. A string has no such limit, since it may span lines.

There is one hole in the limit. A backslash steps over the byte after it whatever it is, a line break too, so `'\` at the end of a line goes on into the next one.

The lexer does not count what is between the quotes. `''` and `'abc'` are both a `Char`.

## What is left to the checker

A token of the kind `String` or `Char` only has its end right. The checker takes its text apart later, and there finds an escape that does not exist. This is all that may stand after a backslash, in a string between double quotes or in a character:

{{check escapes}}
| Escape | Allowed in | Meaning | Example | Its value |
|---|---|---|---|---|
| `\n` | both | line feed | `\n` | `10` |
| `\r` | both | carriage return | `\r` | `13` |
| `\t` | both | tab | `\t` | `9` |
| `\\` | both | the backslash | `\\` | `92` |
| `\"` | strings | the double quote | `\"` | `34` |
| `\'` | characters | the single quote | `\'` | `39` |
| `\a` | both | bell | `\a` | `7` |
| `\b` | both | backspace | `\b` | `8` |
| `\f` | both | form feed | `\f` | `12` |
| `\v` | both | vertical tab | `\v` | `11` |
| `\xhh` | both | the byte with this value, two hexadecimal digits | `\x7E` | `126` |
| `\ooo` | both | the byte with this value, three octal digits, at most `\377` | `\101` | `65` |
| `\uhhhh` | both | the code point with this value, four hexadecimal digits | `\u00e9` | `233` |
| `\Uhhhhhhhh` | both | the same with eight digits, at most `\U0010ffff` | `\U0001f600` | `128512` |

A quote is escaped only where it would end the literal. In the other kind of literal it needs no backslash, and may not have one. In a string `\x` and `\ooo` put in one byte, whatever it is, and `\u` and `\U` the bytes of the character in UTF-8. The values from `d800` to `dfff`, which UTF-16 uses for halves of characters, are no code points, and are refused.

{{check diagnostics}}
| Statement | What the compiler says |
|---|---|
| `_ = "\'";` | `has an escape that is not one` |
| `_ = '\"';` | `is not one character` |
| `_ = "\400";` | `has an escape that is not one` |
| `_ = "\ud800";` | `has an escape that is not one` |
| `_ = "\U00110000";` | `has an escape that is not one` |
| `_ = "\q";` | `has an escape that is not one` |
| `_ = '';` | `is not one character` |

The message lists both escaped quotes for both kinds of literal, which is one too many for each.

The checker should also refuse a character with more than one code point between its quotes. Today's does not:

{{check faults}}
| Literal | What the compiler does today |
|---|---|
| `'ab'` | gives it the value `97`, that of the first letter |

## A trace

```lex table | An escaped quote, a comment that is none, and an escaped backslash before the end.
"a\"b" "// no" "\\" 'x' '\''
```

## Edge cases

{{check cases}}
| Input | Tokens | Why |
|---|---|---|
| `""` | `String` | two bytes |
| `"\"` | `Error` | the quote is escaped, and none follows |
| `"a` | `Error` | to the end of the file, later lines and all |
| `"\q"` | `String` | the checker reports the escape |
| `''` | `Char` | the checker reports it |
| `'a` and a line break | `Error` `Whitespace` | the error stops before the line break |
| `'` at the end of the file | `Error` | one byte |

## Why the escapes are not checked here

The lexer could check each escape as it steps over it. Then there would have to be a way to say *what* is wrong, and a token has room only for a kind. The checker has the text, the place and a list of errors, and looks at every literal anyway to compute its value.
