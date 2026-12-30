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
| `type` | the `*T` that the path has while it is narrowed |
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
    return up is BinaryExpr
        and up.op in ["==", "!="]
        and (code(up.lhs) = "None"
            or code(up.rhs) = "None")
```

[Every expression](../operands/modes.md#down-and-up) asks this. `stored(e)` is true for the left side of the assignment that is looked at: in `p = None` the variable itself is meant, with its own type. So it is behind `&`, and parentheses change nothing there. If `&(p)` were a `**T`, a `None` stored in `p` later would make it a pointer to `nil`. The third exception is a second test. In `if p != None { if p != None { } }` a `*T` could not be compared with `None`, and a test that is needless is no mistake. `next` may be known here because of a line far above.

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

## What ends it

Three things can change what a path holds: an assignment to a part of it, a store through some pointer, and other code that runs.

```pseudo | After an assignment to the node t. After anything that runs code of which nothing is known here. After the call e, and after a pipeline or an element.
changedBy(t):
    if bare(t) = none: changedByCall()
    else:
        here.paths <- [p
            for p in here.paths
            if p.root.name /= bare(t)]

changedByCall():
    here.paths <- [p
        for p in here.paths
        if not far(p)]

far(p):
    return contains(p.key, ".")
        or not inFunction(p.root)
        or among(p, here.open)
        or here.body /= none
            and not declaredIn(p.root,
                here.body)
            and among(p,
                atLarge(here.body))

among(p, os):
    return any(o.name = p.root.name
            and (o.by = none
            or gives(p.root.typ, o.by))
        for o in os)

afterCall(e):
    f <- unparen(e.callee)
    if modeOf(f) = TypeExpr
            and not mayRun(typed(f)):
        return none
    if modeOf(f) = BuiltinMode
            and code(f) in quiet():
        return none
    changedByCall()

afterRun(e):
    changedByCall()

mayRun(t):
    u <- under(t)
    return u is Struct
        and any(defaultRuns(t, f)
            for f in u.fields)

quiet():
    return ["len", "cap", "min", "max",
        "print", "println",
        "unsafe.sizeof",
        "unsafe.alignof",
        "unsafe.offsetof",
        "unsafe.add", "unsafe.slice",
        "unsafe.string",
        "unsafe.stringData",
        "unsafe.sliceData"]
```

[`bare(t)`](../operands/changing.md#a-constant-that-is-pointed-to) is the name that `t` is, parentheses taken away, or `none`.

A path is **far** if other code can reach what it goes through. A variable of the function can be reached by its name alone, as long as nothing has been done to give it away. So an assignment to `p` ends `p` and all paths that begin with it, and no call can touch `p`. It is otherwise with `a.next`. The node behind `a` may be known elsewhere by another name, and a call, or a store `b.next = None`, may change it. So they end every path with a dot, whatever its name. A variable of the package is as open as a field: every function can assign to it. `inFunction(o)` says that `o` is declared in a function, its parameters included. And `here.open` has the variables of the function that [have been given away](#functions-and-defer).

`afterCall` and `afterRun` belong to [[calls => 2.11]]: whoever has checked a call, its arguments included, calls them. A conversion runs nothing, and of the language's functions those in `quiet` change no memory that a path can go through. But `S()` looks like a conversion and runs code, if a field of the struct `S` has a default value: `struct S { id: int = nextId() }`. `defaultRuns(t, f)` says that the field `f` of `t` has a default value that is more than a constant.

Code can run without a call being seen, too, and `changedByCall` is called there as well:

| Where | What runs |
| --- | --- |
| `x \|> f`, after it | `f` |
| `` `${x}` ``, `echo x`, after it | the method `string` of `x` |
| `<Name ... />`, after it | the function `Name` |
| `{id: 1}` for a struct with [default values](../operands/literals.md), after it | what the defaults call |
| [`yield v`](loops.md#yield), after it | the loop that takes the value |
| [`for x in it`](loops.md#what-is-gone-through) over an iterator, before the body | the iterator, until it gives its first value |

### Loops

At the start of a loop's body two ways meet: from above, and from its end. The walk comes to the body only once, and at that time nobody knows yet what the end will bring. So before it everything is taken away that the loop changes anywhere in a turn:

```pseudo | What the node n changes: the names that it assigns, and "." if it stores through memory or runs unknown code.
changesIn(n):
    out <- []
    if n is AssignStmt:
        for t in n.targets:
            append bare(t) ?? "." to out
    if runs(n): append "." to out
    for c in n.children:
        out <- out + changesIn(c)
    return out

