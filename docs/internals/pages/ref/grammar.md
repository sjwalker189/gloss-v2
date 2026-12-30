title: The grammar
tab: The grammar
chapter: R.3
place: 1
search: How to read the grammar of Gloss: its notation in EBNF, the switches that the parser keeps, which forms a rebuild can leave out, where a semicolon may be missing, what the compiler's parser gets wrong, and how to test a parser of your own.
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

The grammar is on three pages. This one has the notation and what holds for all of it. [The rules](grammar-rules.md) are on the second, and [the look-ahead rules](grammar-lookahead.md), which decide where one token is not enough, on the third. The [[chapters on the parser => 1.5]] explain how each part is read and why it is so. Here you look a rule up, or copy it.

The grammar is one that a program can follow. A small parser reads the rules from the file that the second page shows, and has no others. It gives the same tree as the compiler's parser for every file of the Gloss tree.

The look-ahead rules are in words, which a program cannot read. That parser has them as a second program, written by hand from the words. So their words are held to the compiler only by the samples under each rule. The lists of tokens that they name are sets of the grammar, and are read.

## What it reads

The input is the list of tokens that [the lexer](../lexer.md) gives, without white space and comments. The space between two tokens matters in seven look-ahead rules (4, 5, 8 and 10 to 13), and nowhere else.

The grammar is for files of today's Gloss, whose statements end with `;`. [After the loop](../lexer-after.md) says how an older file is told from them. It describes files without errors. What the parser does at an error, and where it reports it, is the subject of [[1.9]], whose [last page](../errors/rules.md) has the rules again that say something.

## The notation

| Written | Meaning |
|---|---|
| `Name : Kind = ...` | a rule, and the kind of the node that holds what it reads |
| `Name = ...` | a rule that makes no node of its own |
| `name = ...` | a part of a rule: read it as if its text stood where its name is |
| `set Name = ...` | a set of token kinds. Its name stands for one token of the set |
| `Word - Name "if"` | in a set: the tokens of `Word`, without those of `Name` and without `if` |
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

At `( X | Y )` the parser takes the first alternative that can start here, and does not come back if it goes wrong later. So the order of the alternatives is a part of the grammar. "Can start here" looks at one token, together with the questions in `<>`, `&( )` and `!( )` that stand before the first token of the alternative. The answer is one of three, yes, no and not yet:

| Part | Can it start here? |
|---|---|
| a token, a kind, a set | yes if it is here, else no |
| a question | no if its answer is not the one wanted, else not yet |
| `^Kind` | not yet |
| a rule | as what stands behind its `=` |
| parts in a row | ask them from left to right. The first answer that is not "not yet" counts. If there is none: not yet |
| `( X \| Y )` | the first answer among the alternatives that is not no. If there is none: no |
| `[ X ]`, `{ X }`, `X ** ","` | yes if X says yes, else not yet |
| `X ++ ","`, and X with a switch | as X, with the switch as it is for X |

An alternative is taken if the answer is yes or not yet: one that can be empty, and whose questions are answered as it wants, is taken too. `[ X ]` and `{ X }` read X only if the answer is yes.

A question in the middle of a rule, after a token, is a demand. If it is not met, the file has an error there. ([The rules for files with mistakes](../errors/rules.md) take the place of those where that can happen, so a parser that has them never meets it.)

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
| `header` | what stands between `if` or `for` and its block | `loop {` is the name `loop` and the block. Off again in a block and in brackets |
| `head` | the same | `Debug {` is a name and the block, also before a label, `if Debug { rows: for ... }`. Elsewhere `T{a: 1}` is an error with a message of its own. Off again in a block, in a match and a switch, in parentheses, arguments, lists, objects, an index, a template and the `{ }` of an element |
| `guard` | the condition after an arm's pattern | the `=>` ends the condition: `x => e` is no arrow function there. Off again in brackets |
| `args` | a constant among type arguments | `>` ends the arguments. Only the operators `+ - * / % << & &^ ^` are read. Off again in brackets and in a block |
| `arm` | the statement or value of a match's arm | a `,` ends the arm and does not go on with a list. Off again in a block and in a match inside |
| `clause` | the statements of a `case` | the next `case` or `default` ends them |
| `body` | the body of a named function | a function at the start of a line is a mistake |

*In brackets* means in parentheses, arguments, lists, objects, an index, a template's `${ }` and the `{ }` of an element.

Two more hold a name while they are on: `label` the label of a statement, and `tag` the name of an element. The name is the text of the token where the switch goes on. They may be nested, so a parser keeps two stacks.

A switch must also go back. When X of `arm-( X )` has been read, `arm` is again what it was before.

