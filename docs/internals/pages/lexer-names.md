title: Names and keywords
tab: Lexing names
need: Required.
search: How the Gloss lexer reads names and keywords. It gives the full list of reserved words with their kinds, explains the words that are keywords only in some places, and says how bytes outside ASCII are treated.

{{tape Circle(r) => 3.14 * r * r | Circle, r | `Circle` starts with a capital and `r` does not, and that alone gives them different kinds.}}

A run of letters may be a word of the language, such as `match`, or a name that the programmer made up, such as `total`. The lexer has to tell them apart, and it has to find where the word ends.

## Where a name ends

A name starts with a letter, `_`, or a byte from `0x80` up. It goes on while the bytes are **name bytes**: ASCII letters, digits, `_`, and any byte from `0x80` up.

{{code compiler/lib/syntax/syntax.gl isIdentChar}}

The longest match holds here too. `format` is one name, not the keyword `for` and the name `mat`.

If the first byte is an ASCII capital the token is a `TypeIdent`, and nothing more is asked, because no reserved word starts with a capital.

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
| `mut` | `Mut` | none in today's Gloss: it marked a method that changes its value, which `&self` does today |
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

Five of the words belong to no construct of today's Gloss: `mut`, `range`, `default`, `switch` and `case`. They keep their kinds, so that the parser can say what replaced them, and they are still reserved. For `mut` it does not say it yet: `mut fn f(self)` is accepted, and means `fn f(&self)`.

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
| `cast` `transmute` | before a `(`, a type, a `)` and an operand | the parser, by the word's text |
| `auto_cast` | before an operand | the parser, by the word's text |
| `todo` | alone, or before a string: code still to be written | the parser, by the word's text |
| `chan` `send` `recv` `go` `goto` `fallthrough` `map` | in statements and types that only the packages below the library may use, or none | the parser, by the word's text |
| `extend` `move` `spawn` | forms of older Gloss, or of other languages | the parser, by the word's text, so that it can say what to write |

Here `val` is once the start of a declaration and once a name. Both are `Ident` in the lexer's list.

```lex table | A variable named val.
val val = 2;
```

## Names after a dot

A reserved word may name what is written after a dot: a field, a method, or a function of a package. `input.type` is a field. It may not name a variable, a parameter, a constant or a type.

The lexer takes no part in this. It gives `type` the kind `Type` in every place, and the parser accepts a longer list of kinds where only a name can stand. That list is on the page on [what the parser is left with](lexer-parser.md#keywords-as-names). The parser takes more than the language allows, a parameter named `type` for example, and the checker then reports it, with a message that can name the word.

{{check diagnostics}}
| Program | What the compiler says |
|---|---|
| `struct Input { type: string }` | accepted |
| `struct S { n: int } impl S { fn match(self) int { self.n } }` | accepted |
| `struct S { n: int } impl S { mut fn f(self) { self.n = 1; } }` | accepted |
| `fn f(type: int) int { 1 }` | `type is a reserved word` |
| `val break = 1;` | `break is a reserved word` |

```lex tape point=Type | A field named type. The word has its keyword's kind.
input.type
```

## Bytes outside ASCII

`δ` is two bytes, `0xce` and `0xb4`. Both are name bytes, so `δ` is a name, and so is `naïve`.

The rule is wider than it should be: it takes *every* character outside ASCII as a letter. The language reference, `docs/reference.md`, says that a letter is any Unicode letter. A curved quotation mark or a no-break space pasted from a document is accepted as part of a name, by the lexer and by everything after it. Bytes that are not valid UTF-8 pass in the same way.

A name whose first character is a capital outside ASCII, such as `É`, is an `Ident`, since only `A` to `Z` are tested.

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
| `2x` | `Int` `Ident` | a name cannot start with a digit, so the number ends |
| `If` | `TypeIdent` | capitals are never looked up |
| `forfor` | `Ident` | the longest match |
| `val` | `Ident` | the parser decides |

## Why it is this way

**Two kinds of name.** The first letter's case is a convention for people, but it is also cheap information. In a pattern, `None` is a variant to look up and `none` a new variable. The parser uses the kind to choose the more likely reading, and the checker has the last word.

**Contextual words.** `val` and `in` came into the language after code had been written that used them as names. Making them reserved would have broken that code. The cost is that the parser looks at the tokens around them, which a list of tokens makes easy.

**The lookup.** The source writes the words as the arms of a `match` on the text, which the compiler turns into tests of length and bytes. A hash table does as well. So does comparing with each word in turn, if speed does not matter yet.