runs(n):
    return n is CallExpr, Element,
            YieldStmt, EchoStmt
            or ObjectExpr
        or n is PrefixExpr
            and n.op = "echo"
        or n is TemplateExpr
            and n.values /= []
        or n is BinaryExpr
            and n.op = "|>"
        or mayIterate(n)

mayIterate(n):
    return n is ForStmt and n.isRange
        and n.init.values[0].value
            is not Literal

changedIn(s):
    here.open <- here.open
        + givenAway(s, s)
    ch <- []
    for c in s.children:
        if c /= s.init or isForVal(s):
            ch <- ch + changesIn(c)
    here.paths <- [p
        for p in here.paths
        if p.root.name not in ch
            and not (far(p)
            and "." in ch)]
```

The first part of `for a; c; p`, and the `e` of `for x in e`, run once and before the first turn. They are no part of a turn, and the list has gone through them already when `changedIn` is called. The value of a `for val P = e` belongs to each turn.

In a loop over `x in e` inside of the loop, the type of `e` is not known yet when this is asked, and it might be an iterator. It counts as one, unless a number or another literal is written there.

An iterator runs between two turns too, and after a `break` to its own end. This needs no line here. What is far is gone at the start of the body, and [behind the loop](loops.md#the-forms) only that is left which was known at its start.

[The loop itself](loops.md#the-forms) then does what an `if` does: the condition shows something for the body if it is true, and for what comes behind the loop if it is false.

### Functions and defer

The body of an arrow function runs at another time. So it begins with an empty list, and what was known outside holds again behind it. The block of a `defer` is the same.

And such a body can assign to `p`: `val f = () => { p = None; };` and later `f()`. From where it is made on, every call may change `p`, although `p` is a name in the function. The same goes for `val q = &p;` and later `*q = None`. Such a variable is **given away**. It can still be narrowed, but it is far from then on: `if p != None { p.v }` is right, and `if p != None { save(); p.v }` is not.

What gives a variable away is found in the tree, before anything inside is looked at. There are three ways, and a record `Open` for each finding, with the `name` and with `by`, the name of a method or `none`:

```pseudo | What the node n itself gives away. inside is true in a body that runs at another time.
gift(n, inside):
    if n is AssignStmt and inside:
        return [Open(name: bare(t),
                by: none)
            for t in n.targets
            if bare(t) /= none]
    if n is PrefixExpr and n.op = "&"
            and bare(n.operand) /= none
            and not vouched(n):
        return [Open(name:
            bare(n.operand), by: none)]
    if n is FieldExpr
            and bare(n.base) /= none:
        return [Open(name:
            bare(n.base),
            by: code(n.field))]
    return []

gives(t, name):
    m <- lookup(t, name)
    if m is Method: return m.method.mut
    return addedChanges(t, name)

vouched(a):
    c <- a.parent
    if c is Arg: c <- c.parent.parent
    return c is CallExpr
        and code(c.callee)
            in ["unsafe.Pointer",
                "unsafe.pointer"]
```

The third way is a method with `&self`, which gets a pointer to what it is called on. An `impl` can [[add one to an Option => 2.17]], and `p.reset()` can then set `p` to `None`, or keep the pointer for later. Whether the method in `p.reset` is one of these depends on the type of `p`, which is not known when the tree is searched. So `by` keeps the name, and `far` asks `gives` once it matters. An address that goes into `unsafe.Pointer` does not count: whoever writes `unsafe` vouches for what happens there, and the runtime does this with variables that it goes on using.

```pseudo | What the body f, which runs at another time, gives away of variables that it has not declared itself. n is f, or a node in it.
changesOf(n, f):
    out <- []
    for c in n.children:
        out <- out + [o
            for o in gift(c, true)
            if not ownIn(c, o.name, f)]
        out <- out + changesOf(c, f)
    return out

