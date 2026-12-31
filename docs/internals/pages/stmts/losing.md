title: What ends what a test has shown
tab: The end of narrowing
chapter: 2.16
place: 2
need: Required. Whatever is forgotten here lets a program follow a pointer that is `nil`.
search: When the Gloss checker forgets that a pointer is there: assignments, stores through memory, calls and all else that runs code, loops, arrow functions and defer that run at another time, variables that are given away by a function, an address or a method, with pseudocode, and a test that follows random programs on all their ways.

```gloss-part
if a.next != None {
	save();
	use(a.next.v);
}
```

`save` may cut the list, and then `a.next` is `None` when `use` is called. So the second line of the block ends what the condition has shown, and the third is refused. [The page before](narrowing.md) says how the list of known paths, `here.paths`, goes with the walk. This one says what is taken from it.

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
            or lends(p.root.typ, o.by))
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
| `` `${x}` ``, `echo x`, also as a value, after it | the method `string` of `x` |
| `<Name ... />`, after it | the function `Name` |
| `{id: 1}` for a struct with [default values](../operands/literals.md), after it | what the defaults call |
| [`yield v`](loops.md#yield), after it | the loop that takes the value |
| [`for x in it`](loops.md#what-is-gone-through) over an iterator, before the body | the iterator, until it gives its first value |
| `for x in ch` over a channel, before the body; `<-ch`, `ch <- v` and `select`, which only the packages that make tasks have | another task, for this one waits |

## Loops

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
        or n is TemplateExpr
            and n.values /= []
        or n is BinaryExpr
            and n.op = "|>"
        or n is PrefixExpr
            and n.op in ["echo", "<-"]
        or n is SendStmt or SelectStmt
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

## Functions and defer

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

lends(t, name):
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

The third way is a method with `&self`, which gets a pointer to what it is called on. An `impl` can [[add one to an Option => 2.17]], and `p.reset()` can then set `p` to `None`, or keep the pointer for later. Whether the method in `p.reset` is one of these depends on the type of `p`, which is not known when the tree is searched. So `by` keeps the name, and `far` asks `lends` once it matters. An address that goes into `unsafe.Pointer` does not count: whoever writes `unsafe` vouches for what happens there, and the runtime does this with variables that it goes on using.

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
		_ = pass.receive();
		use(p.v);
	}
});
_ = ready.receive();
p = None;
pass.send(1);
```

No two tasks are at `p` at the same time here, so nothing is wrong with the program but the use of `p.v`. For an arrow function every assignment counts, therefore, that can run after it was made: those behind it, those in a loop around both, and all in other functions. An assignment before it does no harm, and that is the common case: `if client == None { client = Some(usual); }`, and then a function that uses `client`. The body of a loop is among the findings if the loop may go over an iterator, for it is a function too. A generator cannot keep it, so nothing runs it when the loop is over. In [the lowest packages](../ref/path-rules.md) a loop may still go over a plain function, and that can. The rule is the same for all, so in your program it sometimes takes away more than it has to.

Everything here goes by names and not by objects, for the search comes before the walk. So another variable of the same name is far as well. That is cautious, and hardly ever noticed.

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
| a guard after an else counts for all ways | [narrowing by tests](narrowing.md) |
| what the last arm knows counts for all | [values of blocks](values.md) |
| a guard that is false was reached for sure | [values of blocks](values.md) |
| what a block in an operand has shown stays | [values of blocks](values.md) |
| a break to a label is no way to what is behind it | [loops](loops.md) |
| a loop is left by its condition only | [loops](loops.md) |
| a loop takes nothing away | this page |
| a function that is made in a loop is made too late | this page |
| the operand of & in parentheses is the pointer | [narrowing by tests](narrowing.md) |
| an address gives nothing away | this page |
| only a bare name is a target | this page |
| no method changes an Option | this page |
| a body that runs later knows only what stands before it | this page |
| the names of an if val hold in its else | this page |
| S() runs nothing | this page |
| a store changes only the path that is written | this page |
| a union stays what it was | [narrowing by tests](narrowing.md) |
| if a && b is false, b was looked at | [`logic`](narrowing.md#what-a-test-shows) |
| for val is a loop without a condition | [the end of a body](ends.md) |
| a break in an operand is not seen | [the end of a body](ends.md) |
| the first place of an if is not read | [definite assignment](assigned.md) |
| the first place of a loop is not read | [definite assignment](assigned.md) |
| a break takes nothing along | [definite assignment](assigned.md) |
| the body of a loop runs at least once | [definite assignment](assigned.md) |
