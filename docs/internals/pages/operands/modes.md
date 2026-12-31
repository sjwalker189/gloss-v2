title: What an expression is
tab: Operands and modes
chapter: 2.10
place: 1
need: Required.
search: How the Gloss checker goes through an expression: the expected type goes down, and an operand comes up, a mode with a type and perhaps a constant. With the modes, the pseudocode for names and literals, how an untyped constant gets its default type, and where expected types come from.

```operands-steps | The checker's way through the product in `area`, for an `r` of type `f64`. A dot is a step inwards. The expected type goes down, and what stands on the right comes back up.
f64 <- 3.14 * r * r
```

`3.14` alone is no `f64`. It is an [[untyped constant]], and gets a type from what stands beside it. `r` is an `f64` by its declaration. The product is one because `r` is. To say what `3.14 * r * r` is, the checker has to know what its parts are, so it goes down the [[syntax tree]] and comes back with an answer for each node.

This chapter is about that way: names, literals, operators, fields, lists, and what happens when a value meets the type of the place where it stands. Calls are [[the next chapter => 2.11]], and what a function's body does with its expressions is [[2.13]].

Keep [the last page](messages.md) open beside the others. It has the text of every message, how an operand is described in one, and a table of all words that the pseudocode takes from elsewhere.

What comes in is a node, and perhaps the type that its place expects. What goes out is a record of what the expression is, and messages. The record is also kept in a table for the stage that writes [[the unit => 3.1]], which looks at no rule of this chapter again.

## Mode, type and constant

Three questions are asked of an expression by whatever stands around it. What is its type? Is its value known already? May something be assigned to it? `r` and `r * r` have one type, but `r * r = 2.0` means nothing. And `Shape` and `fmt` are no values at all, though both can stand before a dot. So the type alone does not say enough, and the checker gives each expression a **[[mode => operand mode]]** too:

{{check operands-gives}}
| Expression | Expected | Mode | Type | Value |
| --- | --- | --- | --- | --- |
| `3.14` | nothing | `Constant` | `untyped float` | `157/50` |
| `Limit` | nothing | `Constant` | `untyped int` | `100` |
| `r` | nothing | `Variable` | `f64` | |
| `p.x` | nothing | `Variable` | `f64` | |
| `r * r` | nothing | `Value` | `f64` | |
| `double(n)` | nothing | `Value` | `int` | |
| `near` | `?*Pen` | `Variable` | `Option<*Pen>` | |

| Mode | What the expression is |
| --- | --- |
| `Constant` | a value that the compiler knows. Only this mode has a constant |
| `Variable` | something in memory that has a name or can be reached from one: a variable, a field of one, `*p`, `xs[i]` |
| `Value` | any other value: a result, a sum, a function, `nil` |
| `TypeExpr` | a type: `int`, `Shape`, `List<int>` |
| `BuiltinMode` | a function of the language, `len`, which can only be called |
| `PkgMode` | the name of a package |
| `NoValue` | a call of a function without results |
| `Invalid` | there is an error in it, and the message has been given |

The record of an expression is its **operand**:

| Field | What it holds | If it is not given |
| --- | --- | --- |
| `mode` | one of the eight | always given |
| `type` | the [[type => 2.1]] | `Invalid` |
| `const` | the value of a constant | `none` |
| `object` | the [[object]] that a name stands for. Only the mistakes of `&f`, a package before a dot, and calls ask for it | `none` |
| `readonly` | of a `Variable`: it has a name, but may not be assigned to | false |
| `inParam` | of a `Variable`: it is a parameter, or a part of one that lies inside it | false |

In the source the type is `typ` and the constant `val`, since both words are taken. What `readonly` and `inParam` are for is told [on the page about changing](changing.md).

`Invalid` is there so that one mistake gives one message. In `unknown + 1` the name is reported, and the sum becomes `Invalid` in silence. A type can be `Invalid` as well, with a mode that is not: in `fn f(x: Missing)` the parameter `x` is a `Variable` of this type. Most procedures look at the mode, and those that compare types at the type.

## How to read the pseudocode

The pseudocode of this chapter is a program, and the site's check runs it beside the compiler. It is written like that of [[2.3]]:

| Written | Meaning |
| --- | --- |
| `a = b`, `a /= b` | one record or not, for types, objects and nodes. For names, numbers and modes the usual equality. A token is equal to its text |
| `x <- E`, `x <- y with f: E` | `x` gets the value; it gets a copy of `y` whose field `f` is `E` |
| `e is ListExpr`, `t is Slice or Array`, `o is Var` | the kind of a node, of the record of a type, of an object |
| `none`, `x ?? y` | nothing; `x`, or `y` if `x` is `none` |
| `first(m for m in ms if C)`, `any(C for ...)`, `all(C for ...)`, `[E for m in ms if C]` | the first one or `none`; whether it holds for one, for all; the list |
| `append x to l` | `x` becomes the last of the list `l` |