givenAway(n, top):
    out <- []
    for c in n.children:
        os <- gift(c, false)
        if c is ArrowFn or FnLit:
            os <- changesOf(c, c)
        if mayIterate(c):
            os <- changesOf(c.body,
                c.body)
        out <- out + [o for o in os
            if top = none or not
                ownIn(c, o.name, top)]
        out <- out + givenAway(c, top)
    return out
```

```pseudo | Whether the name at the node n is one that f, a node around n, has declared before n.
ownIn(n, name, f):
    p <- n.parent
    if n = f or p = none: return false
    return any(c.start < n.start
            and reigns(c, n, p)
            and declares(c, name)
        for c in p.children)
        or ownIn(p, name, f)

reigns(c, n, p):
    if p is DeclareStmt: return false
    if p is IfStmt and c = p.binding
            and p.condition = none:
        return n = p.then
    return true
```

[`declares`](../operands/changing.md#a-constant-that-is-pointed-to) is that of the page on changing. `reigns` has two exceptions. In `val p = { p = None; 1 };` the inner `p` is still the older one. And the names of `if val Some(p) = v` are those of the first block only, not of the else and not of `v`.

Three places use this. At the start of a function `begin` puts the findings with a `by` on `here.open`. `changedIn` adds what the loop gives away anywhere, since a function that is made at the end of the body can be called at the beginning of the next turn. What is declared in the loop is left out, for the next turn has [a new variable](loops.md#what-is-gone-through). And these two stand around each body that runs at another time:

```pseudo | Around an arrow function, or the block of a defer. exposed is called after &e has been looked at.
setAside(e):
    if e is not Block:
        here.open <- here.open
            + changesOf(e, e)
    before <- [here.paths, here.open,
        here.body]
    here.paths <- []
    here.body <- e
    return before

takeBack(before):
    here.paths <- before[0]
    here.open <- before[1]
    here.body <- before[2]

exposed(e):
    if bare(e) /= none
            and not vouched(e.parent):
        here.open <- here.open
            + [Open(name: bare(e),
                by: none)]
```

`exposed` is called in [`address`](../operands/changing.md#taking-an-address) after the line `x <- expr(v, h)`. A block of a `defer` gives nothing away for the statements around it, since they are done when it runs.

Inside such a body the order of the text says nothing. When it runs, everything further down may have happened: a function `g` that is declared before this one can have been given a new value after it, and that changes `p`. So `far` asks `atLarge` about a variable that comes from outside of the body:

```pseudo | What can change while the body e runs, of the variables around it.
atLarge(e):
    f <- e
    out <- []
    if e is Block:
        f <- bodyAround(e)
        out <- givenAway(here.top,
            none)
    if f is FnDecl or f = here.top:
        return out
    return out
        + around(here.top, f, false)

around(n, f, again):
    out <- []
    for c in n.children:
        holds <- c.start <= f.start
            and f.end <= c.end
        fun <- c is ArrowFn or FnLit
        if fun and not holds:
            out <- out
                + changesOf(c, c)
        else if c /= f:
            if again or c.start > f.start
                    or c is not
                        AssignStmt:
                out <- out
                    + gift(c, true)
            out <- out + around(c, f,
                again or holds
                and (fun
                or c is ForStmt))
    return out
