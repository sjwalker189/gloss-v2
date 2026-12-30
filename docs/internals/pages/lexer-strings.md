title: Strings and characters
tab: Lexing strings
need: Required.
search: How the Gloss lexer finds the end of a string and of a character literal. It covers line breaks inside strings, the list of escapes with their exact rules, and what the lexer reports of a wrong one.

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
        note if no escape stands here
        pos <- pos + 2
    else:
        pos <- pos + 1
push Error, from the opening quote
    to the end of the file
```

A line break may stand in a string and is part of it. So a string whose closing quote was forgotten runs on to the next `"` in the file, however far away.

The function takes the quote as an argument, from a time when it read strings between backquotes too. It is always called with `"`.

{{code compiler/lib/syntax/syntax.gl Lexer.readString}}

The test before the last error is there for a file that ends in a backslash inside a string: stepping two bytes would end one past the end.

The end of a string and its escapes are two questions. For the end a backslash takes one byte with it, whatever it is. Whether the bytes there are an escape is asked of a function, `escape`, [below](#escapes), and the answer is only kept: the token is a `String` either way, and has one error however many of its escapes are wrong.

The value of an attribute in an [element](lexer-modes.md) is read by the same function, so it has escapes too, unlike in HTML.

## Characters

A character stands between single quotes: `'a'`, `'\n'`, `'é'`. The rule for its end is the same but for line breaks.

{{code compiler/lib/syntax/syntax.gl Lexer.readChar}}

A character ends at a line break if its quote has not come, and what was read is an `Error` token without the line break. This matters because a lone `'` is a common slip, and it should not swallow the rest of the file. A string has no such limit, since it may span lines.

A backslash does not step over a line break, so `'\` at the end of a line ends there too, with the backslash in the token.

What is between the quotes has to be one code point in valid UTF-8, or one escape and nothing else. If it is not, the token is still a `Char`, up to its second quote, and has an error. So `''` and `'abc'` are each one wrong character. In `'''` the first two quotes are one, and the third starts another.

{{code compiler/lib/syntax/literal.gl charValue}}

`decodeRune` reads one code point from the start of a string, and gives it with its length, or says that no valid one is there.

## Escapes

This is all that may stand after a backslash, in a string between double quotes and in a character alike:

{{check escapes}}
| Escape | Meaning | Example | Its value |
|---|---|---|---|
| `\n` | line feed | `\n` | `10` |
| `\r` | carriage return | `\r` | `13` |
| `\t` | tab | `\t` | `9` |
| `\\` | the backslash | `\\` | `92` |
| `\"` | the double quote | `\"` | `34` |
| `\'` | the single quote | `\'` | `39` |
| `\a` | bell | `\a` | `7` |
| `\b` | backspace | `\b` | `8` |
| `\f` | form feed | `\f` | `12` |
| `\v` | vertical tab | `\v` | `11` |
| `\xhh` | the value of two hexadecimal digits | `\x7E` | `126` |
| `\ooo` | the value of three octal digits, at most `\377` | `\101` | `65` |
| `\uhhhh` | the code point with this value, four hexadecimal digits | `\u00e9` | `233` |
| `\Uhhhhhhhh` | the same with eight digits, at most `\U0010ffff` | `\U0001f600` | `128512` |

The number of digits is fixed. `\x4` is no escape, and in `\x414` the last `4` is a character of its own. Hexadecimal digits may be of either case. The values from `d800` to `dfff`, which UTF-16 uses for halves of characters, are no code points, and are refused in `\u` and `\U`. A backslash before a line break is no escape either.

In a string `\x` and `\ooo` put in one byte, whatever it is, and `\u` and `\U` the bytes of the character in UTF-8. In a character all four are the number they write.

One function reads an escape. It is given the text and the place of the backslash, and returns the number, whether that is a byte and not a code point, and where the escape ends, or nothing if there is none.

{{code compiler/lib/syntax/literal.gl escape}}

## The value of a string

The checker needs what a string says, and so do the build command, for the [files that are embedded](lexer-comments.md#embedded-files), and the lowering of elements, for the values of attributes. They all ask the function that stands beside the lexer. It has a value for every `String` token without an error, and none for the others.

{{code compiler/lib/syntax/literal.gl stringValue}}

{{code compiler/lib/syntax/literal.gl backquoted}}

A string between backquotes has no escapes but [`\${`](lexer-templates.md#reading-the-text), and loses its carriage returns, so that a file saved with the line ends of Windows has the same value. A string between double quotes keeps them.

## What the errors say

In the messages `TEXT` stands for the token's text, quotes and all, as it is in the source, however long it is. The other words in capitals are not filled in: `\xhh` is what the reader of the message sees.

{{check messages}}
| What is wrong | Sample | The error covers | Message |
|---|---|---|---|
| an escape that is not one | `f("a\q")` | `"a\q"` | `TEXT has an escape that is not one: the escapes are \n \r \t \\ \" \' \a \b \f \v \xhh \ooo \uhhhh \Uhhhhhhhh` |
| not one character | `x = 'ab'` | `'ab'` | `TEXT is not one character: a character is one code point or one escape (\n \r \t \\ \" \' \a \b \f \v \xhh \ooo \uhhhh \Uhhhhhhhh)` |
| a string without its end | `f("a);` | `"a);` | `the string that starts here has no closing "` |
| a character without its end | `f('a);` | `'a);` | `the character that starts here has no closing ' on its line` |

A string without its end has only that error, also if one of its escapes is wrong. A wrong escape in a character makes it "not one character".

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
| `"\q"` | `String` | an error, but the end is known |
| the bytes `"a\\\nb"` | `String` | a backslash before a line break is no escape; an error |
| `''` | `Char` | an error |
| `'''` | `Char` `Error` | two quotes are a character, and the third starts one |
| the bytes `'\\\n'` | `Error` `Error` | the backslash does not take the line break along |
| `'a` and a line break | `Error` `Whitespace` | the error stops before the line break |
| `'` at the end of the file | `Error` | one byte |

## Why the escapes are checked here

The lexer has to look at every backslash anyway, to find the end. If it left the rest to the checker, each reader of tokens would need an answer for a string that has no value: the checker, the build command, the lowering of elements. Checked here, a `String` or `Char` without an error always has one. The check costs nothing in a string without a backslash.
