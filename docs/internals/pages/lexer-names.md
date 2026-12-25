title: Names and keywords
tab: Lexing names
need: Required.
search: How the Gloss lexer reads names and keywords. It gives the full list of reserved words with their kinds, explains the words that are keywords only in some places, and says which characters outside ASCII a name may have, and what is reported of the others.

{{tape Circle(r) => 3.14 * r * r | Circle, r | `Circle` starts with a capital and `r` does not, and that alone gives them different kinds.}}

A run of letters may be a word of the language, such as `match`, or a name that the programmer made up, such as `total`. The lexer has to tell them apart, and it has to find where the word ends.

## Where a name ends

A name starts with a letter or `_`, and goes on with letters, digits and `_`. A letter here is any letter of Unicode, and a digit any decimal digit of Unicode. Nearly all names are ASCII, so the lexer first steps over [name bytes](lexer-loop.md#classes-of-bytes), and looks closer only if it stops at a byte from `0x80` up.

{{code compiler/lib/syntax/syntax.gl isIdentChar}}

The longest match holds here too. `format` is one name, not the keyword `for` and the name `mat`.

If the first byte is an ASCII capital the token is a `TypeIdent`, and nothing more is asked, because no reserved word starts with a capital. `readName`, which both of these functions call, is [further down](#characters-outside-ascii).

{{code compiler/lib/syntax/syntax.gl Lexer.readTypeIdent}}

Otherwise the whole word is looked up.

{{code compiler/lib/syntax/syntax.gl Lexer.readIdent}}

## The reserved words

{{check keywords}}
| Word | Kind | What it is for |
|---|---|---|
| `package` | `Package` | names the package a file belongs to |
| `import` | `Import` | brings another package in |
| `as` | `As` | gives an import another name |
| `is` | `Is` | tests the type a value holds |
| `pub` | `Pub` | makes a declaration usable from other packages |
| `fn` | `Fn` | a function |
| `mut` | `Mut` | none in today's Gloss: a method that changes its value takes `&self` |
| `var` | `Var` | a variable |
| `const` | `Const` | a constant |
| `interface` | `Interface` | an interface type |
| `struct` | `Struct` | a struct type |
| `enum` | `Enum` | an enum type |
| `type` | `Type` | a named type |
| `extern` | `Extern` | a struct laid out in memory as C does it |
| `foreign` | `Foreign` | functions of a C library |
| `if` | `If` | a condition |
| `else` | `Else` | its other branch |
| `for` | `For` | a loop |
| `range` | `Range` | none in today's Gloss: `for x in xs` replaced it |
| `break` | `Break` | leaves a loop |
| `continue` | `Continue` | goes on with the next turn of a loop |
| `yield` | `Yield` | gives a value from a generator |
| `default` | `Default` | none in today's Gloss: it belonged to `switch` |
| `return` | `Return` | leaves a function |
| `match` | `Match` | chooses by pattern |
| `switch` | `Switch` | none in today's Gloss: `match` replaced it |
| `case` | `Case` | none in today's Gloss: it belonged to `switch` |
| `defer` | `Defer` | runs a call when the function returns |
| `unsafe` | `Unsafe` | a block that may use raw memory |
| `echo` | `Echo` | prints a value while debugging |
| `clone` | `Clone` | copies a value and all it holds |
| `matches` | `Matches` | compares two values and all they hold |
| `true` | `True` | the value |
| `false` | `False` | the value |
| `nil` | `Nil` | the empty value of a union that has one, and of a few old types |

The words are matched exactly, in lower case. `Match` is a `TypeIdent`, and `match_` and `match2` are each an `Ident`.

Five of the words belong to no construct of today's Gloss: `mut`, `range`, `default`, `switch` and `case`. They keep their kinds, so that the parser can say what replaced them, and they are still reserved.

## Words that are keywords only somewhere

Some words mean something only in one place of the grammar, and are ordinary names everywhere else. A program may have a variable named `loop` or `in`. The lexer gives all of these the kind `Ident`, and someone who can see the place decides.

| Word | Where it is special | Who decides |
|---|---|---|
| `val` | at the start of a declaration | the parser, which changes the kind to `Val` |
| `in` | in the head of a `for`, after the loop's names | the parser, which changes the kind to `In` |
| `opaque` | before `struct`, `enum` or `type` | a [pass over the tokens](lexer-after.md#the-word-opaque), which changes the kind to `Opaque` |
| `loop` | before `{`, where a statement or a value starts | the parser, which changes the kind to `For` |
| `impl` | where a declaration starts | the parser, by the word's text |
| `export` | before `fn`, at the start of a declaration | a [rewrite of the source](lexer-parser.md#what-comes-between) made before parsing |
| `self` `Self` `typeof` `select` | in methods, in types, in calls | the parser and the checker, by the word's text |
| `transmute` | before a `(`, a type, a `)` and an operand | the parser, by the word's text |
| `cast` `auto_cast` | the same, and before an operand: older conversions | the parser, by the word's text, so that it can say what to write |
| `todo` | alone, or before a string: code still to be written | the parser, by the word's text |
| `chan` `send` `recv` `go` `goto` `fallthrough` `map` | in statements and types that only the packages below the library may use, or none | the parser, by the word's text |
| `extend` `move` `spawn` | forms of older Gloss, or of other languages | the parser, by the word's text, so that it can say what to write |

Here `val` is once the start of a declaration and once a name. Both are `Ident` in the lexer's list.

```lex table | A variable named val.
val val = 2;
```

## Names after a dot

A reserved word may name what is written after a dot: a field, a method, or a function of a package. `input.type` is a field. It may not name a variable, a parameter, a constant or a type.

The lexer hardly takes part in this. It gives `type` the kind `Type` in every place, and the parser accepts a longer list of kinds where only a name can stand. That list is on the page on [what the parser is left with](lexer-parser.md#keywords-as-names). The parser takes more than the language allows, a parameter named `type` for example, and the checker then reports it, with a message that can name the word.

A function may be named with a reserved word too, since another package calls it after a dot. In its own package it is called without one, `matches(a, b)`. Eight words have another meaning before a `(` or a name: `fn`, `if`, `interface`, `mut`, `pub`, `range`, `struct` and `switch`. So a function with one of these names could not be called from its own package. It must be `pub`, in a package that others can import.

{{check diagnostics}}
| Program | What the compiler says |
|---|---|
| `struct Input { type: string }` | accepted |
| `struct S { n: int } impl S { fn match(self) int { self.n } }` | accepted |
| `struct S { n: int } impl S { mut fn f(self) { self.n = 1; } }` | `mut fn f(self) is written fn f(&self)` |
| `pub fn range(n: int) int { n }` | accepted |
| `fn range(n: int) int { n }` | `names a function only after a dot, in another package` |
| `fn f(type: int) int { 1 }` | `type is a reserved word` |
| `val break = 1;` | `break is a reserved word` |

```lex tape point=Type | A field named type. The word has its keyword's kind.
input.type
```

In one respect the lexer itself treats a reserved word after a dot, or after `fn`, as a name: [a `<` after it is an operator](lexer-elements.md#what-can-end-an-operand).

## Characters outside ASCII

`δ` is two bytes, `0xce` and `0xb4`, and one letter. `naïve` is a name of five letters and six bytes. `€` is no letter, and neither is the curved quotation mark that a word processor puts in place of `"`. To tell them apart the lexer decodes the character, and asks for its class in tables of Unicode {{m unicode.version}}:

- a **letter** is a character of the general category `L`,
- a **digit** is one of the category `Nd`, such as `٣`,
- **white space** is what has the property `White_Space`,
- a character can be **shown** if its category is `L`, `M`, `N`, `P` or `S`.

Any library with the Unicode character database can answer these. In UTF-8 a character has one to four bytes. A sequence that is longer than it has to be, one for a value from `0xd800` to `0xdfff` or above `0x10ffff`, and one that breaks off, is not valid.

A character that belongs in no name does not end it. The name is read as if it did belong there, with the characters after it, and one error is reported at the first such character. So `“hello”` is one wrong name with one message, and not a name between two stray characters with a message each. This is how the rest of a name is read, whether it begins in ASCII or not:

```pseudo | Reading a name that starts at start. pos is at its first character.
while pos < length of src:
    if src[pos] < 0x80:
        stop, unless it is a name byte
        pos <- pos + 1
    else:
        decode the character r at pos
        stop, if it is not valid UTF-8
        stop, if r is white space
        ok <- r is a letter, or
              r is a digit and pos > start
        if not ok, and this is the first
                in the name that is not:
            report r, at pos
        pos <- pos + length of r
```

{{code compiler/lib/syntax/syntax.gl Lexer.readName}}

A mark that is written over the letter before it is a character of its own, of the category `M`, and is no letter. `é` can be written as one character, `U+00E9`, or as `e` and the mark `U+0301`. Only the first is a name.

The token's kind follows from its first byte and its whole text, as before. A name whose first character is a capital outside ASCII, such as `É`, is an `Ident`, since only `A` to `Z` are tested, and so is one that has an error.

## Blank characters

Before the name rule gets a character that starts with a byte from `0x80` up, two things are sorted out, in this function. It is asked in code, and in an [opening tag](lexer-modes.md#in-the-tag).

{{code compiler/lib/syntax/syntax.gl Lexer.readNoText}}

- **A byte that is not UTF-8**, or that starts a sequence that is not, becomes an `Error` token of that one byte. (`hex` writes its value with two digits.) The next turn starts at the byte after it, so two bad bytes are two tokens and two errors.
- **A blank character** that is not one of the six bytes of white space becomes a `Whitespace` token with an error, so that what stands around it is read as the writer meant it. Each such character is a token of its own, also beside other white space.

The blank characters are those that have the property `White_Space`, and fifteen that cannot be seen: `U+200B` to `U+200F`, `U+202A` to `U+202E` and `U+2060` to `U+2064`, and also `U+FEFF`, the byte order mark. Inside a name the two sorts differ. White space ends the name. One of the others does not, and is the character that is reported, with the same message.

{{code compiler/lib/syntax/syntax.gl blankError}}

## What the errors say

Each error is at the first byte of the character, and covers the character. In the messages, `CODE` stands for the character's number, as `U+` and at least four hexadecimal digits in upper case. `SHOWN` is the character and its number, `€ (U+20AC)`, or the number alone if the character cannot be shown. `HH` is the byte as two digits in upper case. The rows are asked from the top, and the first that fits is taken.

{{check messages}}
| What is wrong | Sample | The error covers | Message |
|---|---|---|---|
| a byte that is not UTF-8 | the bytes `a \x80` | the bytes `\x80` | `the byte 0xHH is not UTF-8, which a source file is` |
| a no-break space | the bytes `a\xc2\xa0b` | the bytes `\xc2\xa0` | `a no-break space (U+00A0) is not white space in a program: write a space` |
| a byte order mark inside the file | the bytes `a\xef\xbb\xbfb` | the bytes `\xef\xbb\xbf` | `a byte order mark (U+FEFF) belongs at the start of a file: take it out` |
| a character that cannot be seen | the bytes `a\xe2\x80\x8bb` | the bytes `\xe2\x80\x8b` | `the invisible character CODE is not white space in a program: take it out` |
| any other white space of Unicode | the bytes `a\xe3\x80\x80b` | the bytes `\xe3\x80\x80` | `CODE is not white space in a program: write a space` |
| a double quotation mark of a text | `“a”` | `“` | `SHOWN is no quote of a program: a string is between two "` |
| a single quotation mark of a text | `‘a’` | `‘` | `SHOWN is no quote of a program: a character is between two '` |
| a digit that starts a name | `٣a` | `٣` | `SHOWN starts a name, which starts with a letter or _` |
| any other character | `price€` | `€` | `SHOWN is not a letter or a digit, and cannot be in a name` |

The double marks are `U+201C` to `U+201F`, `U+00AB` and `U+00BB`, and the single ones `U+2018` to `U+201B`.

```lex table errors | A name with two characters that belong in none, and a number of another script inside a name and at the start of one. A name has one error at most.
val “price” = a٣ + ٣;
```

## A trace

```lex trace | An arm of a match, with a variant, a variable and a keyword.
Rect(w, h) => return w
```

## Edge cases

{{check cases}}
| Input | Tokens | Why |
|---|---|---|
| `_` | `Ident` | the blank name is a name to the lexer |
| `_Shape` | `Ident` | the first byte is `_`, not a capital |
| `f64` | `Ident` | a digit may follow a letter; the type's name is not reserved |
| `2x` | `Int` | a name cannot start with a digit; the letters are [read with the number](lexer-numbers.md#letters-after-a-number), which is an error |
| `naïve` | `Ident` | `ï` is a letter |
| `a€b` | `Ident` | one name, with an error |
| `É` | `Ident` | a capital, but not of ASCII |
| the bytes `a\xc2\xa0b` | `Ident` `Whitespace` `Ident` | a no-break space ends the name; an error |
| the bytes `a\xe2\x80\x8bb` | `Ident` | a character that cannot be seen does not; an error |
| the bytes `\xe2\x80\x8bb` | `Whitespace` `Ident` | at the start of a token it is a blank; an error |
| the bytes `a\xffb` | `Ident` `Error` `Ident` | a byte that is not UTF-8 ends the name |
| the bytes `\xe2\x82` | `Error` `Error` | a character that breaks off is as many errors as it has bytes |
| `If` | `TypeIdent` | capitals are never looked up |
| `forfor` | `Ident` | the longest match |
| `val` | `Ident` | the parser decides |

## Why it is this way

**Two kinds of name.** The first letter's case is a convention for people, but it is also cheap information. In a pattern, `None` is a variant to look up and `none` a new variable. The parser uses the kind to choose the more likely reading, and the checker has the last word.

**Contextual words.** `val` and `in` came into the language after code had been written that used them as names. Making them reserved would have broken that code. The cost is that the parser looks at the tokens around them, which a list of tokens makes easy.

**Wrong characters stay in the name.** The lexer could end the name before a `€` and give an `Error` token for it. The parser would then find three things where the writer meant one, and report that something is missing between them. Reading on costs nothing and gives one message, which names the character.

**The lookup.** The source writes the words as the arms of a `match` on the text, which the compiler turns into tests of length and bytes. A hash table does as well. So does comparing with each word in turn, if speed does not matter yet.
