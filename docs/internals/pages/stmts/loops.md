title: Loops, jumps, defer and yield
tab: Checking loops
chapter: 2.13
place: 2
need: Required.
search: How the Gloss checker treats every form of for, the types of its names, break and continue with and without labels, labels that are defined twice, what the body of a loop over an iterator cannot hold, defer and the calls that it takes, and yield in a generator, with pseudocode and messages.

```stmts-steps | The names of three loops. What stands after `in` decides their types.
for x in xs { _ = x; } for k, v in m { _ = (k, v); } for i in n { _ = i; }
```

`for s in [...]` gives `s` the type of the elements. In `for k in m` the one name is a key of the map, though in `for x in xs` it is an element and no position. The word `for` has four other forms besides. One question is common to all of them: which statement does a `break` end?

## The forms

| Written | Parts of the [ForStmt](../ref/node-views.md) |
| --- | --- |
| `for x in e { }`, `for k, v in e { }` | `isRange`; `init` is a `DeclareStmt` whose value is a `RangeExpr` around `e` |
| `for c { }` | `condition` |
| `for a; c; p { }` | `init`, `condition`, `post`, each of which may be missing |
| `for val P = e { }` | `isForVal`; `init` is a `DeclareStmt` with a pattern |
| `loop { }` | `isLoop` and nothing else. `for { }` is the same without a value |

```pseudo | A loop. t is where its value goes, or none: only loop { } has one. clause(s, i) is the part i of the three between the semicolons, if it is an expression.
loop(s, t):
    before <- here.loops
    here.loops <- before + [none]
    if s.isLoop:
        here.loops <- before + [t]
    enter()
    changedIn(s)
    shown <- []
    if s.isRange: over(s)
    else:
        firstPart(s)
        c <- s.condition
        if c /= none:
            truth(c, "loop")
            shown <- tests(c, true)
        m <- show(lasting(shown,
            s.body))
        if s.post /= none:
            statement(s.post, none)
        else if clause(s, 2) /= none:
            expr(clause(s, 2), none)
        forget(m)
    m <- show(shown)
    block(s.body, none)
    forget(m)
    leave()
    here.loops <- before

firstPart(s):
    if isForVal(s):
        declare(s.init, true)
    else if s.init /= none:
        statement(s.init, none)
    else if clause(s, 0) /= none:
        expr(clause(s, 0), none)

truth(c, what):
    x <- valued(c, basic(Bool))
    if x.mode = Invalid
            or kindIn(x.type, truths()):
        return none
    if what = "loop":
        error(c, "loop condition", c)
    else:
        error(c, "condition", c,
            x.type)
```

