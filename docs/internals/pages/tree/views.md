title: Typed views over the tree
tab: Typed views
chapter: 1.10
place: 1
need: Required, or something in its place. The rules for older forms, which are marked, can be left out.
search: How the later stages of the Gloss compiler read the syntax tree. A view is a struct around one node, with a function for each part that finds it when asked, so there is no second tree. The page gives the five sums that every node is sorted into, the six ways in which parts are found, and the rules of the nodes that need more.

```tree-view FnDecl | A function, and what its view gives for it. The node has eight children, and three of them are spaces.
fn area(s: Shape) f64 {
	match s { Circle(r) => 3.14 * r * r, Rect(w, h) => w * h }
}
```

The checker wants to know the name of a function, its parameters, its result and its body. The [tree](tree.md) has a node of the kind `FnDecl`, and in it, one after another, an `fn`, a space, an `Ident`, a `ParamList`, another space, a type, a space and a `Block`. If there is a `pub`, everything stands one place further on. If the function has type parameters, a list more is between. If it has no result, the type is missing. So the third child is nothing in particular.

One could make a second tree, with a struct for a function that has a field for each part. That is what most compilers do. It costs a walk over everything and the memory for it, and it brings a second description of the same program, which has to agree with the first.

Here nothing is copied. A **[[typed view]]** is a struct with one field, the node. Its functions look through the children and return what the caller asked for: `params()` looks for the `ParamList` and gives its `Param`s. Asked twice, it looks twice.

{{code compiler/lib/ast/decl.gl FnDecl.params}}

{{code compiler/lib/ast/ast.gl paramsOf}}

[Page R.2](../ref/node-views.md) has the rule of every function in one line, with what it gives for an example: build from that table. This page has the ideas, and more on those rules that need it: the algorithms, and why a rule is as it is. [The next one](answers.md) is about two questions whose answers are a part of the language.

## The five sums

A stage that has a node in its hand wants to know first what sort of thing it is. There are 105 kinds, and it cares about a group of them: any expression will do as the right side of an `=`. So the kinds are sorted into five enums, each with a variant for a kind, and the view as its field.

| Sum | What it is | An example of a variant |
| --- | --- | --- |
| `Decl` | a declaration | `Fn(FnDecl)` |
| `Stmt` | a statement. One of its variants is `Decl(Decl)`, a declaration inside a function | `If(IfStmt)` |
| `Expr` | an expression | `Call(CallExpr)` |
| `TypeRef` | a type, as it is written | `Name(NameType)` |
| `Pattern` | a pattern | `Variant(VariantPat)` |

For each sum there is a function from a node to the sum, `decl(node)`, `stmt(node)`, `expr(node)`, `typeRef(node)` and `pattern(node)`. It looks at the kind and nothing else, and returns nothing if the kind is not of this sum.

{{check tree-sums}}
| Sum | How many | The kinds of nodes in it |
| --- | --- | --- |
| `Decl` | 10 | `ImportDecl`, `FnDecl`, `StructDecl`, `EnumDecl`, `InterfaceDecl`, `TypeDecl`, `ConstDecl`, `VarDecl`, `OverloadDecl`, `ExtendDecl` |
| `Stmt` | 21 | `Block`, `ExprStmt`, `DeclareStmt`, `AssignStmt`, `IfStmt`, `ForStmt`, `SwitchStmt`, `ReturnStmt`, `BreakStmt`, `ContinueStmt`, `DeferStmt`, `YieldStmt`, `EchoStmt`, `UnsafeStmt`, `IncDecStmt`, `SendStmt`, `LabeledStmt`, `GoStmt`, `SelectStmt`, `GotoStmt`, `FallthroughStmt` |
| `Expr` | 29 | `Literal`, `StmtExpr`, `NameExpr`, `ParenExpr`, `TupleExpr`, `ListExpr`, `PrefixExpr`, `BinaryExpr`, `IsExpr`, `MatchesExpr`, `CallExpr`, `IndexExpr`, `SliceExpr`, `FieldExpr`, `ArrowFn`, `MatchExpr`, `RangeExpr`, `TypeExpr`, `Element`, `SwitchExpr`, `SpreadExpr`, `CastExpr`, `TodoExpr`, `AssertExpr`, `TryExpr`, `InstantiateExpr`, `FnLit`, `ObjectExpr`, `TemplateExpr` |
| `TypeRef` | 11 | `NameType`, `SliceType`, `PointerType`, `FnType`, `TupleType`, `UnionType`, `OptionType`, `TildeType`, `ChanType`, `InterfaceType`, `StructType` |
| `Pattern` | 9 | `WildcardPat`, `LiteralPat`, `BindPat`, `VariantPat`, `TuplePat`, `ListPat`, `RestPat`, `OrPat`, `TypePat` |

