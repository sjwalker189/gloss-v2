title: The grammar
tab: The grammar
search: The complete grammar of Gloss as its compiler parses it, in EBNF, with the kind of node that each rule makes. It has 21 numbered look-ahead rules, which decide where one token is not enough, among them type arguments or less-than, arrow function or parentheses, and object or block.
need: Required. Forms marked elements, foreign, base, unused, refused or loose can be left out, as the page says.

```text | One statement of the running program, and the rules that read it.
total += area(s);

Statement          SimpleStmt
  Expr             NameExpr        total
  setTail          "+="
    ExprList       PostfixExpr
      NamedAtom    NameExpr        area
      postfix      ArgList         (s)
statementEnd       ";"
```

This page has the whole grammar. The pages on the parser explain how each part is read and why it is so. Here you look a rule up, or copy it.

The grammar is one that a program can follow. A small parser reads the rules below from the same file as this page, and has no others. It gives the same tree as the compiler's parser for every file of the Gloss tree.

The look-ahead rules are in words, which a program cannot read. That parser has them as a second program, written by hand from the words. So their words are held to the compiler only by the samples under each rule. The lists of tokens that they name are sets of the grammar, and are read.

## What it reads

The input is the list of tokens that [the lexer](../pages/lexer.md) gives, without white space and comments. The space between two tokens matters in seven look-ahead rules (4, 5, 8 and 10 to 13), and nowhere else.

The grammar is for files of today's Gloss, whose statements end with `;`. [After the loop](../pages/lexer-after.md) says how an older file is told from them. It describes files without errors. What the parser does at an error, and where it reports it, is the subject of another page.

## The notation

| Written | Meaning |
|---|---|
| `Name : Kind = ...` | a rule, and the kind of the node that holds what it reads |
| `Name = ...` | a rule that makes no node of its own |
| `name = ...` | a part of a rule: read it as if its text stood where its name is |
| `set Name = ...` | a set of token kinds. Its name stands for one token of the set |
| `"fn"` | the token with this spelling |
| `'val'` | an `Ident` with this text. The lexer does not know such words |
| `IDENT` | any token of the kind `Ident`; all kinds are written like this. `ANY` is any token |
| `X/Kind` | the token X, which has the kind `Kind` in the tree |
| `~">"` | the character `>`, which may be the first of a longer token |
| `[ X ]` | X or nothing |
| `{ X }` | X any number of times, or not at all |
| `( X \| Y )` | the first of X and Y that can start here |
| `X ++ ","` | X one or more times with commas between, and maybe one after the last |
| `X ** ","` | the same, or nothing |
| `^Kind` | everything read since the rule began becomes a node of this kind |
| `<L7>` `<!L7>` | look-ahead rule 7 says yes here, or no |
| `&(X)` `!(X)` | the next tokens are X, or are not. They are not read yet |
| `arm+( X )` `arm-( X )` | the switch *arm* is on, or off, while X is read |
| `arm- header- ( X )` | several switches for the same X. `arm- X`, without parentheses, holds for the one thing after it |
| `<arm>` `<!arm>` | the switch is on, or off |
| `%base` and the like | what follows is not for every program, see below |

### The first that can start

At `( X | Y )` the parser takes the first alternative that can start here, and does not come back if it goes wrong later. "Can start here" looks at one token, together with the questions in `<>`, `&( )` and `!( )` that stand before the first token of the alternative. If an alternative can be empty and its questions are answered as it wants, it is taken too. So the order of the alternatives is a part of the grammar.

`[ X ]` and `{ X }` go the same way: X is read if it can start here. A question in the middle of a rule, after a token, is a demand. If it is not met, the file has an error there.

### Nodes around what is already read

`a + b` starts with `a`, and only the `+` shows that there is a sum. By then the node of `a` is finished. `^BinaryExpr` puts a node around everything that the rule has read so far:

```text
AddExpr = MulExpr { addOp MulExpr ^BinaryExpr }
```

For `a + b - c` this gives a node for `a + b`, and then one around that node, the `-` and `c`. So each rule of this form groups from the left.

"Since the rule began" means the rule with a capital letter. A part, with a small letter, has no beginning of its own. `postfix` can therefore put a `CallExpr` around the operand that `PostfixExpr` has read before it.

### Switches

Some forms mean something else inside others. The parser keeps a few flags for this, and the grammar calls them switches. All are off when a file begins.

| Switch | On in | Effect |
|---|---|---|
| `header` | what stands between `if` or `for` and its block | `loop {` is the name `loop` and the block. Off again in a block |
| `guard` | the condition after an arm's pattern | the `=>` ends the condition: `x => e` is no arrow function there. Off again in parentheses, arguments, lists and objects |
| `args` | a constant among type arguments | `>` ends the arguments. Only the operators `+ - * / % << & &^ ^` are read. Off again in parentheses |
| `arm` | the statement or value of a match's arm | a `,` ends the arm and does not go on with a list. Off again in a block and in a match inside |
| `clause` | the statements of a `case` | the next `case` or `default` ends them |
| `body` | the body of a named function | a function at the start of a line is a mistake |