```

For a `defer` of the declared function these are the findings of the whole function. The rest of it is over by then. An arrow function is not so lucky. It may run in [[another task => 8.1]], and wait there for a channel while the function that made it goes on:

```gloss-part
val t = sync.spawnVoid(() => {
	if p != None {
		ready.send(1);
		_ = go.receive();
		use(p.v);
	}
});
_ = ready.receive();
p = None;
go.send(1);
```

No two tasks are at `p` at the same time here, so nothing is wrong with the program but the use of `p.v`. For an arrow function every assignment counts, therefore, that can run after it was made: those behind it, those in a loop around both, and all in other functions. An assignment before it does no harm, and that is the common case: `if client == None { client = Some(usual); }`, and then a function that uses `client`. For a similar reason the body of a loop is among the findings if the loop may go over an iterator. It is a function too, and the iterator can call it while something else is waiting.

Everything here goes by names and not by objects, for the search comes before the walk. So another variable of the same name is far as well. That is cautious, and hardly ever noticed.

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

`smaller(name, t)` enters a variable `name` with the type `t` into the innermost scope. It may be assigned to if the older one may. The checker writes the new object down with the node of the `if` or the `&&` that made it, in the table [[`implicits` => 2.18]]. In an arm of a `match` a type does the same for the name behind `match`: [[2.15]].

Once the copy is made, nothing has to end this kind of narrowing. What other code does to the older variable does not reach the copy. It goes the other way too: an assignment in the block changes the copy, and behind the block the older value is back. The program below prints 5 and then 1. Whoever has written `u = 5` will not expect it, and it is the price of the copy.

```gloss
import std.fmt;

