title: From tokens to a tree
tab: How the parser works
chapter: 1.5
place: 1
need: Required. Every later page on the parser uses what is defined here.
search: How the Gloss parser moves through the list of tokens and builds the syntax tree. The page gives the parser's variables, the operations that look, read a token, open and close a node and wrap one around what was read, and the notation of the pseudocode that the next five pages are written in.

```decls-steps | Which procedure of the parser reads which tokens, for the head of `area` in the running program. A procedure that is called stands two columns further right.
fn area(s: Shape) f64 {
	match s {
		Circle(r) => 3.14 * r * r,
		Rect(w, h) => w * h,
	}
}
```

[The lexer](../lexer.md) leaves a flat list: `fn`, `area`, `(`, `s`, `:`, `Shape`, `)`, `f64`, `{` and so on. Nothing in it says that `Shape` belongs to `s`, that `s` belongs to the parentheses, or that `f64` is the function's result and not another parameter. The **parser** finds this out. It goes through the list once, from left to right, and puts the tokens into a tree.

```decls-tree FnDecl | The same function as a tree. A line with two numbers is a node, with the offsets of its start and its end. The others are tokens. The body is a node like any other, and is left closed here.
fn area(s: Shape) f64 { total }
```

This chapter is about declarations: everything that stands in a file outside of functions' bodies. [The next one](types.md) reads types. Expressions are the subject of [[1.7]], and statements that of [[1.8]].

## A procedure for each rule

[The grammar](../ref/grammar.md) says what a file may look like. This is its rule for a list of parameters, without the marks of older forms:

```text
ParamList : ParamList =
	"(" [ SelfParam [ "," ] ] NamedParam ** "," ")"
```

The parser has a procedure for each such rule. `paramList` reads a `(`, calls `param` for each parameter, and reads the `)`. Where the rule has a token, the procedure reads it, and where the rule names another rule, the procedure calls that one. This is **recursive descent**. When a procedure returns, all tokens of its rule have been read, and the next token is the first one behind them. The procedures that are being run at some moment are the nodes that are open at that place, from the file inwards.

Where a rule has a choice, the procedure looks at the next token, and in some places at more than one. It never tries one way and comes back to try another. So the time does not depend on how the choices are nested.

The pages of these two chapters have the procedures in full, as pseudocode. Together they are one program, and no part of it runs before the others are there: a function has parameters, a parameter has a type, and a type may be a struct with a function in it. So write all of both chapters first, and test then, [types](types.md) by themselves before [files](files.md). The site's check runs it as it stands here, and compares its trees with those of the compiler. What a reader copies is what was tested.

## What the parser keeps

{{check decls-state}}