## What can be left out

| Mark | What it means | Needed |
|---|---|---|
| none | the language | always |
| `%elements` | [elements](../lexer-elements.md), `<P>text</P>` | for programs that have them |
| `%foreign` | foreign blocks and `export fn`. They are taken out of the text before the parser reads it | for programs that call C, or are called by it |
| `%base` | forms that the checker takes only in packages below the standard library | to compile the prelude, the runtime, the standard library and the compiler's back end as they are written |
| `%unused` | the same, but no file of the Gloss tree has it | never |
| `%refused` | the parser reads it, and the checker or the back end refuses it in every package | never. Most of these are here so that older Gloss and habits from other languages get a good message |
| `%loose` | the parser reads it, nothing refuses it, and the reference does not have it: `val ( a = 1; b = 2 )` | never |

The forms under `%base` are Go's tasks and channels, types embedded in structs, and `unsafe.Pointer`: `go f(x)`, `select`, `goto`, `chan T`, `ch <- v` and `<-ch`, a struct's field without a name. The runtime uses nearly all of them. The back end of the compiler, the prelude and the lowest packages of the standard library use some. `const` in a function and a method with type parameters in an interface are among the `%unused` ones.

A form without a mark is one that some program may have. It may still be wrong where it stands, and the checker says so: `val type = 1;` is of the grammar, though a variable may not be called `type`.

`switch` and `fallthrough` are not among them. The parser still reads them, but the checker refuses them in every package, so no source has them. The same is true of `[]T`, `[4]T` and `map<K, V>`.

## Tokens that are cut in two

`~">"` reads one `>`. If the token there is `>>`, `>=` or `>>=`, its first character is read, and the rest stays as the next token: `>`, `=` or `>=`. In the same way `~"?"` takes the first half of a `??`. [Lexer and parser](../lexer-parser.md#splitting-a-closing-angle) shows how.

The look-ahead rules come before the cut. In [[rule 7 => look:7]] a `>>` counts as two, and a `>=` ends the search with a no. So `val x: List<int>= y;` can be read, and `x = List<int>=y;` is two comparisons.

## Where the semicolon may be left out

`declEnd`, `statementEnd`, `memberEnd` and `armEnd` are all there is:

- After a `}`, whatever it closes. `val p = {a: 1} g();` is two statements, although the first ends in an object and not in a block. [[Rule 1 => look:1]] asks for the token, and not for what it was a part of.
- Before a `}`. In a block the last statement is then the block's value.
- At the end of the file, after a declaration. A package clause needs its `;` even there.
- After the `)` of a group, `const ( ... )`, outside of functions. In a function a group needs it.

A `,` does what a `;` does between the members of a type. Between the arms of a match only a `,` will do.

## Keywords as names

The set [[rule:Word]] holds the keywords that may stand where only a name can: after `fn`, before a `:`, after a dot. [[rule:Member]] has seven more, for the place after a dot. [[rule:WordValue]] is for a keyword at the start of an operand, `defer(1)` in `x = defer(1);`. A keyword that starts a statement wins there, as in `defer (1);`, but for `match`, `yield`, `echo` and `unsafe`, which may be names at that place too.

That a variable may not be called `type` is not in the grammar. The parser reads `val type = 1;`, and the checker refuses it.

## Operators

The levels are the rules from [[rule:OrExpr]] to [[rule:MulExpr]]. One thing does not show there. After `x is T` and `x matches P` the loop goes on with the operators of every tighter level too. `x is T * b + c` is `((x is T) * b) + c`. The type has been read by then, so there is no right operand that the `*` could belong to. In the grammar these are the last three alternatives of [[rule:CompareExpr]]. A parser with one loop and a table of levels does it without a rule.

`echo` is no operator in this sense. It takes a whole expression: `echo a + b` prints the sum.

## How to test your own

`gloss run ./grammar -tree FILE`, in `docs/internals`, prints the tree of a file by this grammar, in the form of the parser's own `cst.dump`: a line for each node with its start and end, and one for each token. A file with foreign code is shown as it is written, with the foreign code as tokens of the file.

`-sentences 1000` prints files made from the grammar, one on a line. They have no form with a mark, so your parser must take them all. If you have built marked forms too, name the marks: `-sentences 1000 -marks elements,base`. Give the files and the sentences to your parser, and compare the trees. Then do the same with the `.gl` files of the Gloss tree. The sentences find other mistakes than the files, since a program that somebody wrote never has `a |> b matches -1 ?? c` in it.

Test what is refused as well. The lines that start with `not.` in the grammar are the start. A better source is a good file with one token changed: about nine of ten are errors then, and the tenth is a program that nobody would have thought of.
