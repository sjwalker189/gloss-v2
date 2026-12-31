title: A loop over an iterator
tab: Iterator loops
search: How the front end of the Gloss compiler turns the body of a for loop over an iterator into a function that answers whether to go on, and how break, continue, return, ? and jumps to outer loops leave it.
need: Required for iterators, which the standard library uses everywhere.
chapter: 3.8
place: 1

```arms-written | The body of the loop is a function, and the iterator is called with it.
fn f(xs: Iterator<int>) int { for x in xs { if x > 9 { break; } count += x; } return count; }
```

An iterator is no list that a loop could walk along. It is a function that gives values one after the other, and it wants to know from whoever takes them whether to go on. In Gloss's memory it is just that: `Iterator<int>` is `fn(fn(int) bool)`, a function that takes a function. The word for the inner one is *yield*. It is called for each value, and answers `true` for "the next one, please".

So the loop is turned inside out. Its body becomes the function, and the loop is one call of the iterator. This is easy while the body only runs from its start to its end. It is the ways out that need work: a `return` in the body is to leave the function `f`, but there it can only leave the function that the body has become.

| In the body | becomes |
| --- | --- |
| the end, or `continue` | `return true;` |
| `break` | `return false;` |
| `return v;` or a `?` that fails | the value goes into variables outside, a mark too, then `return false;`. After the call, the mark says to return |
| `break` or `continue` of a loop *inside* the body | itself |