To these 21 of `Stmt` come the ten of `Decl`. The table of [node kinds](../ref/node-kinds.md) has the same the other way round, with the rest of the 105. A few variants share a view: `const` and `var` are read alike, and so are `defer`, `yield`, `echo` and `go`.

But for that a kind is in one sum at most. The others are parts of something, such as `ParamList` and `MatchArm`, and are read through the view of the node around them. An `Error` is in no sum and is a part of nothing, so nobody meets it. No node is in two sums, because the same text gets another kind in another place: the `Circle(r)` of an expression is a `CallExpr`, and that of a pattern a `VariantPat`. The parser knows which of the two it is reading. A type that stands where an expression is expected has a node around it, a `TypeExpr`, which is an expression, and `if` as a value has a `StmtExpr`.

A stage takes such a value apart with a `match`. If a new kind of statement is added to the language, each `match` that does not know it is an error of the compiler, and not a program that is silently wrong.

## How a part is found

Nearly all functions are one of six questions. **All of them look only at the children of the node itself**, not deeper. A type inside a parameter is not the result of the function, because it is a child of the parameter.

```pseudo | The six questions. n is a node and sum one of the five. Each result is a list in the order of the text, or one thing, which may be missing.
nodes(n, sum):
    the children of n that are nodes of a
            kind in sum

first(n, sum):
    the first of nodes(n, sum), or nothing

nodesOf(n, kind):
    the children of n that are nodes of
            this kind

tokens(n):
    the children of n that are tokens, and
            no trivia

token(n, kind):
    the first of tokens(n) that has this
            kind, or nothing

before(n, kind), after(n, kind):
    the child nodes before, and after, the
            first of tokens(n) that has
            this kind. If there is none,
            all are before it
```

| Question | Used for | An example |
| --- | --- | --- |
| `first`, or the second | a part that is the only one of its sum, or whose place says what it is | the result of a function is its first type, the right side of an operator the second expression |
| `nodesOf` | the parts of a list. Often the list is a node of its own, and it is found first | the arguments of a call are the `Arg`s of its `ArgList` |
| `tokens(n)`, the first, second or last | an operator, a label | the operator of a `BinaryExpr` is its first token. Those of the operands are deeper |
| `token(n, kind)` | whether a word or a sign is there | a declaration is public if it has a `pub` |
| `before`, `after` | parts of one sum on two sides of a sign | the patterns and the body of an arm are divided by the `=>` |

**A missing part is no error.** The tree may be of a file with mistakes, and any child may be missing. So every function returns nothing, or an empty list, when it does not find what it looks for, and none fails. In `x = ;` the assignment has no value. The caller, which wants to report something sensible about the rest, asks and goes on. That the part is missing has been reported by the parser.

**The words of Gloss are names in some places.** `pub fn default() int` is a function called `default`, and the token keeps its kind, `Default`. So a function that looks for a name cannot look for an `Ident`. The name of a function, a parameter, a field or a constant is the first of `tokens(n)` that is *none* of these kinds:

{{check tree-notnames}}
| Not a name |
| --- |
| `Pub`, `Mut`, `Extern`, `Foreign`, `Opaque`, `Fn` |
| `Comma`, `Assign`, `Ellipsis`, `Colon`, `Period`, `SemiColon` |
| `LParen`, `RParen`, `LBrace`, `RBrace` |
| `String`, `Error` |

