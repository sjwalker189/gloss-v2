title: What can be changed
tab: Changing and pointing
chapter: 2.10
place: 6
need: Required for the packages of the library and the compiler, which take addresses. The refusals can wait: they only make wrong programs errors.
search: Which expressions the Gloss checker lets a program assign to, point to, or call a method with &self on: val and var, parameters and self, fields and elements, a map's value, constants, and when the val of a constant becomes a variable because its address is taken.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `pen.at.x = 1;` | accepted |
| `p.x = 1;` | `cannot assign to p.x: parameter p is immutable` |
| `q.at.x = 1;` | accepted |
| `xs[0] = 1;` | accepted |
| `xs = [];` | `cannot assign to xs: parameter xs is immutable` |
| `val k = p; k.x = 1;` | accepted |
| `val k = p; k = p;` | `cannot assign to k: it is declared with val` |
| `Home.ink = 1;` | `cannot assign to Home.ink: Home is a constant` |
| `pens["a"].ink = 1;` | `cannot assign to pens["a"].ink: pens["a"] is a map's value, not a variable: change a copy of it, and store that in the map` |
| `var z = either; if z is int { z = 5; }` | `cannot assign to z: z is a copy here, the int that the test has found in it, and the change would be lost: change a variable of your own (var own = z;), and assign to z behind the block` |

`total += area(s)` changes `total`, which was declared with `var`. In the table `p` and `q` are both parameters, and only `q.at.x` may change. `q` is a pointer. The parameter is a copy of the pointer, but the pen is the caller's, and the caller has handed out its address on purpose.

So the rule is about memory, and not about names. The question is always the same: from a name, over fields and elements, which memory is reached, and may this function change it? Three constructs ask it: an assignment, `&`, and a call of a method with `&self`.

## The two marks

