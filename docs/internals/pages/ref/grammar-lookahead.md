title: The look-ahead rules
tab: The look-ahead rules
chapter: R.3
place: 3
search: The 21 numbered look-ahead rules of the Gloss parser, which decide where one token is not enough: type arguments or less-than, arrow function or parentheses, object or block, names in a list of parameters, and words that are also names. Each with samples and the right answer.
need: Required, but for rules 4, 5, 8, 19 and 21, which [the end of the page](#why-these-are-needed) says how to do without.

Most choices of [the grammar](grammar-rules.md) need one token. The others are 21 questions, the [[look-ahead rules]], which are numbered and are asked in the grammar by their numbers. They only look. Whatever they find, the next token to be read is the same as before.

A program cannot read these words. The parser that checks the grammar has the rules as a second program, written by hand from the words. The samples under each rule hold that program to them, and the comparison of trees holds it to the compiler. So a mistake in the words alone is found by nobody but a reader. The words hold for files with mistakes too, where a bracket may have no partner, or one of another sort.

In a sample the mark § stands before the token at which the question is asked. It is not a part of the text. `\n` and `\t` are a line's end and a tab. Some samples are wrong further on, and only the answer counts.

## The rules

{{lookahead}}

## Why these are needed

**Less-than or type arguments (6, 7, 17).** `f(a < b, c > (d))` can be read as a call of `a<b, c>` or as two comparisons. Gloss reads types whenever it can: if the tokens up to the matching `>` can be types, and the token after it can follow a value, they are type arguments. It is a decision by the look of the tokens. Whether `a` is a generic function is not asked, since the parser does not know what names mean.

{{check grammar-reads}}

| Input | Read as | A node that shows it |
|---|---|---|
| `f(a < b, c > (d))` | a call with one argument, the call `a<b, c>(d)` | `InstantiateExpr` |
| `f(a < b, c > d)` | a call with two arguments, both comparisons | `BinaryExpr` |
| `List<List<int>>()` | types, where `>>` closes both | `TypeExpr` |
| `a < b && c > (d)` | comparisons: `&&` is in no type | `BinaryExpr` |

After a type's name, `List<int>` is a `TypeExpr`. After any other name, `f<int>` is an `InstantiateExpr` with the name's node in it.

**Constants among them (6).** `Array<int, N>` and `Array<int, N * 2>` start the same. A name alone is read as a type, and the checker finds out that it is a constant. Only a constant with an operator, a literal or a call is read as an expression.

**Arrow function or parentheses (18).** `(a, b)` is a tuple, and `(a, b) => a` a function. The parser finds the closing `)` and looks at the token behind it. A brace or a `;` ends the search, so a default with an object in it makes the parameters unreadable: `(a: T = {}) => a` is an error.

**Object or block (20).** `{ a }` could be both. As a value, braces are a block if they start with a word that starts a statement, or if there is a `;` directly inside. So `{ a }` is an object with the entry `a`, and `{ g(); a }` a block with the value `a`. As a statement, and after `if`, `for`, `=>` and a function's parameters, braces are always a block. In the arm of a match that gives a value they are one only by this rule.

**List or type (19).** `[4]int` is a type of Go, and `[4]` a list. Today's Gloss has no type that starts with a bracket. A parser that leaves the rule out reads fewer wrong programs, and all right ones.

**Names in a list of parameters (3).** `fn(int, string)` lists types, and `fn(a: int, b: string)` names with types. The answer is one for the whole list. In `fn(int, b: string)` the `int` is then a name without a type. A rebuild that needs no older forms can use a simpler rule: an entry is named if a `:` follows its first token.

**Words that are also names (9 to 16).** `match`, `echo`, `clone`, `yield`, `val`, `in`, `todo`, `loop` and `transmute` may name functions and variables. What follows the word decides. White space counts in rules 10, 11 and 12: `yield (a, b);` gives a pair of values, and `yield(a, b);` calls a function.

**Fields, tags and functions (4, 5, 8, 21).** Rule 4 gives a better message for an embedded type, rule 5 is for a form of the channel type, and rule 8 finds the place where a `}` is missing. A rebuild can leave the three out if it takes the few files that are refused by rule 8. Rule 21, on the names of an element's two tags, is needed with elements.