A field may be called `pub` or `mut`. There the parser has [renamed](builder.md#the-moves) the token to `Ident`, so it is found, and the question whether there is a `pub` gets the right answer. The name of a type can be no such word, and is the first `Ident` or `TypeIdent`.

## Nodes that need more

### Constants and variables

A `ConstDecl` or a `VarDecl` may have several names, `var a, b = f();`, and in a function the word at its start may be `val`. Its names are the name tokens *before the first* `=`, without those of the kinds `Const`, `Var` and `Val`. It is the kind that counts, and not the text. The parser gives a word `val` the kind `Val` only where it begins a declaration, and any other `val` stays an `Ident`: `var val = 1;` declares the name `val`. The values are the expressions after it. The type is the first type.

A group, `const ( A = 1; B = 2; )`, is a node of the kind `DeclGroup` whose children are the declarations, each without the word `const`. Nobody wants to deal with the group. So wherever a function gives a list of declarations or statements, for a file, for a block or for a clause of the older `switch`, the declarations of a group stand in its place. The `DeclGroup` itself is in no sum. A `pub` before the group is for all of them: a constant, a variable or a type is public if it has a `pub`, or if its parent is a `DeclGroup` that has one.

A `VarDecl` stands for a `val` or `var` in a function too, if names follow it. A `DeclareStmt` is something else. It is what the head of an `if` or a `for` declares, and what takes a list apart. Its sign is a `=`, an `in` or a `:=`, whichever comes first among its tokens. (The parser has refused the `:=` by then.) Before the sign are the targets and after it the values. The keyword is the first `val` or `var` among the tokens. `for x in xs` has none. If the first of `nodes(n)` is a pattern, that is its pattern.

An `AssignStmt` has one of a dozen signs, `=`, `+=` and so on. The sign is its first token that is no comma.

### The head of an if

The children of an `IfStmt` are the head, a `Block`, and after an `else` another `Block` or another `IfStmt`. The **head** is all child nodes before the first `Block`.

```pseudo | The parts of an if. Each is missing if there is no such child.
if there is a ';' among tokens(n):
    x <- the first node of the head
    init is x, if x is a Stmt
    initExpr is x, if x is an Expr
    binding is missing
else:
    init and initExpr are missing
    binding is the first DeclareStmt of
            the head
condition is the last node of the head,
        if it is an Expr
then is the first Block
elseBlock is the second Block
elseIf is the first IfStmt
```

`binding` is the `val Some(x) = f()` of an `if val`. The parser puts no `ExprStmt` around a call in the head, `if load(); ready { }`, so what is done first is either a statement or an expression, and there are two questions for it. A block that is the value of something in the head is no `Block` here: it has a `StmtExpr` around it.

### The head of a for

There are six forms of a loop, and one kind of node. What stands in the head is in one of three **places**: what is done first, what is tested, and what is done after each turn.

```pseudo | What stands in the place i of a loop: 0, 1 or 2, or nothing.
place <- 0
for each child c of n, in order:
    if c is a token:
        if it is a ';':
            place <- place + 1
    else if c is a Block:
        nothing is there; stop
    else:
        if there is no ';' in tokens(n):
            if c is a DeclareStmt or an
                    AssignStmt:
                place <- 0
            else:
                place <- 1
        if place = i:
            the result is c; stop
nothing is there
```

| Question | Answer |
| --- | --- |
| `init`, `post` | what is in the place 0, and 2, if it is a `Stmt`. If it is an `Expr`, `clauseExpr(0)` and `clauseExpr(2)` give it |
| `condition` | what is in the place 1, if it is an `Expr` |
| `isRange` | whether the loop goes over something: the place 0 has a `DeclareStmt` or an `AssignStmt` with a `RangeExpr` among its values, or the place 1 has a `RangeExpr`. For `x in xs` the parser makes a `DeclareStmt` whose value is a `RangeExpr` around `xs` |
| `isForVal` | whether it is `for val Some(x) = next() { }`: a `DeclareStmt` in the place 0 whose keyword is `val` or missing, no `isRange`, and no `;` |
| `isLoop` | whether the first token is written `loop`. The parser gives this word the kind `For` |

### Match arms

The pattern of a `MatchArm` is its first pattern. The guard is there if the arm has an `If` among its tokens, and is the first expression before the `=>`. The body is the first node after the `=>` that is an expression or a statement, and the view says which. An expression is the arm's value. A statement is an assignment, a `return`, a block, and what else may stand there without a value.

### Arguments and entries

An `Arg` is `x`, `name: x`, or `:name`, which is short for `name: name`. Look at the first two tokens. If the first is a `:`, the second is the label. If the second is a `:`, the first is the label. Else it has none. The value is the first expression in each case, and `:name` has none. These are tokens of the `Arg` itself. In `f({a: 1})` the name and the colon are in a node further down.

An `ObjectEntry` is `name: v`, `key: v` with any expression as the key, or `v`. If its second token is a `:`, the first is the name, and the value is the first expression. If there is a `:` but no name, the key is the first expression and the value the second. Without a `:` it has only a value.

### Slices

In `a[lo:hi]` both bounds may be missing, so counting expressions does not do.

- The low bound is the *second* expression before the first `:`. The first is `a`.
- The high bound is the first expression that has one `:` before it, not none and not two.
- What has two before it is `max`, the third bound.

The parser reads up to two colons, `a[1::3]`, and [the checker refuses the second](../ref/node-views.md#views-of-what-is-refused). So the second bound must not be found where the third is, or the mistake would become another program.

### Impl blocks

`impl T { }`, `impl I for T { }`. If the node has a `For` among its tokens, the type is the first type after it, and the interfaces are the types before it. Without it the type is the first type, and there are no interfaces. (In the older `extend T: I, J` they are the types after the `:`.)

### Parameters and results

A function's parameters are the `Param`s of its `ParamList`. The receiver has a kind of its own, `SelfParam`, and is not among them. In the type of a function, `fn(int, string) bool`, the parameters are the nodes *before the* `)` and the result is the first one after it. They are types, or `Param`s if they have names or a `...`. The type of a tuple is a list of the same sort, and so is what a variant of an enum holds. The answer is a list of types in the order of the nodes: a node that is a type gives itself, and a `Param` its type. A `Param` that has none is left out here. In the lists of a function's parameters and of a variant it keeps its place, without a type.

In older Gloss one type could serve several names, `fn f(a, b: int)`. The parser reads it still, for structs, enums, functions and their types, and the checker says "each name has its own type". For this message, and so that the function's body is not full of errors that follow from it, a name without a type gets that of the next `Param` that has one. A type that stands between them without a name is not looked at:

```pseudo | The types of a list of `Param`s. You need this only for older forms. Without them each has its own type.
next <- nothing
for each Param p, from the last to the
        first:
    t <- first(p, TypeRef)
    if t is there:
        next <- t
    the type of p is next
```

### Elements

The children of an element, `<Row>{a}<Cell/> text</Row>`, are among the children of the node, but so are the expressions in braces that stand between the attributes. The opening tag ends with one of three tokens: `ElementOpenEnd`, which is the `>`, `FragmentOpen`, which is the `<>`, or `ElementVoidEnd`, which is the `/>`, after which nothing follows. The view goes through the children, and what comes after that token is a child: a token `ElementText` is a text, a node `Element` an element, and the first expression in an `EmbeddedExpr` an expression. An `EmbeddedExpr` before it, or in an element whose tag never ends, is a *spread*, `{...props}`, which the checker reports. Braces with nothing in them give nothing. The value of an attribute is its `String`, or the expression in its braces, or nothing. [Elements are optional](../lexer-elements.md).

### Parentheses

`(f)(x)` calls the same function as `f(x)`. The tree has the parentheses, and most stages want to look through them. As long as the expression is a `ParenExpr` with an expression inside, `unparen` goes on with that one. `()` stays as it is, for there is nothing in it.

## Cost

A view is two words and costs nothing to make. A question goes through the children of one node, from the first to the place where the answer is found. Most nodes have few children. A block with thousands of statements is different: asking for the list of its statements again for each of them would take a time that grows with the square of their number. Ask once and keep the list.

A value of `Expr` takes much more room than a node: the compiler lays out an enum with a place for each variant's field. Where a list may be long, as that of the elements of a table of numbers, the source has a second function that gives the nodes, and makes an `Expr` of one at a time. This is a matter of the language it is written in.

## Why it is so

The tree can be asked for everything, so there is no form of the program in which something is lost. The checker can point at a comma, and the formatter and the checker cannot disagree on what the program is. The price is that a question is a small search, each time.

The views also keep the shape of the tree a secret of one package. When a word was added before `struct`, only the functions that counted on a place would have had to change, and none counts on a place that another word can move.

## What to leave out at first

The views for elements, for the [forms that are refused](../ref/grammar.md#what-can-be-left-out) and for those of the base layer. If your parser refuses the older forms, the groups of names go too. A rebuild in a language with good pattern matching on trees may need no views at all: the rules of this page are then written where a stage reads a node.

## How to test your own

Sort first: every node of every file has to be in exactly one of the five sums or be one of the kinds without an entry in [the table](../ref/node-kinds.md). Then compare what your functions give with [the examples of page R.2](../ref/node-views.md), one for each view.

The site's check has the rules of this page and the next a second time, as functions over [its own tree](builder.md#how-to-test-your-own). It compares {{m treeviews.answers}} answers with those of the compiler, for each file of the tree, and for twenty thousand broken pieces, where parts are missing.

{{check tests}}
| Test | What it holds |
|---|---|
| `TestAccessors` in `compiler/lib/ast` | what the views give for a file with one of everything |
| `TestEveryNodeIsCovered` in `compiler/lib/ast` | the first test above, for some files of the compiler |