`changedIn`, `tests`, `lasting`, `show` and `forget` are about [what a test shows](narrowing.md#loops). The names of the head live in a scope around the body, so the body may declare another `i`. The last part of `for a; c; p` is checked before the body, but runs after it.

For `for val P = e` the pattern is tested before each turn, and [[the page of patterns => 2.15]] says which names it binds.

## What is gone through

```pseudo | for a in e and for a, b in e: the names get their types.
over(s):
    ns <- s.init.targets
    e <- s.init.values[0].value
    x <- valued(e, none)
    u <- coreOf(x.type)
    if u is Pointer
            and under(u.elem) is Array:
        u <- under(u.elem)
    ts <- parts(u, x, len(ns), e)
    if x.mode /= Invalid:
        if ts = []:
            error(e, "nothing to go over",
                x.type)
        else if len(ns) > 2:
            error(ns[2], "two names",
                x.type, text(len(ns)))
        else if len(ns) = 2 and u is
                Basic and u.kind
                in integers():
            error(ns[1], "one name",
                x.type)
    if u is Signature:
        ofIterator(s)
        changedByCall()
    for i from 0 to len(ns) - 1:
        t <- basic(Invalid)
        if ts /= []:
            t <- ts[1]
            if i = 0 and len(ns) > 1:
                t <- ts[0]
        if code(ns[i]) /= "_":
            makeName(ns[i].name, t, false,
                true)

parts(u, x, n, e):
    int <- basic(Int)
    if u is Slice or Array:
        return [int, u.elem]
    if u is MapType:
        if n = 1: return [u.key, u.key]
        return [u.key, u.elem]
    if u is Chan: return [u.elem, u.elem]
    if u is Basic:
        if u.kind in integers():
            t <- settled(x, e)
            return [t, t]
        if u.kind in texts():
            return [int, basic(I32)]
    if u is Signature
            and len(u.params) = 1:
        return ofYield(under(
            u.params[0].typ), x, n, e)
    return []

ofYield(y, x, n, e):
    if y is not Signature: return []
    ts <- [p.typ for p in y.params]
    if len(ts) = 2: return ts
    if len(ts) /= 1: return []
    p <- under(ts[0])
    if n = 2 and p is Tuple
            and len(p.elems) = 2:
        return p.elems
    if n = 2:
        error(e, "no pairs", x.type)
    return [ts[0], ts[0]]
```

An iterator is [a function that takes the loop's body](../package/prelude.md): `Iterator<T>` is a type for `fn(yield: fn(T) bool)`. So any function of this form can be gone through, and two parameters of `yield` give two names.

{{check stmts-names}}
| In a function | Names and types |
| --- | --- |
| `for x in xs { _ = x; }` | `x int` |
| `for i, x in ["a"] { _ = (i, x); }` | `i int` `x string` |
| `for k in m { _ = k; }` | `k string` |
| `for k, v in m { _ = (k, v); }` | `k string` `v int` |
| `for c in word { _ = c; }` | `c i32` |
| `for i in b { _ = i; }` | `i u8` |
| `for i in 3 { _ = i; }` | `i int` |
| `for x in evens(n) { _ = x; }` | `x int` |
| `for k, v in couples() { _ = (k, v); }` | `k string` `v int` |

A name of such a loop may be assigned to, as if it had been declared with `var`. It is a new variable for each turn, and the next turn does not see the change.

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `for x in r { }` | `cannot range over f64` |
| `for i, x in n { }` | `range over int permits only one iteration variable: the numbers from 0` |
| `for a, b, c in m { }` | `range over Map<string, int> permits at most two iteration variables, and this has 3` |
| `for a, b in evens(n) { }` | `range over Iterator<int> permits only one iteration variable (two for an Iterator of pairs)` |
| `for n { }` | `non-bool n used as condition` |
| `for x in xs { x = 1; }` | accepted |

## break and continue

```pseudo | break, with a value or a label, and the search for what a jump goes to. word is "break" or "continue", at the node that the search has come to.
breaks(s):
    if s.label /= none:
        jump(s, "break", s)
        return none
    t <- none
    if here.loops /= []:
        t <- here.loops[
            len(here.loops) - 1]
    if s.value = none:
        if t /= none and wants(t):
            error(s, "break alone")
        jump(s, "break", s)
    else if t /= none:
        tailValue(s.value, t)
    else:
        expr(s.value, none)
        error(s, "break with a value")

wants(t):
    if not t.ret: return true
    if not here.fn.infer: return t.need
    here.fn.bare <- true
    return here.fn.found /= none
        and not isVoid(here.fn.found)

jump(s, word, at):
    up <- at.parent
    if up = none or up is ArrowFn,
            FnLit, FnDecl or DeferStmt:
        if s.label = none:
            error(s, "no loop", word)
        else:
            error(s, "no such label",
                word, s.label)
    else if up is ForStmt
            and at is not Block:
        error(s, "jump in the head",
            word)
    else if up is LabeledStmt
            and s.label /= none
            and up.label = s.label:
        if word = "continue"
                and at is not ForStmt:
            error(s, "no loop to go on",
                s.label)
    else if up is not ForStmt
            or s.label /= none:
        jump(s, word, up)
```

`here.loops` is empty at the start of each function and of [each block of a `defer`](#defer), so it never has a loop that the `break` cannot reach.

A `match` does not catch a `break`, nor does a block with a label. The label may stand before any statement for `break`, and only before a loop for `continue`. What a `break` *ends* once it is compiled is [another walk up the same way](../tree/answers.md#what-a-break-ends).

```pseudo | A statement with a label.
labelled(s):
    w <- withLabel(functionOf(s),
        s.label)
    if w /= s:
        error(s, "label twice",
            s.label)
    statement(s.stmt, none)

functionOf(n):
    p <- n.parent
    if p = none: return n
    if p is ArrowFn, FnLit or FnDecl:
        return p
    return functionOf(p)

withLabel(n, l):
    for c in n.children:
        if c is not ArrowFn, FnLit
                or FnDecl:
            if c is LabeledStmt
                    and c.label = l:
                return c
            w <- withLabel(c, l)
            if w /= none: return w
    return none
```

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `break;` | `break is not in a loop` |
| `for c { xs.forEach(x => { break; }); }` | `break is not in a loop` |
| `for c { defer { break; } }` | `break is not in a loop` |
| `for i in (match n { 1 => break, _ => 3 }) { }` | `break is in the loop's header, not its body` |
| `L: { continue L; }` | `continue L: L labels a statement that isn't a loop` |
| `L: { if c { break L; } save(); }` | accepted |
| `for c { break M; }` | `undefined: M` `break with a value is only allowed in a loop used as a value (val x = loop { ... })` |
| `for c { continue M; }` | `continue M: no statement labeled M is around it in this function` |
| `L: for c { break L; } L: for c { break L; }` | `label L is already defined in this function` |
| `for c { break n; }` | `break with a value is only allowed in a loop used as a value (val x = loop { ... })` |

In the seventh row the parser has decided. `M` is no label that it has seen around, so it is a value.

## A loop over an iterator

The body of `for x in evens(n)` is compiled as [[a function of its own => 3.8]], which `evens` calls for each number. A `break` in it is turned into a `return false`, and even a `return` finds its way out. Two things have no such form. A `defer` would run at the end of each turn and not at the end of the function. And a jump to a label further out would have to end two functions at once. They are refused here, for no later stage can give a good message:

```pseudo | What the body of a loop over an iterator cannot have. ls are the labels that may be named: the loop's own, and those inside.
ofIterator(s):
    ls <- []
    if s.parent is LabeledStmt:
        ls <- [code(s.parent.label)]
    inIterator(s.body, ls)

inIterator(n, ls):
    for c in n.children:
        ms <- ls
        if c is DeferStmt:
            error(c, "defer in it")
        if c is LabeledStmt:
            ms <- ls + [code(c.label)]
        if c is BreakStmt
                or c is ContinueStmt:
            if c.label /= none
                    and code(c.label)
                        not in ls:
                error(c, "jump out of it",
                    wordOf(c), c.label)
        if c is not ArrowFn, FnLit
                or FnDecl:
            inIterator(c, ms)

wordOf(c):
    if c is BreakStmt: return "break"
    return "continue"
```

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `for x in evens(n) { if x > 2 { return absent(); } }` | accepted |
| `for x in evens(n) { defer save(); }` | `defer is not allowed in the body of a loop over an iterator, which is run as a function of its own: defer before the loop, or call a function that defers` |
| `L: for c { for x in evens(n) { break L; } }` | `break L would leave a loop over an iterator for a statement around it: only the loop's own break and continue, and return, leave its body (set a variable and break)` |
| `L: for x in evens(n) { for c { continue L; } }` | accepted |

## defer

`defer f(x)` calls `f` at the end of the function, with the `x` of now. `defer { ... }` runs a block then. What only makes a value runs nothing, and is refused.

```pseudo | defer. inOption(f) says that the call is reached through ?.
deferred(s):
    for v in s.values: expr(v, none)
    if s.block /= none:
        loops <- here.loops
        here.loops <- []
        m <- setAside(s.block)
        block(s.block, none)
        takeBack(m)
        here.loops <- loops
        return none
    if s.values = [] or not shrunk:
        return none
    v <- s.values[0]
    if len(s.values) > 1:
        error(s.values[1],
            "one to defer")
        return none
    if v is not CallExpr:
        error(v, "no call to defer", v)
        return none
    f <- unparen(v.callee)
    if throughOption(f):
        error(v, "perhaps no call", v)
    else if modeOf(f) = TypeExpr
            or isVariant(f)
            or code(f) in
                ["Some", "Ok", "Err"]:
        error(v, "value to defer", v)
    else if modeOf(f) = BuiltinMode
            and code(f)
                not in acting():
        error(v, "result to defer", v)

throughOption(n):
    if n is FieldExpr and n.isOptional:
        return true
    return any(throughOption(c)
        for c in n.children
        if c is not ArgList, FnLit
            or ArrowFn)
```

The block of a `defer` runs when everything else is done. So [nothing that a test has shown](narrowing.md#functions-and-defer) holds in it, and `setAside` and `takeBack` see to that.

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `defer save();` | accepted |
| `defer { save(); }` | accepted |
| `defer n;` | `defer needs a call to run when the function returns, and n is not one: write defer f(x), or defer { ... }` |
| `defer int(r);` | `defer needs a call of a function, and int(r) makes a value: nothing would run` |
| `defer len(xs);` | `defer discards the result of len(xs): nothing would run` |
| `defer near?.fill();` | `defer needs a call to run when the function returns, and near?.fill() may call nothing: test the Option, and defer in the branch that has a value` |

## yield

A function whose body has a `yield` is a **[[generator]]**. It returns an `Iterator<T>`, and its body does not run when it is called. Each `yield` gives one value to whoever goes through the iterator.

```pseudo | Whether a body has a yield, functions inside apart. Then yield v and yield ...xs.
yields(n):
    if n = none: return false
    if n is YieldStmt: return true
    return any(yields(c)
        for c in n.children
        if c is not ArrowFn, FnLit
            or FnDecl)

yielded(s):
    vs <- s.values
    ts <- yieldTypes(s)
    if ts = none or vs = []:
        for v in vs: expr(v, none)
        return none
    spread <- any(v is SpreadExpr
        for v in vs)
    bad <- none
    if spread and (len(vs) /= 1
            or len(ts) /= 1):
        bad <- say("spread alone")
    else if len(vs) /= len(ts):
        bad <- say("so many values",
            text(len(ts)),
            text(len(vs)))
        if len(ts) = 1:
            bad <- say("one value a time",
                text(len(vs)))
    if bad /= none:
        error(s, "yield", bad)
        for v in vs: expr(v, none)
    else if spread:
        yieldAll(vs[0], ts[0])
    else:
        for i from 0 to len(vs) - 1:
            x <- valued(vs[i], ts[i])
            fit(x, ts[i], vs[i],
                "yield")
    changedByCall()

yieldTypes(s):
    fn <- here.fn
    if len(fn.results) = 1:
        u <- under(fn.results[0])
        if u is Signature
                and len(u.params) = 1:
            y <- under(u.params[0].typ)
            if y is Signature:
                return [p.typ
                    for p in y.params]
            return none
        if fn.results[0]
                = basic(Invalid):
            return none
    if fn.infer:
        error(s, "yield of what")
    else: error(s, "no generator")
    return none

yieldAll(v, t):
    x <- valued(v.value, none)
    if x.mode = Invalid: return none
    g <- iterated(x.type)
    if g = none
            and under(x.type) is Slice:
        g <- under(x.type).elem
    if g = none:
        error(v, "yield all of what",
            x.type)
    else if not identical(g, t):
        error(v, "yield all of others",
            v.value, g, t)
```

A generator has no tail, and [its `return` has no value](arrows.md#return). `changedByCall` is there because the loop on the other side runs in between, and may change whatever both can reach.

{{check stmts-says}}
| Program | What the checker says |
| --- | --- |
| `fn g() Iterator<int> { yield 1; yield ...[2, 3]; }` | accepted |
| `fn g() Iterator<int> { yield 1, 2; }` | `yield gives one value at a time, and this gives 2: write a yield for each, or yield (a, b) for a tuple` |
| `fn g() Iterator<int> { yield "a"; }` | `cannot use "a" (untyped string constant) as int value in yield` |
| `fn g() Iterator<int> { yield ...["a"]; }` | `yield ...["a"] gives string values, and the generator's are int` |
| `fn g() Iterator<int> { yield ...3; }` | `yield ... takes an Iterator or a List, not untyped int` |
| `fn g() Iterator<int> { yield 1, ...[2]; }` | `yield ...xs gives each value of xs, and is written alone: write a yield for each of the others` |
| `fn g() int { yield 1; }` | `yield gives the next value of an iterator: it belongs to a generator, a function that returns an Iterator<T>` |
| `fn g() Iterator<int> { yield 1; return 2; }` | `a generator's values are yielded: return ends it, and has no value` |
| `fn g() { val f = () => { yield 1; }; _ = f; }` | `yield needs to know the iterator it gives values to: give the arrow function's type (val f: fn() Iterator<int> = () => { ... }), or declare a function` |

## What the compiler does wrongly

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn g() fn(fn(int, string) bool) { yield "a", 1; }` | accepted | `cannot use "a" (untyped string constant) as int value in yield` `cannot use 1 (untyped int constant) as string value in yield` |
| `fn main() { val z = loop { defer { break 4; } break 3; }; _ = z; }` | accepted | `break with a value is only allowed in a loop used as a value (val x = loop { ... })` |
| `fn main() { val z = loop { defer { break; } break 3; }; _ = z; }` | `break without a value from a loop with one: break value` `break is not in a loop` | `break is not in a loop` |

The first is refused by the back end only, with the older words "cannot convert". Behind the second the front end stops with an internal error. The cause of the second and the third is that `here.loops` is not emptied for the block of a `defer`.

## What can wait

A first version needs `for x in xs`, `for c` and `loop`, with `break` and `continue` that have no label. [The first subset](../plan/first.md) has no iterators, no `defer` and no `yield`. The search for a label that is there twice only refuses programs.
