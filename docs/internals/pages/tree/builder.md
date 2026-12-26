title: Building the tree
tab: Building the tree
chapter: 1.4
place: 2
need: Required.
search: How the parser of Gloss builds the syntax tree while it reads. It gives the seven moves a parser can make, among them the mark that lets a node be put around what is already read, and says where spaces and comments go, how a token is renamed or cut in two, and what each move does to the lists.

```tree-steps BinaryExpr | How the tree of `3.14 * r * r` is built. *Pending* is what is read and has no parent yet, *open* the nodes that are begun, and the last column the number and the text of the node that is finished.
fn area(r: f64) f64 { 3.14 * r * r }
```

When the parser reaches `3.14`, it does not know what it is the start of. It may be the value of the function by itself. Only the `*` says that it is the left side of a product, and only the second `*` that this product is the left side of another one. By then the node for `3.14` is finished, and the node that has to be its parent does not exist.

If a tree is built from the root down, this is awkward: the parent is made first, so one has to guess it, and correct the guess. Here a tree is built from the leaves up. What is finished waits in a list until a parent comes and takes it. So a parser can decide late that something belongs together.

The part that does this is the **builder**. The parser tells it what to do, one move after another, and knows nothing of the lists. The [grammar](../ref/grammar.md) says which moves are made for a file. This page says what each does.

## What the builder keeps

