title: Typed views of nodes
tab: Views of nodes
chapter: R.2
place: 2
search: The table of all typed views over the syntax tree of Gloss and of their functions, with the type of what each gives, what it gives for an example, and which children and tokens it reads.
need: Required, or something in its place: whoever writes the checker chooses how it reads the tree. Two results are part of the language, and the page points them out.

A [[view => typed view]] is a struct with one field, the node, and functions that find its parts. `FnDecl.params` gives the parameters of a function, and nothing is stored: the function looks through the children each time. [[1.10]] explains why there is no second tree.

Each view has a function `syntax`, which gives the node and is not listed. The table has every other one. *On the example* is what the function gave when the compiler's own code was run on the example in the first row of its view. *None* is an `Option` without a value.

## The words of the last column

A function looks only at the direct children of its node, unless the table says otherwise. The words mean:

| Words | Meaning |
| --- | --- |
| the first child, the last child | of the children that are nodes. Tokens do not count |
| the first expression, type, pattern | the first child whose kind is in [the sum](node-kinds.md) `Expr`, `TypeRef` or `Pattern` |
| a name token | a direct token that is none of those that `isNameToken` lists. A keyword that serves as a name is one |
| whether there is a `pub` | whether a direct token has the kind `Pub`. Where a word is only a name, the parser has made it an `Ident` |
| after the `=`, before the `:` | after or before the first direct token of this kind. If there is no such token, all children count as before it. Of several signs it is the one that comes first |

{{code compiler/lib/ast/ast.gl isNameToken}}

{{code compiler/lib/ast/ast.gl nodesAround}}

One rule spans several parameters. In the older `a, b int` only the last name has a type, and the names before it have the same one. [Its steps](../tree/views.md#parameters-and-results) are on the page about views.

## The functions

{{table node-views}}

## Functions beside the views

These are no functions of a view. The first two are part of the language: which statement gives a block its value, and what a `break` ends.

| Function | What it gives |
| --- | --- |
| `tailOf` | the statement that gives a block, or a clause of the older `switch`, its value. [The steps](../tree/answers.md#the-tail). `blockTail` is the same for a `Block` |
| `breakTarget` | what a `break` without a label ends, and whether something was passed on the way. [The steps](../tree/answers.md#what-a-break-ends) |
| `hasElse` | whether an `if` has an `elseIf` or an `elseBlock` |
| `ifInitExpr` | with a `;`: the first child, if it is an expression. The parser makes no `ExprStmt` there, so `IfStmt.init` does not give it |
| `isForVal` | whether a loop is a `for val Some(x) = next() { }`: `init` is a `DeclareStmt` whose keyword is no `var`, there is no `;`, and `isRange` says no |
| `unparen` | the expression inside of any number of parentheses. `()` stays |

## Views of what is refused

The parser takes two forms that no program should have. A view of only the right parts would hide them from the checker, so it has a function that tells of them: `isFull()` and `named()`.

{{check nodeviews-gives}}

| Source | Function | Gives |
| --- | --- | --- |
| `x = a[1::3];` | `SliceExpr.high` | none |
| `x = a[1::3];` | `SliceExpr.max` | `3` |
| `x = a[1::3];` | `SliceExpr.isFull` | yes |
| `match a { (x: 1, b) => {} }` | `TuplePat.elements` | `b` |

The checker refuses the first with `a[1::3] does not say where the slice ends`, and the second with `a tuple's elements have no names`. Without the second the pattern `x: 1` would be left out, and `b` matched with the first part of the tuple.

## How to test your own

Let your views print what they give for the example of each view, and compare it with the table. Then walk the trees of the files of the Gloss tree: every node has to be in exactly one of the five sums, or to be one of the kinds without an entry in [the table of kinds](node-kinds.md). The compiler's own test of this is `TestEveryNodeIsCovered` in `compiler/lib/ast`.
