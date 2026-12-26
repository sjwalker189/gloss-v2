title: What the parser is left with
tab: Lexer and parser
need: Required.
search: The decisions the Gloss lexer leaves to later stages. These are splitting closing angle brackets, telling type arguments from comparisons, using keywords as names, contextual words, and the values of literals.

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

This is more than the language allows. A reserved word cannot name a variable, a parameter, a constant or a type. Words that are not in the list may name a function, if a `(` or a type parameter follows: `pub fn struct()`. The parser reads `val type = 1` and `fn f(mut: int)` all the same, and the checker refuses them, since it can say which word is reserved and what for. A rebuild may refuse them in either stage.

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
| a literal, or a `-`, a number and a `=`, in the head of an `if` or a `for` | yes: a pattern that is a value | `if val 0 = n {}` |
| anything else | no | `val = 1;` |

{{code compiler/lib/cst/parser.gl Parser.atVal}}

`nthIndex(n)` is the place in the list of the *n*th token from here that is not trivia, and `nth(n)` its kind. `nthIsWord(n, w)` asks whether it is an `Ident` with the text `w`, and `text(i)` is the text of the token at the place `i`. `hasNewline` looks for a line break in a text. `newlineBeforeNth(n)` asks whether a line break stands before the *n*th token, and in a file of `;`s the answer is always no, since line breaks mean nothing there. The row about literals is a function of its own, `valueAfterVal`, which is asked only in such a head.

## The values of literals

The lexer finds where a literal ends, and whether it is one: the digits fit the base, each escape exists, a character is one code point. The parser has nothing to add. What is left is the value, and the checker computes it where it needs one.

- Of a string or a character, by [the functions beside the lexer](lexer-strings.md#the-value-of-a-string). They return nothing for a token that has an error.
- Of a number, from its digits, with the underscores taken out. That the value fits its type is a question only the checker can answer: `300` is a good number and no `u8`.

A token with an error has its message already. The checker gives it no value, and does not report it a second time.

That each insertion of a template has one expression is a matter of grammar, and the parser reports it.

## What comes between

One step stands between the file and the lexer whose list the parser reads. A file that declares functions of a C library, with `foreign` or `export`, is first rewritten to plain Gloss. The rewrite uses the lexer itself to find the declarations, replaces them by blanks and by calls of a helper package, and hands on the changed text, which is then lexed again. It is skipped if neither word is in the file. A page on it is planned.

Before anything is compiled, the build command reads each file too. It needs to know

- the `#build` line and the package's name, if there are any, and the imports, all from the beginning of the file;
- the files that `#embed("...")` names, from anywhere in it;
- whether the file has a `main` function, which makes a program of a package without a package clause.

For the last two it runs the lexer over the file. The [embedded files](lexer-comments.md#embedded-files) are strings among the tokens, and `main` is a name between an `fn` and a `(` outside all braces. If a `}` is missing in the file, an `fn` at the start of a line inside them counts too. Both are skipped if a search of the text does not find `#embed(` or `main`.

The beginning of the file is read by a small scanner of its own, which stops at the first declaration. It would be a waste to cut a whole file into tokens for a few lines at its top. A second reader can disagree with the first, so it shares what it can with the lexer: the byte order mark, `isWhitespace`, and [`form`](lexer-comments.md#lines-that-start-with-a-hash) for the lines that start with a `#`. Tests give both the same files. A rebuild can use the lexer here as well.

## Why the lexer does not do more

A lexer that knew about type arguments could give `RAngle` at once. It would have to follow the grammar of types, in the lexer, for one operator. The other way, a language can forbid `>>` at the end of nested type arguments, as C++ did for years, and make everyone write a space. Splitting is a few lines in the one place that knows the answer.
