title: Types
tab: Parsing types
chapter: 1.6
place: 1
need: Required. What is marked `old` can be left out, and what is marked `base` is needed only to compile [some packages](files.md#what-can-be-left-out) of the Gloss tree.
search: How the Gloss parser reads a type: names with type arguments, pointers, optional types, functions, tuples, unions, and structs and interfaces without a name. It covers what binds tighter, how a token such as >> closes two lists, and which type argument is a constant expression.

```decls-tree TypeDecl | A type with three kinds of types in it, and the tree. The `|` holds the two outermost parts together.
type Found = Map<string, List<int>> | nil;
```

A type stands after the `:` of a parameter, a field or a variable, as a function's result, and inside of other types. All of them are read by one procedure. It is called where a type has to be, so it need not ask whether one is there, and it stops at the first token that does not belong to the type.

What a type means is not looked at. `List<int, int, int>` and `*nil` are types to the parser.

## A type and a union

```pseudo | Any type, with the parts of a union.
typeRef():
    cp <- checkpoint()
    primaryType()
    if at "|":
        while eat "|":
            primaryType()
        startAt(cp, UnionType)
        finish()
```

A union is two or more **primary types** with a `|` between them, all in one `UnionType`. The checkpoint is taken before the first of them, because the node of the union [is opened when the first part is finished](parser.md#opening-and-closing-a-node). A `|` with nothing behind it is an error, since `primaryType` finds no type.

## The primary types

The first token says which one it is.

```pseudo | One type that is no union.
primaryType():
    if atChan():             -- base
        chanType()
    else if at ( Name | "unsafe" ):
        nameType()
    else if at "nil":
        start(NameType)
        bump()
        finish()
    else if at "*":
        prefixType(PointerType)
    else if at "?":
        prefixType(OptionType)
    else if at "??":
        cut(Question, Question)
        prefixType(OptionType)
    else if at "~":
        prefixType(TildeType)
    else if at "fn":
        fnType()
    else if at "(":
        start(TupleType)
        typeEntries(yes)
        finish()
    else if at "interface":
        start(InterfaceType)
        bump()
        interfaceBody()
        finish()
    else if at "struct":
        start(StructType)
        bump()
        structBody()
        finish()
    else if at "[":          -- old
        sliceType()
    else:
        error()

prefixType(kind):
    start(kind)
    bump()
    primaryType()
    finish()
```

`nil` is a type only as a part of a union, and gets the kind `NameType` like a name. `?T` is an optional type. In `??T` the lexer has made one token of the two signs, the operator `??`, and `cut` parts them. `~T` stands in the lists of an interface.

**What binds tighter.** A sign before a type takes one primary type, and never a union. So `*int | nil` is a union whose first part is a pointer. A function's result, though, is read by `typeRef`, and takes the whole union: in `fn() int | nil` the function returns the union. Whoever wants the other meaning writes parentheses, `(fn() int) | nil`. To the parser these are a tuple with one type in it, and the tree says so. The [[checker]] takes such a tuple as the type inside.

{{check decls-shapes}}
| Type | Tree |
| --- | --- |
| `*int \| nil` | `UnionType(PointerType(NameType) NameType)` |
| `?*int` | `OptionType(PointerType(NameType))` |
| `??int` | `OptionType(OptionType(NameType))` |
| `fn() int \| nil` | `FnType(UnionType(NameType NameType))` |
| `nil \| fn() int` | `UnionType(NameType FnType(NameType))` |
| `?fn() int \| nil` | `OptionType(FnType(UnionType(NameType NameType)))` |
| `(fn() int) \| nil` | `UnionType(TupleType(FnType(NameType)) NameType)` |
| `fn(int, T)` | `FnType(NameType NameType)` |
| `fn(a: int, T)` | `FnType(Param(NameType) Param)` |
| `fn(int, ...T) (int, T)` | `FnType(NameType Param(NameType) TupleType(NameType NameType))` |
| `()` | `TupleType` |
| `a.b.C<int>` | `NameType(GenericArgList(NameType))` |
| `Array<u8, 4>` | `NameType(GenericArgList(NameType Literal))` |
| `Array<u8, N>` | `NameType(GenericArgList(NameType NameType))` |
| `Array<u8, N * 2>` | `NameType(GenericArgList(NameType BinaryExpr))` |
| `interface { f(); T }` | `InterfaceType(FnDecl(ParamList) NameType)` |

## Names

```pseudo | A name, with the packages before it and the type arguments behind it.
nameType():
    start(NameType)
    bump()
    while at "." Name:
        bump()
        bump()
    if at "<":
        genericArgs()
    finish()
```

A path in a type goes on only with a name, and not with a keyword as [the path of an import](files.md#imports) does. All of `a.b.C` are tokens of one `NameType`.

After a type's name a `<` always starts type arguments, because no type goes on with a comparison. The hard case is [the same `<` in an expression](angles.md).

## Tuples and function types

```pseudo | typeEntries reads the list in parentheses. Function types, tuples and variants have one.
fnType():
    start(FnType)
    bump()               -- fn
    typeEntries(yes)
    if at TypeStart:
        typeRef()
    finish()

typeEntries(dots):
    named <- paramsNamed(place(0))
    expect "("
    while not at ( ")" | EOF ):
        if named or (dots and
                at ( "..." | "mut" )):
            param(named)
        else:
            typeRef()
        if not eat ",":
            break
    expect ")"
```

The entries are types, or parameters as in the head of a function. [`paramsNamed`](functions.md#names-or-only-types) decides it for the whole list. `...T` without a name is a `Param` too, since only a parameter can have the `...`. The parentheses belong to the `FnType` or the `TupleType`. There is no `ParamList` in a type.

The parser takes names in a tuple, `(a: int, b: T)`, though a tuple has none. The checker refuses them, but in the results of a function and of a function type.

A function type without a result ends at its `)`. In a list such as `fn(fn(), int)` the `,` after the inner `)` is no start of a type, so nothing goes wrong.

## Structs and interfaces without a name

`struct { x: int }` and `interface { close(self); }` are types as well. Their bodies are read by [`structBody`](members.md#a-struct) and [`interfaceBody`](members.md#an-interface), the same procedures as for declarations.

## Type arguments

```pseudo | A list such as <int, List<T>, 4>. A type is read by typeRef, and a constant by expr.
genericArgs():
    start(GenericArgList)
    remap(LAngle)
    bump()               -- <
    while not atAngle() and not at EOF:
        if isConstant(place(0)):
            was <- inArgs
            inArgs <- yes
            expr()
            inArgs <- was
        else:
            typeRef()
        if not eat ",":
            break
    closeAngle()
    finish()
```

`<>` with nothing in it is read, and so is a comma after the last argument. `A<-1>` is an error, since the lexer makes [one operator](../lexer-operators.md) of the `<-`. A space helps: `A< -1>`.

### The closing angle

A list of type arguments ends with a `>`. The lexer always takes [the longest operator](../lexer-operators.md), so what stands there may be a token that only starts with one. `closeAngle` cuts off the first byte.

```pseudo | Whether a token that begins with > is next, and reading one >.
atAngle():
    return at
            ( ">" | ">>" | ">=" | ">>=" )

closeAngle():
    if at ">>":
        cut(Gt, Gt)
    else if at ">=":
        cut(Gt, Assign)
    else if at ">>=":
        cut(Gt, GtEq)
    if not at ">":
        error()
    remap(RAngle)
    bump()
```

A `>` needs no cut. After the cut of a `>>`, the first half is read as a `RAngle`, and the second is a `Gt`, a plain `>`. The list around this one meets it when its own turn comes. After a `>>=` two cuts are needed: it leaves a `>=`, which is cut again, and at last the `=` stands alone. That `=` is what comes before the value in `var a: List<List<int>>= b;`.

```decls-steps | Two lists that end in one token. Each closeAngle reads one byte of the >>.
type T = Map<int, List<int>>;
```

Over the whole Gloss tree the parser makes {{m decls.splits}} cuts, those in expressions among them.

### Constants among the arguments

`Array<u8, 4>` has a type and a number as its arguments, and `Array<u8, N * 2>` has a constant expression. The parser has to know before it reads an argument which procedure to call. It looks at how the argument begins. ([[Look-ahead rule 6 => look:6]] says the same in words.)

```pseudo | Whether the type argument at the place i is a constant.
isConstant(i):
    if i is ( INT | FLOAT | CHAR | STRING
            | "-" | "+" | "^" | "true"
            | "false" | '_' ):
        return yes
    if i is Name:
        i <- after(i)
        while i is "." Name:
            i <- after(after(i))
        return i is ( "(" | ArgOperator )
    if not i is "(":
        return no
    inside <- after(i)
    depth <- 0
    repeat:
        if i is EOF:
            return no
        if i is "(":
            depth <- depth + 1
        if i is ")":
            depth <- depth - 1
        i <- after(i)
        if depth = 0:
            return i is ArgOperator
                    or isConstant(inside)
                    or operates(inside)

operates(i):   -- a name, and an operator
    if not i is ( IDENT | TYPEIDENT ):
        return no
    i <- after(i)
    while i is "." ( IDENT | TYPEIDENT ):
        i <- after(after(i))
    return i is ParenOperator
```

- A literal of a number, a text or a truth value is a constant, and so is what starts with a sign. `_`, which stands for a length that the compiler counts, is read as an expression too.
- After a name, with the names of packages before it, a `(` means a call, `len(names)`, and [[one of a few operators => rule:ArgOperator]] means a sum or the like.
- A parenthesis starts a tuple or an expression. It is an expression if an operator follows behind it, or if what is inside begins like one. In parentheses more operators show that, those of [[rule:ParenOperator]]: `(a > b)` can be no type. Only `<` and `|` stand in types there too, `(List<int>, b)` and `(a | b)`.

**A name alone is read as a type.** In `Array<u8, N>` nothing shows whether `N` is a type or a constant, for the parser does not know what names mean. It makes a `NameType`, and the checker, which looks `N` up, takes it as the constant that it is.

**The `>` must end the argument.** To an expression, `4 > x` is a comparison. While the variable `inArgs` says yes, the procedure for expressions therefore goes on only with the operators of [[rule:ArgOperator]]: `+ - * / % << & &^ ^`. No comparison is among them, nor `|`, `&&`, `||` or `>>`. `was` keeps the value from before, because a type with arguments may stand in the argument of another.

Brackets set `inArgs` too, for in them a `>` closes nothing outside. What stands in the parentheses of `2 * (a >> 1)`, in those of a call, in a list, an index, an object, a template or a block is read with `inArgs` at no, and the value from before comes back at the closing bracket.

{{check decls-files}}
| File | The parser | Why |
| --- | --- | --- |
| `type T = A<2 * (a >> 1)>;` | taken | in the parentheses of an operand |
| `type T = A<a >> 1>;` | refused | `a` is a type here, and the first `>` of the `>>` ends the list |
| `type T = A<2 * a >> 1>;` | refused | a constant, which ends before the `>>` |
| `type T = A<(8 >> 1)>;` | taken | it begins with a literal, so it is a constant |
| `type T = A<(a >> 1)>;` | taken | a name after a parenthesis, and an operator that no type has |
| `type T = A<(a \| b)>;` | taken | a union of types, in parentheses |
| `type T = A<f(a >> 1)>;` | taken | the parentheses of a call |
| `type T = A<f((a >> 1))>;` | taken | those of an operand, in a call |
| `type T = A<f([a \| 1])>;` | taken | square brackets |

These are the answers of `isConstant` at the argument behind the mark §.

{{check decls-answers isConstant}}
| Argument | A constant? | Why |
| --- | --- | --- |
| `type T = A<§4>;` | yes | |
| `type T = A<§N>;` | no | a name alone |
| `type T = A<§N * 2>;` | yes | an operator follows the name |
| `type T = A<§N, 2>;` | no | |
| `type T = A<§a.B + 1>;` | yes | the names before it are stepped over |
| `type T = A<§len(x)>;` | yes | a call |
| `type T = A<§(N + 1) / 2>;` | yes | an operator follows the parentheses |
| `type T = A<§(N + 1)>;` | yes | what is inside begins like a constant |
| `type T = A<§(N)>;` | no | a tuple with one type |
| `type T = A<§(int, T)>;` | no | |
| `type T = A<§*T>;` | no | a pointer. The `*` is an operator only behind a name |
| `type T = A<T, §-1>;` | yes | |

## The forms of the base layer

The runtime and [some packages around it](files.md#what-can-be-left-out) have channels, as Go does. Programs do not. If you want to compile these packages as they are written, you need this procedure, and also `unsafe` as the first word of a name, `unsafe.Pointer`.

```pseudo | It reads chan T, <-chan T and chan<- T, and also chan[T], send chan[T] and recv chan[T].
atChan():
    if at ( 'send' | 'recv' ) 'chan':
        return yes
    return at 'chan' TypeStart or at "<-"

chanType():
    start(ChanType)
    eat ( 'send' | 'recv' )
    eat "<-"
    expect 'chan'
    if at "[" and not
            isTrivia(place(0)-1): -- base
        bump()
        typeRef()
        expect "]"
        finish()
        return
    eat "<-"
    primaryType()
    finish()
```

`chan`, `send` and `recv` are names to the lexer. `chan` is the type only if another type follows, so a parameter may still be called `chan`. The brackets of `chan[T]` have to touch the word. With a space between, `chan []T` is a channel of an old slice type. `place(0) - 1` is the place right before the next token, where trivia would be.

`[]T`, `[4]T` and `[...]T` are Go's slices and arrays. No file of today uses them, and the checker says to write `List<T>`, `Array<T, 4>` or `Array<T, _>`.

```pseudo | An older type that starts with a bracket.
sliceType():
    start(SliceType)
    bump()               -- [
    if not eat "..." and not at "]":
        expr()
    expect "]"
    primaryType()
    finish()
```

## Why types are read without questions

Nearly each type starts with a token that starts no other. So a type needs no look ahead, but for the names in a list and for constants among arguments. A `<` is no question here, for a type cannot be compared. In an expression it is one, and that is the next page.
