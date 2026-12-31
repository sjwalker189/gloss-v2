title: What a test shows
tab: Narrowing by tests
chapter: 2.16
place: 1
need: Required. Without it a pointer that may be absent has to be taken out by hand at each use, and std does not compile.
search: Narrowing in Gloss: how p != None makes a ?*T a *T and x is T makes a union its member, where the checker applies it, in the block of an if, after an if that leaves, in loops and to the right of && and ||, and everything that ends it, assignments, calls, loops, closures and pointers. With pseudocode, soundness, and a test by running programs.

```stmts-paths | A walk along a list. The last column has the paths that are known to hold a pointer before each statement.
fn sum(first: ?*Node) int { var p = first; var n = 0; for p != None { n += p.v; p = p.next; } if p == None { return n; } return p.v; }
```

`?*Node` is a pointer that may be absent. `p.v` is refused for it, since there may be no node. In the body of `for p != None` it is allowed, and nothing has to be unpacked. Between the test and the use the checker has to be sure that `p` is still what it was. After `p = p.next` it knows nothing again.

This is **[[narrowing]]**: a test says something about a variable, and as long as that is certain, the variable has a smaller type. A mistake here lets a program follow a pointer that is `nil`. So the rule for what *ends* it is longer than that for what begins it.

## Paths

What is narrowed is a **path**: the name of a variable, or a variable and fields, `self.next` or `a.b.c`. An element `xs[i]` is none, and neither is `f().x`. The checker keeps a list of them, `here.paths`, with a record for each:

| Field of a `Path` | What it holds |
| --- | --- |
| `key` | the path as text, without parentheses: `self.next` |
| `root` | the object of the first name |
| `type` | the `*T` that the path has while it is narrowed, or the type of [an arm](#arms-blocks-and-labels) |
| `copy` | false. It is true for what `x is T` shows, which is [another matter](#a-member-of-a-union) |

`root` is there for shadowing. If another `p` is declared further inside, then `p` there is another variable, and the entry does not fit. So `key` and `root` together say which path is meant.

```pseudo | The narrowed type of the node e, or none. path(e) is the text of a name or of fields of one, and root(e) the name in it.
narrowed(e):
    if e is not NameExpr
            and e is not FieldExpr
            or stored(e)
            or pointedTo(e)
            or testedAgain(e):
        return none
    o <- findName(root(e))
    p <- first(q for q in here.paths
        if q.key = path(e)
            and q.root = o
            and not q.copy)
    if p = none: return none
    return p.type

pointedTo(e):
    up <- e.parent
    if up is ParenExpr:
        return pointedTo(up)
    return up is PrefixExpr
        and up.op = "&"

testedAgain(e):
    up <- e.parent
    if up is ParenExpr:
        return testedAgain(up)
    if up is Arg:
        c <- up.parent.parent
        return c is CallExpr
            and code(c.callee) = "typeof"
    return up is BinaryExpr
        and up.op in ["==", "!="]
        and (code(up.lhs) = "None"
            or code(up.rhs) = "None")
```

[Every expression](../operands/modes.md#down-and-up) asks this. `stored(e)` is true for the left side of the assignment that is looked at: in `p = None` the variable itself is meant, with its own type. So it is behind `&`, and parentheses change nothing there. If `&(p)` were a `**T`, a `None` stored in `p` later would make it a pointer to `nil`. The third exception is a second test. In `if p != None { if p != None { } }` a `*T` could not be compared with `None`, nor could `typeof(p.x)` be asked again in an arm, and a test that is needless is no mistake. The path may be known because of a line far above.

A narrowed name is not only for the reader. The back end needs no test for a `*T`, and a `?*T` is [[a pointer that may be 0 => 3.13]], so nothing has to be copied. The checker writes down the node with its older type, and [[the writer of the unit => 3.5]] reads the variable and changes the type.

## A list that walks

`here.paths` is what is known at the place where the walk is. It goes through the function with the walk, statement by statement and operand by operand, in the order in which they run. A test adds to it. An assignment or a call takes away.

Where a way forks, each branch begins with the list of the fork. Where ways meet, only what all of them have is left. And a way that never arrives, for it ends in a `return`, takes no part. That is the whole idea, and everything below only says where ways fork and meet.

```pseudo | What two ways have in common, where none is a way that nobody comes along. behind gives the list behind the statement, the block or the arm n, which has just been looked at.
common(a, b):
    if a = none: return b
    if b = none: return a
    return [p for p in a if has(b, p)]

has(ps, p):
    return any(q.key = p.key
            and q.root = p.root
            and q.copy = p.copy
            and identical(q.type,
                p.type)
        for q in ps)

adding(ps, p):
    if p = none or has(ps, p):
        return ps
    return ps + [p]

behind(n):
    if leaves(n): return none
    return here.paths
```

`leaves` is [the question whether the end of `n` is reached](ends.md#the-rule), where a `break` counts as leaving. In code that nobody reaches the list may be anything, since nothing there runs.

A list is never changed in place: `here.paths <- ...` always gives a new one, and a fork can keep the old one.

## What a test shows

```pseudo | What is known if the condition c is true, and if it is false. c has just been looked at. here.ways is what logic, below, has left there for the last && or ||.
ways(c):
    now <- here.paths
    if c is ParenExpr:
        return ways(c.inner)
    if c is PrefixExpr and c.op = "!":
        w <- ways(c.operand)
        return [w[1], w[0]]
    if here.ways /= none
            and here.ways[0] = c:
        return here.ways[1]
    if c is IsExpr:
        return [adding(now,
            memberOf(c)), now]
    if c is not BinaryExpr
            or c.op not in
                ["==", "!="]:
        return [now, now]
    there <- now
    if code(c.rhs) = "None":
        there <- adding(now,
            pathOf(c.lhs))
    else if code(c.lhs) = "None":
        there <- adding(now,
            pathOf(c.rhs))
    if c.op = "!=": return [there, now]
    return [now, there]

pathOf(e):
    k <- path(e)
    if k = none: return none
    t <- optionPointer(typed(e))
    o <- findName(root(e))
    if t = none or o = none:
        return none
    return Path(key: k, root: o,
        type: t, copy: false)
```

No other form of a condition shows anything: a `bool` that was worked out before from the same test does not.

The right side of `a && b` runs only if `a` was true, and that of `a || b` only if it was false. So the right side begins with one of the two lists of the left one. After `a && b` is true, both have run. If it is false, either `a` was false, or `b` was: two ways that meet. In [`logic(e)`](../operands/operators.md#and) these lines stand in place of the one that looks at the right side:

```stmts-part | In `logic(e)`, in place of `y <- valued(e.rhs, b)`.
    w <- ways(e.lhs)
    run <- w[0]
    skip <- w[1]
    if e.op = "||":
        run <- w[1]
        skip <- w[0]
    enter()
    if e.op = "&&":
        members <- lasting(
            membersOf(e.lhs), run)
        for p in members:
            smaller(p[0], p[1])
    here.paths <- run
    y <- valued(e.rhs, b)
    v <- ways(e.rhs)
    leave()
    if e.op = "&&":
        v <- [v[0], common(skip, v[1])]
    else:
        v <- [common(skip, v[0]), v[1]]
    here.paths <- common(v[0], v[1])
    here.ways <- [e, v]
```

`a != None && b != None` shows both, if it is true. If it is false, one of the two is absent and nobody knows which. With `||` and `==` it is the other way round. In `p != None && { p = None; true }` the right side takes away what the left one has shown, and in `c() && a.next != None` the call comes first and does no harm. No rule is needed for either: the list has gone through them in this order.

## An if

```pseudo | if a; c { } else { }.
branch(s, t):
    enter()
    if s.init /= none:
        if s.init is DeclareStmt and
                mayFail(s.init.pattern):
            error(s.init, "no test")
        statement(s.init, none)
    else if clause(s, 0) /= none:
        expr(clause(s, 0), none)
    enter()
    c <- s.condition
    if s.binding /= none:
        declare(s.binding, c = none)
    else if c = none:
        error(s, "no condition")
    w <- [here.paths, here.paths]
    members <- []
    if c /= none:
        truth(c, "if")
        w <- ways(c)
        members <- lasting(
            membersOf(c), w[0])
    enter()
    for p in members:
        smaller(p[0], p[1])
    here.paths <- w[0]
    valueBlock(s.then, t)
    out <- behind(s.then)
    leave()
    if s.binding /= none
            and c = none:
        leave()
        enter()
    here.paths <- w[1]
    if s.elseIf /= none:
        branch(s.elseIf, t)
        out <- common(out,
            behind(s.elseIf))
    else if s.elseBlock /= none:
        valueBlock(s.elseBlock, t)
        out <- common(out,
            behind(s.elseBlock))
    else:
        lastIf(s, t)
        out <- common(out, here.paths)
    leave()
    leave()
    if out /= none: here.paths <- out
```

A name of the head is in scope in the condition and in all branches. The names of `if val P = v` hold in the first block only, for where the pattern does not match they are bound to nothing. `if val Some(x) = v; c { }` is refused: with a `;` the declaration comes first and is no test, so it cannot have [[a pattern that may fail => 2.15]].

`if p == None { return; }` is a guard: whoever gets past it has a `p`. No rule says so here. The block ends in a `return`, so `behind` gives `none` for it. What is left is the other way, on which `p == None` was false. It is the same with `if p != None { … } else { return; }`, and with `if p == None { p = &spare; }`, if that is followed by one more test only.

A guard may stand where control can go around it: `if b { save(); } else if p == None { return; }`. Then the ways past `b` and past `p == None` meet behind the whole, and the first does not have `p`. The same holds for a guard in an arm of a `match`.

## Arms, blocks and labels

The arms of a `match` are a fork with many ways. [`matched`](values.md#a-match) begins each with what is known where its turn comes: the guards of the arms before it have run, and were false. Behind the `match` all arms meet.

An arm of `match typeof(p.x)` that names one type adds to that, if `p.x` is a union: in `*Pen => p.x.ink` the path has the type `*Pen`. The unit then reads that member of the union and tests nothing, so all that ends a test of a `?*T` has to end this too.

```pseudo | The path x in s, which is typeof(x), with the type that the arm a gives it, or none. onlyType(a) is the one type that the arm names, or none.
armPath(s, a):
    if s is not CallExpr
            or code(s.callee) /= "typeof":
        return none
    x <- s.args[0].value
    t <- onlyType(a)
    if t = none or path(x) = none
            or x is not FieldExpr
            or under(typed(x))
                is not Union:
        return none
    return Path(key: path(x),
        root: findName(root(x)),
        type: t, copy: false)
```

What stands in an operand may be skipped, on the right of `??` for example. So a block, an `if`, a `match` or a `loop` in an expression may take away from the list and not add to it. [`ofBlock`](values.md#an-if-a-block-or-a-loop-in-an-expression) and `matched` see to that with a `common` of the lists before and behind.

A `break` jumps, and takes the list along to where it goes. For this there is one more record, a `Way`, for each loop and each statement with a label that the walk is in, in the list `here.jumps`:

| Field of a `Way` | What it holds |
| --- | --- |
| `at` | the node: a `ForStmt`, a `LabeledStmt` or a `SelectStmt` |
| `out` | what all ways out have in common so far, or `none` if there was none yet |
| `again` | the same for the ways that lead to the next turn |

```pseudo | The record for the statement s, and the end of it. carried is called after a break or a continue has been looked at.
wayOut(s, out):
    w <- Way(at: s, out: out,
        again: none)
    here.jumps <- here.jumps + [w]
    return w

wayEnds():
    here.jumps <- here.jumps[
        :len(here.jumps) - 1]

carried(b):
    at <- aim(b, b)
    if b is ContinueStmt
            and at is LabeledStmt:
        at <- at.stmt
    w <- first(w for w in here.jumps
        if w.at = at)
    if w = none: return none
    if b is BreakStmt:
        w.out <- common(w.out,
            here.paths)
    else:
        w.again <- common(w.again,
            here.paths)
```

[`aim`](ends.md#out-of-a-loop) gives the statement that a jump goes to. In `L: if p == None { break L; }` the `break` arrives behind the `if` as well, without a `p`, so this is no guard. [`labelled`](loops.md#break-and-continue) and [`loop`](loops.md#the-forms) make the records and use them.

## What a checker says

What ends the knowledge of a path is a page of its own: [an assignment, a call, a loop, a function that runs later](losing.md). Some rows need it:

{{check stmts-says}}
| In a function, `near` a parameter of the type `?*Pen` | What the checker says |
| --- | --- |
| `if near != None { near.ink = 1; }` | accepted |
| `near.ink = 1;` | `near.ink undefined (type Option<*Pen> has no field or method ink): near may be None; test it first (if near != None { ... }), or unwrap it` |
| `if near == None { return absent(); } near.ink = 1;` | accepted |
| `if near == None { save(); } near.ink = 1;` | `near.ink undefined …` |
| `if near == None \|\| c { return absent(); } near.ink = 1;` | accepted |
| `if near != None && near.ink > 1 { save(); }` | accepted |
| `val f = () => near.ink; if near != None { _ = f; }` | `near.ink undefined …` |
| `if near != None && near.next != None { near.next.ink = 1; }` | accepted |
| `if near != None && near.next != None { save(); near.next.ink = 1; }` | `near.next.ink undefined …` |
| `var p = near; if p != None { save(); p.ink = 1; p = p.next; }` | accepted |
| `var p = near; if p == None { return absent(); } for c { p.ink = 1; p = None; }` | `p.ink undefined …` |
| `for var p = near; p != None; p = p.next { save(); }` | accepted |
| `for c { if near == None { continue; } near.ink = 1; }` | accepted |

## A member of a union

`x is int` shows something else. `x` has the type `int | string`, and a value of it is larger than an `int`: it has [[a word that says which it is => 3.14]]. The same memory cannot be read with a smaller type. So the narrowed `x` is another variable. At the beginning of the block the `int` is taken out of the union and copied into it.

```pseudo | The names that the condition c shows to be a member of their union, if it is true, each with the type. lasting leaves those of which the list ps still knows it.
membersOf(c):
    if c is ParenExpr:
        return membersOf(c.inner)
    if c is BinaryExpr and c.op = "&&":
        return membersOf(c.lhs)
            + membersOf(c.rhs)
    if memberOf(c) /= none:
        return [[code(c.value),
            typeOf(c.typ)]]
    return []

memberOf(c):
    if c is not IsExpr
            or c.value is not NameExpr
            or code(c.typ) = "nil":
        return none
    o <- findName(c.value)
    if o = none: return none
    return Path(key: code(c.value),
        root: o, type: typeOf(c.typ),
        copy: true)

lasting(ms, ps):
    return [m for m in ms
        if any(p.copy and p.key = m[0]
                and identical(p.type,
                    m[1])
            for p in ps)]
```

Between the test and the copy something may still happen: `if u is int && change() { … }`, and `change` puts a `string` into `u`. The copy would be made of a value that is no `int` any more. So `ways` puts the test on [the list](#a-list-that-walks) as well, as a `Path` with `copy`, and what ends other paths ends it. The copy is made only if it is still there: that is `lasting`. Nothing else asks for these entries.

`smaller(name, t)` enters a variable `name` with the type `t` into the innermost scope. Its `copyOf` is the older one. The checker writes the new object down with the node of the `if` or the `&&` that made it, in the table [[`implicits` => 2.18]]. In an arm of a `match` a type does the same for the name behind `match`: [[2.15]].

Once the copy is made, nothing has to end this kind of narrowing. What other code does to the older variable does not reach the copy. It goes the other way too: an assignment in the block would change the copy, and behind the block the older value would be back. Whoever writes `u = 5` does not expect that. So [an assignment is refused](../operands/changing.md#a-copy-that-a-test-has-made), and with it all else that could change the copy:

{{check stmts-says}}
| In `ask` | What the checker says |
| --- | --- |
| `var u: int \| string = 1; if u is int { u = 5; }` | `cannot assign to u: u is a copy here, the int that the test has found in it, and the change would be lost: change a variable of your own (var own = u;), and assign to u behind the block` |
| `var u: int \| string = 1; if u is int { u++; }` | `cannot change u: u is a copy here, the int that the test has found in it, and the change would be lost: change a variable of your own (var own = u;), and assign to u behind the block` |
| `var u: int \| string = 1; if u is int { save(); } else { u = 5; }` | accepted |
| `var u: int \| string = 1; for u is int && u < 3 { u = "a"; }` | accepted |

Only names are narrowed by `is`. A path gets the type of [an arm of `match typeof(self.state)`](#arms-blocks-and-labels). If `self.state` is an interface, or a value of a type parameter, it has that type only where a field or a method follows, each read tests it anew when the program runs, and there may be no assignment to it or to a part of it.

## Twenty-four ways to nothing

Each of these programs would follow a pointer that is `nil` if the checker let it. The compiler once accepted every one, by a rule with one list for all branches, from which each took away. So try them all:

{{check stmts-crashes}}
| Program | What a checker has to know |
| --- | --- |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val q = &p; if p != None { *q = None; _ = p.v; } }` | the address of `p` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); if p != None && { p = None; true } { _ = p.v; } }` | an assignment in the condition |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); if a.next != None { a \|> cut; _ = a.next.v; } }` | a call by `\|>` |
| `` fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); val w = W(n: a); if a.next != None { val s = `${w}`; _ = (s, a.next.v); } } `` | the method `string` in a template |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); val w = W(n: a); if a.next != None { echo w; _ = a.next.v; } }` | the same in `echo` |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); for x in gives(a) { a.next = None; _ = x; } }` | what runs at a `yield` in `gives` |
| `fn main() { val a = &N(v: 1, next: Some(&N(v: 2))); val it = cuts(a); var t = 0; if a.next != None { for x in it { t += x + a.next.v; } } }` | what an iterator does |
| `fn main() { G = Some(&N(v: 1)); if G != None { drop(); _ = G.v; } }` | that every function reaches `G` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var g = () => {}; for i in 2 { if p != None { g(); _ = p.v; } g = () => { p = None; }; } }` | a function further down in the loop |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val f = () => { if p != None { val g = () => { p = None; }; g(); _ = p.v; } }; f(); }` | a function inside a function |
| `fn main() { var p: ?*N = Some(&N(v: 1)); if p != None { defer { _ = p.v; } p = None; } }` | that a `defer` runs later |
| `fn at(p: ?*N) int { if p == None { for { L: { break; } } } return p.v; } fn main() { _ = at(None); }` | [a `break` below a label](ends.md#out-of-a-loop) |
| `fn past(p: ?*N, c: bool) int { if c { } else if p == None { return 0; } return p.v; } fn main() { _ = past(None, true); }` | that `c` goes around the guard |
| `fn arm(p: ?*N, n: int) int { match n { 1 => if p == None { return 0; }, _ => {} } return p.v; } fn main() { _ = arm(None, 2); }` | that another arm does |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val g = () => { (p) = None; }; if p != None { g(); _ = p.v; } }` | parentheses around a target |
| `fn main() { var p: ?*N = Some(&N(v: 1)); if p != None { val z: **N = &(p); p = None; _ = (*z).v; } }` | parentheses behind `&` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var g = () => {}; val f = () => { if p != None { g(); _ = p.v; } }; g = () => { p = None; }; f(); }` | that `g` is another function by the time `f` runs |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var g = () => {}; defer { if p != None { g(); _ = p.v; } } g = () => { p = None; }; }` | the same for a `defer` |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val it = fn() Iterator<int> { if p != None { yield 1; _ = p.v; } }; for x in it() { p = None; _ = x; } }` | that the body of a loop is a function |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var keep = (n: int) => true; val save = (f: fn(int) bool) => { keep = f; }; save(x => { p = None; return x > 0; }); if p != None { _ = keep(1); _ = p.v; } }` | that a function can be kept, and run when the call that got it is over |
| `fn main() { G = Some(&N(v: 1)); if G != None { _ = D(); _ = G.v; } }` | the default value of a field |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val g = () => { p.wipe(); }; if p != None { g(); _ = p.v; } }` | a method with `&self` on an `Option` |
| `fn main() { var u: *N \| string = &N(v: 1); val g = () => { u = "s"; true }; if u is *N && g() { val q: *N = u; _ = q.v; } }` | that a union can change between the test and the copy |
| `fn make() { var p: ?*N = Some(&N(v: 1)); work.send(() => { if p != None { ready.send(1); _ = pass.receive(); _ = p.v; } }); _ = ready.receive(); p = None; pass.send(1); } fn main() { _ = sync.spawnVoid(make); if val Some(f) = work.receive() { f(); } }` | that a function can wait in another task |

`N` has the fields `v: int` and `next: ?*N`, and `G` is a variable of the package. The others do harm, as their names say:

{{code docs/internals/running/stmtscrash.gl cut}}

{{code docs/internals/running/stmtscrash.gl cuts}}

{{code docs/internals/running/stmtscrash.gl gives}}

`W` holds the node `n`, and its method `string` calls `cut(self.n)`. `drop()` sets `G` to `None`, and so does making a `D`. `p.wipe()` empties an `Option`. `ready`, `pass` and `work` are channels.

One more has nothing to do with the rule. In `a.next.v + cutting(a)` the narrowed path is read before the call, for operands are evaluated from left to right. A back end that reads `a.next` after the call follows a pointer to nothing, though the checker was right. [[3.16]] has the order.

## What stays refused

The list knows only what a test has shown at its place. These programs never fail, and are refused:

{{check stmts-says}}
| In a function, or a program | What the checker says | Why |
| --- | --- | --- |
| `val there = near != None; if there { near.ink = 1; }` | `near.ink undefined …` | a `bool` does not remember what it was made of |
| `var p = near; val f = () => { p = None; }; _ = f; if p != None { save(); p.ink = 1; }` | `p.ink undefined …` | `save` could be a way to `f`, though it is none |
| `struct S { next: ?*S, v: int } fn f(u: *S \| int) int { if u is *S && u.next != None { return u.next.v; } return 0; }` | `u.next.v undefined …` | the `u` in the condition is [another copy](#a-member-of-a-union) than the one in the block |

A test of a path that is known already is accepted. A method of `Option` is not: after `if p == None { return; }` there is no `p.isSome()`, for `p` is a pointer.

## What stays open

A second task can store into `a.next` between the test and the use. No rule about one function can see that, and a program that lets two tasks change one variable [[without a lock => 8.20]] is wrong already. Variables that an arrow function shares with others are safe also if the tasks wait for each other, as shown on [the next page](losing.md#functions-and-defer).

`goto`, which only the runtime still has, jumps past everything that is said here.

## Why so

One could have left it at `match` and `if val Some(p) = near`, which bind a new name to what was found. They need no rule for its end. But in a list or a tree every step would need a name of its own, and a loop like that in `sum` a second variable.

One could do with less than a list that walks: a set of names that an `if` adds to for its block, and that every assignment takes from. The compiler began so. Then each way around a test needs a rule of its own, for the else, the arm, the label, the loop, and each rule that is forgotten is a hole. Here a new statement has to answer one question only: which ways meet behind it.

A name for each path is less than what compilers can do. A finer analysis would know which calls store into which types. It would make the acceptance of a program depend on the body of a function that it calls. Here a call ends it, always, and the message says what to do.

## Cost

`here.paths` seldom has more than three entries, so a list is as good as a map, and most functions never have one. `changesIn` walks over each loop once, and over a loop inside of a loop once more for each level. The searches for what is given away go through the whole function. Do them only when a path is known and something could end it: then nearly no function pays for them. `givenAway` in `begin` is needed only if some `impl` adds a method with `&self` to an `Option`.

## What can wait

[The first subset](../plan/first.md) has no pointers that may be absent. A second version can begin with names alone and add paths with fields later: std and the compiler use both. Whoever leaves out arrow functions has no need of `Open`. `is` can wait until there are unions.