| Name | What it holds | At the start |
| --- | --- | --- |
| `tokens` | the lexer's list, which the parser may change | all tokens |
| `pos` | the place in `tokens` of the first one that is not in the tree yet | 0 |
| `nodes`, `children` | [the lists of the tree](tree.md#three-lists) | empty |
| `pending` | finished nodes and taken tokens that have no parent yet, as entries for `children` | empty |
| `open` | the nodes that are begun and not finished: for each its kind, and `from`, the length that `pending` had where the node begins | empty |

`open` is a stack. The node that was begun last is finished first. At any time, reading from the left, all tokens before `pos` are in the text of `pending`, in their order, and those of the open node on top are the entries from its `from` on. That is all there is to understand about the algorithm.

## The moves

```pseudo | What the moves are made of. next gives the place of the next token that is not trivia. It is EOF at the end of the file, which is no trivia, so both loops end.
flush():
    while tokens[pos] is trivia:
        append the token pos to pending
        pos <- pos + 1

next():
    i <- pos
    while tokens[i] is trivia:
        i <- i + 1
    return i
```

```pseudo | The moves that a parser makes. A kind here is a kind of node. Two more, for tokens, are below.
open(kind):
    flush()
    push (kind, length of pending)
            onto open

mark():
    flush()
    return length of pending

openAt(m, kind):
    push (kind, m) onto open

take():
    flush()
    if tokens[pos] is not EOF:
        append the token pos to pending
        pos <- pos + 1

close():
    (kind, from) <- pop open
    n <- length of nodes
    if length of pending > from:
        start <- where the entry from of
                pending starts
        end <- where the last of pending
                ends
    else:
        start <- start of tokens[next()]
        end <- start
    first <- length of children
    count <- length of pending - from
    for each c in pending, from the place
            from on:
        append c to children
        if c is a node:
            nodes[c].parent <- n
    append to nodes: kind, parent -1,
            first, count, start, end
    cut pending down to its first
            from entries
    append the node n to pending
```

A child starts and ends where its node or its token does. All offsets are known, since a node in `pending` is finished.

**The root** is the exception in one point: it is opened without a `flush`. All moves of the parser stand between these two:

```pseudo | The first and the last step for a file.
begin():
    push (SourceFile, 0) onto open

end():
    flush()
    close()
    root <- length of nodes - 1
```

So a comment at the start of the file is inside the root, which has no parent that could hold it, and the spaces after the last token are in the tree. After `end` the list `pending` has one entry, the root, and `open` none.

There are two more moves, `rename` and `split`, which change a token before it is taken. They concern the next token that is not trivia, and leave the trivia before it where it is.

```pseudo | Changing the next token. kind, one and two are kinds of tokens.
rename(kind):
    tokens[next()].kind <- kind

split(one, size, two):
    i <- next()
    t <- tokens[i]
    replace the entry i by two:
        kind one, at t.start,
                of size bytes
        kind two, at t.start + size,
                of t.len - size bytes
```

`split` makes the list longer. The places from `i` + 1 on move, and nothing refers to them yet: every place that `pending` or `children` holds is less than `pos`. That is the reason why these moves are only for a token that is not taken. The page on [the lexer and the parser](../lexer-parser.md) lists when they are used. `size` is always 1.

```tree-steps GenericArgList | Both moves, for the part of the declaration from the first `<` on. The lexer has given `>>` as one token. The parser cuts it when it wants a `>`, and the rest, which is a `Gt`, gets its new kind when its turn comes.
var x: List<List<int>>;
```

## A mark

`mark` makes nothing. It returns a number, a **checkpoint**, and says: a node may begin here. `openAt` uses the number later, when the parser knows that a node does. In between, other nodes have been finished and wait in `pending`. The new node takes them as its first children.

This is how operators are read. The loop has the same mark for each round, so each product goes around the one before:

```pseudo | A chain of operators of one precedence, read from the left. The whole algorithm is a matter for the chapter on expressions.
m <- mark()
operand()
while the next token is an operator:
    openAt(m, BinaryExpr)
    take()
    operand()
    close()
```

The first table shows this loop. The first `openAt` finds a `Literal` at the mark and puts a `BinaryExpr` around it. The second finds that `BinaryExpr` at the same place, and puts another around it. So `3.14 * r` becomes the left side of the whole, as the rules of the language want.

The same is done wherever a node is known late: `f` becomes the callee when a `(` follows, `a.b` when a dot does, and a list of names the left side of an assignment when the `=` is met. The grammar writes [`^Kind`](../ref/grammar.md#nodes-around-what-is-already-read) for it. Most marks are for nothing, since most operands stand alone: of those that the parser makes for the files of the tree, nearly four of five are never used. An unused mark changes only one thing, the trivia that it has flushed.

Two rules keep the lists right, and a parser that follows a grammar obeys them by itself:

- A mark is used only while the node that was open on top when it was made is on top again. Otherwise the new node would take children that belong to another.
- What is opened is closed, in the reverse order, whatever goes wrong in between. In the source each function of the parser that opens a node closes it before it returns.

The recursion of the parser takes care of both. A builder could also do without marks, and change nodes that are finished already. Then something would have to move children from one node to another, and the numbers of the nodes would no longer be [in the order](tree.md#three-lists) that the checker's tables rely on.

## Where trivia goes

No rule of the grammar mentions a space. Trivia comes into the tree by `flush` alone, and it is done as late as possible: just before the next token is taken, or a node is begun or could begin.

Before a node begins its trivia is flushed, and lands in the node that is open then, outside of the new one. So a node never begins with trivia. After the last token of a node nothing is flushed. The node is closed, and the spaces that follow go to whoever takes or opens something next, outside again. The comment here is inside the function, and the space before it too, because a `}` was still to come:

```tree-steps Block bytes | Where a comment goes. It is flushed by the `take` of the closing brace, into the block. The same comment after the brace would be a child of the file.
fn f() { g(); // done\n}
```

A node can end with trivia all the same, but only if the file has an error: a mark is made, or a node is about to begin, and then nothing comes.

```tree-dump | After the `=` a mark was made where a value should begin. So the space before the `;` is in the declaration, which ends at 11 and not at 9.
const a =  ;
```

An empty node is finished without children. Its place is that of the next token that is not trivia. Because `open` has flushed, this is also where the node would have begun.

## A file with errors

The builder knows no errors. If the parser cannot use a token, it opens a node of the kind `Error`, takes the token, and closes the node. If something is missing, it reports that and makes no move, or closes a node that has stayed empty. Either way each token is taken once, and the tree is lossless. [[1.9]] says when the parser does which.

`take` at the end of the file does nothing. So a parser that asks for a `}` that never comes cannot go past the end, and no token `EOF` gets into the tree.

## Cost

Each token and each node is put into `pending` once, moved to `children` once, and is not touched again. So building takes a time in step with the number of tokens. The parser and the lexer together need about {{m treebuild.nanosPerToken}} nanoseconds for a token, {{m treebuild.milliseconds}} milliseconds for the toolchain's {{m treebuild.megabytes}} million bytes, on an {{m treebuild.machine}} on {{m treebuild.date}}. That is many times what [the lexer](../lexer-cost.md#time) needs by itself.

The source asks for memory once in most files: room for half as many nodes as tokens and 8 more, and for twice as many children as tokens. In {{m treebuild.over}} of the {{m treebuild.files}} files there are more nodes than that, and the list grows. There can never be more children than nodes and tokens together. A `split` copies the whole list of tokens. There are {{m treebuild.splits}} in all these files.

## What goes wrong otherwise

These are mistakes that are easily made, and what finds them.

| The mistake | What is seen |
| --- | --- |
| `open` pushes first and flushes after | nodes begin with spaces. The text of the tree is still right; the dump is not |
| `close` flushes | nodes end with spaces, and a comment after a function is inside of it. The same |
| the root is opened with a flush | a file that begins with a comment has a tree that begins behind it. The text is wrong |
| no flush at the end | the last line feed is missing in the text |
| `close` sets no parent | nothing, until somebody asks for one |
| the mark is the number of nodes, and not the length of `pending` | right until a token stands before the mark |
| `split` after the token is taken | tokens are in the tree twice, or never |

## Why the parser does not build the nodes itself

A parser can return a finished node from each of its functions, and the caller puts it where it belongs. For a tree with a type for each kind of node this is the natural way. A lossless tree has twice as many tokens as nodes, and errors may leave anything anywhere: each function would return a list of whatever it met. With the builder a function of the parser returns nothing, and cannot lose what it read.

Another way is to let the parser write its moves down as a list, and to build the tree from the list afterwards. The parser is then free of the tree altogether, and can be tested by its moves. It is one list more, and `mark` becomes a note in the list that is changed later.

## How to test your own

Write the builder first, and drive it by hand. The moves of the first table give the dump of `3.14 * r * r`. The next moves are ones that no parser would make in this order. They try a mark that nobody uses, a mark before a node that begins with a token, a cut, an empty node in the middle and one at the end, and a `take` too many.

```tree-moves " a >> // c\n" | The moves, with the number that each mark returns, and the dump of what they make of the text ` a >> // c` and a line feed. The root is opened before them, and flushed and closed after them.
mark 1
mark 1
openAt 1 NameExpr
take
close
openAt 1 BinaryExpr
split RAngle 1 Gt
take
open Error
close
take
take
open Error
close
close
```

Then let it build the tree of real files without a parser. Take a dump of the compiler, and work out the moves that make it: a line of a node is an `open`, or a `mark` with an `openAt` if its first child is a node, a line of a token is a `take`, and where the lines go back to the left there is a `close`. If the token has another kind than your lexer gave it, or only its first byte, a `rename` or a `split` comes before. Take files without errors for this: in others a node may end with spaces, which the dump does not tell. The dump of what your builder made has to be the same text. This tests the builder, the dump and the reading of tokens, before there is any grammar to be wrong. The site's check does it for every source file, with a builder made from this page.

`CSTFILE=/abs/main.gl gloss test -v -run TestDumpFile ./lib/cst`, in `compiler`, prints the dump of a file.
