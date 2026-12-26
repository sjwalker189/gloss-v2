title: What a block gives, and what a break ends
tab: Tails and breaks
chapter: 1.10
place: 2
need: Required. Without the two rules correct programs mean something else.
search: Two questions about a statement that the Gloss compiler answers from the syntax tree alone. The first is which statement gives a block its value, the tail. The second is which loop a break without a label ends, through match arms and blocks with labels. Each is given as an algorithm with a table of cases.

{{dump tree area :: Block :: Match "match" | Block, ExprStmt | The body of `area` ends in a statement without a `;`. So the value of the `match` is the value of the function.}}

There is no `return` in `area`. The function returns what its `match` gives, because the `match` is the last thing in the body and no `;` follows it. With a `;` behind it the function would return nothing, and the checker would refuse it.

Whether a statement is a value can be seen from the tree, without types. Two stages need the answer, [[the checker => 2.14]] and [[the writer of the unit => 3.5]], and if they gave different ones, the program would be checked as one thing and compiled as another. So there is one function for it, beside [the views](views.md). The same goes for the question which loop a `break` ends.

## The tail

The statement that gives a block its value is the block's **tail**. A block has one if its last statement is of the right sort and no `;` comes after it.

```pseudo | The tail of the node n, a Block. The result is a statement or nothing.
if the file is of older Gloss:
    nothing; stop
last <- nothing
ended <- no
for each child c of n, in order:
    if c is a node that is a Stmt:
        last <- c
        ended <- no
    else if c is a token ';':
        ended <- yes
if ended is yes, or last is nothing:
    nothing
else if last is an ExprStmt or a Block:
    last
else if last is an IfStmt:
    last, if it has an else
else if last is a ForStmt:
    last, if it is written loop
else:
    nothing
```

