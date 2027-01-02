title: Hoisting expressions into statements
tab: Hoisting expressions
search: How the front end of the Gloss compiler turns ?, ??, ?., todo and if, block and loop values into statements before the one that holds them, how temporaries keep the order of evaluation, when a value has to be kept, and when && and || become an if.
need: Required for `?`, `??` and values of blocks. A first version can keep every operand.
chapter: 3.6
place: 1

```bodies-written | A function with `??` in an argument, and what is in the unit. The first `next()` has a variable of its own, although nobody asked for its value early.
fn g(a: int, b: int, c: int) int { return a + b + c; }
fn f(n: int) int { return g(next(), ask(n) ?? 0, next()); }
```

`ask(n) ?? 0` works out its left side, tests it, and only perhaps works out the right side. The back end has no expression that does this. It has `if`. So the value is made by statements that end up in a variable, a **[[temporary]]**, and the expression reads the variable. The statements stand before the one that contained the expression. This is [[hoisting]].

It would be simple if nothing stood before `ask(n)`. But `next()` does, and the language promises that operands are worked out from left to right. If only `ask(n) ?? 0` moved to the front, `ask` would run before `next`. So all before it that could notice has to move too. Finding out what could notice is the larger part of this page.

## The data

The writer has a list `held` of pairs: a node, and the variable that has its value. Once a node is in it, [`expr` and `conv`](expressions.md#conversions) read the variable. So hoisting changes no tree. It writes statements, notes the node, and the statement is then written as if nothing had happened.

{{check bodies-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `chain`, `optional` | an expression | for one that ends a chain with `?.`: the selector that has the `?.`; and whether a selector is written with `?.` |
| `echoes`, `place` | `echo x` or `echo(x)` as an expression | the expression whose value it prints; and its file and line, as `area.gl:12` |
| `message` | a `todo` | the expression in it, or `none` |
| `changes` | a selector | whether it is a method with `&self`, which can change what it is called on |

{{check bodies-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `typeOf`, `expr`, `direct`, `conv`, `convertIn`, `isBlank` | an expression and its type | [Expressions](expressions.md) |
| `as`, `implicit`, `default`, `zero`, `tagTest`, `payload`, `variantOf`, `variantValue`, `unionOf` | conversions, enums and unions | [Expressions](expressions.md#a-value-in-an-enum) |
| `nameAs`, `callTo`, `isPointer` | a name that is a value without being an expression, `:a` or the key `a` of a map, calls by symbol, pointers | [Calls](calls.md) |
| `stmt`, `written`, `ifStmt`, `beginIf`, `endIf`, `returnValue` | statements | [Function bodies](statements.md#statements) |
| `emit`, `begin`, `finish`, `scopeAt`, `addLocal`, `localOf` | the writer's list, scopes and locals | [Function bodies](statements.md#the-writer) |

```pseudo | A temporary is called .t1, .t2 and so on, which no program can write.
held(b, n):
    for h in b.held:
        if h.node = n: return h.var
    return none

hold(b, n, v):
    b.held <- [Held(node: n, var: v)]
        + b.held

temp(b, t, n):
    b.temps <- b.temps + 1
    return Var(name: ".t" + text(b.temps),
        type: t, pos: n.pos,
        global: false,
        fixed: false)

define(b, v, x):
    addLocal(b, v)
    values <- []
    if x /= none: values <- [x]
    emit(b, stmtAssign(pos: v.pos,
        to: [assignDef(pos: v.pos,
            name: v.name, type: v.type)],
        values: values))

setTo(b, v, pos, x):
    emit(b, stmtAssign(pos: pos,
        to: [assignExpr(
            place: localOf(b, v))],
        values: [x]))
```

`define` with `none` declares the variable without a value. The back end sets it to zero, which no one sees, since every way to a use sets it.

## What has to go

```pseudo | Whether something in n has to become statements. In a function without a name, it has its own statements to go before.
needsHoist(b, n):
    if n.implicit is Widen: return true
    if n.chain /= none
            or n.echoes /= none:
        return true
    if n is BinaryExpr:
        if n.op = "??": return true
        if n.op = "|>"
                and pipesFirst(b, n):
            return true
    if n is TodoExpr, MatchExpr,
            TryExpr or StmtExpr:
        return true
    if n is ArrowFn, FnLit or Block:
        return false
    if n is ArgList and outOfOrder(n):
        return true
    return any(needsHoist(b, x)
        for x in n.children)
```

This is asked for every node again and again. The compiler keeps the answers, and forgets them where `held` changes.

```pseudo | What each statement hoists before it is written.
plain(b, s):
    if s is IfStmt:
        if s.init /= none
                and needsHoist(b,
                    s.condition):
            return afterInit(b, s)
        hoist(b, s.condition)
    else if s is ForStmt:
        if s.over /= none:
            hoist(b, s.over)
    else if s is VarDecl:
        hoistAll(b, s, s.values, none)
    else if s is not ExprStmt, Block
            or LabeledStmt:
        hoist(b, s)
    written(b, s)
    return none

afterInit(b, s):
    open <- scopeAt(b, s.pos)
    outer <- begin(b)
    stmt(b, s.init)
    hoist(b, s.condition)
    emit(b, ifStmt(b, s, none))
    stmts <- finish(b, outer)
    emit(b, stmtBlock(block: Block(
        open: open, stmts: stmts,
        close: scopeAt(b, s.end))))
    return none

exprStmt(b, e):
    if e is TryExpr:
        return try(b, e, none)
    if e is TodoExpr: return todo(b, e)
    if e is MatchExpr:
        return otherChapter(e)
    hoist(b, e)
    if held(b, e) /= none: return none
    if e is CallExpr and e.pushes:
        return pushed(b, e)
    emit(b, stmtExpr(x: direct(b, e)))
    return none

pushed(b, e):
    base <- e.callee.base
    t <- typeOf(b, base)
    list <- expr(b, base)
    if isPointer(t):
        t <- t.under.elem
        list <- exprUnaryOp(op: "ODEREF",
            pos: e.pos, x: list)
    elem <- t.core.elem
    x <- exprCall(callee: exprGlobal(
        object: "append"), pos: e.pos,
        args: [list] + [conv(b, a.value,
            elem) for a in e.args],
        spread: false, rtype: elem)
    emit(b, stmtAssign(pos: e.pos,
        to: [assignExpr(place: list)],
        values: [x]))
    return none
```

An `if` can have statements before its condition, and an `else if` can too, because it is an `if` in a list of its own. With `if val k = next(); ask(k) ?? false`, the condition needs `k`. Then the first part becomes a statement, and both go into a block.

A [declaration with several values](statements.md#declarations-and-assignments) is a node with several children, like a call. For `var` the names are not among the children.

`xs.push(a, b)` as a statement becomes `xs = append(xs, a, b)`. The method of the prelude does the same, but the back end knows this form and makes good code for it.

```pseudo | One node. What is written first is what its operands need.
hoist(b, n):
    if held(b, n) /= none
            or not needsHoist(b, n):
        return none
    if n.implicit is Widen:
        if n is ObjectEntry:
            widen(b, n, n.implicit)
        for x in n.children: hoist(b, x)
        if n is not ObjectEntry:
            widen(b, n, n.implicit)
        return none
    if n.echoes /= none: return echo(b, n)
    if n is BinaryExpr:
        if n.op in ["&&", "||"]
                and needsHoist(b,
                    n.right):
            return shortCircuit(b, n)
        if n.op = "??":
            return orElse(b, n)
    if n.chain /= none: return chain(b, n)
    if n is TryExpr, TodoExpr or StmtExpr:
        return asValue(b, n)
    if n is MatchExpr:
        return otherChapter(n)
    hole <- none
    if n is BinaryExpr and n.op = "|>"
            and n.right is CallExpr
            and n.right.onHole:
        hole <- n.left
    hoistAll(b, n, n.children, hole)
    return none

asValue(b, n):
    r <- temp(b, default(n.type), n)
    define(b, r, none)
    if n is TryExpr: try(b, n, r)
    else if n is TodoExpr: todo(b, n)
    else:
        s <- n.stmt
        to <- Into(var: r)
        if s is IfStmt: sendIf(s, to)
        if s is Block: sendTail(s, to)
        if s is ForStmt: s.gives <- to
        plain(b, s)
    hold(b, n, r)
    return none
```

`hoist` goes down to the first thing that has to go. All that is on the way there goes by `hoistAll`, which keeps the order.

## The order of evaluation

```pseudo | The children of n before the last one that is hoisted are kept in variables, if something that comes later could change them.
hoistAll(b, n, cs, hole):
    last <- 0
    for i in indexes(cs):
        if needsHoist(b, cs[i]): last <- i
    if n is ArgList and outOfOrder(n):
        last <- len(cs)
    else if last = 0 and len(cs) = 2
            and pipesFirst(b, n):
        last <- 1
    for i in indexes(cs):
        c <- cs[i]
        if i >= last:
            was <- b.pipe
            if i > 0 and hole /= none:
                b.pipe <- hole
            hoist(b, c)
            b.pipe <- was
        else:
            ch <- Changes(calls: false,
                vars: [])
            for x in cs[i + 1:last + 1]:
                changes(x, ch)
            early(b, n, i, c, ch)

early(b, n, i, c, ch):
    if n is AssignStmt
            and i < len(n.targets):
        placeFirst(b, c, ch)
        if n.op /= "": wasFirst(b, n, ch)
    else if n is CallExpr and i = 0:
        calleeFirst(b, c, ch)
    else if n is IndexExpr or SliceExpr
            and i = 0:
        placeFirst(b, c, ch)
    else: valueFirst(b, c, ch)
```

1. Find the last child that has to be hoisted. All after it stays in the expression, and so runs later anyway.
2. For each child before it, collect what the children from there up to the last one can change: `Changes` has the variables, and `calls` for "anything that a call can reach".
3. Keep the child in a variable if that can matter.
4. Hoist the last one.

Three kinds of children are no values that can be kept. The left side of an assignment is a place: in `a[i()] = x?` it is `i()` that must be kept, and `a` stays. The callee may be a method, of which only the receiver is a value. And what is indexed must not be copied if it is an array.

```pseudo | Keeping one child. It is hoisted itself first, which may keep it already.
valueFirst(b, n, ch):
    if n is SpreadExpr, Arg, ParenExpr,
            ArgList, ObjectEntry,
                Attribute
            or EmbeddedExpr:
        if n.implicit is Widen:
            hoist(b, n)
            if n is not ObjectEntry:
                return none
        else if n is Arg or ObjectEntry:
            shorthandFirst(b, n, ch)
        for c in n.children:
            valueFirst(b, c, ch)
        return none
    hoist(b, n)
    if n.mode not in ["Value", "Variable"]
            or held(b, n) /= none:
        return none
    if not hasCall(n) and not mayPanic(n)
            and not reads(n, ch):
        return none
    t <- default(n.type)
    v <- temp(b, t, n)
    define(b, v, convertIn(b, n, t, true))
    hold(b, n, v)
    return none

shorthandFirst(b, n, ch):
    if n.object is Var
            and changed(n, ch):
        t <- n.object.type
        v <- temp(b, t, n)
        define(b, v, nameAs(b, n.pos,
            n with implicit: none, t))
        hold(b, n, v)
```

A value can stay where it is if it has no call, cannot panic, and reads nothing that changes. A panic counts because the program must not print something that stands after it. An untyped constant expression can stay too, but no comparison: its operands may change.

```pseudo | Keeping what a call or an assignment begins with.
calleeFirst(b, n, ch):
    if n is ParenExpr:
        return calleeFirst(b, n.inner, ch)
    if n.instance /= none: return none
    if n is InstantiateExpr:
        return calleeFirst(b, n.base, ch)
    if n is NameExpr:
        if n.object is Var:
            valueFirst(b, n, ch)
        return none
    if n is not FieldExpr:
        if n.mode in ["Value",
                "Variable"]:
            valueFirst(b, n, ch)
        else: hoist(b, n)
        return none
    x <- n.base
    s <- n.selects
    if n.object /= none: return none
    late <- (ch.calls or ch.vars /= [])
        and loads(b, n)
    if isBlank(b, x):
        if late:
            loadFirst(b, n, b.pipe, ch)
        return none
    if x.mode not in ["Value",
            "Variable"]: return none
    if s is not Method
            and n.extends = none:
        valueFirst(b, n, ch)
    else if x.mode = "Variable"
            and n.changes
            and not isPointer(typeOf(b,
                x)):
        placeFirst(b, x, ch)
    else if late: loadFirst(b, n, x, ch)
    else: valueFirst(b, x, ch)
    return none

loads(b, n):
    if n.extends /= none:
        return n.extends.how
            = "dereference"
    t <- typeOf(b, n.base)
    return n.selects is Method
        and (t is TypeParam
            or isPointer(t) and not
                n.selects.wantsPointer)

loadFirst(b, n, x, ch):
    t <- typeOf(b, x)
    if not isPointer(t):
        return valueFirst(b, n, ch)
    hoist(b, x)
    hold(b, x, copied(b, x, t))
    return none

copied(b, x, t):
    v <- temp(b, t.under.elem, x)
    define(b, v, exprUnaryOp(
        op: "ODEREF", pos: x.pos,
        x: expr(b, x)))
    r <- temp(b, t, x)
    define(b, r, exprUnaryOp(
        op: "OADDR", pos: x.pos,
        x: localOf(b, v)))
    return r

placeFirst(b, n, ch):
    if n is NameExpr: return none
    if n is ParenExpr:
        return placeFirst(b, n.inner, ch)
    if n is FieldExpr and not n.optional:
        return placeFirst(b, n.base, ch)
    if n is IndexExpr or SliceExpr:
        placeFirst(b, n.children[0], ch)
        for c in n.children[1:]:
            valueFirst(b, c, ch)
        return none
    if n is PrefixExpr and n.op = "*":
        return placeFirst(b, n.value, ch)
    return valueFirst(b, n, ch)

wasFirst(b, n, ch):
    x <- n.targets[0]
    if reads(x, ch):
        t <- typeOf(b, x)
        v <- temp(b, t, x)
        define(b, v, conv(b, x, t))
        hold(b, n, v)
```

A pointer before the dot has one more thing to keep. If the method takes `self`, `p.m(e)` means `(*p).m(e)`, and the operand is what `p` leads to, not `p`. `e` can change that while `p` stays the same. So `loadFirst` makes a copy, and `p` becomes a pointer to the copy. The call stays as it is, and loads from there. For a `p` of a type parameter nobody knows here whether it is a pointer. There the method value `p.m` is kept, for which [the back end](../reading/expressions.md) makes the copy if there is one to make.

`x += e` reads `x` before `e` is worked out. If `e` is hoisted and can change `x`, the old value is kept, and the [assignment](statements.md#declarations-and-assignments) becomes `x = old + e`.

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(xs: List<int>, n: int) { xs[next()] = ask(n) ?? 0; }` | `var .t1 = next(); var .t2 = ask(n); var .t3: int; if (.t2._tag == 1) { .t3 = .t2._0; } if !(.t2._tag == 1) { .t3 = 0; } xs[.t1] = .t3;` |
| `fn f(n: int) int { var x = 1; x += ask(n) ?? 0; return x; }` | `var x = 1; var .t1 = ask(n); var .t2: int; if (.t1._tag == 1) { .t2 = .t1._0; } if !(.t1._tag == 1) { .t2 = 0; } x += .t2; return x;` |
| `fn f(n: int) { count += ask(n) ?? 0; }` | `var .t1 = count; var .t2 = ask(n); var .t3: int; if (.t2._tag == 1) { .t3 = .t2._0; } if !(.t2._tag == 1) { .t3 = 0; } count = (.t1 + .t3);` |
| `fn f(a: int, xs: List<int>, n: int) int { return a + xs[0] + (ask(n) ?? 0); }` | `var .t1 = (a + xs[0]); var .t2 = ask(n); var .t3: int; if (.t2._tag == 1) { .t3 = .t2._0; } if !(.t2._tag == 1) { .t3 = 0; } return (.t1 + .t3);` |

In the second row nothing can change `x`, so `+=` stays. In the third `ask` could change `count`. In the last, `a` alone could stay, but `xs[0]` can panic, and the whole left side of the second `+` is one operand.

### What can change what

```pseudo | What makes a value one that has to be kept.
hasCall(n):
    if n is CallExpr or Element:
        return true
    if n is BinaryExpr and n.op = "|>":
        return true
    if n is TemplateExpr:
        return n.children /= []
    if n is ArrowFn, FnLit or Block:
        return false
    return any(hasCall(c)
        for c in n.children)

mayPanic(n):
    if n is ArrowFn, FnLit or Block:
        return false
    if n is IndexExpr, SliceExpr
            or AssertExpr:
        return true
    if n is BinaryExpr
            and n.op in ["/", "%",
            "<<", ">>"]
            and n.right.const = none:
        return true
    return any(mayPanic(c)
        for c in n.children)

reads(n, ch):
    if n is ArrowFn, FnLit or Block:
        return false
    if n is NameExpr:
        return n.object is Var
            and changed(n, ch)
    if n is Arg or ObjectEntry
            and n.object is Var
            and changed(n, ch):
        return true
    if n is PrefixExpr and n.op = "&":
        return n.value is not NameExpr
            and reads(n.value, ch)
    if n is PrefixExpr and n.op = "*"
            and ch.calls:
        return true
    if n is FieldExpr
            and n.object /= none:
        return ch.calls
            and n.object is Var
            and not n.object.fixed
    if n is FieldExpr, IndexExpr
            or SliceExpr
            and ch.calls:
        return true
    return any(reads(c, ch)
        for c in n.children)

changed(n, ch):
    v <- n.object
    if v in ch.vars: return true
    if not ch.calls or v.fixed:
        return false
    return v.global
        or v.name in sharedNames(n.top)
```

```pseudo | The names of the locals of a declaration that something else than their own statements may change.
sharedNames(top):
    names <- Names(list: [])
    shareIn(top, false, names)
    return names.list

shareIn(n, nested, names):
    for c in n.children:
        if nested and c is AssignStmt:
            for x in c.targets:
                share(x, names)
        if nested and c is IncDecStmt:
            share(c.target, names)
        if c is PrefixExpr and c.op = "&":
            share(c.value, names)
        if c is CallExpr
                and c.callee is FieldExpr:
            x <- c.callee.base
            if c.callee.changes
                    and x.mode
                        = "Variable"
                    and not isPointer(
                        x.type):
                share(x, names)
        shareIn(c, nested
            or c is ArrowFn
                or FnLit, names)

share(x, names):
    if x is ParenExpr:
        share(x.inner, names)
    if x is FieldExpr or IndexExpr:
        share(x.base, names)
    if x is NameExpr:
        append x.name to names.list
```

A call can change a global, but a local only if someone outside has a way to it: a function without a name assigns to it, its address has been taken, or a method with `&self` was called on it. `sharedNames` collects these by name, for the whole declaration at the top of the file. Two variables of one name are then taken for one. That keeps a value too many now and then, and never one too few.

A `val` and a parameter are `fixed` and need no question.

```pseudo | What n can change when it runs.
changes(n, ch):
    if n is CallExpr, Element, TryExpr,
            EchoStmt or YieldStmt:
        ch.calls <- true
    if n is TemplateExpr
            and n.children /= []:
        ch.calls <- true
    if n is BinaryExpr and n.op = "|>":
        ch.calls <- true
    if n is PrefixExpr:
        if n.op = "&":
            changesPlace(n.value, ch)
        if n.op in ["<-", "echo"]:
            ch.calls <- true
    if n is ForStmt and n.over /= none:
        ch.calls <- true
    if n is AssignStmt:
        for x in n.targets:
            changesPlace(x, ch)
    if n is IncDecStmt:
        changesPlace(n.target, ch)
    if n is CallExpr
            and n.callee is FieldExpr
            and n.callee.base /= none:
        changesPlace(n.callee.base, ch)
    for c in n.children: changes(c, ch)

changesPlace(n, ch):
    while n is ParenExpr: n <- n.inner
    if n is NameExpr:
        if n.object is Var:
            append n.object to ch.vars
        return none
    ch.calls <- true
    if n is FieldExpr or IndexExpr:
        changesPlace(n.base, ch)
    return none
```

### Pipes and names

```pseudo | Two cases where the text has another order than the call.
pipesFirst(b, n):
    if n is not BinaryExpr
            or n.op /= "|>":
        return false
    x <- n.left
    to <- n.right
    if x.const /= none: return false
    before <- []
    f <- to
    if to is CallExpr:
        if to.onHole: return false
        f <- to.callee
        i <- first(i
            for i in indexes(to.args)
            if to.args[i].isHole)
        before <- to.args[:i ?? 0]
    if hasCall(x):
        return not fixedCallee(f)
            or any(not isFixed(a)
                for a in before)
    ch <- Changes(calls: false, vars: [])
    for a in before: changes(a, ch)
    changes(f, ch)
    return reads(x, ch)

isFixed(a):
    return all(c.const /= none
        for c in a.children)

fixedCallee(n):
    if n is ParenExpr:
        return fixedCallee(n.inner)
    if n.instance /= none: return true
    if n is InstantiateExpr:
        return fixedCallee(n.base)
    if n is NameExpr:
        return n.object is not Var
    return n is FieldExpr
        and n.object /= none
        and n.object is not Var

outOfOrder(n):
    named <- [a for a in n.children
        if a is Arg and a.label /= none]
    if len(named) < 2
            or not any(hasCall(a)
                for a in n.children):
        return false
    at <- 0
    for a in named:
        if a.to < at: return true
        at <- a.to
    return false
```

In `x |> f(a, _)` the value `x` comes first in the text, and `a` first in the call. If `a` or `f` can notice, `x` is kept, although nothing has to be hoisted. The same with names: `g(b: one(), a: two())` runs `one` first, but `a` is the first parameter. If the names go backwards somewhere and there is a call among them, all arguments are kept.

## Conditions

```pseudo | The right side is only worked out if the left one does not decide.
shortCircuit(b, n):
    hoist(b, n.left)
    t <- default(n.type)
    r <- temp(b, t, n)
    define(b, r, conv(b, n.left, t))
    i <- beginIf(b, n.pos)
    hoist(b, n.right)
    setTo(b, r, n.pos,
        conv(b, n.right, t))
    c <- localOf(b, r)
    if n.op = "||":
        c <- exprUnaryOp(op: "ONOT",
            pos: n.pos, x: c)
    endIf(b, i, n.pos, c, n.end)
    hold(b, n, r)
    return none
```

If only the left side has to be hoisted, `&&` can stay, since the left side runs first anyway. If it is the right one, its statements must not run before the test. So they go into an `if`:

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(a: int, b: int) bool { return a > 1 && (ask(b) ?? 0) == 2; }` | `var .t1 = ‹bool›((a > 1)); if .t1 { var .t2 = ask(b); var .t3: int; if (.t2._tag == 1) { .t3 = .t2._0; } if !(.t2._tag == 1) { .t3 = 0; } .t1 = ‹bool›((.t3 == 2)); } return .t1;` |
| `fn f(a: int, b: int) bool { return (ask(a) ?? 0) == 2 \|\| b > 1; }` | `var .t1 = ask(a); var .t2: int; if (.t1._tag == 1) { .t2 = .t1._0; } if !(.t1._tag == 1) { .t2 = 0; } return ‹bool›((‹bool›((.t2 == 2)) \|\| ‹bool›((b > 1))));` |

## Failures and defaults

```pseudo | a ?? b. The value of a is in v, the result in r.
orElse(b, n):
    hoist(b, n.left)
    t <- typeOf(b, n.left)
    to <- default(n.type)
    v <- temp(b, t, n)
    define(b, v, conv(b, n.left, t))
    r <- temp(b, to, n)
    define(b, r, none)
    x <- localOf(b, v)
    some <- variantOf(t, "Some")
    test <- tagTest("OEQ", t, some, x,
        n.pos)
    i <- beginIf(b, n.pos)
    y <- localOf(b, v)
    if t /= to:
        p <- partOf(t, some, x, n.pos)
        y <- as(b, n.pos, p.type, p.x, to)
    setTo(b, r, n.pos, y)
    endIf(b, i, n.pos, test, n.end)
    i <- beginIf(b, n.pos)
    hoist(b, n.right)
    setTo(b, r, n.pos,
        conv(b, n.right, to))
    test <- exprUnaryOp(op: "ONOT",
        pos: n.pos, x: test)
    endIf(b, i, n.pos, test, n.end)
    hold(b, n, r)
    return none
```

The second `if` asks the tag again, with the opposite. An `if` with an else would do as well, but the back end makes the same code of both.

```pseudo | x? ends the function if x is a failure. The failure is converted to the function's last result.
try(b, n, r):
    x <- n.value
    t <- typeOf(b, x)
    v <- temp(b, t, x)
    hoist(b, x)
    define(b, v, conv(b, x, none))
    a <- localOf(b, v)
    good <- none
    bad <- none
    if t.under is Enum:
        ok <- variantOf(t, "Ok")
            ?? variantOf(t, "Some")
        no <- variantOf(t, "Err")
        good <- partOf(t, ok, a, n.pos)
        if no /= none:
            bad <- partOf(t, no, a, n.pos)
        test <- tagTest("OEQ", t, no
            ?? variantOf(t, "None"), a,
            n.pos)
    else:
        bad <- Typed(type: t, x: a)
        if t.under is Tuple:
            xs <- tupleParts(t, a, n.pos)
            bad <- last(xs)
            good <- joined(n, xs)
        test <- exprBinaryOp(op: "ONE",
            x: bad.x, pos: n.pos,
            y: zero(bad.type, n.pos))
    i <- beginIf(b, n.pos)
    emit(b, stmtReturn(pos: n.pos,
        values: failure(b, n, bad)))
    endIf(b, i, n.pos, test, n.end)
    if r /= none:
        y <- as(b, n.pos, good.type,
            good.x, r.type)
        setTo(b, r, n.pos, y)
    return none

partOf(t, i, x, pos):
    f <- t.under.variants[i].fields[0]
    return Typed(type: f.type,
        x: payload(t, i, 0, x, pos))

tupleParts(t, x, pos):
    es <- t.under.elems
    return [Typed(type: es[i],
        x: exprFieldVal(x: x, pos: pos,
            name: "F" + text(i)))
        for i in indexes(es)]

joined(n, xs):
    if len(xs) = 2: return xs[0]
    return Typed(type: n.type,
        x: exprCompLit(pos: n.pos,
            type: n.type,
            parts: [Part(pos: n.pos,
                field: none, value: x.x)
                for x
                    in xs[:len(xs) - 1]]))

failure(b, n, bad):
    pos <- n.pos
    rs <- b.results
    out <- [zero(t, pos)
        for t in rs[:len(rs) - 1]]
    t <- last(rs)
    if t.under is Enum:
        i <- variantOf(t, "None")
        values <- []
        if i = none:
            i <- variantOf(t, "Err")
            v <- t.under.variants[i]
            f <- v.fields[0]
            values <- [passed(b, n,
                bad, f.type)]
        x <- variantValue(b, t, i, pos,
            values)
    else:
        x <- passed(b, n, bad, t)
    return out + [x]

passed(b, n, bad, to):
    from <- bad.type
    if from.under is Union
            and to.under is Union
            and from /= to
            and from
                not in to.under.members:
        return localOf(b, widened(b, n,
            from, bad.x, to))
    return as(b, n.pos, from, bad.x, to)
```

`?` works on three types: a `Result`, an `Option`, and a tuple or several results whose last one is an error. For each it is known where the failure is and how it is recognised: the variant `Err`, the variant `None`, or an error that is not `nil`. The function's own result has one of these forms as well, and the other results are zeros. An error of type `A | B` may be returned as one of `A | B | C`. That takes the statements of [`widened`](#echo-todo-and-wider-unions), before the `return`.

`ask(n)?` as a statement needs no result, and `r` is `none`.

## Chains

```pseudo | p?.x.y(). All behind the ?. is only worked out if there is a value.
chain(b, n):
    f <- n.chain
    x <- f.base
    if n is BinaryExpr
            and not isBlank(b, x):
        ch <- Changes(calls: false,
            vars: [])
        changes(n.right, ch)
        valueFirst(b, n.left, ch)
    hoist(b, x)
    t <- typeOf(b, x)
    v <- temp(b, t, n)
    define(b, v, conv(b, x, t))
    pipe <- b.pipe
    if isBlank(b, x): b.pipe <- none
    y <- localOf(b, v)
    some <- variantOf(t, "Some")
    test <- tagTest("OEQ", t, some, y,
        n.pos)
    r <- none
    if n.mode /= "NoValue":
        r <- temp(b, default(n.type), n)
        define(b, r, none)
    i <- beginIf(b, n.pos)
    p <- partOf(t, some, y, n.pos)
    append Over(node: x, type: p.type,
        x: p.x)
        to b.over
    path <- chainPath(n, f)
    saved <- [Was(type: e.type,
        mode: e.mode)
        for e in path]
    for e in path:
        e.type <- e.inner.type
        e.mode <- e.inner.mode
    for e in path: chainArgs(b, e, x)
    if r = none:
        emit(b, stmtExpr(x: expr(b, n)))
    else:
        y <- expr(b, n)
        if typeOf(b, n) /= r.type:
            y <- variantValue(b, r.type,
                variantOf(r.type, "Some"),
                n.pos, [y])
        setTo(b, r, n.pos, y)
    for k in indexes(path):
        e <- path[k]
        e.type <- saved[k].type
        e.mode <- saved[k].mode
    b.over <- b.over[:len(b.over) - 1]
    endIf(b, i, n.pos, test, n.end)
    b.pipe <- pipe
    hold(b, n, r ?? v)
    return none

chainPath(n, f):
    path <- [n]
    while n /= f:
        if n is BinaryExpr:
            n <- n.right
            if n is CallExpr:
                n <- n.callee
        else if n is CallExpr:
            n <- n.callee
        else: n <- n.base
        append n to path
    return path

chainArgs(b, e, x):
    if e is BinaryExpr:
        hoist(b, e.left)
        e <- e.right
    if e is CallExpr:
        if any(needsHoist(b, a)
                for a in e.args):
            chainLoad(b, e.callee, x)
        hoistAll(b, e, e.args, none)

chainLoad(b, f, x):
    if f is InstantiateExpr: f <- f.base
    if f is not FieldExpr
            or not loads(b, f):
        return none
    t <- typeOf(b, x)
    if isPointer(t):
        o <- last(b.over)
        o.x <- localOf(b, copied(b, x, t))
        return none
    v <- temp(b, typeOf(b, f), f)
    define(b, v, expr(b, f))
    hold(b, f, v)
    return none
```

A chain goes on to the end: in `p?.x.y()` without a value neither `x` nor `y` is looked at, nor the arguments of `y`. The result is an `Option` of what the last link gives, or that itself if it is an `Option` already.

Inside of the `if`, `p` is a value and no `Option`. For this time the pair in `over` says so. The checker has given `p?.x` the type that it has outside, `?int`. Inside it is an `int`, so the types along the path are changed, and put back when it is done. `inner` is the type and mode that the link has inside; for the last it is that of the field or of the call.

```bodies-written | A chain with a method call whose argument prints. The argument is in the `if`.
fn f(p: ?*Point) ?int { return p?.move(next()); }
```

A chain can stand on the right of a pipe, `x |> p?.m()`. Then `x` was before it in the text, and is kept if needed.

## echo, todo and wider unions

```pseudo | Three that have statements of their own.
echo(b, n):
    x <- n.echoes
    hoist(b, x)
    t <- default(typeOf(b, x))
    v <- temp(b, t, n)
    define(b, v, conv(b, x, t))
    emit(b, echoed(n.pos, n.place,
        implicit(n.pos, t, basic("any"),
            localOf(b, v))))
    hold(b, n, v)
    return none

echoed(pos, place, x):
    at <- exprConst(pos: pos,
        type: basic("string"),
        value: quoted(place))
    return stmtExpr(
        x: callTo("Gloss_echo", pos,
            [at, x]))

todo(b, n):
    if n.message /= none:
        x <- conv(b, n.message,
            basic("string"))
    else:
        x <- exprConst(pos: n.pos,
            type: basic("string"),
            value: quoted(""))
    emit(b,
        stmtExpr(x: callTo("Gloss_todo",
        n.pos, [x])))
    return none

widen(b, n, c):
    if n is Arg or ObjectEntry:
        x <- nameAs(b, n.pos, n, c.from)
    else: x <- expr(b, n)
    hold(b, n,
        widened(b, n, c.from, x, c.to))
    return none

widened(b, n, from, x, to):
    v <- temp(b, from, n)
    define(b, v, x)
    r <- temp(b, to, n)
    define(b, r, none)
    ms <- from.under.members
    for k in indexes(ms):
        f <- k + 1
        if from.under.hasNil: f <- f + 1
        test <- tagTest("OEQ", from,
            f - 1,
            localOf(b, v), n.pos)
        i <- beginIf(b, n.pos)
        x <- exprFieldVal(x: localOf(b,
            v),
            pos: n.pos,
            name: "V" + text(k + 1))
        j <- index(ms[k],
            to.under.members)
        setTo(b, r, n.pos, unionOf(n.pos,
            to, j, x))
        endIf(b, i, n.pos, test, n.end)
    return r
```

`echo` prints the value of an expression with its file and line, and gives the value. As a [statement](statements.md#statements), `echo x;`, it needs no variable for that: `x` is converted to `any` and handed over. `todo` panics, and so has no value that anyone can use.

An `int | string` for a place that takes `int | string | bool` is not another view of the same bytes: the numbers and fields of the members differ. So there is one `if` for each member. A union with `nil` alone keeps the 0, because the zero value of the wider one is `nil` too.

## Blocks that have a value

```pseudo | A note on the last statement of each branch says where its value goes: to a variable, or out of the function.
sendTail(n, to):
    if n.tail /= none: n.tail.goes <- to

sendIf(s, to):
    sendTail(s.then, to)
    if s.elseIf /= none:
        sendIf(s.elseIf, to)
    if s.elseBlock /= none:
        sendTail(s.elseBlock, to)

tailStmt(b, s, to):
    if s is ExprStmt
            and s.expr.mode /= "NoValue":
        return tailValue(b, s.expr, to)
    if s is IfStmt: sendIf(s, to)
    if s is Block: sendTail(s, to)
    if s is ForStmt and s.forever:
        s.gives <- to
    return plain(b, s)

tailValue(b, e, to):
    if to is Return:
        returnValue(b, e)
        return none
    hoist(b, e)
    setTo(b, to.var, e.pos,
        conv(b, e, to.var.type))
    return none
```

`val s = if c { "a" } else { "b" }` declares a variable, sends both [[tails]] to it, and writes the `if` as a statement. An `if` that is itself the last statement of a branch hands the note down. A `loop` hands it to its `break`s. For the body of a function the note says `Return`, and no variable is needed. [[`match` => 3.7]] uses the same notes for its arms.

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(c: bool) string { val s = if c { "a" } else { "b" }; return s; }` | `var .t1: string; if c { .t1 = "a"; } else { { .t1 = "b"; } } var s = .t1; return s;` |
| `fn f(n: int) int { if n > 1 { ask(n) ?? 0 } else { n } }` | `if (n > 1) { var .t1 = ask(n); var .t2: int; if (.t1._tag == 1) { .t2 = .t1._0; } if !(.t1._tag == 1) { .t2 = 0; } return .t2; } else { { return n; } }` |
| `fn f() int { val x = loop { if next() > 3 { break count; } }; return x; }` | `var .t1: int; for { if (next() > 3) { .t1 = count; break; } } var x = .t1; return x;` |

## Why so

A back end with expressions that contain statements would need none of this. It exists in many compilers, and then each of their later steps has to know it. Here [[one step => 3.33]] of the back end does much the same as this page, for calls in operands. It cannot help, because it sees the `if` after the statement was cut into pieces.

The other simple way is to keep every operand, always. It is right, and it would make the compiler's own code slower to compile and harder to read in a debugger. Most kept values are gone again after [[register allocation]].

## Cost

Without the kept answers `needsHoist` would go over the tree below a node for each node above it. `sharedNames` goes over a declaration once, when it is first asked for. In most functions nothing is hoisted, and both are never needed.

## What can wait

Begin with `??`, `?` and the values of `if`, and let `valueFirst` keep each operand that is no constant. Then leave out `reads`, `changed`, `sharedNames`, `changes`, `hasCall` and `mayPanic`: they only find out what need not be kept. `placeFirst` and `calleeFirst` are needed from the beginning. Chains and wider unions come when a program has them.

## How to test your own

Programs that print from every operand. Take a call with three operands, and let each be one of these: a variable, a global, `next()`, `xs[i]`, a field through a pointer, a `??`, a `?`, an `if`. Let some of them change what others read. A small interpreter that works out a tree strictly from left to right tells what must be printed. Such an interpreter and random functions were compared with the compiler while this page was written. Short functions with one hoisted value find more than long ones, for in a long one all is kept anyway.

These were planted in the pseudocode, and each was found:

{{check bodies-planted}}
| Mistake |
| --- |
| the operands before the hoisted one keep their places |
| a variable that changes later is not held |
| a value that may panic is taken for one without effect |
| && works out its right side in any case |
| x += f() reads x behind the call |
| the place that is assigned to is held as a value |
| names in the wrong order are left to the call |
| a closure that assigns to a local is forgotten |
| the arguments of a chain are worked out before its test |
