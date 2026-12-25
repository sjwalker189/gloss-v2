title: Strings and characters
tab: Lexing strings
need: Required.
search: How the Gloss lexer finds the end of a string and of a character literal. It covers escapes, line breaks inside strings, and what is left to the checker, such as whether an escape exists.

{{tape fmt.println(`total ${total}`); | | A string with something inserted is several tokens, which the next page is about. This page has the ones that are a single token.}}

Inside quotes the usual rules stop. Spaces count, `//` is not a comment, and a brace is only a brace. The lexer's one task is to find the quote that ends the string, and not to be fooled by a quote that belongs to the text.

## Strings

A string between double quotes ends at the next `"` that is not escaped. A backslash escapes whatever byte comes after it, so the rule is to step over both.

```pseudo | Finding the end of a string.
pos <- pos + 1                      -- the opening quote
while pos < length of src:
    if src[pos] = '"':
        push String, the closing quote included
        stop
    if src[pos] = '\\': pos <- pos + 2
    else:               pos <- pos + 1
push Error, from the opening quote to the end of the file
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

A token of the kind `String` or `Char` only has its end right. The checker takes its text apart later, and there finds an escape that does not exist. This is all that a string between double quotes, or a character, may have after a backslash:

| Escape | Meaning |
|---|---|
| `\n` `\r` `\t` | line feed, carriage return, tab |
| `\\` `\"` `\'` | the character itself |
| `\a` `\b` `\f` `\v` | bell, backspace, form feed, vertical tab |
| `\xhh` | the byte with this value, two hexadecimal digits |
| `\ooo` | the byte with this value, three octal digits |
| `\uhhhh` `\Uhhhhhhhh` | the code point with this value, in UTF-8 |

The checker should also refuse a character with more than one code point between its quotes. It refuses `''`. At commit `{{m commit}}` it accepts `'ab'` and gives it the value of `a`.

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
