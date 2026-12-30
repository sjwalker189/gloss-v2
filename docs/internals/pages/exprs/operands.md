title: Expressions: operands
tab: Parsing operands
chapter: 1.7
place: 2
need: Required. Elements are needed only for programs that have them.
search: How the Gloss parser reads an operand: a name, a literal, a call, a list, an object, a template or a function, and the chain of calls, indexes and fields attached to it. Pseudocode for every form, which nodes come out, and which commas and brackets are optional.

```exprs-tree | A name with three things attached. Each is wrapped around all that is before it, so the call at the end is on top.
shapes[0].area(s)
```

An operand is what stands between two operators. It begins with something small, a name or a number or an opening bracket. Then more may follow that belongs to it: `(s)` calls it, `[0]` takes a part, `.area` selects a field. These can be repeated without end, and there is no operator between them.

[The page before](operators.md) has the loop over the operators, and says how to read the pseudocode. `postfix` is what it calls for each operand.

## What follows an operand

The first part is the **atom**. Each thing after it is a **postfix**, and applies to everything before it. So this is a loop too, and it wraps from the same mark each time.

```pseudo | An atom, and all that is attached to it. named is true while the last thing read was a name.
postfix():
    m <- mark()
    named <- atom()
    while true:
        if here is "(":
            arguments()
            wrap(m, CallExpr)
            named <- false
        else if here is "[":
            index(m)
            named <- false
        else if here is "."
                and next is "(":
            take
            take
            type()
            need ")"
            wrap(m, AssertExpr)
            named <- false
        else if here is "." or "?.":
            take
            need Member or INT
            wrap(m, FieldExpr)
            named <- true
        else if here is "?":
            take
            wrap(m, TryExpr)
            named <- false
        else if here is "<" and named
                and opensTypes(here):
            typeArgs()
            wrap(m, InstantiateExpr)
        else:
            return
```

