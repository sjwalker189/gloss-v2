title: Elements
tab: Writing elements
search: How the Gloss compiler checks and writes elements such as <Div class="a">text</Div>: a tag that is a struct becomes a construction, one that is a function a call, with attributes, text and its white space, children, and parts that become functions of their own.
need: Only programs with elements need it. They are for user interfaces.
chapter: 3.9
place: 1

```arms-written | An element whose tag is a struct. Below it is a value of this struct, with functions of the package for the text and for the part in braces.
fn f(n: int) Node<int> { return <Box id="a" size={n}>Hello {n}</Box>; }
```

[The lexer](../lexer-modes.md) and [the parser](../exprs/operands.md) have made a node of the element, with a tag, attributes and what stands between the tags. The rest is short. A tag that is a struct is a construction, and one that is a function is a call. The compiler knows no names of tags and nothing of HTML. All that is particular to one kind of user interface is in the package that declares the *node type*.

`Node<int>` above is such a type, an interface. Its package has four functions that the compiler calls by their names:

| Function | Is given | For |
| --- | --- | --- |
| `text` | a string | text between the tags |
| `child` | a `fn() any` | an expression in braces |
| `component` | a `fn()` with a node as its result | an element whose tag is a function |
| `fragment` | nodes | `<>…</>` |

Three of them take functions, not values. The package decides when to call them, and how often. If `n` is a signal, `{n}` can be worked out again when it changes, without the rest of the element. This is the reason for everything on this page that is not simple.

## What the checker does

1. A tag is a name, or `pkg.Name`. It has to be a struct type or a function with one result, and neither may have type parameters.
2. An attribute is a field of the struct, or a parameter of the function. If there is none of the name, one with a `_` behind it is taken: `type` is `type_`, since `type` is a word of the language. If the struct has neither, but a map `attrs`, the attribute becomes an entry of it, and `data-id` finds its place there. Else it is an error.
3. The value has to fit the type. For an attribute without a value the type must be `bool`. If the type is an enum with the variants `Static` and `Reactive`, such as `Prop<string>`, or with `Some` and `None`, as `Option` is, the value has to fit what is inside.
4. A parameter without a default value needs an attribute, and so does a field that has neither a default nor a zero value, such as a `*Point`. This is [the rule of a construction](../callsch/construct.md). A parameter `children` never needs one.
5. If there is something between the tags, a field or parameter `children` has to be a list of nodes, and there may be no attribute `children` as well.
6. The type of the element is the struct, or the result of the function. A fragment has the type that its place expects.
7. In a part that becomes a function of its own (below), `return`, `x?`, `yield`, and a `break` or `continue` of a loop outside are refused. They would leave a function that is called later, by somebody else.

