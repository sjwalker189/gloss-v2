title: What the parser is left with
tab: Lexer and parser
need: Required.
search: The decisions the Gloss lexer leaves to later stages. These are splitting closing angle brackets, telling type arguments from comparisons, using keywords as names, contextual words, and checking escapes and number values.

```lex tape point=>> | Two lists of type arguments end here. The lexer sees one shift operator.
Map<K, List<V>> 
```

The lexer cuts by local rules: the bytes at hand, the token before, two stacks. Some questions need the grammar. The lexer then gives the token that its rules give, always the same one, and the parser changes it.

These are the changes. They are listed here because a lexer is only right together with them. How the parser finds the places is a matter for the pages on the parser, which are planned.

## Splitting a closing angle

`>>` is a shift in `a >> 2`, and closes two lists of type arguments in `List<List<int>>`. By the longest match it is one token in both.

When the parser is at the end of a list of type arguments, it knows that it wants a single `>`. If the token there starts with `>` but is longer, the parser cuts it in two, in the list.

{{check splits}}
| Token met | In the end | Example |
|---|---|---|
| `Gt` | `RAngle` | `var x: List<int> = y;` |
| `>>`, a `BitshiftR` | `RAngle` `RAngle` | `var x: List<List<int>> = y;` |
| `>=`, a `GtEq` | `RAngle` `Assign` | `var x: List<int>= y;` |
| `>>=`, a `ShrAssign` | `RAngle` `RAngle` `Assign` | `var x: List<List<int>>= y;` |
| `??`, a `Coalesce` | `Question` `Question` | `var x: ??int = y;` |

One split takes off one byte. The second half gets the kind that its bytes would have had: `>>=` becomes `RAngle` and `GtEq`, and the `GtEq` is split in its turn.

The offsets still fit together, so the rules that a list of tokens obeys hold afterwards too.

{{code compiler/lib/cst/parser.gl Parser.splitCurrent}}

This copies the whole list for each split. Such splits are few in most files. A rebuild can as well insert into the list, or keep the split halves apart from it.

The `??` of the last row stands in front of a type, where it means an optional type of an optional type.

## Less-than or type arguments

After a name, `<` has the kind `Lt`. In `f<int>(x)` it opens type arguments, and the parser changes it to `LAngle`. In an expression this takes a look ahead: the parser walks the tokens to the matching `>`, asks whether everything between could be types, and whether the token after can follow such a list. The list of tokens makes this walk cheap.

## Keywords as names

After a dot, and wherever only a name can stand, the parser accepts these kinds as names:

{{check name-like}}
| Kinds |
|---|
| `Ident`, `TypeIdent` |
| `Package`, `Import`, `As`, `Is`, `Var`, `Val`, `In`, `Const`, `Enum`, `Type`, `Extern`, `Foreign` |
| `If`, `Else`, `For`, `Range`, `Break`, `Continue`, `Yield`, `Default`, `Return`, `Match`, `Switch`, `Case`, `Defer` |
| `Unsafe`, `Echo`, `Clone`, `Matches` |

The function is `isNameLike` in `compiler/lib/syntax/token.gl`. The tokens keep their kinds; whoever needs the name takes the text.

Not in the list are `pub`, `fn`, `mut`, `struct` and `interface`, which start a modifier or a type, and `true`, `false` and `nil`. In a few places the parser takes `mut`, `pub` and some of the others as names too, and then changes the token's kind to `Ident`.

This is more than the language allows. A reserved word cannot name a variable, a parameter, a constant or a type. The parser reads `val type = 1` and `fn f(mut: int)` all the same, and the checker refuses them, since it can say which word is reserved and what for. A rebuild may refuse them in either stage.

## Contextual words

`val` and `in` arrive as `Ident`. Where the parser finds that one starts a declaration or stands in a loop's head, it changes the token's kind to `Val` or `In`, so that later stages need not decide again. The word `loop` before a block is changed to `For`.

`atVal` says when `val` is the keyword, at a place where a declaration or a pattern may begin. What comes after it decides.

{{check val}}
| After `val` | Is `val` the keyword? | Example |
|---|---|---|
| a name, or a keyword that may be one | yes | `val x = 1;` |
| a name on a later line | yes, in a file of `;`s. In an older file the name must be on the same line | the bytes `val\nx = 1;` |
| `in`, and after it neither `=` nor `,` | no: it is a loop's variable | `for val in xs {}` |
| `in`, and after it `=` or `,` | yes: a variable named `in` | `val in = 1;` |
| `pub` or `mut` | yes; the checker then refuses the name | `val mut = 1;` |
| a space and then `[`, `(` or `.`, on the same line | yes: a pattern follows, which takes a value apart | `val [a, b] = xs;` |
| `(`, `[` or `.` with no space | no: a call, an index or a field | `val(1);` |
| a literal, in the head of an `if` | yes: a pattern that is a value | `if val 0 = n {}` |
| anything else | no | `val = 1;` |

{{code compiler/lib/cst/parser.gl Parser.atVal}}

`nthIndex(n)` is the place in the list of the *n*th token from here that is not trivia, and `nth(n)` its kind. `nthIsWord(n, w)` asks whether it is an `Ident` with the text `w`, and `text(i)` is the text of the token at the place `i`. `hasNewline` looks for a line break in a text. `newlineBeforeNth(n)` asks whether a line break stands before the *n*th token, and in a file of `;`s the answer is always no, since line breaks mean nothing there. The row about literals is a function of its own, `valueAfterVal`, which is asked only in the head of a statement.

## What the checker should do with literals

The lexer finds where a literal ends. Whether it means anything is found much later, when its value is computed. A complete checker makes sure

- of a number, that the digits fit the base, that a hexadecimal fraction has its exponent, and that the value fits its type;
- of a string, that each escape exists;
- of a character, that it is one code point or one escape.

Today's checker misses a part of this: [some malformed numbers](lexer-numbers.md#numbers-with-a-prefix) and [characters with several letters](lexer-strings.md#what-is-left-to-the-checker).

The underscores are taken out of a number, and the `\${` of a template becomes `${`, at the same time. That each insertion of a template has one expression is a matter of grammar, and the parser reports it.

## What comes between

One step stands between the file and the lexer whose list the parser reads. A file that declares functions of a C library, with `foreign` or `export`, is first rewritten to plain Gloss. The rewrite uses the lexer itself to find the declarations, replaces them by blanks and by calls of a helper package, and hands on the changed text, which is then lexed again. It is skipped if neither word is in the file. A page on it is planned.

The build command does not use this lexer. Before anything is compiled it reads each file with a small scanner of its own, and learns

- the `#build` line and the package's name, if there are any, and the imports, all from the beginning of the file;
- the files that `#embed("...")` names, from a search of the whole text that passes over comments and strings;
- whether the file has a `main` function, which makes a program of a package: it searches for `fn main(` at the start of a line.

A second reader can disagree with the first, and this one does in a few cases. An indented `#build` is one, white space other than spaces, tabs and line ends is another, and an `#embed` inside an insertion of a template is a third: the scanner takes the whole template for a string, so a change of the embedded file does not cause a new build. A rebuild that uses one lexer for both has none of these.

## Why the lexer does not do more

A lexer that knew about type arguments could give `RAngle` at once. It would have to follow the grammar of types, in the lexer, for one operator. The other way, a language can forbid `>>` at the end of nested type arguments, as C++ did for years, and make everyone write a space. Splitting is a few lines in the one place that knows the answer.
