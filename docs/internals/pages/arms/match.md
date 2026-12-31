title: Lowering a match
tab: Lowering match
search: How the front end of the Gloss compiler writes a match into the unit as a switch: the subject in a variable, one case for each arm, tests, names and guards, a match that gives a value, and guards that need statements of their own.
need: Required.
chapter: 3.7
place: 1

```arms-written | A function like `area` of the running program, with whole numbers in `Rect`, and what is in the unit.
fn f(s: Shape) f64 { match s { Circle(r) => 3.14 * r * r, Rect(w, h) => f64(w * h), _ => 0.0 } }
```

A match does two things at once: it asks which arm takes the value, and it gives names to parts of the value. The back end knows no patterns. It has a `switch` with cases, `if`, comparisons and variables. So each arm becomes a case with a condition, and at the start of the case stand variables, one for each name.

Above, the enum is [a struct with a tag](../unit/enums.md), and since all arms only ask for the variant, the switch is over the tag. That is the *keyed* form, which has [a page of its own](keyed.md). This page has what every match has in common, and the *plain* form, a switch without a value whose cases are conditions, tried from the top:

```arms-written | The second arm asks more than which variant it is, so the cases are conditions.
fn f(s: Shape) int { return match s { Rect(w, 2) => w, Rect(w, h) if w > h => h, _ => 0 }; }
```

[Patterns](patterns.md) turns a pattern into tests and names, and has `if val`, `for val` and `val P = v`. [Types](types.md) has unions, `match typeof` and `x is T`.

## How these pages go on from 3.5