After a dot nearly any word is a name: `Member` is [[rule:Word]] with `fn`, `nil`, `true` and the like. No keyword means anything at that place. `INT` is for the parts of a tuple, `t.0`; [the lexer](../lexer-numbers.md#dots-and-numbers) sees to it that `t.0.1` is no number with a fraction.

`named` is needed for the `<` alone. Type arguments follow a name, `f<int>` or `list.map<string>`. After a call or an index, `f(a)<b` compares, and nobody has to look for a `>`. After type arguments the question cannot come again: `opensTypes` wants one of [a few tokens](../ref/grammar-rules.md#sets-of-tokens) behind the `>`, and `<` is none of them.

Two pairs of these look alike. `x?.name` is one token, `?.`, and asks an option for a field. `x?` alone leaves the function if `x` is an error or nothing, and `x? .name` with a space is that, followed by a field. The lexer has decided it by the longest match. And `.(` is an assertion of a type, `v.(int)`, though a tuple in parentheses could be meant by nobody there.

A line break before a postfix makes no difference. White space is not looked at, so `f` on one line and `(x)` on the next is a call. That is why every statement needs its `;`.

## Arguments

```pseudo | The arguments of a call, with their parentheses.
arguments():
    m <- mark()
    take
    with args off, guard off, header off:
        while here is not ")":
            argument()
            if here is not ",": break
            take
    need ")"
    wrap(m, ArgList)

argument():
    m <- mark()
    if here in Word and next is ":":
        take
        take
        expr()
    else if here is ":" and next in Word:
        take
        take
    else:
        spreadable()
    wrap(m, Arg)

spreadable():
    m <- mark()
    expr()
    if here is "...":
        take
        wrap(m, SpreadExpr)
```

An argument is `value`, `name: value`, or `:name`, which is short for `name: name`. The name may be a keyword, and two tokens are enough to see it.

The loop has the form of all lists between brackets. After an element, a comma goes on, and anything else ends it; then the closing bracket is needed. So one comma may stand after the last element, and none before the first, and no two together: `f(,)` calls `expr` at the `,`, which finds no operand.

Every argument gets a node `Arg`, also if it is a single name. The code that reads the tree later has one kind of thing to go through.

`xs...` after a value is Go's way to write `...xs`. Both are read here and give a `SpreadExpr`, with the dots in another place.

## An index or a slice

```pseudo | What stands in square brackets after an operand. m is the mark before the operand.
index(m):
    take
    with args off, guard off, header off:
        if here is not ":": expr()
        if here is "]":
            take
            wrap(m, IndexExpr)
            return
        need ":"
        if here is not "]"
                and here is not ":":
            expr()
        if here is ":":
            take
            expr()
    need "]"
    wrap(m, SliceExpr)
```

`a[i]` is an `IndexExpr`. `a[i:j]`, `a[:j]`, `a[i:]` and `a[:]` are a `SliceExpr`, as is `a[i:j:k]`, whose third number is the capacity. The colons stay in the [[node]] as tokens. They are how a reader of the tree knows which of the numbers are there: `a[:j]` and `a[j:]` have the same children in another order.

If there is a second colon, a number has to follow it. That one has to stand before it too is left to the checker: `a[0::1]` is read, and refused later.

## The atoms

```pseudo | An atom. It returns whether it ended with a name.
atom():
    m <- mark()
    if arrows():
        arrow()
    else if here in Value:
        take
        wrap(m, Literal)
    else if here is 'loop'
            and next is "{"
            and header is off:
        loopStmt()
        wrap(m, StmtExpr)
    else if here is "match"
            and applies():
        matchExpr(false)
    else if here is TEMPLATEHEAD:
        template()
    else if here is "(":
        parens()
    else if here is "[":
        list()
    else if here is "{"
            and opensBlock():
        block()
        wrap(m, StmtExpr)
    else if here is "{":
        object()
    else if here is "if":
        ifStmt()
        wrap(m, StmtExpr)
    else if here is "fn":
        type()
        if here is "{":
            block()
            wrap(m, FnLit)
        else:
            wrap(m, TypeExpr)
    else if here is "interface"
            or "struct" or "?"
            or genericType()
            or channelHere():
        type()
        wrap(m, TypeExpr)
    else if here is ELEMENTOPENSTART
            or FRAGMENTOPEN:
        element()
    else if here is ".":
        take
        need Word
        wrap(m, FieldExpr)
        return true
    else:
        need Name or WordValue
        wrap(m, NameExpr)
        return true
    return false
```

The order matters where two lines fit. `arrows` comes first, since an arrow function may start with a name or with a `(`. `loop` and `genericType` stand before the last line, which takes any name.

What each line is:

- **A literal**: a number, a string, a character, `true`, `false` or `nil`.
- **A statement as a value.** `if`, `loop` and a block may stand where a value is wanted: `val a = if x { 1 } else { 2 }`. They are read by [the procedures for statements](statements.md), and get a node `StmtExpr` around them. So whoever reads the tree sees at once that a value is meant. A `match` has the node `MatchExpr` in both roles, and [its arms](match.md) differ.
- **A function.** `fn(a: int) int` is a type, and `fn(a: int) int { a }` a function. The type is read first, by `type()`, and the brace behind it makes the difference. The node `FnLit` has the type and the block as its children.
- **A type as a value**: `List<int>` in `List<int>()`, or `struct { a: int }`.
- **A variant without its type**: `.Circle(1.0)`, where the place says which enum is meant. It is a `FieldExpr` without a left side.
- **A name**, and last a keyword as a name. [[rule:WordValue]] lists the keywords that may start an operand. `return` is one of them, and is read as a name in `x = return;`. The checker refuses it. The parser would find it hard to do so with one rule, since a function may be called `default`.

Everything else is refused by the `need` in the last branch: a missing operand is noticed there.

## Brackets

```pseudo | Something in parentheses, a tuple, or the empty one.
parens():
    m <- mark()
    take
    with args off, guard off, header off:
        if here is ")":
            take
            wrap(m, TupleExpr)
            return
        spreadable()
        if here is ")":
            take
            wrap(m, ParenExpr)
            return
        while here is ",":
            take
            if here is not ")":
                spreadable()
    need ")"
    wrap(m, TupleExpr)
```

One value without a comma is a `ParenExpr`. The parentheses have done their work when the tree is made, for the shape says what belongs to what. The node stays because the tree has every token of the file. `(a,)` is a tuple of one part, and `()` one of none.

```pseudo | A list, and an object with its entries.
list():
    m <- mark()
    take
    with args off, guard off, header off:
        while here is not "]":
            spreadable()
            if here is not ",": break
            take
    need "]"
    wrap(m, ListExpr)

object():
    m <- mark()
    take
    with args off, guard off, header off:
        while here is not "}":
            entry()
            if here is not ",": break
            take
    need "}"
    wrap(m, ObjectExpr)

entry():
    m <- mark()
    if here is "...":
        take
        expr()
    else if here in Word
            and next is ":":
        take
        take
        expr()
    else:
        expr()
        if here is ":":
            take
            expr()
    wrap(m, ObjectEntry)
```

`{w: 3.0, h: 4.0}` names fields, `{"a": 1}` has keys that are values, and `{w, h}` is short for `{w: w, h: h}`. All three are an `ObjectExpr`. Whether a struct or a map is made depends on the type that is expected, so only the [[checker]] knows. In `{w: 3.0}` the name before the colon is a plain token, and in `{(w): 3.0}` the key is an expression. That is the difference between the field `w` and the value of a variable `w`.

## Templates

{{tape `total ${total}` | TemplateHead, TemplateTail | The lexer has cut the template at its values. The dollar and both braces are in the outer parts.}}

```pseudo | A template with at least one value in it.
template():
    m <- mark()
    take
    with args off, guard off, header off:
        expr()
        while here is TEMPLATEMIDDLE:
            take
            expr()
    need TEMPLATETAIL
    wrap(m, TemplateExpr)
```

The lexer has [done the hard part](../lexer-templates.md). A template without a value is a single `String`, and so a literal. There is a value between any two parts, so `${}` is an error.

## Arrow functions

```pseudo | An arrow function: x => e, (a: int, b) => e, or with a block.
arrow():
    m <- mark()
    if here is "(":
        arrowParameters()
    else:
        take
        wrap(m, Param)
        wrap(m, ParamList)
    need "=>"
    if here is "{":
        block()
    else:
        expr()
    wrap(m, ArrowFn)
```

A single name gets the same two nodes as a list of parameters would: a `ParamList` with one `Param`. Both wraps start at the same mark, so the second goes around the first.

After the `=>` a `{` is always a block. To return an object, put it in parentheses: `x => ({a: x})`. Without them, `x => {a: x}` is a block with a [label](statements.md#leaving-a-loop-a-function-or-a-statement) `a`, and the parser has nothing against it. If no brace follows, the function takes all of the expression: `a + x => b * c` is `a + (x => (b * c))`.

## Elements

An element, `<P class="a">{name}</P>`, is an operand like a list. [The lexer](../lexer-modes.md) has cut it into tokens of its own kinds, which are written in capitals here, and has decided that its `<` compares nothing.

```pseudo | An element or a fragment, with what is inside.
element():
    m <- mark()
    if here is FRAGMENTOPEN:
        take
        content()
        need FRAGMENTCLOSE
    else:
        take
        tag <- here
        need ELEMENTIDENT
        while here is ELEMENTATTR:
            attribute()
        if here is ELEMENTVOIDEND:
            take
        else:
            need ELEMENTOPENEND
            content()
            closing(tag)
    wrap(m, Element)

content():
    while true:
        if here is ELEMENTTEXT:
            take
        else if here is ELEMENTOPENSTART
                or FRAGMENTOPEN:
            element()
        else if here is "{":
            embedded()
        else:
            return

attribute():
    m <- mark()
    take
    if here is "=":
        take
        if here is "{":
            embedded()
        else:
            need STRING
    wrap(m, Attribute)

embedded():
    m <- mark()
    take
    with args off, guard off, header off:
        if here is not "}": spreadable()
    need "}"
    wrap(m, EmbeddedExpr)

closing(tag):
    m <- mark()
    need ELEMENTCLOSESTART
    if not sameText(here, tag): refuse
    need ELEMENTIDENT
    need ELEMENTCLOSEEND
    wrap(m, CloseTag)
```

`tag` keeps the place of the element's name until its end tag comes. In between, other elements may be read, and each has a `tag` of its own, since `element` calls itself. `sameText` compares what the two tokens spell. Only here and for [the labels of loops](statements.md#leaving-a-loop-a-function-or-a-statement) does the parser compare names that are no words of the language.

The text between tags is a token directly in the node of the element, and an attribute without a value has only its name. `{}` holds nothing and is allowed; a comment may stand in it.

```exprs-tree | An element with an attribute, a text and a value. Its end tag is a node of its own.
<P class="total">sum {total}</P>
```

## Edge cases

{{check exprs-shapes}}
| Input | Read as |
|---|---|
| `f(a)(b)[c].d` | `f(a)(b)[c].d` |
| `t.0.1` | `t.0.1` |
| `f(a, b: 1, :c, ...d,)` | `f(a, b: 1, :c, ...d,)` |
| `f(,)` | refused |
| `f(a b)` | refused |
| `a[1:2:]` | refused |
| `a[]` | refused |
| `(a,)` | `(a,)` |
| `(,)` | refused |
| `x => {}` | `x => {}` |
| `fn(a: int) int { a }(1)` | `fn(a: int) int { a }(1)` |
| `.Some(1)` | `.Some(1)` |
| `x.type.fn` | `x.type.fn` |
| `x.1.5` | `x.1.5` |
| `<A></B>` | refused |