fn main() {
	var u: int | string = 1;
	if u is int {
		u = 5;
		fmt.println(u);
	}
	fmt.println(u);
}
```

Only names are narrowed by `is`. In an arm of `match typeof(self.state)` that names one type, the path `self.state` has it where a field or a method follows, and there may be no assignment to it or to a part of it.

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
| `fn main() { var p: ?*N = Some(&N(v: 1)); val it = (y: fn(int) bool) => { if p != None { _ = y(1); _ = p.v; } }; for x in it { p = None; _ = x; } }` | that the body of a loop is a function |
| `fn main() { var p: ?*N = Some(&N(v: 1)); var keep = (n: int) => true; val it = (y: fn(int) bool) => { keep = y; }; for x in it { p = None; _ = x; } if p != None { _ = keep(1); _ = p.v; } }` | that it can be kept, and run when the loop is over |
| `fn main() { G = Some(&N(v: 1)); if G != None { _ = D(); _ = G.v; } }` | the default value of a field |
| `fn main() { var p: ?*N = Some(&N(v: 1)); val g = () => { p.wipe(); }; if p != None { g(); _ = p.v; } }` | a method with `&self` on an `Option` |
| `fn main() { var u: *N \| string = &N(v: 1); val g = () => { u = "s"; true }; if u is *N && g() { val q: *N = u; _ = q.v; } }` | that a union can change between the test and the copy |
| `fn make() { var p: ?*N = Some(&N(v: 1)); work.send(() => { if p != None { ready.send(1); _ = go.receive(); _ = p.v; } }); _ = ready.receive(); p = None; go.send(1); } fn main() { _ = sync.spawnVoid(make); if val Some(f) = work.receive() { f(); } }` | that a function can wait in another task |

`N` has the fields `v: int` and `next: ?*N`, and `G` is a variable of the package. The others do harm, as their names say:

{{code docs/internals/running/stmtscrash.gl cut}}

{{code docs/internals/running/stmtscrash.gl cuts}}

{{code docs/internals/running/stmtscrash.gl gives}}

`W` holds the node `n`, and its method `string` calls `cut(self.n)`. `drop()` sets `G` to `None`, and so does making a `D`. `p.wipe()` empties an `Option`. `ready`, `go` and `work` are channels.

One more has nothing to do with the rule. In `a.next.v + cutting(a)` the narrowed path is read before the call, for operands are evaluated from left to right. A back end that reads `a.next` after the call follows a pointer to nothing, though the checker was right. [[3.16]] has the order.

## What stays refused

The list knows only what a test has shown at its place. These programs never fail, and are refused:

- `val there = p != None; if there { p.v }`. A `bool` does not remember what it was made of.
- `for i in 3 { if p != None { save(); p.v } }`, if a function that is made anywhere assigns to `p`.
- `if u is S && u.next != None { u.next.v }`. The `u` in the condition is [another copy](#a-member-of-a-union) than the one in the block, and what was shown of the first is not carried over.

A test of a path that is known already is accepted. A method of `Option` is not: after `if p == None { return; }` there is no `p.isSome()`, for `p` is a pointer.

## What stays open

A second task can store into `a.next` between the test and the use. No rule about one function can see that, and a program that lets two tasks change one variable [[without a lock => 8.20]] is wrong already. Variables that an arrow function shares with others are safe also if the tasks wait for each other, as shown [above](#functions-and-defer).

`goto`, which only the runtime still has, jumps past everything that is said here.

## Why so

One could have left it at `match` and `if val Some(p) = near`, which bind a new name to what was found. They need no rule for its end. But in a list or a tree every step would need a name of its own, and a loop like that in `sum` a second variable.

One could do with less than a list that walks: a set of names that an `if` adds to for its block, and that every assignment takes from. The compiler began so. Then each way around a test needs a rule of its own, for the else, the arm, the label, the loop, and each rule that is forgotten is a hole. Here a new statement has to answer one question only: which ways meet behind it.

A name for each path is less than what compilers can do. A finer analysis would know which calls store into which types. It would make the acceptance of a program depend on the body of a function that it calls. Here a call ends it, always, and the message says what to do.

## Cost

`here.paths` seldom has more than three entries, so a list is as good as a map, and most functions never have one. `changesIn` walks over each loop once, and over a loop inside of a loop once more for each level. The searches for what is given away go through the whole function. Do them only when a path is known and something could end it: then nearly no function pays for them. `givenAway` in `begin` is needed only if some `impl` adds a method with `&self` to an `Option`.

## What can wait

[The first subset](../plan/first.md) has no pointers that may be absent. A second version can begin with names alone and add paths with fields later: std and the compiler use both. Whoever leaves out arrow functions has no need of `Open`. `is` can wait until there are unions.

## How to test your own

Examples are not enough. The rules that were here before passed five hundred of them and had twelve holes. They were found by a program that has no rule at all: it makes a body, follows it as a machine would, with a list of random bits for the answers of the conditions, and tells when a pointer is not there, a variable has no value, or the end is reached without a result. Where a rule accepts a body, and the follower fails on one of 250 lists, there is a hole.

1. **Make trees, not text**, so that the follower can run them without a parser or a checker, also those that are refused.
2. **Make most of them short and about one thing.** Take a path. Something tests it, perhaps in an else, an arm, below a label or in an operand. Something may end it, at once or by a function that was made before. Then it is used. Bodies about everything at once are refused for reasons that have nothing to do with the rule.
3. **Hold the follower to compiled programs.** Let both take their answers from the same bits, and compare a hash of all values that were used. If they differ, one of them does not know the language.
4. **Plant mistakes.** Leave out one line of your rule, and see that a body is found. If none is, the bodies lack the form that this line is for. As long as they were all about everything, 1,500 of them found seven mistakes out of twenty-seven.

The site's check does all four with the pseudocode of these pages. It makes 1,000 bodies and follows each on 250 ways. It plants these mistakes, one at a time:

{{check stmts-planted}}
| Mistake | In |
| --- | --- |
| a guard after an else counts for all ways | this page |
| what the last arm knows counts for all | [values of blocks](values.md) |
| a guard that is false was reached for sure | [values of blocks](values.md) |
| what a block in an operand has shown stays | [values of blocks](values.md) |
| a break to a label is no way to what is behind it | [loops](loops.md) |
| a loop is left by its condition only | [loops](loops.md) |
| a loop takes nothing away | this page |
| a function that is made in a loop is made too late | this page |
| the operand of & in parentheses is the pointer | this page |
| an address gives nothing away | this page |
| only a bare name is a target | this page |
| no method changes an Option | this page |
| a body that runs later knows only what stands before it | this page |
| the body of a loop over an iterator is no function | this page |
| the names of an if val hold in its else | this page |
| S() runs nothing | this page |
| a store changes only the path that is written | this page |
| a union stays what it was | this page |
| if a && b is false, b was looked at | [`logic`](#what-a-test-shows) |
| for val is a loop without a condition | [the end of a body](ends.md) |
| a break in an operand is not seen | [the end of a body](ends.md) |
| the first place of an if is not read | [definite assignment](assigned.md) |
| the first place of a loop is not read | [definite assignment](assigned.md) |
| a break takes nothing along | [definite assignment](assigned.md) |
| the body of a loop runs at least once | [definite assignment](assigned.md) |