*Has an else* means that there is an `elseIf` or an `elseBlock` in [the parts of the `if`](views.md#the-head-of-an-if). The function `hasElse` tells it. It asks for this one `if` and not for the chain: whether the last `if` of a chain has an else is looked at when the value is needed, and then the checker says what is missing.

A declaration is a `Stmt` too, so it replaces what stood before it as the last one. A group of them, `var ( … )`, is a `DeclGroup`, which is in no sum, and the steps pass over it. That is an oversight of the compiler: in the body `if a { 1 } else { 2 } var (_ = two();)` the `if` is the tail, the function returns its value, and `two` is never called. Without the parentheses there is no tail, and the checker says "missing return". In your own version let a `DeclGroup` replace what stood before it.

A comment or a line break changes nothing. A file of older Gloss ends its statements with line breaks, and there no block has a value.

{{check tree-tails}}
| In the braces of a function | The tail | Why |
| --- | --- | --- |
| `a` | `a` | |
| `a;` | none | the `;` |
| `g(); a + b` | `a + b` | |
| `if a { b } else { c }` | `if a { b } else { c }` | the value comes from the tail of the block that is run |
| `if a { b }` | none | if `a` is false there is no value |
| `if a { b } else if c { d }` | `if a { b } else if c { d }` | there is an else. The second `if` has none, and the checker refuses it if a value is needed |
| `if a { b } else { c } g();` | none | a statement follows, and it has its `;` |
| `if a { b } else { c };` | none | the `;` |
| `if a { b } else { c } var (x = a;)` | `if a { b } else { c }` | the group is passed over, which is the oversight |
| `{ g(); a }` | `{ g(); a }` | a block in a block. Its value is that of its own tail |
| `loop { break a; }` | `loop { break a; }` | its value is what `break` gives |
| `for a { break; }` | none | a `for` may run no times |
| `x: loop { break a; }` | none | a loop with a label is a `LabeledStmt` |
| `match a { _ => b }` | `match a { _ => b }` | a `match` is an expression |
| `return a` | none | the function ends here. That is no value of the block |
| `x = a` | none | an assignment |
| `val x = a;` | none | |
| `unsafe { a }` | none | |

A tail has no value of its own by this. It says where to look, and the search goes on: for an `if` in the tails of its blocks, for a block in its own. `return a` without a `;` has no tail, and a function that ends so is all right all the same, because its end is not reached. Both are matters of [[blocks as values => 2.14]].

The same function is asked for a clause of the older `switch`, whose statements are children of the clause.

## What a break ends

`break` ends the innermost loop. The tree says which one that is: go up from the `break` until there is a loop. What stands between is not always harmless.

```pseudo | The loop that a break without a label ends, and whether something was passed on the way. at is the node that the walk comes from.
passed <- no
at <- the break
repeat:
    up <- the parent of at
    if there is none:
        nothing; stop
    if up is a ForStmt, or a SelectStmt,
            SwitchStmt or SwitchExpr:
        up, passed; stop
    if up is a MatchExpr:
        if the file is of older Gloss:
            up, passed; stop
        passed <- yes
    if up is a LabeledStmt, and at is
            a Block, and the file is not
            of older Gloss:
        passed <- yes
    if up is an FnDecl, FnLit or ArrowFn:
        nothing; stop
    at <- up
```

**Why something is passed.** To the reader of Gloss a `break` in an arm of a `match` ends the loop around the `match`. But the front end writes the `match` for the back end as [[a statement => 3.7]] that catches a `break` itself, as `switch` does in Go and in C. A plain `break` there would only end the `match`. So when something was passed, the writer gives the loop a label and writes a `break` with that label. The same is so for a block with a label. The answer *passed* is what tells it.

**Where the walk ends.** A function inside a loop runs when it is called, which may be after the loop. So a `break` cannot end what is around the function. The walk gives nothing, and the checker says "break is not in a loop".

{{check tree-breaks}}
| In a function | The break ends | Passed |
| --- | --- | --- |
| `loop { break; }` | `loop { break; }` | no |
| `for a { for b { break; } }` | `for b { break; }` | no |
| `loop { if a { { break; } } }` | `loop { if a { { break; } } }` | no |
| `loop { match a { 1 => break, _ => {} } }` | `loop { match a { 1 => break, _ => {} } }` | yes |
| `loop { match a { _ => loop { break; } } }` | `loop { break; }` | no |
| `loop { x: { break; } }` | `loop { x: { break; } }` | yes |
| `loop { x: loop { break; } }` | `loop { break; }` | no |
| `loop { x: if a { break; } }` | `loop { x: if a { break; } }` | no |
| `loop { g(() => { break; }); }` | nothing | no |
| `loop { val g = fn() { break; }; }` | nothing | no |
| `match a { _ => break }` | nothing | yes |
| `loop { unsafe { break; } }` | `loop { unsafe { break; } }` | no |
| `loop { defer { break; } }` | `loop { defer { break; } }` | no |
| `for x in (match a { 1 => break, _ => b }) { }` | `for x in (match a { 1 => break, _ => b }) { }` | yes |

For the last two the answer is wrong, and it does not matter. The block of a `defer` is run at the end of the function, and in the head of a loop the loop has not begun. The checker walks up by itself before, with these two cases, and refuses the program. If your version has one walk for both purposes, let it stop at a `DeferStmt`, and at a `ForStmt` that it reaches from another child than its `Block`.

A `break` with a label ends the statement that the label names, and this question is not asked. Whether `x` in `break x` is a label or a value the parser has decided: it is a label if one of the statements that are being read has that label. Then the name is a token of the `BreakStmt`, its second one. Else it is an expression in a node of its own.

`continue` needs no such care. A `match` does not catch it.

**Older forms.** In a file that ends its statements with line breaks a `match` caught a `break` itself, and the tests for such a file are for this. `switch` is refused in every file today. `select` is left in the packages of the runtime, and there it does catch a `break`. A rebuild that compiles the runtime as it is written needs this one.

Of the {{m treeviews.breaks}} `break`s without a label in the files of the tree, {{m treeviews.through}} pass something. It is a rare case, and a rebuild that forgets it compiles nearly everything, and gets a loop that does not end where it is met.

## Why the parser does not decide it

The parser could mark a tail when it closes a block. The mark would have to be in the tree, and every program that changes a tree, or builds one, would have to keep it right. The question costs one walk over the children of a block, or up to a loop.

## How to test your own

Compare with the two tables. For the first, a block with each kind of statement at its end, with and without a `;`, is a complete test. The kinds are those that the table of [node kinds](../ref/node-kinds.md) has as a `Stmt` or a `Decl`.

For the second, it is not enough that your compiler accepts the program. Run it: in `loop { match n { 3 => break, _ => {} } n += 1; }` a compiler that forgets the label never ends.