The operand of a name and of its parts has the marks `readonly` and `inParam`. This is how they arise, from [the names](modes.md#names) over [the fields](parts.md#fields-and-methods-of-a-value) to [the elements](parts.md#an-element):

| Expression | Mode | `readonly` | `inParam` |
| --- | --- | --- | --- |
| a `var`, and a name of `for x in xs` | `Variable` | no | no |
| a `val` of something that is no constant | `Variable` | yes | no |
| a `val` of a constant | [mostly `Constant`](#a-constant-that-is-pointed-to) | | |
| a parameter, `self` | `Variable` | yes | yes |
| a computed constant | `Variable` | yes | yes |
| a name that [a test has shown to hold a `T`](../stmts/narrowing.md#a-member-of-a-union) | `Variable` | yes | yes |
| a field, an element of a tuple or an array | `Variable` | as `inParam` | as before the dot or the bracket |
| the same through a pointer | `Variable` | no | no |
| an element of a list or a map | `Variable` | no | no |
| `*p` | `Variable` | no | no |

A `val` fixes the name and not what it holds: `k.x = 1` is allowed after `val k = p`. A parameter fixes both. A caller who passes a struct may rely on it that nothing of the struct changes under a name that the function shows. It is a rule for readers, since the function has a copy anyway. A list that is a parameter may change in its elements, which lie outside of it. It may not grow, for its length is a part of it.

## Assigning

```pseudo | The left side e of an assignment. Its operand is returned, so that the right side can be compared with its type.
target(e):
    x <- expr(e, none)
    if x.mode = Invalid: return x
    why <- none
    if x.mode = Constant
            or x.mode = Variable
            and x.readonly:
        why <- reason(e, true)
    else if x.mode /= Variable:
        error(e, "no target", e)
        return x
    else:
        why <- noHome(e)
        k <- inConstant(e)
        if why = none and k /= none:
            why <- say("a constant", k)
    if why /= none:
        error(e, "no assignment", e, why)
    return x
```

While `e` is looked at, `stored(e)` is true, for this node and none inside it. So a map may be [stored into](parts.md#an-element) whose elements have no zero value, and [a tested `?*T`](modes.md#down-and-up) is an `Option` again. `x = v` does not count as a use of `x`, but `x.f = v` and `x += v` do. In an arm of `match typeof(self.state)` the path `self.state` and what begins with it cannot be assigned to: "its type is narrowed there". [[2.16]] keeps these paths.

If something is wrong with the left side, the right one is still looked at and compared.

```pseudo | Why a name cannot change. findName(n) is the object that the name n stands for here, isLocal(o) says that a constant is the val of a function, and say gives a text of the table without reporting it. assigned is false for the receiver of a method.
reason(e, assigned):
    k <- inConstant(e)
    if k /= none:
        return say("a constant", k)
    o <- none
    if root(e) /= none:
        o <- findName(root(e))
    if o is Var and o.copyOf /= none:
        if not isParam(o.copyOf) and not (
                assigned and o.isVal
                and bare(e) /= none):
            return ofCopy(e)
        o <- o.copyOf
    else:
        why <- ofCopy(e)
        if why /= none: return why
    if o is Var and isParam(o):
        if o.name = "self":
            if under(o.typ) is Pointer:
                return say(
                    "self, a pointer")
            return say("self as it is")
        return say("a parameter", o.name)
    if o is Const or o is Var
            and o.isVal:
        return say("a val")
    return say("no reason")

root(e):
    if e is NameExpr: return e
    if e is ParenExpr:
        return root(e.inner)
    if e is FieldExpr or IndexExpr:
        return root(e.base)
    return none
```

### A copy that a test has made

Behind `if either is int` the name `either` is [another variable](../stmts/narrowing.md#a-member-of-a-union), into which the `int` has been copied. Its `copyOf` is the older one. What is written to the copy never reaches that one, so nothing of the copy may change: not the name, not a field in it, not by a method with `&self`. A pointer to it is refused as well, for the same reason. What lies behind a pointer or in a list is no part of the copy, and may change. A path in [an arm of `match typeof(p.x)`](parts.md#the-four-sorts-of-dots) is such a copy too, made anew at each read.

```pseudo | Why e can't change, if it is a copy that a test has made or a part of one, or none.
ofCopy(e):
    t <- armType(e)
    if t /= none:
        return say("a copy", code(e), t)
    if e is ParenExpr:
        return ofCopy(e.inner)
    if e is NameExpr:
        o <- findName(e)
        if o is not Var
                or o.copyOf = none:
            return none
        if o.isVal:
            return say("a copy of a val",
                code(e), o.typ)
        return say("a copy", code(e),
            o.typ)
    if e is not FieldExpr or IndexExpr
            or e.base = none
            or coreOf(typed(e.base))
                is Pointer, Slice
                    or MapType:
        return none
    return ofCopy(e.base)
```

If the older variable is a parameter or a `val`, the message is the one that it would have had before the test. `isVal` of the copy is true for both.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `val z = either; if z is int { z = 5; }` | `cannot assign to z: it is declared with val` |
| `if either is int { either = 5; }` | `cannot assign to either: parameter either is immutable` |
| `var z = either; if z is int { _ = &z; }` | `cannot take the address of z: z is a copy here, the int that the test has found in it, and the change would be lost: change a variable of your own (var own = z;), and assign to z behind the block` |
| `val z = either; if z is int { _ = &z; }` | `cannot take the address of z: z is a copy here, the int that the test has found in it, and the change would be lost: change a variable of your own (var own = z;)` |
| `var z: Pen \| int = 1; match z { Pen => { z.fill(); }, _ => {} }` | `cannot call fill (an &self method) on z: z is a copy here, the Pen that the test has found in it, and the change would be lost: change a variable of your own (var own = z;), and assign to z behind the block` |
| `var z: *Pen \| int = 1; if z is *Pen { z.ink = 1; z.fill(); _ = &z.ink; }` | accepted |

## What has a place

A `Variable` is not always in a place that lasts. `home().ink` is a field of a value that is gone after the statement, and its operand is a `Variable` like that of any field. So before an assignment and before `&` one more question is asked:

```pseudo | Why e, a field or an element, is in no variable, or none if it is in one. typed(b) is the type that note has written for b, which has an entry whenever e has one.
noHome(e):
    if e is ParenExpr:
        return noHome(e.inner)
    if e is FieldExpr:
        if e.isOptional:
            return say("after ?.")
        if e.base = none: return none
        if under(typed(e.base))
                is Pointer:
            return none
        return noHomeIn(e.base)
    if e is IndexExpr:
        u <- coreOf(typed(e.base))
        if u is Array:
            return noHomeIn(e.base)
        if kindIn(u, texts()):
            return say("a byte of a text")
    return none

noHomeIn(b):
    if b is ParenExpr:
        return noHomeIn(b.inner)
    if b is NameExpr: return none
    if b is TypeExpr:   -- Tree<int>.Leaf
        return none
    if b is PrefixExpr and b.op = "*":
        return none
    if b is FieldExpr:
        if narrowed(b) /= none:
            return say("in a union", b)
        return noHome(b)
    if b is IndexExpr:
        return mapValue(b) ?? noHome(b)
    return say("a value", b)

mapValue(e):
    if e is ParenExpr:
        return mapValue(e.inner)
    if e is IndexExpr
            and under(typed(e.base))
                is MapType:
        return say("in a map", e)
    return none
```

A field of a map's value is refused, because `m[k]` gives a copy: the change would be lost. The map moves its values when it grows, so it cannot give their places away.

`m[k] = v` is another matter, and so `noHome` says nothing against `m[k]` itself. The address of it is refused for the same reason as that of its field, and `address` below asks `mapValue` too. If it were accepted, the pointer would go on pointing to where the value was. For a missing key it would point to [[the zero value that all maps share => 8.5]], and a program that writes there would give every map another zero.

## Constants and their parts

```pseudo | The name of the constant that e is a part of, or none. modeOf(e) is the mode that note has written.
inConstant(e):
    if e is ParenExpr:
        return inConstant(e.inner)
    if e is NameExpr:
        if isConstant(findName(e)):
            return code(e)
    if e is IndexExpr:
        return constantAround(e.base)
    if e is not FieldExpr
            or e.base = none:
        return none
    if e.base is NameExpr:
        o <- findName(e.base)
        if o is PkgName:
            m <- exported(o.imported,
                code(e.field))
            if m /= none
                    and isConstant(m):
                return code(e.base) + "."
                    + code(e.field)
            return none
    if modeOf(e) = Constant:
        return code(e)
    return constantAround(e.base)

constantAround(b):
    if under(typed(b)) is Pointer:
        return none
    return inConstant(b)

isConstant(o):
    if o is Var: return o.fixed
    if o is Const:
        return o.pkg /= none
            and not isLocal(o)
    return o is TypeName
        and constParam(o) /= none
```

This looks at the tree again and not at the marks, for a [[computed constant => 2.9]] protects more than a parameter: `Home.marks[0] = 1` is refused as well, though the element lies outside of `Home`. The pens of a constant are shared by the whole program. Only a pointer ends it.

A constant parameter, the `N` of `N const int`, counts as a constant. `true` and `false` have no package, and are none.

## Taking an address

```pseudo | &e. hint is the type that is expected of the pointer.
address(e, hint):
    v <- e.operand
    h <- none
    if hint /= none and under(hint)
            is Pointer:
        h <- under(hint).elem
    x <- expr(v, h)
    if x.mode = Invalid: return x
    if x.mode = TypeExpr:
        return error(e.op,
            "address of a type")
    if noOperand(x, v) or noNil(x.type,
            v) = basic(Invalid):
        return invalid()
    if x.object is Func
            and x.mode /= Variable:
        return error(v,
            "address of a function", v)
    why <- noHome(v) ?? ofCopy(v)
        ?? mapValue(v)
    if why /= none:
        return error(v, "no address", v,
            why)
    if ofContext(v):
        return error(v, "shared", v)
    k <- localConstant(v)
        ?? inConstant(v)
    if k /= none:
        if x.mode = Variable:
            error(v,
                "into a constant", v,
                k)
        else:
            error(v,
                "constant has none", v,
                k)
    return value(Pointer(
        elem: settled(x, v)))

localConstant(e):
    if e is ParenExpr:
        return localConstant(e.inner)
    if e is not NameExpr: return none
    o <- findName(e)
    if o is Const and isLocal(o):
        return code(e)
    return none
```

```pseudo | Whether e is the context of the task, or a part of it that is reached without a pointer.
ofContext(e):
    if e is ParenExpr:
        return ofContext(e.inner)
    if e is NameExpr:
        o <- findName(e)
        return o is Var
            and o.name = "context"
            and o.pkg /= none
            and o.pkg.path
                = "gloss/prelude"
    if e is FieldExpr and e.base /= none
            or e is IndexExpr:
        return under(typed(e.base))
            is not Pointer, Slice
                or MapType
            and ofContext(e.base)
    return false
```

`context` looks like a variable, and [is none](../package/hooks.md#the-context): the record behind it belongs to the callers too, and to other tasks. An assignment makes a new one. A pointer into it would get around that. No type of its parts has a method with `&self`. A program can [add one](../methods/extension.md#the-call), and then a call of it is refused for the same reason.

What stands after `&` need not be in memory yet. `&Point(x: 1, y: 2)` puts a new struct there, and so do `&5` and `&double(1)`. Only a field or an element has to be in a place that lasts, for a copy of it would be surprising. The type is the default one, `*int` for `&5`.

A parameter may be pointed to, and changed through the pointer. It is the function's own copy.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = &p.x;` | accepted |
| `_ = &5;` | accepted |
| `_ = &double;` | `cannot take the address of double: it is a function, not a variable` |
| `_ = &word[0];` | `cannot take the address of word[0]: a string's bytes don't change` |
| `_ = &home().ink;` | `cannot take the address of home().ink: home() is a value, not a variable` |
| `_ = &Limit;` | `cannot take the address of Limit: Limit is a constant: point to a variable that has its value (var v = Limit; then &v)` |
| `_ = &Home.at;` | `cannot take the address of Home.at: Home is a constant, and a pointer to it could change it` |
| `_ = &pens["a"].ink;` | `cannot take the address of pens["a"].ink: pens["a"] is a map's value, not a variable: change a copy of it, and store that in the map` |
| `_ = &context.deadline;` | `cannot take the address of context.deadline: tasks and callers share the context, and a function's change of it is undone when it returns: change it by assigning to it` |
| `_ = &nil;` | `nothing here says what type this nil is of: write the type` |

## A constant that is pointed to

`val k = 5` makes a [[constant => 2.9]], and a constant is nowhere in memory. After `&k` it has to be somewhere. So the checker makes `k` a variable if its address is taken. It has to know this when it meets the declaration, and the `&k` comes later. The function is therefore searched before the declaration is entered:

```pseudo | Whether the val name, declared by the node d with a constant of the type t, can stay a constant. top is the function, the method or the other declaration of the file that d is in.
staysConstant(d, name, t):
    top <- d
    while top.parent.parent /= none:
        top <- top.parent
    return not any(changes(u, t)
        and reaches(u, name, d)
        for u in uses(top, name))

uses(n, name):
    out <- []
    for c in n.children:
        if c is PrefixExpr and c.op = "&"
                and bare(c.operand)
                    = name
                or c is FieldExpr
                and bare(c.base) = name:
            append c to out
        out <- out + uses(c, name)
    return out

bare(e):
    if e is ParenExpr:
        return bare(e.inner)
    if e is NameExpr: return code(e)
    return none

changes(u, t):
    if u is PrefixExpr: return true
    m <- lookup(default(t),
        code(u.field))
    if m is Method: return m.method.mut
    return addedChanges(default(t),
        code(u.field))
```

```pseudo | Whether the name at u is the one that d declares, going outwards from u to the block of d. The parameters of an arrow function stand among its children. hasToken looks at the tokens directly in a node, and mentions at all below it. c.names are the names or the pattern of a declaration.
reaches(u, name, d):
    if u.start < d.end: return false
    n <- u
    while n.parent /= none:
        p <- n.parent
        for c in p.children:
            if c.start < n.start
                    and (p /= d.parent
                    or c.start > d.start)
                    and declares(c,
                        name):
                return false
        if p = d.parent: return true
        n <- p
    return false

declares(c, name):
    if c is DeclareStmt:
        return any(mentions(t, name)
            for t in c.names)
    if c is VarDecl, ConstDecl or Param:
        return hasToken(c, name)
    if c is ParamList:
        return any(declares(q, name)
            for q in c.children)
    return c is BindPat, VariantPat,
            TuplePat or ListPat
        and mentions(c, name)

mentions(n, name):
    return hasToken(n, name)
        or any(mentions(c, name)
            for c in n.children)
```

The search goes by the text of names, for no scopes are there yet. It walks from the use outwards, and wherever something before it declares the same name, another `k` is meant. What it misses is reported by `address` as a constant that cannot be pointed to. `addedChanges` asks [[the added methods => 2.17]].

A `var` is never a constant, and neither is `k` in `if val k = 5`, which is a pattern. `val k: any = 5` is a variable too, since only basic types have constants.

The compiler keeps the list of uses for the last function it has searched, so that a function with many constants is walked through once.

## Methods that change

```pseudo | A call of the method m, which takes &self, on the operand x of e.base.
changing(e, x, m):
    if under(x.type) is Pointer:
        return none
    n <- code(e.field)
    if inConstant(e.base) = none:
        why <- inMap(e.base)
        if why /= none:
            error(e.field,
                "method in a map", n,
                e.base, why)
            return none
        if m.sig.results = []
                and unnamed(e.base, x):
            error(e.field,
                "method of a value", n,
                e.base)
            return none
        if not x.inParam: return none
    if m.pkg /= none
            and corePath(m.pkg.path):
        error(e.field,
            "method of the prelude", n,
            e.base,
            reason(e.base, false))
    else:
        error(e.field,
            "method that changes", n,
            e.base,
            reason(e.base, false))

unnamed(b, x):
    return b is CallExpr
        or x.mode /= Variable

inMap(e):
    if e is ParenExpr:
        return inMap(e.inner)
    why <- mapValue(e)
    if why /= none: return why
    if e is not FieldExpr or IndexExpr:
        return none
    u <- coreOf(typed(e.base))
    if u is not Struct, Array or Tuple:
        return none
    return inMap(e.base)
```

A pointer is passed on as it is. For everything else the compiler takes the address of the value, so the value should be a variable. It is an error to call such a method on a parameter or a constant. On a value without a name it is an error only if the method has no result, because then the call would do nothing at all. With a result it works on a copy: `home().take()` returns a number, and what it changed is gone. A map's value, and what lies in one, is refused in either case. `pens["a"].take()` would leave the map as it was, and nothing in the program would show it.

The two wordings are for methods of the prelude, `xs.push(1)`, and all others. `corePath` is true for `gloss/prelude` and `internal/core`.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `pen.fill();` | accepted |
| `q.fill();` | accepted |
| `home().fill();` | `cannot call &self method fill on home(): it isn't a variable` |
| `_ = home().take();` | accepted |
| `Home.fill();` | `cannot call fill (an &self method) on Home: Home is a constant` |
| `xs.push(1);` | `cannot call &self method push on xs: parameter xs is immutable` |
| `val ys = [1]; ys.push(2);` | accepted |

In a method with `self` the receiver is a parameter like others. With `&self` it is a pointer, so `self.ink = 9` goes through it, and `*self = p` replaces the whole. Only `self` itself stays what it is, and the message about `self = p` says so.

## Why parameters do not change

In Go a function may assign to its parameters, and the caller sees nothing of it. The commonest mistake with this is a method that was meant to change its receiver and changes a copy. Gloss refuses the assignment, and the author learns that the method needs `&self`. Whoever wants a working copy writes `var q = p`.

The rule costs nothing at run time and is not needed to generate code. The marks have done their work when the checker ends: the next stage gets a tree without wrong assignments, and does not ask.
