title: Types in arms and conditions
tab: Matching on types
search: How the front end of the Gloss compiler writes a match on a union by type, match typeof on an interface, x is T, and conditions behind which a name has a smaller type, and when && has to become an if for it.
need: Required for unions and interfaces. A first version without them can leave the page out.
chapter: 3.7
place: 4

```arms-written | A union matched by type. In each arm x is the member.
fn f(x: int | string | bool) int { return match x { int => x + 1, string | bool => 0 }; }
```

The arms of a match on a union name types, not patterns. They bind no new name either. In the arm `int` the name `x` itself has the type `int`. The checker calls this [[narrowing]], and to the writer it means one thing: where the source has one `x`, the unit has two or three variables, and each use of the name has to read the right one.

The checker has settled that already. [For each place where a name gets a smaller type](../patterns/match.md#a-match-on-the-type) it has made a variable of its own, with the same name and the smaller type, and the uses of the name in that place point to it. So the writer declares that variable, or lets it stand for the part, and need not look at the uses at all.

{{check arms-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `isUnion`, `beginSwitch`, `beginCase`, `endSwitch`, `armBody` | the switch, case by case | [A match](match.md) |
| `tagTest`, `typeOf`, `expr`, `implicit` | a comparison of a tag; an expression and its type; a conversion | [Expressions](../bodies/expressions.md) |
| `define`, `changes`, `changed` | a variable of the compiler; what a node can change, and whether a name is among it | [Hoisting](../bodies/hoisting.md) |
| `scopeAt`, `begin`, `finish`, `stmt` | scopes, lists of statements, one statement | [Function bodies](../bodies/statements.md) |
| `apart` | the functions inside of a node | [Elements](../elements/elements.md) |

{{check arms-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `types` | an arm | the types it names, with `none` for `nil`; `none` in place of the list if it names none |
| `asked` | `x is T` | the type `T`, or `none` for `nil` |
| `narrows` | an `if`, an `&&` | the names that have a smaller type in the block, or in the right side: a `Narrowed` for each |
| `test` | a `Narrowed` | the `x is T` that shows it. Its `var` is the variable with the smaller type |
| `asserts` | a field, `p.x.a` | whether `p.x` has a smaller type here because an arm says so: that `type`, with the `name` of the field `a` in it |

## A union

```pseudo | The tests and the name of an arm with types, and the number and the field of a member.
typesOf(x, a, f):
    ts <- a.types ?? []
    for t in ts:
        append tagTest("OEQ", x.type,
            memberTag(x.type, t), x.x,
            a.pos) to f.tests
    for v in a.narrowed:
        append Named(var: v,
            part: member(x, ts[0], a.pos))
                to f.names

memberTag(u, t):
    if t = none: return 0
    i <- index(t, u.under.members)
    if u.under.hasNil: return i + 1
    return i

member(x, t, pos):
    i <- index(t, x.type.under.members)
    return Typed(type: t,
        x: exprFieldVal(x: x.x, pos: pos,
            name: "V" + text(i + 1)))
```

`member` counts from the place of the type in the union. The [layout](../unit/sums.md) has the fields `V1`, `V2` and so on, in the order of the members, and one called `Nil` that nobody reads. The tag counts from 0, but with `nil` among the members it is `nil` that has the 0, and the others move up by one.

An arm for one type makes the subject's name a variable of that type. An arm for several, `string | bool`, has the subject as it was, and `_` too: nothing is `narrowed`. If the subject is an expression without a name, there is nothing to narrow either.

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(x: nil \| int \| string) int { return match x { nil => 0, int => x, string if len(x) > 1 => 2, _ => 3 }; }` | `var .t1: int; switch var .t2 = x; { case (.t2._tag == 0): .t1 = 0; case (.t2._tag == 1): var x = .t2.V1; .t1 = x; case ((.t2._tag == 2) && ‹bool›((len(.t2.V2) > 1))): var x = .t2.V2; .t1 = 2; default: .t1 = 3; } return .t1;` |

As in every match, the names stand for their parts while the guard is written.

## An interface

```pseudo | A match typeof of a value that is no union. The switch has the subject in over.
typeSwitch(b, m, s, r):
    w <- beginSwitch(b, m.pos)
    w.over <- TypeOf(pos: s.pos,
        x: inInterface(b, s).x)
    for a in m.arms:
        beginCase(b, w,
            Case(pos: a.pos,
                types: a.types ?? []))
        for v in a.narrowed:
            define(b, v,
                holds(inInterface(b, s),
                    v.type, a.pos).x)
        armBody(b, a, r)
    endSwitch(b, w, m.end)
    return none

inInterface(b, e):
    t <- typeOf(b, e)
    if t is not TypeParam:
        return Typed(type: t,
            x: expr(b, e))
    to <- basic("any")
    return Typed(type: to,
        x: implicit(e.pos, t, to,
            expr(b, e)))

holds(x, t, pos):
    if isUnion(x.type):
        return member(x, t, pos)
    return Typed(type: t,
        x: exprAssert(x: x.x, pos: pos,
            type: t, from: x.type))
```

An interface has no tag that the front end could read. The type is behind the first word of the value, and how to compare it is [the back end's knowledge](../bodies/expressions.md). So here the unit has a switch of another sort, over the type of a value, with types in its cases. In the unit's element `over` takes the place of `tag`: it is `TypeOf`, with the place and the value. A case has `types` in place of `values`, with `none` for `nil`, and no types at all for the default. The switch gets no variable in its first part. In an arm the name is declared by an assertion, `x.(T)`, which cannot fail there.

A type parameter is no interface. `match typeof(x)` with `x: T` first puts the value into an `any`, and the switch asks that.

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(x: any) int { return match typeof(x) { int => x, string => len(x), _ => 0 }; }` | `var .t1: int; switch typeof(x) { case int: var x = x.(int); .t1 = x; case string: var x = x.(string); .t1 = len(x); default: .t1 = 0; } return .t1;` |
| `fn f<T any>(x: T) int { return match typeof(x) { int => x, _ => 0 }; }` | `var .t1: int; switch typeof(‹any›(x)) { case int: var x = ‹any›(x).(int); .t1 = x; default: .t1 = 0; } return .t1;` |
| `struct Own { x: any } fn f(p: Own) int { return match typeof(p.x) { Base => p.x.a, _ => 0 }; }` | `var .t1: int; switch typeof(p.x) { case Base: .t1 = p.x.(Base).a; default: .t1 = 0; } return .t1;` |

In the last row the subject is a path, `p.x`, and there is no name that could become another variable. The checker lets the arm use a field of it, `p.x.a`, and notes there what `p.x` is. The writer reads the part each time, from the path itself. It cannot have changed: an assignment to `p.x` in such an arm is refused.

```arms-change expressions | In `field` of Expressions: a field of a path that is known to hold a type.
+     a <- e.asserts
+     if a /= none:
+         x <- holds(inInterface(b, e.base),
+             a.type, e.base.pos)
+         return exprFieldVal(x: x.x,
+             pos: e.pos, name: a.name)
      s <- e.selects
      if s is Method
              and e.base.mode = "TypeExpr":
```

```arms-change expressions | In `narrowedRead`: a union that is known to hold a member.
      x <- expr(b, e)
      b.raw <- was
+     if isUnion(e.narrowed):
+         return holds(
+             Typed(type: e.narrowed, x: x),
+             e.type, e.pos).x
```

## x is T

```pseudo | The test, and the variables behind it.
isTest(b, e):
    t <- typeOf(b, e.value)
    return tagTest("OEQ", t,
        memberTag(t, e.asked),
        expr(b, e.value), e.pos)

narrowedPart(b, n):
    e <- n.test
    x <- Typed(type: typeOf(b, e.value),
        x: expr(b, e.value))
    return Named(var: n.var,
        part: holds(x, n.var.type, e.pos))

declareNarrowed(b, ns):
    for n in ns:
        define(b, n.var,
            narrowedPart(b, n).part.x)

guardedBlock(b, s):
    open <- scopeAt(b, s.then.pos)
    outer <- begin(b)
    declareNarrowed(b, s.narrows)
    for t in s.then.stmts: stmt(b, t)
    stmts <- finish(b, outer)
    return Block(open: open, stmts: stmts,
        close: scopeAt(b, s.then.end))
```

```arms-change expressions | In `bare` of Expressions.
+     if e is IsExpr: return isTest(b, e)
      if e is CastExpr:
```

On a union, `x is T` is the comparison of the tag. (On an interface it is not allowed: `match typeof` asks that.) Behind it the name has the smaller type at two places.

**In the block of an `if`**, `if x is int { … }`, the variable is declared at the start of the block.

```arms-change statements | In `ifStmt` of Writing a function body.
-         then <- block(b, s.then)
+         then <- guardedBlock(b, s)
```

**In the right side of `&&`**, `x is int && x > 1`, no variable can be declared, for this is an expression. It is the case of [the guard](match.md#names-in-a-guard) once more, and has the same answer. While the right side is written, the name stands for the part.

```arms-change expressions | In `binary` of Expressions.
+     names <- b.stands
+     b.stands <- names
+         + [narrowedPart(b, n)
+             for n in e.narrows]
      y <- conv(b, e.right, t)
+     b.stands <- names
      b.context <- was
```

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(x: int \| string) int { if x is int && x > 1 { return x; } return 0; }` | `if ((x._tag == 0) && ‹bool›((x.V1 > 1))) { var x = x.V1; return x; } return 0;` |

## When && needs a copy

The part is read when the right side uses the name, and that may be too late:

```arms-written | h sets y to a string. The language says that y > 2 still has the number that was tested.
fn both(b: bool, n: int) bool { return b && n > 1; }
fn f(x: int | string) bool { var y = x; val h = () => { y = "a"; return true; }; return y is int && both(h(), y); }
```

If `y` stood for the part here, the program would read the number of a `y` that holds a string by then. So the right side gets a variable after all, and `&&` becomes [the `if` that it is when its right side has to be hoisted](../bodies/hoisting.md#conditions). This is one of the rare reasons to hoist an expression that has nothing in it that cannot be written.

```pseudo | Whether a name with a smaller type is used behind something that can change it, or in a function.
needsCopy(n):
    vs <- [x.var for x in n.narrows]
    return any(readsLate(n.right,
        x.test.value, vs,
        Changes(calls: false, vars: []))
            for x in n.narrows)

readsLate(n, e, vs, ch):
    if n is NameExpr:
        return n.object in vs
            and n.object.name
                = e.object.name
                    and changed(e, ch)
    if any(usesOne(f, vs)
            for f in apart(n)):
        return true
    if n is ArrowFn or FnLit:
        ch.calls <- true
        return false
    for c in n.children:
        if readsLate(c, e, vs, ch):
            return true
    changes(n, ch)
    return false

usesOne(n, vs):
    if n is NameExpr:
        return n.object in vs
    return any(usesOne(c, vs)
        for c in n.children)
```

`readsLate` goes through the right side in the order in which it runs. `ch` collects what has been changed on the way, as in the [order of evaluation](../bodies/hoisting.md#what-can-change-what). At a use of the name it asks whether the *old* variable, the one that was tested, may be another by now.

A function inside is a second reason. It runs at a time that nobody knows, and it can capture only a variable. Such a function also counts as something that may change anything, although making it changes nothing. That gives a copy too many now and then, and the compiler does it so.

```arms-change hoisting | In `needsHoist` of Hoisting.
-         if n.op = "??": return true
+         if n.op = "??" or needsCopy(n):
+             return true
          if n.op = "|>"
```

```arms-change hoisting | In `hoist`.
          if n.op in ["&&", "||"]
-                 and needsHoist(b,
+                 and (needsHoist(b,
-                     n.right):
+                     n.right)
+                 or needsCopy(n)):
              return shortCircuit(b, n)
```

```arms-change hoisting | In `shortCircuit`: the variables are declared in the `if`.
      i <- beginIf(b, n.pos)
+     if n.op = "&&":
+         declareNarrowed(b, n.narrows)
      hoist(b, n.right)
      setTo(b, r, n.pos,
          conv(b, n.right, t))
```

## Why so

**Why a variable for each type and not one that is converted at each use?** Because of the closures and pointers: `() => x + 1` in an arm captures a number. And because all later stages then know the type of a name from its declaration, without asking where the name is used.

**Why does the arm copy the member instead of reading it at each use?** The arm may assign to the variable that was tested, through a pointer or by a call, and the name in the arm still has the value of the test. A copy that nobody writes to costs nothing in the machine code.

## Cost

`readsLate` is asked for each `&&` whose left side has an `is`, and goes through the right side once for each name. The compiler keeps the answer with that of `needsHoist`.

## What can wait

`x is T` in an `if`, and `match` by type, come first. `&&` can always take the way over `needsCopy`: let it answer true when `narrows` is not empty. Then `stands` is needed for guards only.

## How to test your own

Let the right side of an `&&` change the name that the left side has tested, in every way there is: by a call of a function that captures it, by a method with `&self`, through a pointer, in an operand before and in one behind. The answer must always be that of the moment of the test. Then the same with a guard.

{{check arms-planted}}
| Mistake |
| --- |
| nil is counted behind the members |
| a name is read late, behind a call that changes it |
| a name counts as unchanged behind every call |
| an arm with several types asks for all of them |

## What the compiler gets wrong

These pages say what is right. Gloss's own compiler does otherwise in some programs of this chapter. The check of the site compiles each, and complains when one has been mended, so that it leaves this list:

{{check arms-faults}}
| Mistake of the compiler | Program | What happens |
| --- | --- | --- |
| && has no copy for a name that a function in its right side reads | `x is int && call(() => x > 3)` | an internal error |
| an element behind && has a function that reads the name | `x is int && renders(<Badge label="a" count={x}/>)` | an internal error |
| a guard has an element with a function that reads a name of the arm | `k if renders(<Badge label="q" count={k}/>) => k` | an internal error |
| the subject of a match by type is not hoisted | `match x ?? "none" { int => 1, string => 2 }` | an internal error |
| an if whose name is assigned to in its block | `if y is int { y = 5; }` | the 5 goes to the variable of the block, and `y` has the old value behind it. In an arm of a match the assignment is refused, and it should be here |
