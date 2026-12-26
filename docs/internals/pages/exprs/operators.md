title: Expressions: operators
tab: Parsing operators
chapter: 1.7
place: 1
need: Required.
search: How the Gloss parser finds out which operands belong to which operator: six levels of precedence, one loop that climbs them, and nodes that are put around what has been read already. With the pseudocode that the site's check runs, and the steps of an example.

```exprs-tree | The value of the first arm of `area`, and a sum with a product in it. A box is a node, and what stands in it belongs to it.
3.14 * r * r
total + w * h
```

To the lexer `3.14 * r * r` is five tokens in a row. Two multiplications share the `r` in the middle, and nothing in the row says which of them takes it. In `total + w * h` the `w` stands between a sum and a product. The [[parser]] has to decide, and it writes its decision down as the shape of a tree.

What comes in is the list of [[tokens]]. What goes out is a [[node]] for each expression. The node of an operator has three children: what is on its left, the operator, and what is on its right. The kinds of nodes are listed in [the reference](../ref/node-kinds.md), and the forms of all expressions in [the grammar](../ref/grammar-rules.md). These pages say how a program reads them.

This page has the operators between two operands and those before one. [The next](operands.md) has the operands: names, calls, lists, functions. [The third](ahead.md) has the questions that the parser asks about tokens further on.

## The levels

Each operator between two operands has a level. A higher one binds tighter: it takes the operand that it shares with a lower one.

{{check exprs-levels}}
| Level | Operators | What they are |
|---|---|---|
| 1 | `\|\|` `??` | or; the value of an option, or else another |
| 2 | `&&` | and |
| 3 | `==` `!=` `<` `<=` `>` `>=` `is` | comparisons, and the question for a type |
| 4 | `\|>` | hands a value to a function |
| 5 | `+` `-` `\|` `^` | sums, and what is like them on bits |
| 6 | `*` `/` `%` `<<` `>>` `&` `&^` | products, shifts, and what is like them on bits |

A token that is not in the table has the level 0: it ends the expression. This list is complete.