The writer is the one of [chapters 3.5](../bodies/statements.md) and 3.6. Where a line of theirs changes, it is shown with its neighbours: a line with `-` goes, one with `+` comes. The first change gives the writer four more fields: `pos` is where the function begins, `stands` belongs to [guards](#names-in-a-guard), and `round` and `yielder` to [loops over iterators](../loops/iterators.md#the-body) and [generators](../loops/generators.md).

```arms-change statements | The end of `writer` in [Writing a function body](../bodies/statements.md#the-writer).
-         apart: none)
+         apart: none, pos: pos, stands: [],
+         round: none, yielder: none)
```

{{check arms-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `hoist`, `needsHoist`, `temp`, `define`, `setTo` | write what an expression needs before it, and ask whether it needs anything; a new variable; its declaration, with a value or `none`; an assignment to it | [Hoisting](../bodies/hoisting.md) |
| `typeOf`, `conv`, `default` | the type of an expression; its element, converted to a type; the type that an untyped constant gets | [Expressions](../bodies/expressions.md) |
| `emit`, `begin`, `finish`, `scopeAt`, `localOf` | append a statement; begin a list of its own, and end it; the place of a scope; the element that reads a variable | [Function bodies](../bodies/statements.md#the-writer) |
| `stmt`, `panics` | one statement; a call of `panic` with a text | [Function bodies](../bodies/statements.md#statements) |
| `found`, `allOf`, `anyOf` | the tests and names of an arm; tests joined by `&&` and by `\|\|` | [Patterns](patterns.md) |
| `keyedArms`, `switchKey` | the arms of the keyed form, or `none`; what it switches on | [The keyed form](keyed.md) |
| `typeSwitch` | `match typeof` of an interface | [Types](types.md) |
| `functionsIn` | the functions that a node makes: for an `ArrowFn` or a `FnLit` a list of itself, for all others but elements none | [Elements](../elements/elements.md#what-runs-when) |

## What the checker has left

{{check arms-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `subject`, `typeof` | a match | the expression after `match`; and for `match typeof(x)` the `x`, else `none` |
| `arms` | a match | its arms, in order |
| `unchecked` | a match | whether the package is [code translated from Go](../ref/path-rules.md). There a match on an interface, a pointer, a function or a map may leave values out on purpose, and the program goes on behind it |
| `guard` | an arm | the condition after `if`, or `none` |
| `narrowed` | an arm | [the variables](types.md) that are the subject with a smaller type: at most one, or none |
| `words` | a function without a name, or a part of an element that becomes one | the names that are written in it |

`body` of an arm is a statement. An arm `p => e` has `e` as an [expression statement](../bodies/hoisting.md#what-has-to-go), and one with braces has a block.

The records that the pseudocode makes for itself:

| Record | Fields |
| --- | --- |
| `Plan` | what is the same for all arms of a match: `value`, the subject's variable with its type; `byType`, whether arms name types; `keyed` and `key`, for the keyed form; `to`, the variable for the match's value, or `none`; `pos` |
| `Switch` | a switch that is being written: its `init`, `tag` or `over`, and the `cases` so far; `outer`, the list that goes on behind the case |
| `Case` | one case of it: `pos`; `values`, the constants or conditions, of which one has to fit, or in their place [`types`](types.md), and then `values` is none; `open` and `close`, where its scope begins and ends; `stmts` |
| `Found` | what an arm asks and names: `tests`, a list of conditions that must all hold, and `names` |
| `NamedPart` | a variable `var` and the `part` of the value that it is, a `Typed` |
| `Typed` | an element `x` and its `type` |

## The whole match

```pseudo | Writes match m. The value goes to the variable r, or nowhere if r is none.
match(b, m, r):
    s <- m.typeof ?? m.subject
    hoist(b, s)
    t <- default(typeOf(b, s))
    byType <- isUnion(t)
        and (m.typeof /= none
            or any(a.types /= none
                for a in m.arms))
    if m.typeof /= none and not byType:
        return typeSwitch(b, m, s, r)
    v <- temp(b, t, s)
    p <- Plan(pos: m.pos, byType: byType,
        keyed: false, value: none,
        key: none, to: r)
    arms <- m.arms
    k <- keyedArms(m, t)
    if k /= none:
        p.keyed <- true
        arms <- k
    if k = none and mayMiss(m, byType):
        arms <- arms
            + [Arm(pos: m.pos,
                pattern: none,
                guard: none, keys: [])]
    if any(waits(b, a) for a in arms):
        open <- scopeAt(b, m.pos)
        outer <- begin(b)
        subject(b, p, v, s)
        tryArms(b, m, p, arms)
        stmts <- finish(b, outer)
        emit(b,
            stmtBlock(
                block: Block(open: open,
                    stmts: stmts,
                    close: scopeAt(b,
                        m.end))))
        return none
    w <- beginSwitch(b, m.pos)
    outer <- begin(b)
    subject(b, p, v, s)
    w.init <- finish(b, outer)
    if p.keyed:
        p.key <- switchKey(p.value, m.pos)
        w.tag <- p.key.x
    for a in arms: arm(b, w, p, a)
    endSwitch(b, w, m.end)
    return none

isUnion(t):
    return t.under is Union

subject(b, p, v, s):
    define(b, v, conv(b, s, v.type))
    p.value <- Typed(type: v.type,
        x: localOf(b, v))
```

The subject gets a variable, so that it is worked out once however many arms look at it. Even a name gets one: a guard may change the variable `s`, and the next arm must not see that. It is declared *in* the switch, in its first part, so its scope ends with it. If a guard waits there are several switches, and a block around them holds the variable.

A match is a statement or stands in an expression. As a statement its arms run and nothing is kept. In an expression it is [hoisted](../bodies/hoisting.md#what-has-to-go) like a `?`: `asValue` makes a variable, and each arm sets it.

```arms-change hoisting | In `exprStmt` of Hoisting: a match as a statement. An `if` or a block between braces is then a statement as well.
      if e is MatchExpr:
-         return otherChapter(e)
+         return match(b, e, none)
+     if e is StmtExpr:
+         return stmt(b, e.stmt)
      hoist(b, e)
```

```arms-change hoisting | In `hoist`: a match as a part of an expression is a value that needs statements.
-     if n is TryExpr, TodoExpr or StmtExpr:
+     if n is TryExpr, TodoExpr,
+             MatchExpr or StmtExpr:
          return asValue(b, n)
-     if n is MatchExpr:
-         return otherChapter(n)
```

```arms-change hoisting | In `asValue`: the variable is `r`.
      else if n is TodoExpr: todo(b, n)
+     else if n is MatchExpr: match(b, n, r)
      else:
```

## The switch

```pseudo | A switch is written case by case. Each case has a scope that ends where the next begins.
beginSwitch(b, pos):
    return Switch(open: scopeAt(b, pos),
        pos: pos, init: [], tag: none,
        over: none, cases: [],
        outer: none)

beginCase(b, w, c):
    endCase(b, w, c.pos)
    c.open <- scopeAt(b, c.pos)
    append c to w.cases
    w.outer <- begin(b)

endCase(b, w, pos):
    if w.cases /= []:
        c <- last(w.cases)
        c.stmts <- finish(b, w.outer)
        c.close <- scopeAt(b, pos)

endSwitch(b, w, end):
    endCase(b, w, end)
    emit(b,
        stmtSwitch(open: w.open,
            pos: w.pos, init: w.init,
            tag: w.tag, over: w.over,
            cases: w.cases,
            close: scopeAt(b, end)))
```

The order of these calls matters, for `scopeAt` notes the places in the order in which a reader meets them. A case ends where the next arm starts, and the last one at the end of the match.

```pseudo | One arm: its condition, its names, its body.
arm(b, w, p, a):
    if a.pattern = none:
        beginCase(b, w,
            Case(pos: a.pos, values: []))
        why <- "no arm of the match "
            + "takes the value"
        emit(b, panics(a.pos, why))
        return none
    f <- found(p, a)
    beginCase(b, w,
        Case(pos: a.pos,
            values: questions(b, p, a,
                f)))
    declareParts(b, f.names)
    armBody(b, a, p.to)
    return none

armBody(b, a, r):
    if r /= none:
        a.body.goes <- Into(var: r)
    stmt(b, a.body)

declareParts(b, names):
    for n in names:
        define(b, n.var, n.part.x)

questions(b, p, a, f):
    if p.keyed:
        return [exprConst(pos: a.pos,
            type: p.key.type, value: k)
                for k in a.keys]
    c <- none
    if not p.byType:
        c <- allOf(f.tests, a.pos)
    else if f.tests /= []:
        c <- anyOf(f.tests, a.pos)
    g <- a.guard
    if g /= none and not waits(b, a):
        y <- guardTest(b, g, f.names)
        if c = none: c <- y
        else:
            c <- exprBinaryOp(
                op: "OANDAND", x: c,
                pos: g.pos, y: y)
    if c = none: return []
    return [c]
```

A variable that the checker made for a [smaller type](types.md) has no place in the source. It gets the place of the function.

```arms-change hoisting | In `define` of Hoisting.
+     pos <- v.pos ?? b.pos
-     emit(b, stmtAssign(pos: v.pos,
+     emit(b, stmtAssign(pos: pos,
-         to: [assignDef(pos: v.pos,
+         to: [assignDef(pos: pos,
              name: v.name, type: v.type)],
          values: values))
```

A case with no value at all is the default, and the back end takes it when no other case fits, wherever it stands. `questions` gives an empty list for an arm that asks nothing: `_`, or a name. In a match by type an arm may have several types, of which one has to fit, so its tests are joined by `||`.

A test without an answer to give stands as `true`. That is what `allOf` makes of no tests, and `case true` is what an arm with a name gets. Only `_` in a match by type becomes a default there. Both run the same way.

```pseudo | Whether to add an arm for a value that no arm takes, in a match that has not the keyed form.
mayMiss(m, byType):
    if m.unchecked: return false
    if any(a.guard = none
            and (a.pattern is WildcardPat
                or a.pattern.var /= none)
                    for a in m.arms):
        return false
    return not byType
```

[The checker](../patterns/search.md) has proved that every value has an arm. Where the proof is long, the match gets an arm that panics all the same:

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(p: (bool, int)) int { return match p { (true, n) => n, (false, _) => 0 }; }` | `var .t1: int; switch var .t2 = p; { case (.t2.F0 == true): var n = .t2.F1; .t1 = n; case (.t2.F0 == false): .t1 = 0; default: panic(‹any›("no arm of the match takes the value")); } return .t1;` |

It costs a few bytes that never run. If the checker is ever wrong, the program stops here and does not go on with a zero value. Where one look shows that all is taken, no arm is added: one without a guard is `_` or a name, or it is the keyed form or a match by type. There the checker has only had to see that every variant, or every member, has an arm of its own. (Gloss's compiler counts them once more, and adds the arm if one is missing.)

## Names in a guard

The case `Rect(w, h) if w > h` has a difficulty of order. `w` and `h` are declared inside of the case, but the guard belongs to its condition, before them. So the guard cannot read variables. While it is written, a name *stands for* the part of the value itself. In the listing at the top of the page `w > h` has become `int(.t2._1) > int(.t2._2)`.

```pseudo | The guard, with the names of the arm standing for their parts.
guardTest(b, g, names):
    b.stands <- names
    x <- conv(b, g, basic("bool"))
    b.stands <- []
    return x
```

```arms-change statements | `localOf` of Writing a function body looks there first.
  localOf(b, v):
+     for s in b.stands:
+         if s.var = v: return s.part.x
      return exprLocal(var: useOf(b, v))
```

`stands` is empty before. A match in another guard makes that one wait, a match behind `&&` turns the `&&` into an `if`, and a function without a name has a writer of its own.

That is possible as long as the guard is one expression. It is not if the guard needs statements of its own, as `ask(k)?` or a `??` do, nor if a function in the guard uses a name. Such a function [captures variables](../bodies/statements.md#variables-are-numbers), and a part of a value is none.

```pseudo | Whether the guard of an arm has to wait for its names.
waits(b, a):
    if a.guard = none: return false
    names <- [v.name
        for v in varsIn(a.pattern)
            + a.narrowed]
    return needsHoist(b, a.guard)
        or insideUses(a.guard, names)

varsIn(p):
    vs <- []
    if p.var /= none: vs <- [p.var]
    for q in p.parts:
        vs <- vs + varsIn(q.pattern)
    for q in p.elements:
        vs <- vs + varsIn(q)
    return vs

insideUses(n, names):
    for f in functionsIn(n):
        if any(w in names
                for w in f.words):
            return true
    return any(insideUses(c, names)
        for c in n.children)
```

The question goes by the names as they are written. If the function has a parameter of the same name, the answer is a needless yes, and the program is right either way.

## Guards that wait

```arms-written | The guard needs statements. They stand in a switch before the one that has the body.
fn f(s: Shape) int { return match s { Circle(r) => int(r), Rect(w, h) if (ask(w) ?? 0) > h => w, _ => 0 }; }
```

The arms before the one that waits are cases of a switch as usual. Its default has the rest:

{{check arms-read above}}
| In the listing | What it is |
| --- | --- |
| `var .t1: int; {` | the value of the match, and the block around all switches |
| `var .t2 = s;` | the subject |
| `switch { case (.t2._tag == 0): var r = .t2._0; .t1 = int(r); default:` | the arm that does not wait, and the default for the arms from the one that waits on |
| `var .t3 = false;` | `ok`: whether the pattern fits and the guard holds |
| `switch { case (.t2._tag == 1): var w = int(.t2._1); var h = int(.t2._2);` | the pattern alone, and the names for the guard |
| `var .t4 = ask(w); var .t5: int; if (.t4._tag == 1) { .t5 = .t4._0; } if !(.t4._tag == 1) { .t5 = 0; }` | what the guard needs before it |
| `.t3 = ‹bool›((.t5 > h)); }` | the guard |
| `switch { case .t3: var w = int(.t2._1); var h = int(.t2._2);` | the second switch asks `ok`, and declares the names once more |
| `.t1 = w; default:` | the body, and the default for the arms behind |
| `switch { case true: .t1 = 0; } } } }` | those arms: they begin again with a switch |
| `return .t1;` | behind the match its value is used |

```pseudo | The arms with some that wait. An arm that waits has others behind it, but in code translated from Go it may be the last.
tryArms(b, m, p, arms):
    i <- first(i for i in indexes(arms)
        if waits(b, arms[i]))
    if i = 0:
        return guardFirst(b, m, p, arms)
    w <- beginSwitch(b, m.pos)
    for a in arms[:i ?? len(arms)]:
        arm(b, w, p, a)
    if i /= none:
        beginCase(b, w,
            Case(pos: arms[i].pos,
                values: []))
        tryArms(b, m, p, arms[i:])
    endSwitch(b, w, m.end)
    return none

guardFirst(b, m, p, arms):
    a <- arms[0]
    g <- a.guard
    ok <- temp(b, basic("bool"), g)
    define(b, ok,
        exprConst(pos: g.pos,
            type: ok.type,
            value: "false"))
    f <- found(p, a)
    w <- beginSwitch(b, a.pos)
    beginCase(b, w,
        Case(pos: a.pos,
            values: questions(b, p, a,
                f)))
    declareParts(b, f.names)
    hoist(b, g)
    setTo(b, ok, g.pos,
        conv(b, g, ok.type))
    endSwitch(b, w, a.end)
    b.locals <- [without(v, f.names)
        for v in b.locals]
    w <- beginSwitch(b, a.pos)
    beginCase(b, w,
        Case(pos: a.pos,
            values: [localOf(b, ok)]))
    declareParts(b, f.names)
    armBody(b, a, p.to)
    if len(arms) > 1:
        beginCase(b, w,
            Case(pos: arms[1].pos,
                values: []))
        tryArms(b, m, p, arms[1:])
    endSwitch(b, w, a.end)
    return none

without(v, names):
    if any(n.var = v for n in names):
        return none
    return v
```

The names are declared twice, since the first set lives in a case that ends before the body begins. Declared outside of both, a name of an arm that did not fit would hold a part that does not exist, such as the string of a variant that is not there. Reading a part twice is safe, since nobody else can change the subject's variable. The [locals](../bodies/statements.md#variables-are-numbers) are found by their number, so `without` takes the first set out of the list without closing the gap: the numbers stay used, and the same variables get new ones for the second set.

`b.locals` has an entry for each declaration in the order of the declarations in the unit, and the reader counts them the same way. If the two counts differ by one, every name behind reads another variable. Look at this first if a program goes wrong only behind a match.

## Why so

**Why a switch, and not a chain of ifs?** The back end turns a switch without a value into such a chain. But its first part can hold the variable, and one procedure writes both forms. It has a price: a `break` in an arm means the loop around the match, and in the unit it would leave the switch. So [such a `break` gets a label](../bodies/statements.md#labels-break-and-defer).

**Why no decision tree?** Compilers of functional languages often share tests between arms: if the first arm has found that the value is a `Rect`, the second need not ask. Gloss asks again. In return a match is written in one pass, an arm at a time, and the order of the guards is that of the source by itself. The keyed form removes the most frequent repetition.

## Cost

One pass over the arms, and one over each pattern. A waiting guard puts the rest of the arms one level deeper, so a match with a hundred of them would nest a hundred switches.

## What can wait

Begin with the plain form and no waiting guards: `match` without its middle, `arm`, `questions` and the switch. An arm whose guard waits can be refused with a message until `tryArms` is there. `mayMiss` needs its first two questions, for a switch has at most one default.

## How to test your own

Compare [the unit itself](../bodies/statements.md#how-to-test-your-own), element by element, with the one in the archive of the compiler, and look at the first difference. For running programs, let every guard print: `k if say(k) > 1` shows both the order of the tests and how often each runs.

These were planted in the pseudocode of this chapter, and each was found by at least one of the made programs:

{{check arms-planted}}
| Mistake |
| --- |
| the guard is asked before the pattern |
| a guard that needs statements writes them before the switch |
| the names of a waiting arm keep their first numbers |
| the subject is not kept in a variable |
| an arm's scope ends with its body |
