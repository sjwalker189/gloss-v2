title: Tree operations
tab: Tree operations
chapter: R.9
need: Reference. The numbers, structs, fields and the order of the walks are made from the source each time the site is; what an operation and a field are is written by hand.
search: The 150 operations of the tree in the back end of the Gloss compiler, with their numbers, the struct that holds each, and what each means. For every struct it gives the fields with their types, which of them a walk visits and in what order, and the flags and classes of names.


{{dump ir area before walk :: SWITCH tc :: MUL float64 | SWITCH, CASE, LITERAL, DCL, AS, DOT, NAME, MUL | The first arm of the `match` in `area`, typed, as `-W=2` prints it. A line begins with an operation, without the `O` of its name.}}

The back end works on a tree of nodes. Each node has an **operation**, a number that says what it is, and is one of some fifty structs. One struct may serve many operations: `BinaryExpr` is `x + y` and `x == y`. One operation may be in several structs, so that a program that walks the tree asks for the operation first, and then takes the node as the struct that the table names.

[[3.15]] teaches the tree. The numbers of the operators are also in [the unit](unit-codes.md), in the rule `op`.

## The operations

- *Struct* is held to the source in two ways: `setOp` of a struct refuses any other operation, and the functions that make a node set one of those shown here.
- *Named by walk* is said of an operation that `walkExpr1` or `walkStmt` names, the two functions that take a tree apart into simpler ones, which [[the chapters on walk => 3.34]] teach. The others are gone before that step, or are only a part of another node, as a case is.
- *Named by the maker of SSA* is said of those that `stmt`, `exprCheckPtr` or `addr` name, the functions of [[the chapters from the tree to SSA => 4.8]]. A few of these are only asked about there, as a part of another node. What is not named has been made into calls or simpler nodes by then.

The names `x`, `y` and those in italics are the fields of the struct. The code is the back end's spelling of Gloss, where a list is a `List` whether it is of `Bytes` or not, and `nil` is None.

{{table tree-operations}}

The order means nothing. But the front end writes the numbers of operators into the unit, so the two have to have the same ones: a test in `unified/zz_ops_test.gl` compares them.

## The structs

Each struct begins with one of three parts, which the heading names. `MiniNode` has what every node has. `MiniExpr` and `MiniStmt` begin with it, and add what expressions and statements have.

*Visited* is the place of the field in a walk over the children of a node. If the struct begins with `MiniExpr` or `MiniStmt`, the statements in `init` are visited first of all, and the numbers begin after them. Fields of a type like `Node` that have no number are not visited: they lead back up the tree, or across it. A **hidden** field is one that holds an expression for the descriptor of a type. The usual walk leaves these out, since they are no part of the program, and `doChildrenWithHidden` visits them at the place shown. A field that is nil is passed over.

`Name` visits nothing, not even its `init`. The same `Name` stands wherever the variable is used, so a walk would come to it again and again. For the same reason `Name`, and constants and types, are never copied with a tree.

`NilExpr` has no fields of its own.

{{table tree-fields}}

## Classes of names

The field `class` of a `Name`.

{{table tree-classes}}

## Flags

The fields `flags` of three structs. The names in the source have the struct's before them, `nameReadonly`.

{{table tree-flags}}

## How the page is tested

The numbers are compared with the second list of the compiler, by which it prints them, and with the count. The fields of each struct and the order of the walks are read from the declarations and from the functions `doChildren` and `doChildrenWithHidden` themselves, and the check fails if a walk visits what is no field, or visits anything before `init`. Each operation that a struct's functions set has to be in the list. What an operation, a field or a class is was written by reading the source and is held to nothing but the row being there.

To test a tree of your own, print it as `-W=2` does and compare the text for the running program, before and after each step.
