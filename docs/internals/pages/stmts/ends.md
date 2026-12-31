title: Where a body does not reach its end
tab: Reaching the end
chapter: 2.13
place: 3
need: Required. A function that ends without its result gives something that nobody has set, such as a pointer that is `nil`.
search: When the end of a function's body cannot be reached, decided from the syntax tree: return, if with else, match, loops without a condition, break that leaves a loop from inside an operand, labels, panic, todo and os.exit. With pseudocode, a table of cases, and a test by running programs made at random.

```graph right | `loop { if c { break; } save(); }`. The way out of the loop decides whether the end is reached. Without the `break` nothing would lead there.
loop -> test
test -> leave : c is true
test -> save : c is false
save -> loop
*leave : break
leave -> end
end : the end of the body
```

`fn sign(n: int) int { if n < 0 { return -1; } else { return 1; } }` is right, although nothing follows the `if`. Its end is not reached. In `fn first(xs: List<int>) int { for x in xs { return x; } }` the end is reached whenever the list is empty, and then there is no result. The checker has to tell the two apart, and it is asked four times:

| Who asks | What for |
| --- | --- |
| the end of [a function with a result](functions.md#around-the-body) | "missing return" |
| [a block that needs a value](values.md#a-branch) and has none | it may leave instead |
| [a test](narrowing.md#an-if), `if p == None { return; }` | after it `p` is there |
| [definite assignment](assigned.md) | behind a `return` everything counts as assigned |

A wrong "it is not reached" is dangerous in all four. The function returns a pointer that nobody has set, or a test counts that was never passed. A wrong "it is reached" only refuses a program. So the rule may be cautious, and must never guess.

## The rule

The answer comes from the form of the statements. No condition is evaluated: `for true { }` counts as a loop that may end. Only the last statement of a block counts, though nothing behind a `return` is reached either: `return 1; save();` has a "missing return". A program with something behind its `return` is mostly a mistake.

```pseudo | ends says that what follows the statement n, or the block n, is not reached. leaves says so too if n ends with a break or a continue.
ends(n):
    return goes(n, false)

leaves(n):
    return goes(n, true)

goes(n, jumps):
    if n is ReturnStmt: return true
    if n is BreakStmt or ContinueStmt:
        return jumps
    if n is Block or CaseClause:
        return n.stmts /= []
            and goes(n.stmts[
                len(n.stmts) - 1], jumps)
    if n is UnsafeStmt:
        return goes(n.body, jumps)
    if n is IfStmt:
        o <- n.elseIf ?? n.elseBlock
        return o /= none
            and goes(n.then, jumps)
            and goes(o, jumps)
    if n is ForStmt:
        return endless(n)
            and not leftBy(n, n)
    if n is LabeledStmt:
        return goes(n.stmt, jumps)
            and not leftBy(n, n)
    if n is ExprStmt:
        return goes(n.expr, jumps)
    if n is StmtExpr:
        return goes(n.stmt, jumps)
    if n is SelectStmt:
        return all(goes(c, jumps)
                for c in n.cases)
            and not leftBy(n, n)
    if n is MatchExpr:
        return n.arms /= []
            and all(goes(a.body, jumps)
                for a in n.arms)
    return stops(n)

endless(s):
    return not s.isRange
        and not isForVal(s)
        and s.condition = none
```

`n.stmts` are the statements of a block, and of a case of a `select` too. An arm's `body` is an expression or a statement. A `match` always runs one of its arms, for [[it must have one for each value => 2.15]], so it needs no arm `_` here.

```pseudo | Whether the expression e is a call, or a pipeline, that never comes back.
stops(e):
    if e is TodoExpr: return true
    f <- e
    if e is BinaryExpr
            and code(e.op) = "|>":
        f <- e.rhs
    if f is CallExpr: f <- f.callee
    else if f = e: return false
    f <- unparen(f)
    if f is FieldExpr
            and f.base is NameExpr:
        p <- findName(f.base)
        return p is PkgName
            and p.imported.path
                = "gloss/std/os"
            and code(f.field)
                in ["exit", "fail"]
    if f is not NameExpr: return false
    o <- findName(f)
    if o is Builtin:
        return o.name = "panic"
    return o is Func
        and current.path = "runtime"
        and o.pkg = current
        and o.name in
            ["throw", "fatal"]
```

It is the object that counts and not the text. A program may have a `panic` of its own, or a function `todos`. A function of the program that ends in a `panic` itself is not known to do so: that is no part of its type.

One way out goes past every rule. A `defer` with a `recover()` ends a panic, and then the function returns, though its end was not reached and nobody gave a result: `fn f() *N { defer { _ = recover(); } panic("x"); }`. Which calls can panic nobody can say, so this is no question for the checker. The function that was generated has to panic again at that place if its result has no zero value.

## Out of a loop

A loop without a condition goes on until a `return`, a `panic` or a `break`. The `break` may stand anywhere in it:

```pseudo | Whether a break in n ends s, a loop or a statement with a label. aim gives the statement that the break b ends; at is where the search has come to.
leftBy(n, s):
    if apart(n): return false
    if n is BreakStmt
            and aim(n, n) = s:
        return true
    return any(leftBy(c, s)
        for c in n.children)

aim(b, at):
    up <- at.parent
    if up = none or apart(at):
        return none
    if b.label = none and up is ForStmt
            and at is Block:
        return up
    if b.label = none
            and up is SelectStmt:
        return up
    if b.label /= none
            and up is LabeledStmt
            and up.label = b.label:
        return up
    return aim(b, up)
```

[`apart(n)`](loops.md#break-and-continue) is true for a function and for the block of a `defer`. `leftBy` goes into every other node, expressions included. An `if`, a `match` and a block can be operands, so a `break` may stand to the right of a `val y =` or in an argument. A `select`, which only the packages that make tasks have, catches a `break` as a loop does. Its `cases` are `CaseClause`s with statements.

{{check stmts-ends}}
| The body of a function with the result `int` | Its end is | Why |
| --- | --- | --- |
| `return 1;` | not reached | |
| `if c { return 1; }` | reached | there is no else |
| `if c { return 1; } else { return 2; }` | not reached | |
| `match n { 1 => { return 1; }, _ => { return 2; } }` | not reached | |
| `match n { 1 => { return 1; }, _ => save() }` | reached | |
| `match n { 1 => { return 1; }, _ => panic("x") }` | not reached | |
| `match n { 1 => { return 1; }, _ => os.exit(1) }` | not reached | |
| `for { save(); }` | not reached | |
| `for true { save(); }` | reached | no condition is evaluated |
| `for x in xs { return x; }` | reached | `xs` may be empty |
| `for val Some(x) = best { return x; }` | reached | the pattern is a condition |
| `for { if c { break; } }` | reached | |
| `for { for { break; } }` | not reached | the `break` ends the inner loop |
| `for { match n { 1 => break, _ => {} } }` | reached | a `match` catches nothing |
| `for { val y = if c { break; } else { 3 }; _ = y; }` | reached | the `break` is in an operand |
| `for { val y = match n { 9 => break, _ => 3 }; _ = y; }` | reached | |
| `for { L: { if c { break; } } }` | reached | a label catches only its own `break L` |
| `for { L: { if c { break L; } } }` | not reached | |
| `L: for { for { break L; } }` | reached | |
| `L: { if c { break L; } return 1; }` | reached | |
| `for { defer { for { break; } } }` | not reached | |
| `for { defer print(if c { break; } else { n }); }` | reached | the argument is evaluated in the loop |
| `for { xs.forEach(x => { for { break; } }); }` | not reached | |
| `panic("no");` | not reached | |
| `todo "later";` | not reached | |
| `os.exit(1);` | not reached | |
| `todos(n);` | reached | |
| `val panic = (s: string) => save(); panic("x");` | reached | this `panic` is a variable |
| `return 1; save();` | reached | only the last statement counts |
| `if c { return 1; } else { return 2; } save();` | reached | |

## Why so

One could follow the conditions. Then `for true` would be endless, and `if n > 0 { … } else if n <= 0 { … }` would need no else. But whoever reads the program would have to follow them too, and a change of a constant far away would make a function wrong. The rule here can be applied by eye.

The answer could also come from the back end, which has [[a graph of blocks => 4.1]] and knows exactly what is reached. It comes too late: only after all [[narrowing => 2.16]], which needs the answer, and after [[inlining => 3.25]] and folding of constants, so that it would change with the version of the compiler.

## Cost

`goes` looks at the last statement of each block and all arms: at each level once. `leftBy` walks through the whole loop. A body of loops inside loops, each the last statement of the other, is walked through once for each level. The compiler accepts that.

## How to test your own

Compare the table first. Then make bodies at random, out of `if`, `match`, `for`, labels, `break` and `return`, with blocks as operands, and with conditions that are taken from a list of random bits. Give each function a result that cannot be there by accident, and run what your rule accepts with many lists. The site's check makes 1,500 functions so and runs the 400 or so that are accepted. Then leave out one line of your rule at a time, the condition `isForVal` first: functions that return nothing have to appear, or the bodies are too simple.

These are the programs with which the compiler itself was caught once, each by one line of the rule that it did not have. The first three returned a 0 that nobody had written:

{{check stmts-says}}
| Program | What the checker says |
| --- | --- |
| `fn next() ?int { None } fn f() int { for val Some(x) = next() { return x; } }` | `missing return` |
| `fn f(c: bool) int { for { val y = if c { break; } else { 3 }; _ = y; } }` | `missing return` |
| `fn f(n: int) int { for { val y = match n { 9 => break, _ => 3 }; _ = y; } }` | `missing return` |
| `fn f(c: bool) int { for { L: { if c { break; } } } }` | `missing return` |
| `fn todos(n: int) {} fn f(n: int) int { todos(n); }` | `missing return` |
| `fn f() int { val panic = (s: string) => {}; panic("x"); }` | `missing return` |
| `struct O { n: int } impl O { fn exit(self, n: int) {} } fn f() int { val os = O(n: 1); os.exit(1); }` | `missing return` |