Two operators of one level group from the left: `a - b + c` is `(a - b) + c`. That holds for comparisons too. `a == b == c` compares a `bool` with `c`, and the [[checker]] decides whether that is allowed. No operator of Gloss groups from the right. An assignment is not an operator here but [a statement](statements.md#simple-statements).

`&` and `<<` stand with `*`, which is Go's order and not C's. In `x & 1 == 0` the `&` comes first. `|>` stands below the sums and above the comparisons, so `xs |> count == 3` compares the count.

## A node around what is there

A parser that goes from left to right meets a difficulty at once. It reads `total`, and makes a node of it. Only then does it see the `+`. The node of the sum should have begun before `total`, and now it is too late to open one.

So nodes are not opened. They are put around what is already there. The parser keeps a list of **pieces**: the tokens and the nodes that have been read and do not belong to a node yet. Three things are done with it:

- **take** puts the present token at the end of the list, and goes on to the next token.
- **mark** gives the length of the list: a place to come back to. The glossary calls it a [[checkpoint]].
- **wrap** takes off all pieces from a mark on, makes a node with these children, and puts the node in their place.

A node begins where its first piece begins, and ends where its last one ends. All of the tree is made with these three, children always before their parent. [[The lossless tree => 1.4]] is the chapter on how the nodes are stored.

White space and comments are in the tree too. `take` and `mark` first put those that stand before the present token on the list. So a mark is always behind them, and no node in a function begins or ends with a space or a comment. Each belongs to the smallest node that has tokens on both sides of it. From here on these pages act as if there were none.

Some tokens mean something else inside others: the `>` in `Array<int, N * 2>` ends the arguments and compares nothing. The parser keeps such facts in a few flags, called **switches**: `args`, `guard`, `header`, `body`, `arm` and `clause`. All are off where a file begins. The lines that need one say so, and [the third page](ahead.md#six-switches) has all of them together.

## How to read the pseudocode

The pseudocode of these pages is a program. The site's check cuts it out of the pages, runs it, and compares the trees that it makes with those of the compiler. So it says a few things in a fixed way. The table is for looking up; this page needs only its first half.

| Written | Meaning |
|---|---|
| `here` `next` `third` `fourth` | the places of the present token and of the three after it, white space and comments not counted |
| `i is "("` | the token at `i` is written so. `'val'` stands for a name with this text, and `INT` for any token of the kind `Int` |
| `i is "(" or "["` | it is one of them. Elsewhere parentheses show what an `and` and an `or` beside each other belong to |
| `i in Word` | it is in this set of [the grammar](../ref/grammar-rules.md#sets-of-tokens): `Word`, `Name`, `Value` and all others with a capital letter |
| `need ")"` | takes this token, or refuses if another is here. `need Word` takes one of a set |
| `refuse` | the file has an error here |
| `i + 1` | the place after the place `i`. `end` is the place of the token `EOF`, and there is nothing behind it: a place further on is the same |
| `last` | the place of the token before `here` |
| `take as In` | takes the token, and gives it this kind in the tree. All other tokens keep the kind that the lexer gave them, a keyword that is used as a name too |
| `with guard on:` | a [[switch => parser switch]] has this state for the lines below it, and afterwards the one that it had before |
| `break` | leaves the innermost `while` |

`need` and `refuse` end the work, as far as these pages go. The compiler's parser notes the error and goes on, to find more of them. [[Errors and recovery => 1.9]] is a chapter of its own, and adds nothing to what is said here about files without errors.

Four procedures are not on these pages. They read types, parameters and declarations, which are the subject of [[1.5]] and [[1.6]]. As long as these are not written, take the procedures from the rules of the grammar, which say what is read and which nodes are made:

| Procedure | What it reads |
|---|---|
| `type()` | a type: [[rule:Type]] |
| `typeArgs()` | `<int, 4>`, with its angle brackets, which get the kinds `LAngle` and `RAngle`: [[rule:GenericArgs]] |
| `arrowParameters()` | the parameters of an arrow function, `(a: int, b)`: [[rule:ArrowParams]] |
| `declaration()` | a declaration that may stand in a function: of a struct, an enum, an interface or a type, and `var` and `const` with a type or with parentheses: [[rule:LocalDecl]] |

`declaration` is as large as all the others together. It takes some thirty rules of the grammar with their questions 2, 3 and 4. The running program has no declaration inside a function, so let it refuse everything until the rest is right.

A type may have an expression in it: the length in `Array<int, N * 2>`, or the value of a field. So these procedures call `expr` in their turn.

The grammar describes everything that the compiler's parser reads, and the pseudocode what a parser needs for correct programs. The grammar marks what goes beyond that, and [a table](statements.md#what-the-compiler-reads-and-refuses) lists each form that the two read differently. For every other text they give the same tree, or both refuse.

## One loop

Reading an expression of the level 1 and up could be one procedure, that of level 2 and up another, and so on, each calling the next. The [grammar](../ref/grammar-rules.md) is written that way. A program does it with one procedure that gets the level as a number. This is called [[precedence climbing]].

```pseudo | An expression whose operators have at least the given level.
expr():
    climb(1)

climb(least):
    m <- mark()
    prefix()
    while level(here) >= least:
        p <- level(here)
        if here is "is":
            take
            type()
            wrap(m, IsExpr)
        else:
            take
            climb(p + 1)
            wrap(m, BinaryExpr)
```

`prefix` reads one [[operand]] with all that belongs to it. After it stands an operator, or something that ends the expression. If the operator is too weak for this call, the call ends and leaves it to the one that called. If not, `climb` takes it and reads its right side: an expression again, with only *tighter* operators in it. Then the left side, the operator and the right side are wrapped into one node. This node is the left side for the next turn of the loop.

The `+ 1` makes the operators group from the left. The right side of a `-` may have a `*` in it, but no second `-`. That one ends the inner call, and the outer loop finds it with the first difference already wrapped. If the call were `climb(p)`, then `a - b - c` would be `a - (b - c)`.

```exprs-climb | `climb` at work on the first tree at the top. The last column is the list of pieces after each step. A node is in brackets.
3.14 * r * r
```

```exprs-climb | A sum with a product: the inner call has 6 as its least level, so it takes the `*`, and `w` is inside before the sum is wrapped.
total + w * h
```

Each call of `climb` inside another, with no bracket or prefix between the two, has a higher number. So there are never more than seven of them, from `climb(1)` to `climb(7)`, however long the expression is. A sum of a thousand terms is one loop that turns a thousand times. After each operand every open call looks at the operator that comes and decides whether it is its own, which is at most seven comparisons of small numbers.

## The question for a type

`is` has a type on its right side, not an expression. The type is read as far as a type goes: in `x is int | string` the `|` belongs to it.

Then the loop goes on with the same `least`. This has an effect that surprises. In `a is T * b` the type has been read when the `*` comes, and 6 is at least 3. So it is `(a is T) * b`, though `*` binds tighter than `is`. The checker refuses this one, since a `bool` cannot be multiplied. But `x is int |> f` is a program: it hands the answer to `f`.

A `<` directly after the type is part of it, as the start of its arguments. So `x is T < y` is refused, and it is the only one of all pairs of operators that cannot be read.

## Operators before an operand

`-x`, `!done` and `*p` have the operator first. No operand is shared, so there is nothing to compare. The only question is how much of what follows belongs to the operator.

```pseudo | An operand with what stands before it.
prefix():
    m <- mark()
    if here in Prefixed or here is "<-":
        take
        prefix()
        wrap(m, PrefixExpr)
    else if here is "...":
        take
        expr()
        wrap(m, SpreadExpr)
    else if here is "echo" and echoes():
        take
        expr()
        wrap(m, PrefixExpr)
    else if here is "clone" and applies():
        take
        prefix()
        wrap(m, PrefixExpr)
    else if here is 'transmute'
            and casts():
        take
        need "("
        type()
        need ")"
        prefix()
        wrap(m, CastExpr)
    else if here is 'todo' and stands():
        take
        if here is STRING or TEMPLATEHEAD:
            expr()
        wrap(m, TodoExpr)
    else:
        postfix()
```

`Prefixed` is `-`, `+`, `!`, `~`, `^`, `&` and `*`. They call `prefix` for their operand. So they can be repeated, `!!a` and `-*p`, and they take one operand with what is attached to it, but no operator between two: `-a.b(c) * d` is `(-(a.b(c))) * d`. `<-` receives from a channel, in the [[base layer]] only.

`echo` and `...` call `expr`, and take all of the rest: `echo n * 2` prints the product. Both could stand in the middle of an expression, as in `1 + echo n * 2`, and take the rest there too.

`echo`, `clone`, `transmute` and `todo` are also names that a program may use, and `echoes`, `applies`, `casts` and `stands` tell the two apart. They look at the tokens after the word and read nothing. [The page on questions](ahead.md) has them.

{{check exprs-shapes}}
| Input | Read as |
|---|---|
| `a - b - c` | `(a - b) - c` |
| `a \|\| b && c` | `a \|\| (b && c)` |
| `a ?? b \|\| c` | `(a ?? b) \|\| c` |
| `a & b == 0` | `(a & b) == 0` |
| `a + b << c` | `a + (b << c)` |
| `a \| b & c ^ d` | `(a \| (b & c)) ^ d` |
| `a == b < c` | `(a == b) < c` |
| `xs \|> f == n` | `(xs \|> f) == n` |
| `a + b \|> f` | `(a + b) \|> f` |
| `x is A \| B` | `x is A\|B` |
| `x is T * b` | `(x is T) * b` |
| `x is T < b` | refused |
| `a && x is T` | `a && (x is T)` |
| `-a * b` | `(-a) * b` |
| `-a.b(c)` | `-(a.b(c))` |
| `!a?` | `!(a?)` |
| `a - -b` | `a - (-b)` |
| `echo a + b` | `echo (a + b)` |
| `clone a + b` | `(clone a) + b` |
| `transmute(u64) a + b` | `(transmute(u64) a) + b` |
| `a + todo "x" + b` | `a + (todo ("x" + b))` |
| `x => a + b` | `x => (a + b)` |
| `a + x => b * c` | `a + (x => (b * c))` |

## Inside type arguments

In `Array<int, N * 2>` the length is an expression, and it ends at a `>`. The same character is an operator of the level 3. So the switch `args` is on while a constant among type arguments is read. `typeArgs` asks for each argument whether it is a constant, by [[rule 6 => look:6]], and turns the switch on for the call of `expr` that reads it. An argument that is a type is read with the switch as it was. While it is on, only some operators count:

```pseudo | The level of the token at the place t. table(t) is the number of the first table on this page, and 0 for a token that is not in it.
level(t):
    if args is on
            and t not in ArgOperator:
        return 0
    return table(t)
```

`ArgOperator` is `+`, `-`, `*`, `/`, `%`, `<<`, `&`, `&^` and `^`. All comparisons are missing, `>>` because it closes two lists of arguments at once, and `|` because it stands between types there. Round brackets turn the switch off, so `Array<int, (N >> 1) + 1>` is right.

Only `parens`, on the next page, does that. The brackets of a call's arguments, of a list and of an index leave the switch on. `Array<int, len(a >> 1)>` is therefore refused, though its `>>` could mean only one thing. It is a gap in the compiler's parser, and it costs a pair of parentheses.

{{check grammar-parses}}
| Input | |
|---|---|
| `var a: Array<int, N * 2>;` | taken |
| `var a: Array<int, (N >> 1) + 1>;` | taken |
| `var a: Array<int, len((N >> 1))>;` | taken |
| `var a: Array<int, len(N >> 1)>;` | refused |

## Why it is made this way

**One loop and not six procedures.** With a procedure for each level, reading the lone operand `r` goes through six calls that find nothing to do. Of the expressions in the tree {{m exprs.alone}} in 100 have no operator between operands at all. With the loop it is one call and one look in a table, and a new operator is a new row.

**No node before it is known.** The other way to deal with `total` before the `+` is to change the tree later: to take the node of `total` out of where it hangs and hang it below a new one. With the list of pieces nothing that is finished ever changes.

**The levels are the parser's business alone.** Later stages see only the tree. They never compare two levels.