`and` and `or` look at the right side only if they must. A word that no page of the chapter defines comes from another chapter or reads the tree, and [the last page](messages.md#words-from-elsewhere) lists them all.

`error(at, "name", ...)` gives a message at the beginning of the node or token `at`, and returns the invalid operand. The name in quotes is a row of [the table of messages](messages.md#the-messages), and what follows fills its holes. After `error` without `return` the checking goes on. `say("name", ...)` gives such a text back without reporting it.

The pseudocode does what is right. In one place the compiler does something else. The text says so there, and so does [the last page](messages.md#what-the-compiler-does-wrongly).

## Down and up

`None` alone says nothing. In `val best: ?int = None` it is a value of `Option<int>`, for the declaration says so. So the type that is expected of an expression goes down the tree with the question. This **[[expected type]]** is a hint and no order. `val z: u8 = "a"` looks at `"a"` with `u8` expected, gets an untyped string back, and only then compares the two. That comparison is a step of its own, [`fit`](fitting.md), and belongs to whoever knows the place.

```pseudo | The one way in: the operand of the expression e, where the type hint is expected, or none. called says that e is what a call calls.
expr(e, hint):
    return check(e, hint, false)

check(e, hint, called):
    x <- byForm(e, hint, called)
    if x.mode = Invalid: return x
    p <- narrowed(e)
    if p /= none:
        if under(x.type) is Union:
            x <- x with mode: Value
        x <- x with type: p
    if x.type = basic(Invalid)
            and (x.mode = Variable
                or x.mode = Value
                and x.object = none):
        return invalid()
    note(e, x)
    return x
```

`narrowed(e)` is for a `?*T` that a test has shown not to be `None`. [[2.16]] keeps the list of such paths, and answers here with `*T` for a name or a field that is one of them. For two nodes it answers `none` all the same: the whole left side of an assignment, and the whole operand of `&`. There the variable is meant and not the pointer in it, so in `near = None` and `&near` the name is a `?*Pen`. Nothing else inside such a node is excepted, so `near` is a `*Pen` in `near.ink = 1`. Parentheses change nothing: `(near) = None` and `&(near)` are the same. [A test that is needless](../stmts/narrowing.md#paths) is the third exception. The other paths in the list are those of a union, which have a type of the union in [an arm of `match typeof(p.x)`](../stmts/narrowing.md#arms-blocks-and-labels). Such an operand is a value: `p.x.n = 1` would store into the union, and `p.x` is no variable of that type.

{{check operands-says}}
| In a function | What the checker says |
| --- | --- |
| `var h = near; if h != None { h = None; }` | accepted |
| `var h = near; if h != None { (h) = None; }` | accepted |
| `if near != None { val z: *?*Pen = &near; _ = z; }` | accepted |
| `if near != None { val z: *?*Pen = &(near); _ = z; }` | accepted |
| `if near != None { near.ink = 1; }` | accepted |

`near` is a parameter of the type `?*Pen`, and [below](#where-a-value-is-needed) are the declarations of all examples.

`note` writes the operand into the table that later stages read, by the node. An invalid one leaves no entry. A variable, a field or a result whose type is in error is invalid too: its declaration has been reported, and nothing more is said of what is done with it.

`called` matters in two places. A struct may have a field and a method of one name, and `x.count()` means the method. And `Circle` alone is no value, while `Circle(1.0)` is one. It holds for the node directly under the call, and not for what is inside it.

```pseudo | Which page has the rule for which node. elsewhere stands for the forms of other chapters.
byForm(e, hint, called):
    if e is NameExpr:
        return name(e, hint, called)
    if e is FieldExpr:
        return field(e, hint, called)
    if e is Literal: return literal(e)
    if e is TemplateExpr:
        return template(e)
    if e is ParenExpr:
        return expr(e.inner, hint)
    if e is PrefixExpr:
        return prefix(e, hint)
    if e is BinaryExpr:
        return binary(e, hint)
    if e is IndexExpr: return index(e)
    if e is SliceExpr: return slice(e)
    if e is TupleExpr:
        return tuple(e, hint)
    if e is ListExpr:
        return list(e, hint)
    if e is ObjectExpr:
        return object(e, hint)
    if e is IsExpr: return isTest(e)
    if e is TryExpr: return tried(e)
    if e is AssertExpr:
        return asserted(e)
    if e is SpreadExpr:
        return spread(e, hint)
    if e is TodoExpr:
        return todo(e, hint)
    return elsewhere(e, hint, called)
```

The names of the nodes and of their parts are [those of the tree](../ref/node-views.md). If the parser has left out a part, there is a syntax error, and the parser has reported it. Every procedure then returns an invalid operand, which the pseudocode does not say each time.

`elsewhere` has all other nodes:

| Node | For example | Chapter |
| --- | --- | --- |
| `CallExpr`, and `BinaryExpr` with `\|>` | `area(s)`, `s \|> area` | [[2.11]] |
| `CastExpr` | `transmute(u64) r`. An older `cast(int) r` is refused | [[2.11]] |
| `InstantiateExpr` | `id<int>` | [[2.12]] |
| `TypeExpr` | `List<int>` | [[2.7]] |
| `ArrowFn`, `FnLit` | `x => x + 1`, `fn(x: int) int { x }` | [[2.13]] |
| `StmtExpr` | an `if`, a block or a loop that gives a value | [[2.14]] |
| `MatchExpr` | `match s { ... }` | [[2.15]] |
| `Element` | `<p>{n}</p>` | [[3.9]] |
| `RangeExpr` | `xs` in `for x in xs`. It is no expression, and the statement looks at it | [[2.13]] |
| `SwitchExpr`, `MatchesExpr` | forms of older Gloss, which are always refused | |

They get the same three arguments and return an operand as well, so a first version can leave them empty.

These make the operands:

```pseudo | The operands that the pages return.
invalid():
    return Operand(mode: Invalid,
        type: basic(Invalid))

value(t):
    return Operand(mode: Value, type: t)

variable(t, readonly):
    return Operand(mode: Variable,
        type: t, readonly: readonly)

part(t, inParam):
    return Operand(mode: Variable,
        type: t, readonly: inParam,
        inParam: inParam)

constant(t, v):
    if v = none: return value(t)
    return Operand(mode: Constant,
        type: t, const: v)
```

A constant without a known value is one whose declaration was wrong. It counts as a plain value, so that nobody computes with it.

## Where a value is needed

`val x = Shape` is a mistake, but `Shape.Circle` is none. So `check` takes a type for good, and whoever needs a value asks through `valued`:

```pseudo | The same, for a place where only a value will do. noOperand is true for what is neither a value nor a type, and gives the message.
valued(e, hint):
    x <- expr(e, hint)
    if x.mode = TypeExpr:
        if braceAfter(e):
            return error(e,
                "type before a brace",
                x.type, local(x.type))
        return error(e, "type as value",
            x.type)
    if noOperand(x, e): return invalid()
    s <- x.type
    if s is Signature and s.tparams /= []
            and hint = none and shrunk:
        return error(e, "generic value",
            e, s.tparams[0].name)
    return x

noOperand(x, e):
    if x.mode = PkgMode:
        error(e, "package as value", e)
    if x.mode = BuiltinMode:
        error(e, "not called", e)
    if x.mode = NoValue:
        error(e, "no value", e)
    if x.object is OverloadSet:
        error(e, "not called", e)
    return x.object is OverloadSet
        or x.mode in [PkgMode,
            BuiltinMode, NoValue]
```

A generic function has no type until its parameters are known, so it can be used as a value only where a function type is expected, which gives them.

`shrunk` is true for all code but [the few packages that keep Go's rules](../ref/path-rules.md). `braceAfter` asks whether the next byte after `e` that is no white space is a `{`. In the head of an `if` that brace begins the block, and the author of `if Point {x: 1} == p` needs to be told:

{{check operands-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = Shape;` | `Shape is a type, not a value` |
| `if Point {}` | `Point is a type, not a value (the { after it starts the block: a Point is made with parentheses, Point(...))` |
| `_ = errors;` | `use of package errors without a selector` |
| `_ = len;` | `len must be called` |
| `_ = save();` | `save() has no value` |
| `_ = ask;` | `ask is a generic function, and nothing here says what T is: write its type arguments (ask<...>)` |
| `_ = unknown + 1;` | `undefined: unknown` |

The examples of this chapter all stand in one function, which has a parameter for each kind of type:

{{code docs/internals/running/operands.gl ask}}

The declarations around it are `Shape` and `Point` of the running program, `type Meters f64`, and

{{code docs/internals/running/operands.gl Pen}}

It has the methods `fill(&self)`, `take(&self) int` and `empty(self) bool`. `Limit` is the constant 100, `Home` a constant `Pen` that a function makes when the program starts, and `pen`, `pens` and `corners` are variables of the package: a `Pen`, a `Map<string, Pen>` and an `Array<Point, 4>`. `double` takes and returns an `int`, `pair()` gives `(int, string)`, and `save()` nothing.

## Names

```pseudo | A name. e.name is its token. The object that the scopes give is turned into an operand.
name(e, hint, called):
    if e.name = "_":
        return piped(e)
            ?? error(e, "blank")
    o <- find(e, called)
    v <- variant(hint, e.name)
    if v /= none and (o = none
            or collection(o)):
        return variantAt(e, hint, v,
            hint, called)
    if o = none:
        return error(e, "undefined", e)
    return meant(o)

variant(t, name):
    if t = none: return none
    u <- under(t)
    if u is not Enum: return none
    return first(v for v in u.variants
        if v.name = name)
```

```pseudo | Whether o is one of the three built-in collection types. universe(n) is the object of the universe with the name n, or none.
collection(o):
    if o is not TypeName or o.name not in
            ["List", "Map", "Array"]:
        return false
    return o = universe(o.name)
        or o.pkg /= none and o.pkg.path
            = "gloss/prelude"
```

`find` is [[the search through the scopes => 2.2]], with all its exceptions for predeclared names. A variant goes behind every name that it finds. So `None` is found by its expected type, for no scope has it, and in `None == near` the [comparison](operators.md#comparisons) has to see to it that there is one. The names `List`, `Map` and `Array` give way to a variant with their name. The prelude declares a `List` and a `Map` of its own, only to give them methods, and it is these two that the search finds in a program. They stand for the types of the universe, so `meant` takes the universe's object for them. A `List` that the program itself declares, as a type or as a type parameter, is an ordinary name.

`piped` is the value that `_` stands for in `x |> _.f()`, and `none` everywhere else.

```pseudo | The operand that an object gives. Then one that says that e is the type t.
meant(o):
    if o is Var:
        p <- isParam(o) and shrunk
            or o.fixed
            or o.copyOf /= none
        x <- part(o.typ, p)
        if o.isVal:
            x <- x with readonly: true
    else if o is Const:
        if o.value = none
                and o.typ
                = basic(Invalid):
            return invalid()
        x <- constant(o.typ, o.value)
    else if o is TypeName:
        c <- constParam(o)
        if c /= none:
            x <- value(c)
        else if collection(o):
            x <- typeOperand(universe(
                o.name).typ)
        else:
            x <- typeOperand(generic(
                o.typ))
    else if o is Func:
        x <- function(o)
    else if o is Builtin:
        x <- Operand(mode: BuiltinMode,
            type: basic(Invalid))
    else if o is PkgName:
        x <- Operand(mode: PkgMode,
            type: basic(Invalid))
    else:
        x <- value(basic(Invalid))
    return x with object: o

typeOperand(t):
    return Operand(mode: TypeExpr,
        type: t)
```

```pseudo | A generic alias without its arguments that only gives a type another name, type Same<T> = Box<T>, is that type.
generic(t):
    if t is not Alias or t.tparams = []:
        return t
    n <- unalias(t)
    if n is not Named
            or n.origin = none
            or len(n.targs)
                /= len(t.tparams):
        return t
    for i from 0 to len(n.targs) - 1:
        p <- t.tparams[i]
        q <- n.origin.tparams[i]
        if n.targs[i] /= p
                or not identical(
                    p.constraint,
                    q.constraint):
            return t
    return n.origin
```

`Same.of(1)` is therefore `Box.of(1)`, and [[the call finds the argument => 2.12]]. The prelude's `Option` is such an alias, of the one in `internal/core`. An alias that says more, as `type Counted<T> = Pair<T, int>`, needs its arguments, and [the dot](parts.md#after-a-type) asks for them.

A variable that is declared with `val` is a `Variable` too, but a `readonly` one: its address may be taken and its fields may change. A parameter is `inParam` besides, and so is a [[computed constant => 2.9]], which is a variable to the rest of the compiler and has the mark `fixed`. `isParam` asks a set that the checker fills as it enters the parameters of a function and `self`.

A `Const` keeps the type that its declaration gave it, which is an untyped one for `const Limit = 100`. A type parameter `N const int` stands for a number, so its name is a value and no type. The last line of the chain is for a name of several functions, an `OverloadSet`, which only a call can use: `noOperand` refuses it everywhere else.

A function name is a `Value`. `f = g` is refused by that alone.

## Literals

```pseudo | A literal, and a text with expressions in it. e.kind is the kind of the token.
literal(e):
    if e.kind = Nil:
        return value(basic(UntypedNil))
    v <- valueOf(e)
    if v = none: return invalid()
    return constant(basic(
        untypedOf(e.kind)), v)

untypedOf(kind):
    if kind = Int: return UntypedInt
    if kind = Float: return UntypedFloat
    if kind = Char: return UntypedRune
    if kind = String:
        return UntypedString
    return UntypedBool

template(e):
    for v in e.values:
        settled(valued(v, none), v)
    return value(basic(String))
```

`valueOf` [[reads the number, the character or the string => 2.9]]. It gives `none` for one that the lexer has refused, and for a number that is too large to keep.

A template is a `string` and never a constant, even if all of its values are. In `` `total ${total}` `` nothing is expected of `total`. A constant in such a place gets its default type. `fits(v, t)` says whether the number `v` is in the range of the basic type `t`, or gives the reason, and [`basicOf`](operators.md#operators-on-type-parameters) is the basic type under a type:

```pseudo | The type that an operand has where nothing gives it one. at is the node for the message.
settled(x, at):
    t <- default(x.type)
    if untyped(x.type):
        settledAs(x, t, at)
    return t

settledAs(x, t, at):
    unfitShift(x, t, at)
    if x.const = none: return none
    why <- fits(x.const, basicOf(t))
    if why /= ok and contains(why,
            "overflows"):
        error(at, "beyond default", why,
            at)

noNil(t, at):
    if t = basic(UntypedNil):
        error(at, "nil of no type")
        return basic(Invalid)
    return t
```

`settled` is called wherever a value is kept without a type beside it: for `var x = 1`, an element of a tuple, `x` in `x.f`. `settledAs` compares with the type under `t`, and only a number that is too large is reported by it. All other reasons cannot come up, for the default type is made for the constant. [`unfitShift`](operators.md#shifts) asks the same of a shift that the program does, `(1 << 63) << n`.

{{check operands-says}}
| In a function | What the checker says |
| --- | --- |
| `var z = 1 << 62; _ = z;` | accepted |
| `var z = 1 << 63; _ = z;` | `constant 9223372036854775808 overflows int: nothing gives 1 << 63 another type here` |
| `val z = 1 << 63; _ = z > 1;` | accepted |
| `_ = (1, nil);` | `nothing here says what type this nil is of: write the type` |
| `_ = unknown;` | `undefined: unknown` |

In the third row `z` is a constant itself, and needs no type yet. `error` leaves out one message in one case: "nil of no type" is not given if the last message so far has the same text and the same place. In `{nil: nil}` both sides ask for a type at the `{`, and one message is enough. No other message of this chapter is treated so.

## Where the expected type comes from

| Place | What is expected |
| --- | --- |
| `val x: T = e`, the default value of a parameter or a field | `T` |
| `val x = e`, `var x = e`, `_ = e` | nothing |
| `x = e`, `x += e` | the type of `x` |
| `return e`, and the last expression of a body | the type of the result. For several results a tuple of them, and for an arrow function whose result nobody has said nothing |
| an argument | the type of the parameter. While the types of a generic call are being found, the part that is known: [[2.12]] |
| `T(e)` | `T`, but nothing if `e` is a `match`, an `if` or a block |
| the condition of an `if` or a loop, a guard | `bool` |
| `e` in `match e`, `for x in e`, `e.f`, `e[i]`, `e?`, `e ?? y` | nothing |
| the parts of operators, lists, tuples and objects | [the next pages](operators.md) have the rules |

"Nothing" is not the same as a wrong hint. `[]` where nothing is expected is an error, and so is `[]` where an `int` is, but with another message.

## Why so

A checker could work in two passes, one that gives each expression a type of its own and one that repairs what does not fit. Then `1` would be an `int` at first, and `var b: u8 = 1 << 7` would have to go back into the shift to change it. With the hint going down, each node is looked at once, and what comes up is final. The price is that every form has to say what it hands down, and a wrong hint is worse than none, as [one mistake of the compiler](operators.md#comparisons) shows.

Two ways of going up were possible too. The operand could be written into the node. But an arrow function may be looked at twice, first to find a type and then to stay, and the first must leave nothing behind. So the record is returned, and only `note` writes it down. While the checker is trying, `note` does nothing.

## Cost

Each node is entered once, but for the body of an arrow function in a generic call and the arguments that [[inference => 2.12]] peeks at. The table is a list with a place for each node of the file, since nearly every expression gets an entry. The tables that few nodes are in are maps.

## What can wait

A first version needs all modes, and of the forms names, literals, calls, operators, fields and `match`. `area` and `main` have no others besides a list, a template and an index. `inParam` only refuses programs, and can come last.
