title: Every token kind
tab: Token kinds
need: Required, as reference. The kinds marked as unused can be left out.
search: The complete list of token kinds in the Gloss lexer, each with a sample that produces it. It also lists the kinds that only the parser assigns and the kinds that are declared but never produced.

{{tape for s in [Shape.Circle(1.0), Shape.Rect(3.0, 4.0)] { | | A line of the running program, and the kinds of its tokens.}}

A kind answers the only question the parser asks of most tokens: what sort of thing is this? This page lists all of them. Read it once lightly; the later pages say when each is given.

The samples are run through the real lexer when the site is made, and each must give its kind. The list as a whole is compared with the source, so a kind that is added or removed there fails the site's check.

## Trivia

{{check kinds}}
| Kind | Sample | What it covers |
|---|---|---|
| `Whitespace` | ` ` | a run of spaces, tabs, line breaks, carriage returns, vertical tabs and form feeds, as long as it goes; also a byte order mark at the start of the file, and each blank character of Unicode that Gloss does not take, with an error |
| `Comment` | `// note` | a line comment without its line break, a block comment with both its marks, or a line that starts with `#` and a letter |

## Names and literals

{{check kinds}}
| Kind | Sample | What it covers |
|---|---|---|
| `Ident` | `total` | a name that starts with an ASCII lower-case letter, `_` or a character outside ASCII; also `#embed` |
| `TypeIdent` | `Shape` | a name that starts with an ASCII capital |
| `True` | `true` | the word |
| `False` | `false` | the word |
| `Nil` | `nil` | the word |
| `Int` | `0x1f` | a whole number in any base, well formed or not |
| `Float` | `3.14` | a number with a fraction or an exponent, well formed or not |
| `String` | `"a"` | a string between double quotes, or one between backquotes with nothing inserted |
| `Char` | `'a'` | what stands between two single quotes, and the quotes, whether it is one character or not |
| `TemplateHead` | `` `a ${b}` `` | a template from its backquote to its first `${`, both included |
| `TemplateMiddle` | `` `${a} and ${b}` `` | from a `}` to the next `${` |
| `TemplateTail` | `` `${a}.` `` | from the last `}` to the closing backquote |

`Ident` and `TypeIdent` differ only in their first byte. The grammar uses the difference in a few places, to tell a variant or a type from a variable without looking anything up.

## Keywords

Each reserved word has a kind of its own, named as the word with a capital. What each is for is on the page on [names](lexer-names.md#the-reserved-words).

{{check kinds}}
| Kind | Sample |
|---|---|
| `Package` | `package` |
| `Import` | `import` |
| `As` | `as` |
| `Is` | `is` |
| `Pub` | `pub` |
| `Fn` | `fn` |
| `Mut` | `mut` |
| `Var` | `var` |
| `Const` | `const` |
| `Interface` | `interface` |
| `Struct` | `struct` |
| `Enum` | `enum` |
| `Type` | `type` |
| `Extern` | `extern` |
| `Foreign` | `foreign` |
| `If` | `if` |
| `Else` | `else` |
| `For` | `for` |
| `Range` | `range` |
| `Break` | `break` |
| `Continue` | `continue` |
| `Yield` | `yield` |
| `Default` | `default` |
| `Return` | `return` |
| `Match` | `match` |
| `Switch` | `switch` |
| `Case` | `case` |
| `Defer` | `defer` |
| `Unsafe` | `unsafe` |
| `Echo` | `echo` |
| `Clone` | `clone` |
| `Matches` | `matches` |
| `Opaque` | `opaque struct` |

`Opaque` is given by a [pass after the loop](lexer-after.md#the-word-opaque), and only before `struct`, `enum` or `type`.

## Delimiters and operators

{{check kinds}}
| Kind | Sample | Kind of thing |
|---|---|---|
| `Period` | `.` | delimiter |
| `Colon` | `:` | delimiter |
| `SemiColon` | `;` | delimiter |
| `Comma` | `,` | delimiter |
| `LParen` | `(` | delimiter |
| `RParen` | `)` | delimiter |
| `LBrace` | `{` | delimiter |
| `RBrace` | `}` | delimiter |
| `LBracket` | `[` | delimiter |
| `RBracket` | `]` | delimiter |
| `Assign` | `=` | assignment |
| `Declare` | `:=` | older declaration, which the parser refuses |
| `FatArrow` | `=>` | arm of a match, arrow function |
| `PlusAssign` | `+=` | assignment |
| `MinusAssign` | `-=` | assignment |
| `MulAssign` | `*=` | assignment |
| `DivAssign` | `/=` | assignment |
| `ModAssign` | `%=` | assignment |
| `AndAssign` | `&=` | assignment |
| `OrAssign` | `\|=` | assignment |
| `XorAssign` | `^=` | assignment |
| `ShlAssign` | `<<=` | assignment |
| `ShrAssign` | `>>=` | assignment |
| `AndNotAssign` | `&^=` | assignment |
| `Inc` | `++` | adds one |
| `Dec` | `--` | takes one away |
| `Plus` | `+` | arithmetic |
| `Minus` | `-` | arithmetic |
| `Mul` | `*` | arithmetic, and pointers |
| `Div` | `/` | arithmetic |
| `Mod` | `%` | arithmetic |
| `Eq` | `==` | comparison |
| `NotEq` | `!=` | comparison |
| `Lt` | `<` | comparison, and the start of type arguments |
| `LtEq` | `<=` | comparison |
| `Gt` | `>` | comparison, and the end of type arguments |
| `GtEq` | `>=` | comparison |
| `And` | `&&` | logic |
| `Or` | `\|\|` | logic |
| `Bang` | `!` | logic |
| `BitwiseOr` | `\|` | bits, and alternatives |
| `BitwiseAnd` | `&` | bits, and taking an address |
| `Caret` | `^` | bits: exclusive or; before an operand, its complement |
| `BitwiseNot` | `~` | bits: the complement; in a constraint, a type set |
| `BitshiftL` | `<<` | bits |
| `BitshiftR` | `>>` | bits |
| `AndNot` | `&^` | bits: and with the other's complement |
| `Ellipsis` | `...` | the rest of a list |
| `Pipe` | `\|>` | passes a value to a function |
| `Question` | `?` | returns an error early, and an optional type |
| `Coalesce` | `??` | the value of an `Option`, or another |
| `QDot` | `?.` | a field of what an `Option` holds |
| `Arrow` | `<-` | channels, in the packages that implement them |
| `At` | `@` | starts an attribute |

## Elements

Gloss has a notation for trees of user interface elements that looks like HTML: `<Li class="on">text</Li>`. Its parts have kinds of their own.

{{check kinds}}
| Kind | Sample | What it covers |
|---|---|---|
| `ElementOpenStart` | `<a>b</a>` | the `<` of an opening tag |
| `ElementIdent` | `<ui.Button/>` | the name in a tag, dots included |
| `ElementAttr` | `<a data-id="1"/>` | an attribute's name |
| `ElementOpenEnd` | `<a>b</a>` | the `>` of an opening tag |
| `ElementVoidEnd` | `<br/>` | `/>`, ending an element that has no content |
| `ElementText` | `<a>b</a>` | text between tags, up to the next `<` or `{` |
| `ElementCloseStart` | `<a>b</a>` | `</` |
| `ElementCloseEnd` | `<a>b</a>` | the `>` of a closing tag |
| `FragmentOpen` | `<>b</>` | `<>`, opening a group of elements without a tag |
| `FragmentClose` | `<>b</>` | `</>` |

## Error and end

{{check kinds}}
| Kind | Sample | What it covers |
|---|---|---|
| `Error` | `$` | what no rule reads, or what is not closed; see [errors](lexer-errors.md) |
| `EOF` | `` | nothing, at the end of every list |

## Kinds the lexer never gives

Four kinds are given to tokens by the parser, which knows from the grammar what the lexer cannot. It changes the token in the list. (It also gives `Ident` to a keyword and `For` to the word `loop` in places, but the lexer gives those kinds too.) What each change is about is on the page on [what the parser is left with](lexer-parser.md).

{{check kinds-parser}}
| Kind | Given to |
|---|---|
| `Val` | the name `val` where it starts a declaration |
| `In` | the name `in` in the head of a `for` loop |
| `LAngle` | the `<` that opens type arguments or parameters |
| `RAngle` | the `>` that closes them |

Eight more are declared and given to no token by anything. They are left from earlier forms of the language. A rebuild does not need them.

{{check kinds-unused}}
| Kinds |
|---|
| `U8`, `U16`, `U32`, `U64` |
| `Quote`, `Tick`, `BackTick` |
| `BitwiseXor` |

`BitwiseXor` is easy to trip over: the exclusive-or operator is the kind `Caret`. Parts of the parser and the checker accept both.

## Why one kind for each keyword

The kind could be `Keyword`, with the parser comparing the text. A kind for each makes the parser's tests comparisons of one byte, and its choices a `match` that names what it expects. The same holds for the operators.
