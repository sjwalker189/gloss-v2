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

| Token met | Becomes | Example |
|---|---|---|
| `Gt` | `RAngle` | `List<int>` |
| `BitshiftR` `>>` | `RAngle` and `Gt` | `List<List<int>>` |
| `GtEq` `>=` | `RAngle` and `Assign` | `var x: List<int>= y` |
| `ShrAssign` `>>=` | `RAngle` and `GtEq` | `var x: List<List<int>>= y`, where the second half is split again |

The second half gets the kind that its bytes would have had, and is looked at anew. The offsets still fit together, so the rules that a list of tokens obeys hold afterwards too.

{{code compiler/lib/cst/parser.gl Parser.splitCurrent}}

This copies the whole list for each split. Such splits are few in most files. A rebuild can as well insert into the list, or keep the split halves apart from it.

The same is done to `??` in front of a type, where it means an optional type of an optional type: it becomes two `Question` tokens.

## Less-than or type arguments

After a name, `<` has the kind `Lt`. In `f<int>(x)` it opens type arguments, and the parser changes it to `LAngle`. In an expression this takes a look ahead: the parser walks the tokens to the matching `>`, asks whether everything between could be types, and whether the token after can follow such a list. The list of tokens makes this walk cheap.

## Keywords as names

After a dot, and wherever only a name can stand, these kinds are accepted as names:

{{check name-like}}
| Kinds |
|---|
| `Ident`, `TypeIdent` |
| `Package`, `Import`, `As`, `Is`, `Var`, `Val`, `In`, `Const`, `Enum`, `Type`, `Extern`, `Foreign` |
| `If`, `Else`, `For`, `Range`, `Break`, `Continue`, `Yield`, `Default`, `Return`, `Match`, `Switch`, `Case`, `Defer` |
| `Unsafe`, `Echo`, `Clone`, `Matches` |

{{code compiler/lib/syntax/token.gl isNameLike}}

Not in the list are `pub`, `fn`, `mut`, `struct` and `interface`, which start a modifier or a type, and `true`, `false` and `nil`. In a few places the parser takes some of these as well, for a parameter named `mut` for example.

## Contextual words

`val` and `in` arrive as `Ident`. Where the parser finds that one starts a declaration or stands in a loop's head, it changes the token's kind to `Val` or `In`, so that later stages need not decide again. The word `loop` before a block is changed to `For`.

A function of the parser says when `val` is the keyword. It is, if a name follows on the same line, or a space and then `.`, `(` or `[`. So `val x = 1` declares, and `val(1)` calls.

{{code compiler/lib/cst/parser.gl Parser.atVal}}

## What the checker does with literals

The lexer finds where a literal ends. Whether it means anything is checked much later, when its value is computed.

| Literal | Checked later |
|---|---|
| number | that the digits fit the base, that a hexadecimal fraction has its exponent, that the value fits its type |
| string | that each escape exists |
| character | that there is one code point or one escape |
| template | that each insertion has one expression |

The underscores are taken out of a number, and the `\${` of a template becomes `${`, at the same time.

## What comes between

One step stands between the file and the lexer whose list the parser reads. A file that declares functions of a C library, with `foreign` or `export`, is first rewritten to plain Gloss. The rewrite uses the lexer itself to find the declarations, replaces them by blanks and by calls of a helper package, and hands on the changed text, which is then lexed again. It is skipped if neither word is in the file. A page on it is planned.

The build command reads the beginning of each file with a small scanner of its own, to learn the file's `#build` line and its imports. It does not use this lexer.

## Why the lexer does not do more

A lexer that knew about type arguments could give `RAngle` at once. It would have to follow the grammar of types, in the lexer, for one operator. The other way, a language can forbid `>>` at the end of nested type arguments, as C++ did for years, and make everyone write a space. Splitting is a few lines in the one place that knows the answer.
