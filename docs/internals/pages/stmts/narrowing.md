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
| `type` | the `*T` that the path has while it is narrowed |
| `root` | the object of the first name |

`root` is there for shadowing. If another `p` is declared further inside, then `p` there is another variable, and the entry does not fit.

```pseudo | The narrowed type of the node e, or none. path(e) is the text of a name or of fields of one.
narrowed(e):
    if e is not NameExpr
            and e is not FieldExpr
            or stored(e)
            or e.parent is PrefixExpr
            and e.parent.op = "&":
        return none
    p <- first(q for q in here.paths
        if q.key = path(e))
    if p = none or findName(root(e))
            /= p.root:
        return none
    return p.type
```

[Every expression](../operands/modes.md#down-and-up) asks this. `stored(e)` is true for the left side of the assignment that is looked at: in `p = None` the variable itself is meant, with its own type. So it is behind `&`.

A narrowed name is not only for the reader. The back end needs no test for a `*T`, and a `?*T` is [[a pointer that may be 0 => 3.13]], so nothing has to be copied. The checker writes down the node with its older type, and [[the writer of the unit => 3.5]] reads the variable and changes the type.

## What a test shows

```pseudo | The paths that are there if the condition c is true, with some = true, or if it is false.
tests(c, some):
    ps <- shownBy(c, some)
    ch <- changesIn(c)
    return [p for p in ps
        if not spoiled(p, ch)]

shownBy(c, some):
    if c is ParenExpr:
        return shownBy(c.inner, some)
    if c is not BinaryExpr: return []
    chain <- "||"
    test <- "=="
    if some:
        chain <- "&&"
        test <- "!="
    if c.op = chain:
        return shownBy(c.lhs, some)
            + shownBy(c.rhs, some)
    if c.op /= test: return []
    if code(c.rhs) = "None":
        return pathOf(c.lhs)
    if code(c.lhs) = "None":
        return pathOf(c.rhs)
    return []

pathOf(e):
    k <- path(e)
    if k = none or code(root(e))
            in here.never:
        return []
    t <- optionPointer(typed(e))
    o <- findName(root(e))
    if t = none or o = none: return []
    return [Path(key: k, type: t,
        root: o)]
```

`a != None && b != None` shows both, if it is true. If it is false, one of the two is absent and nobody knows which. With `||` and `==` it is the other way round. `!(p == None)` shows nothing, and no other form does.

A path that is narrowed already has the type `*T`, so `optionPointer` gives nothing for it, and the older entry stays.

## An if

```pseudo | if a; c { } else { }. ps are paths; show adds those that are not known yet and returns their keys, and forget takes keys away.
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
    yes <- []
    no <- []
    is1 <- []
    if c /= none:
        truth(c, "if")
        is1 <- members1(c)
        yes <- tests(c, true)
        no <- tests(c, false)
    enter()
    for p in is1: smaller(p[0], p[1])
    m <- show(yes)
    valueBlock(s.then, t)
    forget(m)
    leave()
    if s.binding /= none
            and c = none:
        leave()
        enter()
    m <- show(no)
    if s.elseIf /= none:
        branch(s.elseIf, t)
    else if s.elseBlock /= none:
        valueBlock(s.elseBlock, t)
    else: lastIf(s, t)
    leave()
    leave()
    if s.elseIf = none
            and s.elseBlock = none
            and (ends(s.then)
            or jumpsAway(s.then)):
        here.guards <- here.guards + m
    else: forget(m)

show(ps):
    new <- []
    for p in ps:
        if not any(q.key = p.key
                for q in here.paths):
            append p.key to new
            here.paths <-
                here.paths + [p]
    return new

forget(ks):
    here.paths <- [p
        for p in here.paths
        if p.key not in ks]
```

A name of the head is in scope in the condition and in all branches. The names of `if val P = v` hold in the first block only, for where the pattern does not match they are bound to nothing. `if val Some(x) = v; c { }` is refused: with a `;` the declaration comes first and is no test, so it cannot have [[a pattern that may fail => 2.15]].

### After the if

`if p == None { return; }` is a guard: whoever gets past it has a `p`. So if there is no else, and the block does not let anyone through, then what holds for the false condition holds for the rest of the statements around. `here.guards` keeps the keys, and [`statements`](functions.md#statement-by-statement) takes them away at the end of the list.

```pseudo | Whether the block b ends with a break or a continue of its own.
jumpsAway(b):
    if b.stmts = []: return false
    s <- b.stmts[len(b.stmts) - 1]
    return s is BreakStmt
        or s is ContinueStmt
        or s is Block and jumpsAway(s)
```

This is less than [`leaves`](ends.md#the-rule), which would be right too: after `if p == None { if c { break; } else { continue; } }` the compiler knows nothing of `p`.

## && and ||

The right side of `a && b` runs only if `a` was true, and that of `a || b` only if it was false. [The operator](../operands/operators.md#and) shows it before it looks at the right side. In `logic(e)` these lines stand between those that look at the two sides:

```stmts-part | In `logic(e)`, in place of `y <- valued(e.rhs, b)`.
    enter()
    if e.op = "&&":
        for p in members1(e.lhs):
            smaller(p[0], p[1])
    m <- show(tests(e.lhs,
        e.op = "&&"))
    y <- valued(e.rhs, b)
    forget(m)
    leave()
```

## What ends it

Three things can change what a path holds: an assignment to a part of it, a store through some pointer, and other code that runs.

```pseudo | After an assignment to the node t. After anything that runs code of which nothing is known here. After the call e, and after a pipeline or an element.
changedBy(t):
    if t is NameExpr:
        here.paths <- [p
            for p in here.paths
            if p.key /= code(t)
                and not startsWith(
                    p.key,
                    code(t) + ".")]
    else: changedByCall()

changedByCall():
    here.paths <- [p
        for p in here.paths
        if not far(p)]

far(p):
    return contains(p.key, ".")
        or not inFunction(p.root)

afterCall(e):
    f <- unparen(e.callee)
    if modeOf(f) = TypeExpr:
        return none
    if modeOf(f) = BuiltinMode
            and code(f) in quiet():
        return none
    changedByCall()

afterRun(e):
    changedByCall()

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

A variable of the function can be reached by its name alone. So an assignment to `p` ends `p` and all paths that begin with it, and no call can touch `p`. It is otherwise with `a.next`. The node behind `a` may be known elsewhere by another name, and a call, or a store `b.next = None`, may change it. So they end every path with a dot, whatever its name. A variable of the package is as open as a field: every function can assign to it. `inFunction(o)` says that `o` is declared in a function, its parameters included.

`afterCall` and `afterRun` belong to [[calls => 2.11]]: whoever has checked a call, its arguments included, calls them. A conversion runs nothing, and of the language's functions those in `quiet` change no memory that a path can go through. Code can run without a call being seen, too, and `changedByCall` is called there as well:

| Where | What runs |
| --- | --- |
| `x \|> f`, after it | `f` |
| `` `${x}` ``, `echo x`, after it | the method `string` of `x` |
| `<Name ... />`, after it | the function `Name` |
| [`yield v`](loops.md#yield), after it | the loop that takes the value |
| [`for x in it`](loops.md#what-is-gone-through) over an iterator, before the body | the iterator |

### Loops

At the start of a loop's body two ways meet: from above, and from its end. What a test above has shown must hold for both. So before the head is looked at, everything ends that the loop changes anywhere:

```pseudo | What the node n changes: the names that it assigns, and "." if it stores through memory or runs unknown code.
changesIn(n):
    out <- []
    for c in n.children:
        if c is AssignStmt:
            for t in c.targets:
                if t is NameExpr:
                    out <- out
                        + [code(t)]
                else:
                    append "." to out
        if runs(c): append "." to out
        out <- out + changesIn(c)
    return out

runs(c):
    return c is CallExpr, Element,
            YieldStmt or EchoStmt
        or c is TemplateExpr
            and c.values /= []
        or c is BinaryExpr
            and c.op = "|>"
        or c is ForStmt and c.isRange
            and c.init.values[0].value
                is not Literal

spoiled(p, ch):
    return p.root.name in ch
        or far(p) and "." in ch

changedIn(s):
    expose(exposes(s))
    ch <- changesIn(s)
    here.paths <- [p
        for p in here.paths
        if not spoiled(p, ch)]

exposes(n):
    out <- []
    for c in n.children:
        if c is ArrowFn or FnLit:
            out <- out + shared(c, c)
        else:
            if c is PrefixExpr
                    and c.op = "&"
                    and bare(c.operand)
                        /= none
                    and not vouched(c):
                out <- out
                    + [bare(c.operand)]
            out <- out + exposes(c)
    return out

lasting(ps, b):
    ch <- changesIn(b)
    return [p for p in ps
        if not spoiled(p, ch)]
```

The condition of a loop shows something for its body, [as in an `if`](loops.md#the-forms). The third part of `for a; c; p` runs behind the body, so for it only holds what the body leaves alone: `lasting`. In `for var p = first; p != None; p = p.next { }` the `p.next` is allowed, as long as the body does not assign to `p`.

In a loop over `x in e` inside of the loop, the type of `e` is not known yet when this is asked, and it might be an iterator. It counts as one, unless a number or another literal is written there.

`tests` uses `changesIn` as well. In `p != None && { p = None; true }` the right side undoes what the left one has shown.

### Functions and defer

The body of an arrow function runs at another time. So it begins with nothing narrowed, and what was known outside holds again behind it. The block of a `defer` is the same:

```pseudo | Around a body that runs at another time.
setAside(e):
    expose(shared(e, e))
    before <- [here.paths, here.guards]
    here.paths <- []
    here.guards <- []
    return before

takeBack(before):
    here.paths <- before[0]
    here.guards <- before[1]
```

And such a body can assign to `p`. From where it is made, every call may change `p`, although `p` is a name in the function: `val f = () => { p = None; };` and later `f()`. The same goes for `val q = &p;` and later `*q = None`. Such a name is **exposed**, and it is not narrowed again to the end of the declared function. `here.never` has these names.

```pseudo | From here on the names ns can be changed from elsewhere. The second is called after &e has been looked at.
expose(ns):
    here.never <- here.never + ns
    here.paths <- [p
        for p in here.paths
        if p.root.name not in ns]

exposed(e):
    if bare(e) /= none
            and not vouched(e.parent):
        expose([bare(e)])

vouched(a):
    c <- a.parent
    if c is Arg: c <- c.parent.parent
    return c is CallExpr
        and code(c.callee)
            in ["unsafe.Pointer",
                "unsafe.pointer"]
```

```pseudo | The names of variables outside of f that the arrow function f assigns to, in it or in a function inside of it, or whose address it takes. ownIn says that f has declared the name before n.
shared(n, f):
    out <- []
    for c in n.children:
        ns <- []
        if c is AssignStmt:
            ns <- [t for t in c.targets
                if t is NameExpr]
        if c is PrefixExpr and c.op = "&"
                and bare(c.operand)
                    /= none:
            ns <- [c.operand]
        out <- out + [bare(t)
            for t in ns
            if not ownIn(t, bare(t),
                f)]
        out <- out + shared(c, f)
    return out

ownIn(n, name, f):
    if n = f: return false
    return any(declares(c, name)
            for c in n.parent.children
            if c.start < n.start)
        or ownIn(n.parent, name, f)
```

`setAside` calls `expose` before the body of the function is looked at, and `&e` calls `exposed`, in [`address`](../operands/changing.md#taking-an-address) after the line `x <- expr(v, h)`. A loop has to know it before: a function that is made at the end of the body can be called at the beginning of the next turn. So [`changedIn`](#loops) exposes what the loop exposes anywhere.

[`bare` and `declares`](../operands/changing.md#a-constant-that-is-pointed-to) are those of the page on changing. The names go by text, so another variable of the same name is not narrowed either. That is cautious, and hardly ever noticed. An address that goes into `unsafe.Pointer` does not count: whoever writes `unsafe` vouches for what happens there, and the runtime does this with variables that it goes on using.

{{check stmts-says}}
| In a function, `near` a parameter of the type `?*Pen` | What the checker says |
| --- | --- |
| `if near != None { near.ink = 1; }` | accepted |
| `near.ink = 1;` | `near.ink undefined (type Option<*Pen> has no field or method ink): near may be None; test it first (if near != None { ... }), or unwrap it` |
| `if near == None { return absent(); } near.ink = 1;` | accepted |
| `if near == None { save(); } near.ink = 1;` | `near.ink undefined (type Option<*Pen> has no field or method ink): near may be None; test it first (if near != None { ... }), or unwrap it` |
| `if near == None \|\| c { return absent(); } near.ink = 1;` | accepted |
| `if near != None && near.ink > 1 { save(); }` | accepted |
| `val f = () => near.ink; if near != None { _ = f; }` | `near.ink undefined (type Option<*Pen> has no field or method ink): near may be None; test it first (if near != None { ... }), or unwrap it` |
| `if near != None && near.next != None { near.next.ink = 1; }` | accepted |
| `if near != None && near.next != None { save(); near.next.ink = 1; }` | `near.next.ink undefined (type Option<*Pen> has no field or method ink): near.next may be None; test it first (if near.next != None { ... }), or unwrap it` |
| `var p = near; if p != None { save(); p.ink = 1; p = p.next; }` | accepted |
| `var p = near; if p == None { return absent(); } for c { p.ink = 1; p = None; }` | `p.ink undefined (type Option<*Pen> has no field or method ink): p may be None; test it first (if p != None { ... }), or unwrap it` |
| `for var p = near; p != None; p = p.next { save(); }` | accepted |
| `for c { if near == None { continue; } near.ink = 1; }` | accepted |

## A member of a union

`x is int` shows something else. `x` has the type `int | string`, and a value of it is larger than an `int`: it has [[a word that says which it is => 3.14]]. The same memory cannot be read with a smaller type. So the narrowed `x` is another variable. At the beginning of the block the `int` is taken out of the union and copied into it.

```pseudo | The names that the condition c shows to be a member of their union, if it is true, each with the type.
members1(c):
    if c is ParenExpr:
        return members1(c.inner)
    if c is BinaryExpr and c.op = "&&":
        return members1(c.lhs)
            + members1(c.rhs)
    if c is IsExpr
            and c.value is NameExpr
            and code(c.typ) /= "nil":
        return [[code(c.value),
            typeOf(c.typ)]]
    return []
```

`smaller(name, t)` enters a variable `name` with the type `t` into the innermost scope. It may be assigned to if the older one may. The checker writes the new object down with the node of the `if` or the `&&` that made it, in the table [[`implicits` => 2.18]]. In an arm of a `match` a type does the same for the name behind `match`: [[2.15]].

Nothing has to end this kind of narrowing. What other code does to the older variable does not reach the copy. It goes the other way too: an assignment in the block changes the copy, and behind the block the older value is back. The program below prints 5 and then 1. Whoever has written `u = 5` will not expect it, and it is the price of the copy.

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

## What the compiler does wrongly

The compiler of today ends narrowing in fewer places. Each of these programs is accepted, and follows a pointer that is `nil`:

{{check stmts-crashes}}
| Program | What it misses |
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
| `fn at(p: ?*N) int { if p == None { for { L: { break; } } } return p.v; } fn main() { _ = at(None); }` | [the `break` below a label](ends.md#what-the-compiler-does-wrongly) |

`N` has the fields `v: int` and `next: ?*N`, and `G` is a variable of the package. The others do harm, as their names say:

{{code docs/internals/running/stmtscrash.gl cut}}

{{code docs/internals/running/stmtscrash.gl cuts}}

{{code docs/internals/running/stmtscrash.gl gives}}

`W` holds the node `n`, and its method `string` calls `cut(self.n)`. `drop()` sets `G` to `None`.

One more has nothing to do with the rule: `a.next.v + cutting(a)` crashes too, because the back end reads `a.next` after the call. The language says that operands are evaluated from left to right. With numbers the same fault gives a wrong sum: [[3.16]] has the order.

## What stays open

A second task can store into `a.next` between the test and the use. No rule about one function can see that, and a program that lets two tasks change one variable [[without a lock => 8.20]] is wrong already.

## Why so

One could have left it at `match` and `if val Some(p) = near`, which bind a new name to what was found. They need no rule for its end. But in a list or a tree every step would need a name of its own, and a loop like that in `sum` a second variable.

A name for each path is less than what compilers can do. A finer analysis would know which calls store into which types. It would make the acceptance of a program depend on the body of a function that it calls. Here a call ends it, always, and the message says what to do.

## Cost

`changesIn` walks over each loop once, and over a loop inside of a loop once more for each level. `here.paths` seldom has more than three entries, so a list is as good as a map.

## What can wait

[The first subset](../plan/first.md) has no pointers that may be absent. A second version can begin with names alone and add paths with fields later: std and the compiler use both. `is` can wait until there are unions.

## How to test your own

Make programs that walk through lists with `if`, loops, calls that cut the list, arrow functions, `defer`, `&` and blocks in conditions. Compare what your checker accepts with the compiler's, and expect the differences of the table above. Then run what yours accepts, with random answers for the other conditions. Not one may stop at a pointer that is `nil`. The site's check runs 1,500 functions.
