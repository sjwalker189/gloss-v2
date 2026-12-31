title: The body of a generator
tab: Writing generators
search: How the front end of the Gloss compiler writes a function with yield into the unit: a function that returns a function, a call of the yield function with a test behind it, yield of all values of a list or an iterator, and why no task or saved state is needed.
need: Required for iterators.
chapter: 3.8
place: 2

```arms-written | A generator, and what is in the unit.
fn f(n: int) Iterator<int> { var i = 0; for i < n { yield i; i++; } }
```

A generator reads as if it stopped at each `yield` and went on when the next value is wanted. Nothing stops. Its body becomes a function that is given the body of [somebody's loop](iterators.md) as `yield`, and calls it for each value. While the loop's body runs, the generator waits as every caller does, with its variables on the same stack.

`f` itself does only one thing: it makes this function and returns it. So `f(3)` runs none of the generator's body, and every loop over the result runs it from the start.

{{check arms-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `writer`, `addLocal`, `localOf`, `bodyStmts`, `beginIf`, `endIf`, `closure` | the writer of a function without a name, its variables, the statements of a block, and an `if` | [Function bodies](../bodies/statements.md) |
| `as`, `conv` | conversions | [Expressions](../bodies/expressions.md) |
| `callInstance` | a call of a function of the prelude with type arguments | [Calls](../bodies/calls.md) |
| `leave` | a way out of a function | [A loop over an iterator](iterators.md#leaving-the-function) |

{{check arms-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `yields` | a block | whether it is the body of a function and has a `yield`, functions inside apart |
| `all`, `helper` | a `yield` | the `xs` of `yield ...xs`, else `none`; and which function of the prelude goes through it |

`values` of a `yield` are the expressions behind it. There is one, or two if the result of the generator is a function type whose yield function takes two.

## The function in the function

```pseudo | What stands in the unit for the body n of a generator: one return.
generator(b, n):
    t <- b.results[0]
    v <- Var(name: "yield",
        type: t.under.params[0])
    f <- writer(n.pos, [], b)
    f.yielder <- v
    addLocal(f, v)
    stmts <- bodyStmts(f, n)
    x <- closure(b, f, n.pos,
        "fn(" + v.type.text + ")",
        Body(stmts: stmts, end: n.end))
    x <- as(b, n.pos, t.under, x, t)
    return [stmtReturn(pos: n.pos,
        values: [x])]
```

```arms-change statements | In `bodyStmts` of Writing a function body. When the inner body is written, `yielder` is set, and the block is taken as it is.
  bodyStmts(b, n):
+     if n.yields and b.yielder = none:
+         return generator(b, n)
```

The writer's `yielder` is the variable `yield`. It has no place in the source, so its declaration gets the place of the body. No name of the program can be the same, since `yield` is a [reserved word](../lexer-names.md). A loop over an iterator in a generator has a writer of its own, and takes `yielder` over: a `yield` in its body calls the generator's.

The function has the type `fn(fn(int) bool)` and the result is an `Iterator<int>`. In memory these are the same. The conversion is there because the types are two, and one is opaque. A function whose result is written as `fn(fn(int) bool)` is a generator too, and gets none.

## yield

```pseudo | A value is given, and if no more is wanted, the generator ends.
yieldStmt(b, s):
    gives <- b.yielder.type.under.params
    if s.all /= none:
        x <- callInstance(s.helper, gives,
            s.pos,
            [conv(b, s.all, s.wants),
                localOf(b, b.yielder)])
    else:
        to <- localOf(b, b.yielder)
        xs <- [conv(b, s.values[i],
            gives[i])
                for i in indexes(gives)]
        x <- exprCall(callee: to,
            pos: s.pos, args: xs,
            spread: false, rtype: none)
    i <- beginIf(b, s.pos)
    leave(b, s, [])
    endIf(b, i, s.pos,
        exprUnaryOp(op: "ONOT",
            pos: s.pos, x: x), s.end)
    return none
```

```arms-change statements | In `stmt` of Writing a function body.
+     else if s is YieldStmt:
+         yieldStmt(b, s)
      else if s is IfStmt:
          if s.pattern /= none:
```

`yield v;` is `if !yield(v) { return; }`. This test is what a loop [relies on](iterators.md#if-the-iterator-does-not-listen): when its body has answered `false`, it is not called again.

The `return` goes through `leave`. If the `yield` is in the body of a loop over another iterator, the generator has to end that loop first. The answer `false` goes from loop to loop, inwards out:

```arms-written | A generator that goes through another. The test behind yield answers the inner iterator, and the mark ends the generator.
fn f(xs: Iterator<int>) Iterator<int> { for x in xs { if x > 0 { yield x; } } }
```

`yield ...xs` does not write a loop. The prelude has two functions that go through a list or an iterator and give each value to a yield function, and answer whether all were wanted. In the unit that is one call and the same test:

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(xs: List<int>, n: int) Iterator<int> { yield ...xs; if n > 0 { yield ...f(xs, n - 1); } }` | `return ‹Iterator<int>›(fn(yield) { if !Gloss_yieldList<int>(xs, yield) { return; } if (n > 0) { if !Gloss_yieldAll<int>(f(xs, (n - 1)), yield) { return; } } });` |
| `fn f(n: int) Iterator<int> { yield 1; if n > 0 { return; } yield 2; }` | `return ‹Iterator<int>›(fn(yield) { if !yield(1) { return; } if (n > 0) { return; } if !yield(2) { return; } });` |

A generator that yields all of itself, as in the first row, has one call of `Gloss_yieldAll` on the stack for each level. A walk over a tree does the same, and its depth is that of the tree.

A `return;` in a generator is a `return` of the inner function. It has no value: `results` of that writer is empty.

## Why so

**Why not a task or a state machine?** Other languages turn a generator into an object that remembers at which `yield` it is, with all variables as fields. Then the user can take one value now and one later. Here the values are pushed, and nobody can hold a half-finished generator. In return there is no object to allocate, a `defer` works, and once the back end has put both functions in line, a loop over a generator is an ordinary loop.

**What if someone wants to take values one at a time**, as a merge of two iterators does? That needs two stacks, so it is made of tasks, in a library.

## Cost

One function more in the unit, and a call with a test for each value. The variables and parameters of the generator are captured by the inner function, since the call of the outer one is over before the first value.

## What can wait

`yield ...xs` can be written as the loop `for x in xs { yield x; }`, which gives the same values.

## How to test your own

A loop that takes *k* values of a generator with *n*, for all *k* from 0 to *n* + 1, and prints from both. Behind the last value taken nothing of the generator may run but its `defer`s. Then the same with a `yield` in one, two and three loops, over lists and over iterators, and with `yield ...xs` at each place.

{{check arms-planted}}
| Mistake |
| --- |
| yield does not look at the answer |
| the function in a generator is a generator again |
| a loop in a generator forgets where to yield |