{{check arms-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `tag` | an element | `none` for a fragment. Else a `TypeName` or a `Func`, with the type that the element `returns` |
| `attributes` | an element | in order: `name`, and the `value`, an expression, or the `text` of a string |
| `content` | an element | what is between the tags, in order |
| `lines`, `isElement` | a part of the content | the lines of a text, else `none`, and the part is an expression, its `value`; whether it is an element without braces |
| `kit` | a node type | the symbols of `text`, `child`, `component`, `fragment` |

Each parameter of a `Func` has `name`, `type` and `default`, as a field has.

{{check arms-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `writer`, `addLocal`, `begin`, `finish`, `emit`, `closure` | a function without a name | [Function bodies](../bodies/statements.md) |
| `hoist`, `hoistAll` | what an expression needs before it | [Hoisting](../bodies/hoisting.md) |
| `conv`, `as`, `variantOf`, `variantValue` | expressions and enums | [Expressions](../bodies/expressions.md) |
| `callInstance`, `defaultOf` | a call of a generic function; a default value | [Calls](../bodies/calls.md) |

## The element

```pseudo | Element e as an element of the unit. want is the node type that its place expects, which only a fragment asks for.
elementValue(b, e, want):
    if e.tag = none:
        return kitCall(e.pos, want,
            want.kit.fragment,
            childValues(b, e, want))
    if e.tag is TypeName:
        return elementOf(b, e,
            e.tag.returns)
    x <- ownFunction(b, e, e.tag.returns,
        none)
    return kitCall(e.pos, e.tag.returns,
        e.tag.returns.kit.component, [x])

kitCall(pos, node, name, args):
    return callInstance(name, node.args,
        pos, args)

elementOf(b, e, t):
    fs <- t.under.fields
    parts <- []
    for i in indexes(fs):
        f <- fs[i]
        a <- givenFor(e, fs, f)
        x <- none
        if f.name = "children"
                and e.content /= []:
            x <- childList(b, e, f.type)
        else if a /= none:
            x <- attributeValue(b, a,
                f.type)
        else if f.name = "attrs":
            x <- otherAttributes(b, e, fs,
                f.type)
        if x = none and f.default /= none:
            x <- defaultOf(b, f.default,
                f.type, e.pos)
        if x /= none:
            append Part(pos: e.pos,
                field: i, value: x)
                    to parts
    return exprCompLit(pos: e.pos,
        type: t, parts: parts)

fieldOf(name, fs):
    return first(f for f in fs
        if f.name = name) ?? first(f
            for f in fs
                if f.name = name + "_")

givenFor(e, fs, f):
    return first(a for a in e.attributes
        if fieldOf(a.name, fs) = f)

otherAttributes(b, e, fs, t):
    parts <- []
    for a in e.attributes:
        if fieldOf(a.name, fs) = none:
            k <- exprConst(pos: a.pos,
                type: basic("string"),
                value: quoted(a.name))
            append Entry(pos: a.pos,
                key: k,
                value: attributeValue(b,
                    a, t.under.elem))
                        to parts
    if parts = []: return none
    return exprCompLit(pos: e.pos,
        type: t, parts: parts)
```

For a struct, go through its fields, and not through the attributes: a field gets its attribute, the children, the map of the other attributes, or its default value. Fields without any of these are left out and are zero.

```arms-change expressions | In `bare` of Expressions.
      if e is IsExpr: return isTest(b, e)
+     if e is Element:
+         return elementValue(b, e,
+             typeOf(b, e))
```

```pseudo | The value of an attribute for a field of type t.
attributeValue(b, a, t):
    v <- a.value
    i <- none
    if isReactive(t):
        i <- variantOf(t, "Static")
        to <- inside(t, i)
        if v /= none:
            x <- ownFunction(b, a, to, v)
            return variantValue(b, t,
                variantOf(t, "Reactive"),
                a.pos, [x])
    else if t.under is Enum
            and variantOf(t, "None")
                /= none:
        i <- variantOf(t, "Some")
    if i /= none:
        return variantValue(b, t, i,
            a.pos,
            [plainValue(b, a,
                inside(t, i))])
    return plainValue(b, a, t)

isReactive(t):
    return t.under is Enum
        and variantOf(t, "Static") /= none
            and variantOf(t, "Reactive")
                /= none

inside(t, i):
    v <- t.under.variants[i]
    return v.fields[0].type

plainValue(b, a, t):
    if a.value /= none:
        return conv(b, a.value, t)
    if a.text = none:
        return exprConst(pos: a.pos,
            type: t, value: "true")
    return exprConst(pos: a.pos, type: t,
        value: quoted(a.text))
```

If the type has `Static` and `Reactive`, a text or no value becomes a `Static`, and an expression a `Reactive` with a function that works it out. So `title={name}` follows `name`, and nobody has written a function. If the type is an `Option`, the value goes into a `Some`.

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(n: int) Node<int> { return <Box hidden note="x" type="t" data-id="7" size={n}/>; }` | `return ‹Node<int>›(Box{1: Prop<bool>{3: 1, 1: true}, 2: n, 3: Option<string>{2: 1, 1: "x"}, 4: "t", 5: Map<string, Prop<string>>{"data-id": Prop<string>{3: 1, 1: "7"}}});` |
| `fn f(s: string) Node<int> { return <Box id={s}/>; }` | `return ‹Node<int>›(Box{0: Prop<string>{3: 2, 2: fn() { return s; }}});` |

## What is between the tags

```pseudo | The children as nodes, and the text without the white space of the source's lines.
childList(b, e, t):
    parts <- [Part(pos: none, field: none,
        value: x)
            for x in childValues(b, e,
                t.under.elem)]
    return exprCompLit(pos: e.pos,
        type: t, parts: parts)

childValues(b, e, node):
    out <- []
    for c in e.content:
        if c.lines /= none:
            s <- trimmed(c.lines)
            x <- exprConst(pos: e.pos,
                type: basic("string"),
                value: quoted(s))
            if s /= "":
                append kitCall(e.pos,
                    node, node.kit.text,
                    [x]) to out
        else if c.isElement:
            t <- node
            if c.value.tag /= none:
                t <- c.value.tag.returns
            append as(b, c.value.pos, t,
                elementValue(b, c.value,
                    node), node) to out
        else:
            append kitCall(c.value.pos,
                node, node.kit.child,
                [ownFunction(b, c.value,
                    basic("any"),
                    c.value)]) to out
    return out

trimmed(ls):
    out <- []
    for i in indexes(ls):
        t <- ls[i]
        if i > 0:
            while t /= ""
                    and isSpace(t[:1]):
                t <- t[1:]
        if i < len(ls) - 1:
            while t /= ""
                    and isSpace(
                        t[len(t) - 1:]):
                t <- t[:len(t) - 1]
        if t /= "": append t to out
    return join(out, " ")
```

Text is written over several lines so that the source looks well, and these line breaks and blanks are not meant. The rule is that of JSX:

1. Split the text into its lines.
2. Take the white space at the start of each line but the first, and at the end of each but the last.
3. Leave out the empty lines, and join the others with one blank.
4. If nothing is left, there is no child.

So the blank in `Hello {n}` stays, since it stands at the end of the last line, and a text that is only a line break between two tags is no child. Whoever wants a blank at a line break writes `{" "}`.

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f() Node<int> { return <Bare>  one\n    two  \n\n</Bare>; }` | `return ‹Node<int>›(Bare{3: List<Node<int>>{text<int>("  one two")}});` |
| `fn f(n: int) Node<int> { return <><Lone size={n}/> and </>; }` | `return fragment<int>(‹Node<int>›(Lone{0: n}), text<int>(" and "));` |

(`\n` stands for a line break here.) White space is what `isSpace` of [Function bodies](../bodies/statements.md) takes: a carriage return too, so that a file from Windows gives the same text, but not a no-break space. An element between the tags is made at once, and converted to the node type. Anything in braces goes to `child` as a function, also an element in braces.

## A component

```pseudo | An element whose tag is a function: a call in the order of the parameters, in a function that component gets.
componentCall(b, e):
    args <- []
    for p in e.tag.params:
        a <- givenFor(e, e.tag.params, p)
        if a /= none:
            append attributeValue(b, a,
                p.type) to args
        else if p.name = "children":
            append childList(b, e, p.type)
                to args
        else:
            append defaultOf(b, p.default,
                p.type, e.pos) to args
    return exprCall(
        callee: exprGlobal(
            object: e.tag.symbol),
                pos: e.pos, args: args,
                spread: false,
                rtype: none)

ownFunction(b, n, t, v):
    f <- writer(n.pos, [t], b)
    addLocal(f, Var(name: "", type: t))
    outer <- begin(f)
    if v /= none:
        hoist(f, v)
        x <- conv(f, v, t)
    else:
        hoistAll(f, n, partsNow(n, true),
            none)
        x <- componentCall(f, n)
    emit(f,
        stmtReturn(pos: n.pos,
            values: [x]))
    stmts <- finish(f, outer)
    b.temps <- f.temps
    return closure(b, f, n.pos,
        "fn() " + t.text,
        Body(stmts: stmts, end: n.end))
```

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(n: int) Node<int> { return <Badge label="x" count={next()}>hi</Badge>; }` | `return component<int>(fn() { return Badge("x", next(), List<Node<int>>{text<int>("hi")}); });` |

The whole call is in the function, with all attributes. So a component runs when the package makes it a part of the page, and what it sets up can be taken down with it.

A parameter without an attribute gets [its default value](../bodies/calls.md), as in a call. The `children` get an empty list if there are none.

## What runs when

An element has parts that are worked out where it stands, and others that belong to functions. Three places ask which is which: [hoisting](../bodies/hoisting.md), for a `??` in an attribute needs its statements before the element only if it is worked out there; the [guards of a match](../arms/match.md#names-in-a-guard); and [conditions with `is`](../arms/types.md#when-needs-a-copy).

```pseudo | The parts of element e that are evaluated where it stands, or, if inside, in the function that a component gets. And the functions in a node.
partsNow(e, inside):
    if e.tag is Func and not inside:
        return []
    fs <- []
    if e.tag is TypeName:
        fs <- e.tag.returns.under.fields
    if e.tag is Func: fs <- e.tag.params
    out <- []
    for a in e.attributes:
        f <- fieldOf(a.name, fs)
        if f /= none: t <- f.type
        else:
            t <- fieldOf("attrs",
                fs).type.under.elem
        if a.value /= none
                and not isReactive(t):
            append a.value to out
    return out + [c.value
        for c in e.content if c.isElement]

functionsIn(n):
    if n is ArrowFn or FnLit: return [n]
    if n is not Element: return []
    now <- partsNow(n, false)
    vs <- [a.value for a in n.attributes
        if a.value /= none] + [c.value
            for c in n.content
                if c.value /= none]
    return [v for v in vs if v not in now]
```

| Part | Of a struct | Of a component |
| --- | --- | --- |
| an attribute | now, unless the field is a `Prop` | in the component's function |
| an attribute whose type is a `Prop` | in a function of its own | in a function in that function |
| `{e}` between the tags | in a function of its own | in a function in that function |
| `<A/>` between the tags | now | in the component's function |

```arms-change hoisting | In `needsHoist` of Hoisting.
      if n is ArgList and outOfOrder(n):
          return true
      return any(needsHoist(b, x)
-         for x in n.children)
+         for x in operands(n))
```

```arms-change hoisting | In `hoist`. `operands` takes the place of `children`.
-     hoistAll(b, n, n.children, hole)
+     hoistAll(b, n, operands(n), hole)
      return none
+
+ operands(n):
+     if n is Element:
+         return partsNow(n, false)
+     return n.children
```

Each function in an element has a writer of its own, so what a part needs before it is written in that function, before its `return`. `ownFunction` does the hoisting there.

## Why so

**Why is `{e}` always a function, even for `{n}` with a number that never changes?** The compiler cannot know. Whether `n.get()` reads a signal is a matter of the package. A function that is called once costs little.

**Why are `x?` and `return` refused in `{e}`?** They would mean the function around the element. But when `child` calls the function, that one may be over. Write the value before the element: `val x = ask(n)?;`.

## Cost

For each part in braces a function in the unit, and at run time a small object with what it captures.

## What can wait

All of it, for a compiler that builds no user interfaces. The order after that: structs with plain attributes, text and children, then `{e}`, then components, then `Prop`.

## How to test your own

Write a package of twenty lines with a node type and the four functions, that prints when each is called. Take an element with an attribute, a text, a part in braces and a child, all of which print, and look at the order. For the white space compare your results with the rules above for texts of blanks and line breaks: all with up to six characters are few enough to try.

{{check arms-planted}}
| Mistake |
| --- |
| a line's white space at the end stays |
| a line of white space makes a blank |
| an element in braces is made at once |
| what a part in braces needs goes before the element |
| an attribute with an expression is static |
| the parts of a component are worked out where it stands |

Where the compiler does otherwise today:

{{check arms-faults}}
| Mistake of the compiler | Program | What happens |
| --- | --- | --- |
| a component is given the zero value for a parameter with a default value | `<Badge label="a"/>`, where `count: int = 7` | `count` is 0 |
| a struct's default values are left out of an element | `<Card/>`, where `size: int = 5` | `size` is 0, but `Card()` has 5 |
| a component without an attribute for a parameter that has no default value | `<Badge label="a"/>` | accepted, and the parameter is zero |
| an attribute of a component is given to the parameter with a _ behind the name too | `<Two kind="a"/>`, where `fn Two(kind: string, kind_: string = "q")` | `kind_` is `a` as well |
| children as an attribute and between the tags as well | `<Badge label="a" count={1} children={[]}>x</Badge>` | accepted. A component gets the attribute, a struct what is between the tags, and the other is lost |
| an attribute that is given twice | `<Box size={1} size={2}/>` | accepted. The last one counts, and the other is worked out too if it has to be hoisted |
| x? between the tags of an element | `<Bare>{ask(n)?}</Bare>` | accepted, and worked out before the element |
| return between the tags of an element | `<Bare>{if n > 2 { return 9; } else { n }}</Bare>` | the same |
