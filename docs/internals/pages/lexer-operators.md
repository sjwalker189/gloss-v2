title: Operators
tab: Lexing operators
need: Required.
search: How the Gloss lexer reads operators and delimiters by the longest match. It gives the complete table of operators with their token kinds, and the cases where the longest match surprises.

{{tape total += area(s); | += | `+` alone is an operator, and so is `=`. The lexer takes both together, because together they are a longer one.}}

Many operators begin with the same byte. After a `<` the token may be `<`, `<<`, `<<=`, `<=` or `<-`. The lexer must choose, without knowing what the programmer meant.

## The longest match

The rule is old and simple: take the longest operator that the coming bytes spell. It is often called *maximal munch*. No operator in Gloss is longer than three bytes, so at most three are compared.

```pseudo | Reading an operator, given the table below.
for n in 3, 2, 1:
    if the next n bytes are in the table:
        push their kind with length n
        pos <- pos + n
        stop
```

## The table

{{check operators}}
| Bytes | Kind |
|---|---|
| `.` | `Period` |
| `...` | `Ellipsis` |
| `,` | `Comma` |
| `;` | `SemiColon` |
| `(` | `LParen` |
| `)` | `RParen` |
| `[` | `LBracket` |
| `]` | `RBracket` |
| `:` | `Colon` |
| `:=` | `Declare` |
| `=` | `Assign` |
| `==` | `Eq` |
| `=>` | `FatArrow` |
| `!` | `Bang` |
| `!=` | `NotEq` |
| `+` | `Plus` |
| `++` | `Inc` |
| `+=` | `PlusAssign` |
| `-` | `Minus` |
| `--` | `Dec` |
| `-=` | `MinusAssign` |
| `*` | `Mul` |
| `*=` | `MulAssign` |
| `/` | `Div` |
| `/=` | `DivAssign` |
| `%` | `Mod` |
| `%=` | `ModAssign` |
| `&` | `BitwiseAnd` |
| `&&` | `And` |
| `&=` | `AndAssign` |
| `&^` | `AndNot` |
| `&^=` | `AndNotAssign` |
| `\|` | `BitwiseOr` |
| `\|\|` | `Or` |
| `\|>` | `Pipe` |
| `\|=` | `OrAssign` |
| `^` | `Caret` |
| `^=` | `XorAssign` |
| `~` | `BitwiseNot` |
| `<` | `Lt` |
| `<<` | `BitshiftL` |
| `<=` | `LtEq` |
| `<-` | `Arrow` |
| `<<=` | `ShlAssign` |
| `>` | `Gt` |
| `>>` | `BitshiftR` |
| `>=` | `GtEq` |
| `>>=` | `ShrAssign` |
| `?` | `Question` |
| `??` | `Coalesce` |
| `?.` | `QDot` |
| `@` | `At` |

The braces are missing because they do more than push a token, and are described with [templates](lexer-templates.md#the-two-braces). Three of the rows apply only when an earlier rule has not taken the byte:

- `.` before a digit may start [a number](lexer-numbers.md#a-number-that-starts-with-a-dot).
- `/` before `/` or `*` starts [a comment](lexer-comments.md).
- `<` before a letter or `>` may open [an element](lexer-elements.md).

## In the source

The source has no table. Each first byte has an arm of the `match` that tests the bytes after it, longest first. This is the arm for `&`.

{{code compiler/lib/syntax/syntax.gl Lexer.tokenize :: '&' => { :: self.consume(BitwiseAnd) +3}}

The operators with only one longer form share a function.

{{code compiler/lib/syntax/syntax.gl Lexer.consumeOr}}

{{code compiler/lib/syntax/syntax.gl Lexer.consumeN}}

A table in memory and code that tests bytes give the same tokens. The code touches no memory but the source.

## Choosing, step by step

```lex tape match | For each operator, the longest candidate is tried first, and the first that is in the table is taken. The last row is a surprise: the two bytes `<-` are an operator, so `<` and `-1` are never considered.
x >> 2 &^ y |> f + a<-1
```

## Edge cases

The longest match never goes back. If the bytes after it make no sense, the parser complains; the lexer does not try a shorter operator.

{{check cases}}
| Input | Tokens | Note |
|---|---|---|
| `&&=` | `&&` `=` | there is no such assignment |
| `??=` | `??` `=` | nor this one |
| `\|>=` | `\|>` `=` | |
| `===` | `==` `=` | |
| `..` | `.` `.` | two periods: `...` needs three |
| `....` | `...` `.` | |
| `a+++b` | `a` `++` `+` `b` | |
| `a<-1` | `a` `<-` `1` | not "less than minus one": write `a < -1` |
| `r?.f` | `r` `?.` `f` | not "`r?`, then its field `f`": write `(r?).f` |
| `List<List<int>>` | `List` `<` `List` `<` `int` `>>` | the [parser splits it](lexer-parser.md#splitting-a-closing-angle) |

`a<-1` compares nothing: `<-` is the channel operator, which only a few packages of the runtime may use, and in any other place the compiler reports an error.

## Why the longest

The other rule, the shortest match, would make `<=` impossible to write. A rule that asks the parser which operators fit at this point would remove the surprises in the table, but then no one could cut a line into tokens without parsing everything before it. The formatter and the editor do that, and so does a reader.