A jump to a loop *outside*, `break rows`, is not in the table. [The checker](../stmts/loops.md#a-loop-over-an-iterator) refuses it.

{{check arms-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `writer`, `addLocal`, `useOf`, `begin`, `finish`, `emit`, `scopeAt`, `localOf`, `block` | the writer of a function; its variables by number; lists of statements | [Function bodies](../bodies/statements.md#the-writer) |
| `beginIf`, `endIf`, `values`, `closure`, `defined` | an `if` of the compiler's own; the values of a `return`; a function without a name; the target of a declaration | [Function bodies](../bodies/statements.md) |
| `temp`, `define`, `setTo` | variables that the compiler adds | [Hoisting](../bodies/hoisting.md) |
| `typeOf`, `expr`, `conv` | an expression, its type, and its conversion | [Expressions](../bodies/expressions.md) |
| `callInstance` | a call of a generic function of the prelude | [Calls](../bodies/calls.md) |

{{check arms-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `wants` | a loop over an `Iterator<(K, V)>` with two names, and a `yield ...xs` | the type that the prelude's helper takes, else `none` |
| `returns` | the body of a loop | whether a `return` or a `?` in it leaves the function: one in a function without a name inside does not count |
| `about` | `break`, `continue` | the statement that it leaves or goes on with |
| `params` | a function type | the types of what it takes |

## The call

```pseudo | A loop over an iterator. gives has the types of the values that the iterator gives at a time. A Round is a loop that is a function: the loop, the variables for the results, and the mark.
isIterator(b, s):
    return s.over /= none
        and typeOf(b,
            s.over).core is Signature

iteratorLoop(b, s):
    t <- typeOf(b, s.over).core
    gives <- t.params[0].under.params
    if s.wants /= none:
        gives <- gives[0].under.elems
    vars <- []
    for i in indexes(gives):
        v <- none
        if i < len(s.vars): v <- s.vars[i]
        append v ?? temp(b, gives[i], s)
            to vars
    open <- scopeAt(b, s.pos)
    outer <- begin(b)
    r <- Round(loop: s, results: [],
        done: none)
    if s.body.returns:
        for t in b.results:
            v <- temp(b, t, s)
            define(b, v, none)
            append v to r.results
        r.done <- temp(b, basic("bool"),
            s)
        define(b, r.done, none)
    if s.wants = none:
        over <- expr(b, s.over)
    else:
        over <- callInstance(
            "Gloss_pairs", gives, s.pos,
            [conv(b, s.over, s.wants)])
    each <- roundOf(b, s, vars, r)
    emit(b,
        stmtExpr(x: exprCall(callee: over,
            pos: s.pos, args: [each],
            spread: false, rtype: none)))
    if r.done /= none:
        i <- beginIf(b, s.pos)
        leave(b, s,
            [localOf(b, v)
                for v in r.results])
        endIf(b, i, s.pos,
            localOf(b, r.done), s.end)
    stmts <- finish(b, outer)
    emit(b,
        stmtBlock(block: Block(open: open,
            stmts: stmts,
            close: scopeAt(b, s.end))))
    return none
```

1. Take the types that the yield function gets. The type of the iterator says them.
2. Give each a variable: the loop's, or a temporary if the loop names fewer.
3. If something in the body returns, declare a variable for each result of the function, and one for the mark. They stand before the call and are zero.
4. Call the iterator with the body as a function.
5. If something in the body returns, test the mark, and leave with the results.

All of it is in a block of its own. In the unit nothing is left that is a loop, so a label is not needed, and a `break` that would have needed one is a `return` now.

```arms-change statements | In `loop` of Writing a function body, behind the lines for [a pattern](../arms/patterns.md#for-val).
+     else if isIterator(b, s):
+         iteratorLoop(b, s)
      else if s.over /= none:
          emit(b, rangeLoop(b, s))
```

```arms-change statements | In the same procedure.
-     if s.leftThrough and s.label = none:
+     if s.leftThrough and s.label = none
+             and not isIterator(b, s):
```

### Pairs

An iterator of pairs is one that gives tuples: `Iterator<(string, int)>` gives one value at a time. With two names, `for k, v in m.iter()`, the loop wants two. The prelude has a function for this, `Gloss_pairs`, which takes such an iterator and gives a function whose yield takes two. The loop calls it and goes on as before.

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(xs: Iterator<(string, int)>) { for k, v in xs { count += v + len(k); } }` | `{ Gloss_pairs<string, int>(xs)(fn(k, v) { { count += (v + len(k)); } return true; }); }` |

## The body

```pseudo | The body as a function. r says where a return puts its values.
roundOf(b, s, vars, r):
    f <- writer(s.pos, b.results, b)
    f.void <- b.void
    f.emit <- b.emit
    f.round <- r
    more <- Var(name: "",
        type: basic("bool"))
    for v in vars + [more]: addLocal(f, v)
    outer <- begin(f)
    emit(f,
        stmtBlock(block: block(f,
            s.body)))
    answer(f, s.pos, true)
    stmts <- finish(f, outer)
    b.temps <- f.temps
    t <- "fn("
        + join([v.type.text
            for v in vars], ", ")
                + ") bool"
    return closure(b, f, s.pos, t,
        Body(stmts: stmts,
            end: s.body.end))

answer(b, pos, more):
    emit(b,
        stmtReturn(pos: pos,
            values: [truth(pos, more)]))

truth(pos, v):
    x <- "false"
    if v: x <- "true"
    return exprConst(pos: pos,
        type: basic("bool"), value: x)
```

The new function has a writer of its own, as [every function without a name](../bodies/statements.md#functions-without-a-name). It captures what it uses from outside. Two things are different: `results` are those of the function *around*, since a `return` in the body means that one, and `round` is set, which says that a `return` is not a simple one. The parameters are the loop's variables, and one more for the function's own result.

A function without a name in the body has a writer with `round` none again. Its `return` is its own.

```graph | A loop whose body returns. The function of the body captures the three variables of the function around, and sets them.
f : results r1, r2 / mark done / call of the iterator / if done: return r1, r2
yield : the body of the loop
f -> yield
yield -> f : r1, r2, done
```

```arms-change statements | In `jump` of Writing a function body. `round.loop` is the loop whose body this is.
  jump(b, s):
+     if b.round /= none
+             and s.about = b.round.loop:
+         return answer(b, s.pos,
+             s is ContinueStmt)
      label <- s.label
```

A `break` in a loop inside of the body is about that loop, and stays. A `break` without a label in a `match` in the body is about the loop, and becomes an answer.

## Leaving the function

```pseudo | Leaves the function with values that have their types already, or with expressions.
leave(b, n, xs):
    r <- b.round
    if r = none:
        emit(b,
            stmtReturn(pos: n.pos,
                values: xs))
        return none
    open <- scopeAt(b, n.pos)
    outer <- begin(b)
    for i in indexes(xs):
        setTo(b, r.results[i], n.pos,
            xs[i])
    setTo(b, r.done, n.pos,
        truth(n.pos, true))
    answer(b, n.pos, false)
    stmts <- finish(b, outer)
    emit(b,
        stmtBlock(block: Block(open: open,
            stmts: stmts,
            close: scopeAt(b, n.end))))
    return none

leaveWith(b, n, es):
    r <- b.round
    if r = none:
        return leave(b, n,
            values(b, n.pos, b.results,
                es))
    if len(es) < len(b.results):
        vs <- [temp(b, t, n)
            for t in b.results]
        xs <- values(b, n.pos, b.results,
            es)
        emit(b,
            stmtAssign(pos: n.pos,
                to: [defined(b, v)
                    for v in vs],
                        values: xs))
        return leave(b, n,
            [localOf(b, v) for v in vs])
    xs <- []
    for i in indexes(es):
        useOf(b, r.results[i])
        append conv(b, es[i],
            b.results[i]) to xs
    return leave(b, n, xs)
```

`leave` is what every way out of a function now goes through:

1. Without a `round` it is a `return`.
2. Else each value goes to its variable outside, the mark is set, and the answer is `false`. The iterator then has nothing more to do and returns. Behind the call the mark is found, and the loop leaves with the values.

Step 2 may happen in a loop in a loop. The outer loop's writer has a `round` too, so its `leave` does the same once more, one level further out.

If the function has several results, all expressions are worked out before the first variable is set, as far as one can see the difference: when one call gives them all, `return two();`, they need variables in between. In `leaveWith` the variables outside are used once before the values are converted. This only fixes the order in which they are captured, and the unit has the captured variables in that order.

```arms-change statements | In `returnStmt` of Writing a function body.
      if b.void and s.values = []:
-         emit(b, stmtReturn(pos: s.pos,
-             values: [zero(basic("void"),
+         leave(b, s, [zero(basic("void"),
-                 s.pos)]))
+             s.pos)])
+     else: leaveWith(b, s, s.values)
-     else:
-         emit(b, stmtReturn(pos: s.pos,
-             values: values(b, s.pos,
-                 b.results, s.values)))
```

```arms-change hoisting | In `try` of Hoisting. A `?` in the body leaves in the same way.
+     leave(b, n, failure(b, n, bad))
-     emit(b, stmtReturn(pos: n.pos,
-         values: failure(b, n, bad)))
```

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(xs: Iterator<int>) int { for x in xs { if x > 9 { return x; } } return 0; }` | `{ var .t1: int; var .t2: bool; xs(fn(x) { { if (x > 9) { { .t1 = x; .t2 = true; return false; } } } return true; }); if .t2 { return .t1; } } return 0;` |
| `fn f(xs: Iterator<int>) ?int { for x in xs { count += ask(x)?; } return None; }` | `{ var .t1: Option<int>; var .t2: bool; xs(fn(x) { { var .t3 = count; var .t4: int; var .t5 = ask(x); if (.t5._tag == 0) { { .t1 = Option<int>{2: 0}; .t2 = true; return false; } } .t4 = .t5._0; count = (.t3 + .t4); } return true; }); if .t2 { return .t1; } } return Option<int>{2: 0};` |
| `fn f(xs: Iterator<int>) int { for x in xs { for y in xs { if x == y { return x; } } } return 0; }` | `{ var .t1: int; var .t2: bool; xs(fn(x) { { { var .t3: int; var .t4: bool; xs(fn(y) { { if (x == y) { { .t3 = x; .t4 = true; return false; } } } return true; }); if .t4 { { .t1 = .t3; .t2 = true; return false; } } } } return true; }); if .t2 { return .t1; } } return 0;` |

## If the iterator does not listen

An iterator that calls the function again after it has answered `false` would run the body of a loop that is over. Such a program could print after its `break`. Languages where anyone can write the iterator by hand must guard against it: a variable holds the state of the loop, and each call of the body tests it.

Gloss does not, because `Iterator<T>` is opaque. Only a [generator](generators.md) makes one, and there the compiler puts a test behind each `yield`. The checker also lets a loop go through a plain function of the form `fn(fn(int) bool)`. With one of those it is the duty of whoever writes it to stop, and nobody notices if it does not.

## Why so

**Why not a loop that asks for the next value?** Then the iterator would be an object with a state, and for a walk over a tree the state is a stack that the programmer has to keep. As a function that is given a function, the walk is two calls of itself. The price is the work on this page.

**What does it cost to run?** As written, a call for each value through a pointer, and the captured variables in memory. The back end [[puts the functions in line => 3.25]] where it can. After that the loop over a list's iterator is a loop again.

## Cost

One more function in the unit for each loop, and all variables that the body uses become captured ones. The compiler finds `returns` when it checks the loop.

## What can wait

`return` out of the body, for a first program. Then `round` is not needed, and only `break` and `continue` answer. The pairs can wait for `Gloss_pairs`.

## How to test your own

For each way out, count what ran: write a generator that prints before and behind each `yield`, and a loop over it with one way out, then two loops inside of each other, with the way out in the inner one and in a `match`. Give the function no result, one, two, and a `Result` that a `?` fills. Then compare with the same loop over a list, which must print the same.

{{check arms-planted}}
| Mistake |
| --- |
| the body does not ask for another value |
| a loop that nothing returns from has a mark |
| a return in a loop in a loop leaves only the inner one |
| the mark is not set |
| results that one call gives are set one by one |

One mistake of Gloss's own compiler belongs here:

{{check arms-faults}}
| Mistake of the compiler | Program | What happens |
| --- | --- | --- |
| a loop with one name over a function whose yield takes two different types | `for k in q { }`, with a `q` of the type `fn(fn(int, string) bool)` | an internal error |