| Variable | At the start | What it is |
| --- | --- | --- |
| `tokens` | all tokens of the file | the lexer's list, white space, comments and the last token, `EOF`, among them. The parser changes it in two ways, [below](#changing-the-list) |
| `pos` | 0 | the place in the list of the first token that is not in the tree yet |
| `declared` | no | whether a declaration that is no import has been read |
| `groupEnd` | 0 | the value of `pos` after the `)` of the latest [group](files.md#a-group-of-declarations) |
| `inArgs` | no | whether [a constant among type arguments](types.md#constants-among-the-arguments) is being read |

A **place** is an index into `tokens`. An offset, by contrast, counts bytes of the source. The compiler's parser keeps more, for expressions and statements, and [[their chapters => 1.7]] add it.

All else that the parser knows is in the local variables of the procedures, and in which procedure called which.

## Looking

White space and comments are in the list, and no rule of the grammar speaks of them. So two procedures step over them. `isTrivia(i)` says whether the token at the place `i` is one of the kinds `Whitespace` and `Comment`. For a place that is not in the list the answer is no.

```pseudo | The place of the nth token from here that is no trivia, where 0 is the next one to be read, and the place of the one after the place i. Behind the last token both stay at EOF.
place(n):
    i <- pos
    repeat:
        if not isTrivia(i):
            if n = 0 or i is EOF:
                return i
            n <- n - 1
        i <- i + 1

after(i):
    repeat:
        if i is EOF:
            return i
        i <- i + 1
        if not isTrivia(i):
            return i
```

Both can ask for more tokens than there are, so `EOF` has to be a token that can be looked at any number of times. A question that finds it gets the answer no without a special case.

`place(n)` begins at `pos` each time. For the next two or three tokens that is cheap. The few questions that look through a whole list, such as [whether parameters have names](functions.md#names-or-only-types), go with `after` from place to place. With `place(0)`, `place(1)`, `place(2)` and so on they would take a time that grows with the square of the list.

### Questions about tokens

Nearly every step asks whether certain tokens come next. The pseudocode has a notation for it, that of the grammar.

| Written | Asks or does |
| --- | --- |
| `at "fn"` | whether the next token, `place(0)`, is an `fn` |
| `at "." Name` | whether the next is a `.` and the one after it is in the set `Name` |
| `at(n) "("` | the same from `place(n)` on |
| `i is "," "}"` | the same from the place `i` on |
| `'impl'` | a token of the kind `Ident` with this text. The lexer does not know such words |
| `IDENT`, `EOF` | any token of this kind. The kinds are in [their table](../ref/tokens.md), and are in capitals here only where a question is asked: `remap(Ident)` gives a kind |
| `( "," \| ")" )` | one of these |
| `Name`, `Word`, `TypeStart` | one token of [a set of the grammar](../ref/grammar-rules.md#sets-of-tokens). Every name in a question that has small letters after a capital one is a set |
| `eat ","` | if the next token is a `,`, reads it with `bump()` and answers yes. If not, does nothing and answers no |
| `expect ")"` | `eat ")"`, and `error()` if the answer is no |

Between the tokens of a question there may be white space and comments. A question changes nothing. `not` belongs to the one question after it, `and` binds tighter than `or`, and what is right of either is not asked if the left side decides.

Three sets occur all the time. [[rule:Name]] is `Ident` and `TypeIdent`. [[rule:Word]] has these and the keywords that may stand where only a name can: `type`, `match`, `for` and more. [[rule:TypeStart]] is what a type can begin with: a `Name`, one of `* ? ?? ~ ( [ <-`, or `fn`, `interface`, `struct`, `nil` and `unsafe`.

`<-` sets a variable, and `=` compares. A line that is indented by two steps more than the one above goes on with it. `break` leaves the innermost loop. A comment `-- old` or `-- base` marks [what can be left out](files.md#what-can-be-left-out).

## Reading a token

To read a token is to put it into the tree and to go on. Trivia before it goes into the tree first.

```pseudo | Reading the next token.
flushTrivia():
    while isTrivia(pos):
        b.token(pos)
        pos <- pos + 1

bump():
    flushTrivia()
    if not pos is EOF:
        b.token(pos)
        pos <- pos + 1
```

`b.token(i)` is one of the five operations of the tree's **builder**, which [[1.4]] describes. You need this much of it here. The builder has a list of things that wait for a parent: tokens, and nodes that are finished. It also has a stack of the nodes that are open.

| Operation | Does |
| --- | --- |
| `b.token(i)` | puts the token at the place `i` at the end of the waiting list |
| `b.startNode(kind)` | opens a node. Its children will be what comes into the waiting list from now on |
| `b.checkpoint()` | returns how long the waiting list is |
| `b.startNodeAt(cp, kind)` | opens a node whose children begin at the length `cp` of the waiting list |
| `b.finishNode(i)` | closes the node that was opened last. Its children leave the waiting list, and the node takes their place there. It starts where its first child starts and ends where its last one ends. A node without children gets the offset of the token at the place `i` for both |

`EOF` is never put into the tree: it has no text, and `bump` stops before it.

## Opening and closing a node

```pseudo | Four procedures around the builder's.
start(kind):
    flushTrivia()
    b.startNode(kind)

finish():
    b.finishNode(place(0))

checkpoint():
    flushTrivia()
    return b.checkpoint()

startAt(cp, kind):
    b.startNodeAt(cp, kind)
```

`start` first gives the trivia before the node to the parent. So a node never begins with white space or a comment. It never ends with any either, since trivia is only read when something comes after it. In

```gloss-part
// area returns the area of s.
fn area(s: Shape /* any */) f64 { ... }
```

the first comment is a child of the `SourceFile`, next to the `FnDecl` and not in it. The second one belongs to the `ParamList`: it was read together with the `)`, when the `Param` was closed. A tool that looks for the comment above a declaration looks at what stands before the node. There is one exception. The root of the tree has no parent, so it is opened with `b.startNode`, and holds the trivia at both ends of the file.

**A node around what was read.** In the type `int | nil` the parser reads `int` first. Only the `|` shows that this is the first part of a union. By then the node of `int` is finished, and a union has to be put around it. So before it reads a type the parser takes a checkpoint, and `startAt` opens a node there later, with the finished one as its first child. `checkpoint` passes the trivia on first, for the same reason as `start`. In these two chapters [unions](types.md#a-type-and-a-union) are the only case. Expressions do it all the time.

## Changing the list

The lexer has cut the text by rules that know nothing of the grammar. In two cases the parser knows better, and changes the list. [Lexer and parser](../lexer-parser.md) has the examples.

- `remap(Kind)` gives the next token another kind. In `pub fn struct()` the token `struct` is a name, and gets the kind `Ident`. Later stages then need not decide again.
- `cut(A, B)` cuts the next token in two. The first part is its first byte and gets the kind `A`, and the second is the rest, of the kind `B`. In `List<List<int>>` the last token is one `>>`, and two lists have to be closed.

The compiler copies the list for each cut. That is cheap as long as cuts are rare, and slow for a text that is made of nothing else. After a `cut` all later places are higher by one. A place behind the next token that was kept from before is then wrong. The procedures here keep none across a call that may cut.

The offsets are not touched, and the texts of all tokens, one after another, are still the source.

## When something is wrong

`error()` says that the file is wrong at the next token. On these pages it also ends the work, and the file is refused. That is all that a first version needs: a correct file never gets there.

A compiler has to say more, and has to go on, to find other mistakes. How it does that is the subject of [[1.9]]. It will change the loops. Each turn of a loop on these pages either reads a token or comes to an `error()`. If `error()` returns, a turn may read nothing, and the loop never ends. The compiler's loops therefore note `place(0)` before each turn. If it is the same afterwards, they read one token into a node of the kind `Error`.

## What is left to others

Two procedures are called here and belong to later chapters:

- `expr()` reads one expression, from its first token to its last: the value of a constant, a default, an argument of an attribute. It reads as far as it can, so what follows is a token that no expression goes on with, such as a `,`, a `;` or a `)`.
- `block()` reads a function's body, from its `{` to the matching `}`, as one node of the kind `Block`.

You can test declarations before you have either. For a block, count the braces: `{` adds one, `}` takes one away, and the block ends where the count is 0 again. Strings and templates are tokens with kinds of their own, so no brace in them is counted. For an expression, take all tokens up to the first one, outside of any brackets which began in the expression, that is

- a `,`, `;`, `)`, `]`, `}` or `EOF`,
- in a constant among type arguments, also a `>`, `>>`, `>=` or `>>=`,
- right after a `}`, a token that starts a declaration: an `@`, a modifier, `fn`, `struct`, `enum`, `interface`, `type`, `const`, `var` or `impl`.

One case is left, `Map<string, int>()`, where the `,` ends nothing. So at each `<` that follows a name ask [`typeArgsAhead`](angles.md#the-procedure), which you have to write anyway, and if it says yes, step over all tokens to the matching `>`. This finds the right end of every value in the declarations of the Gloss tree. Without the last step about one in a hundred is cut wrongly. Put one closed node in the tree for each expression and each block, and do the same to the trees that you compare with.

## What it costs

Every token is read once. What is not bounded by that is the looking. Most questions look at one to three tokens, and the ones that look further are asked at the start of a list and go through it once. A list inside a list is looked through again for each level that it is in, so many levels of nesting cost more; programs have few.

Each level of nesting in the source also takes a few frames of the stack. The compiler sets no limit of its own: its stack grows up to that of any program, a gigabyte. If yours has a fixed stack, count the levels and refuse a file that has too many.

The compiler parses {{m decls.speed}} MB of source in a second on one processor, the lexer included, over the {{m decls.files}} files of the Gloss tree ({{m decls.machine}}, {{m decls.date}}).