Two more hold a name while they are on: `label` the label of a statement, and `tag` the name of an element. The name is the text of the token where the switch goes on. They may be nested, so a parser keeps two stacks.

A switch must also go back. When X of `arm-( X )` has been read, `arm` is again what it was before.

## What can be left out

| Mark | What it means | Needed |
|---|---|---|
| none | the language | always |
| `%elements` | [elements](../pages/lexer-elements.md), `<P>text</P>` | for programs that have them |
| `%foreign` | foreign blocks and `export fn`. They are taken out of the text before the parser reads it | for programs that call C, or are called by it |
| `%base` | forms that the checker takes only in packages below the standard library | to compile the prelude, the runtime, the standard library and the compiler's back end as they are written |
| `%unused` | the same, but no file of the Gloss tree has it | never |
| `%refused` | the parser reads it, and the checker or the back end refuses it in every package | never. Most of these are here so that older Gloss and habits from other languages get a good message |
| `%loose` | the parser reads it, nothing refuses it, and it means nothing | never, but for one field, see below |

The forms under `%base` are Go's tasks and channels, types embedded in structs, and `unsafe.Pointer`: `go f(x)`, `select`, `goto`, `chan T`, `ch <- v` and `<-ch`, a struct's field without a name. The runtime uses nearly all of them. The back end of the compiler, the prelude and the lowest packages of the standard library use some. `const` in a function and a method with type parameters in an interface are among the `%unused` ones.

One line of the compiler needs a form under `%loose`. In `compiler/lib/backend/base/debug.gl` a struct has the field `pub nil int`, without a colon, as older Gloss wrote it. To read that file, take the alternative for `nil` in `OldWordField`, or put a colon in the line.

A form without a mark is one that some program may have. It may still be wrong where it stands, and the checker says so: `val type = 1;` is of the grammar, though a variable may not be called `type`, and so is `extern const A = 1;`, where `extern` means nothing.

`switch` and `fallthrough` are not among them. The parser still reads them, but the checker refuses them in every package, so no source has them. The same is true of `[]T`, `[4]T` and `map<K, V>`.

## The rules

{{grammar}}

## The look-ahead rules

Most choices need one token. The others are 21 questions, which are numbered and are asked in the grammar by their numbers. They only look. Whatever they find, the next token to be read is the same as before.

{{lookahead}}

### Why these are needed

**Less-than or type arguments (6, 7, 17).** `f(a < b, c > (d))` can be read as a call of `a<b, c>` or as two comparisons. Gloss reads types whenever it can: if the tokens up to the matching `>` can be types, and the token after it can follow a value, they are type arguments. It is a decision by the look of the tokens. Whether `a` is a generic function is not asked, since the parser does not know what names mean.

| Input | Read as |
|---|---|
| `f(a < b, c > (d))` | a call with one argument, the call `a<b, c>(d)` |
| `f(a < b, c > d)` | a call with two arguments, both comparisons |
| `List<List<int>>()` | types, where `>>` closes both |
| `a < b && c > (d)` | comparisons: `&&` is in no type |

After a type's name, `List<int>` is a `TypeExpr`. After any other name, `f<int>` is an `InstantiateExpr` with the name's node in it.

**Constants among them (6).** `Array<int, N>` and `Array<int, N * 2>` start the same. A name alone is read as a type, and the checker finds out that it is a constant. Only a constant with an operator, a literal or a call is read as an expression.

**Arrow function or parentheses (18).** `(a, b)` is a tuple, and `(a, b) => a` a function. The parser finds the closing `)` and looks at the token behind it. A brace or a `;` ends the search, so a default with an object in it makes the parameters unreadable: `(a: T = {}) => a` is an error.

**Object or block (20).** `{ a }` could be both. As a value, braces are a block if they start with a word that starts a statement, or if there is a `;` directly inside. So `{ a }` is an object with the entry `a`, and `{ g(); a }` a block with the value `a`. As a statement, and after `if`, `for`, `=>` and a function's parameters, braces are always a block. In the arm of a match that gives a value they are one only by this rule.

**List or type (19).** `[4]int` is a type of Go, and `[4]` a list. Today's Gloss has no type that starts with a bracket. A parser that leaves the rule out reads fewer wrong programs, and all right ones.

**Names in a list of parameters (3).** `fn(int, string)` lists types, and `fn(a: int, b: string)` names with types. The answer is one for the whole list. In `fn(int, b: string)` the `int` is then a name without a type. A rebuild that needs no older forms can use a simpler rule: an entry is named if a `:` follows its first token.

