title: Node kinds
tab: All node kinds
chapter: R.2
place: 1
search: The table of all 105 kinds of nodes in the syntax tree of Gloss, with an example of each, the grammar's rules that make it, the variant of Decl, Stmt, Expr, TypeRef or Pattern that it is, and the typed view that reads it.
need: Required. The kinds are read from the compiler's source each time the site is made, and what a kind is stands beside them by hand.

The parser makes a tree of [[nodes => node]] and tokens. Each node has a [[kind => node kind]], one of those below, and a list of children. [[1.4]] describes the tree, and [the grammar](grammar.md) says which rule makes which node.

The table is in the order of the compiler's list, whose comments are its headings. The order has no meaning: the number of a kind stays in the memory of the compiler, and is written to no file. The columns are:

- **Example** is the text of a node of the kind. The compiler's parser made that node of one of the examples of the grammar.
- **Rule** is the rules of the grammar that make such a node. A rule makes one of its own kind, or puts one around what it has read, which the grammar writes `^Kind`.
- **In a sum as** is the variant that the later stages see. The views have five sums, `Decl`, `Stmt`, `Expr`, `TypeRef` and `Pattern`, and a node is in one of them at most. A declaration inside a function is a `Stmt` too, as `Stmt.Decl`. A kind without an entry is a part of another node, and is read through it.
- **View** is the struct with the functions that read the node. [Typed views](node-views.md) has them all.

*Refused* is said of a form that the parser reads and the checker refuses everywhere. *Base layer* is said of one that only packages below the standard library may use. [What can be left out](grammar.md#what-can-be-left-out) has more on both.

{{table node-kinds}}

## How to test your own

Give your parser the examples of [the grammar's rules](grammar-rules.md), and compare the trees with those that `gloss run ./grammar -tree FILE` prints in `docs/internals`. Then do it for the files of the Gloss tree. [The grammar](grammar.md#how-to-test-your-own) says how.