**Words that are also names (9 to 16).** `match`, `echo`, `clone`, `yield`, `val`, `in`, `todo`, `loop` and `transmute` may name functions and variables. What follows the word decides. White space counts in rules 10, 11 and 12: `yield (a, b);` gives a pair of values, and `yield(a, b);` calls a function.

**Fields, tags and functions (4, 5, 8, 21).** Rule 4 gives a better message for an embedded type, rule 5 is for a form of the channel type, and rule 8 finds the place where a `}` is missing. A rebuild can leave the three out if it takes the few files that are refused by rule 8. Rule 21, on the names of an element's two tags, is needed with elements.

## Tokens that are cut in two

`~">"` reads one `>`. If the token there is `>>`, `>=` or `>>=`, its first character is read, and the rest stays as the next token: `>`, `=` or `>=`. In the same way `~"?"` takes the first half of a `??`. [Lexer and parser](../pages/lexer-parser.md#splitting-a-closing-angle) shows how.

The look-ahead rules come before the cut. In rule 7 a `>>` counts as two, and a `>=` ends the search with a no. So `val x: List<int>= y;` can be read, and `x = List<int>=y;` is two comparisons.

## Where the semicolon may be left out

`declEnd`, `statementEnd`, `memberEnd` and `armEnd` are all there is:

- After a `}`, whatever it closes. `val p = {a: 1} g();` is two statements, although the first ends in an object and not in a block. Rule 1 asks for the token, and not for what it was a part of.
- Before a `}`. In a block the last statement is then the block's value.
- At the end of the file, after a declaration. A package clause needs its `;` even there.
- After the `)` of a group, `const ( ... )`, outside of functions. In a function a group needs it.

A `,` does what a `;` does between the members of a type. Between the arms of a match only a `,` will do.

## Keywords as names

The set `Word` holds the keywords that may stand where only a name can: after `fn`, before a `:`, after a dot. `Member` has seven more, for the place after a dot. `WordValue` is for a keyword at the start of an operand, `defer(1)` in `x = defer(1);`. A keyword that starts a statement wins there, as in `defer (1);`, but for `match`, `yield`, `echo` and `unsafe`, which may be names at that place too.

That a variable may not be called `type` is not in the grammar. The parser reads `val type = 1;`, and the checker refuses it.

## Operators

The levels are the rules from `OrExpr` to `MulExpr`, and the page on expressions has them as a table. One thing does not show there. After `x is T` and `x matches P` the loop goes on with the operators of every tighter level too. `x is T * b + c` is `((x is T) * b) + c`. The type has been read by then, so there is no right operand that the `*` could belong to. In the grammar these are the last three alternatives of `CompareExpr`. A parser with one loop and a table of levels does it without a rule.

`echo` is no operator in this sense. It takes a whole expression: `echo a + b` prints the sum.

## What the parser gets wrong

A rebuild should do these differently. The compiler's parser is not changed for this page, and the grammar here says what it does.

| Input | What happens |
|---|---|
| `if Debug { rows: for x in xs {} }` | refused: the label after a name with a capital letter and a `{` is taken for a field, `T{a: 1}` |
| `for spawn in xs {}` | refused: `spawn` before a word is taken for `spawn f()` |
| ``todo `a ${b}` `` | refused, though `todo "a"` is read: the message cannot have insertions |
| ``transmute(T) `a ${b}` `` | not read as a cast: a template is missing in the set `OperandStart` |
| `fn 3 = { f }` | taken: any token may be the name of a set of functions |
| `struct S { @a pub: int }` | the attribute gets no node |
| `a, b++;` | taken. With `a` 1 and `b` 2 before, they are 0 and 2 after |
| a file that ends in `` `a ${ `` | taken by the parser, without a message that the template has no end |

The first four are refused although they mean something. The others are taken although they do not.

## How to test your own

`gloss run ./grammar -tree FILE`, in `docs/internals`, prints the tree of a file by this grammar, in the form of the parser's own `cst.dump`: a line for each node with its start and end, and one for each token. A file with foreign code is shown as it is written, with the foreign code as tokens of the file.

`-sentences 1000` prints files made from the grammar, one on a line. They have no form with a mark, so your parser must take them all. If you have built marked forms too, name the marks: `-sentences 1000 -marks elements,base`. Give the files and the sentences to your parser, and compare the trees. Then do the same with the `.gl` files of the Gloss tree. The sentences find other mistakes than the files, since a program that somebody wrote never has `a |> b matches -1 ?? c` in it.

Test what is refused as well. The lines that start with `not.` in the grammar are the start. A better source is a good file with one token changed: about nine of ten are errors then, and the tenth is a program that nobody would have thought of.
