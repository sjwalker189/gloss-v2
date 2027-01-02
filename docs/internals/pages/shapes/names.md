title: The names of instances, and the dictionary of the compiler
tab: Instances and names
chapter: 3.21
place: 2
need: Required.
search: How an instance of a generic function or type is named in the object file, with its type arguments, and what the Gloss front end writes beside each generic object: the list of types, methods, other instances and interface tables that its body needs. The element is read with a set of type arguments and gives the compile-time dictionary.

An instance has to be made once and found again: by the next call in the same package, and by the linker when two packages have made it. Both go by its name, as [everything does in the back end](../reading/unit.md#what-the-reader-keeps). So the name says all there is to say, which generic object and which arguments, and two instances have one name exactly if they are one.

These words come from elsewhere. The table serves [the page before](sharing.md) and the next ones too, and [how the steps are read](../reading/typing.md#how-to-read-the-steps) is told in 3.18.

{{check shapes-words}}
| Word | What it gives |
| --- | --- |
| `count`, `cut`, `empty`, `upTo`, `must`, `first`, `last`, `any` | [lists, as in 3.18](../reading/calls.md) and [3.19](../reading/unit.md#what-is-there-before) |
| `open`, `finish`, `bool`, `uint`, `ref` | [the reader of an element](../reading/unit.md#what-is-there-before) |
| `string(r)` | the next value, a text |
| `typeRef`, `typeOf`, `nameOf`, `selector`, `position`, `objectAt` | [the procedures of 3.19](../reading/unit.md) |
| `symbol`, `symbolIn`, `basic`, `under`, `hasShape`, `identical`, `linkText` | [the same as there](../reading/unit.md) |
| `methodSymbol(t, s)` | [the symbol of a method](../wrappers/methods.md#the-symbol-of-a-method): the type of the receiver, a dot, the name |
| `nodesBelow(n)` | [`n` and all nodes below it](../reading/calls.md) |
| `outside(t)` | whether `t` has the flag [`typeNotInHeap`](../backtypes/types.md#named-types): it is the type `nih` of `internal/runtime/sys`, or an array, a struct or a name with one in it |
| `unfinished(t)` | whether `t` is a name whose type is [still being read](../backtypes/types.md#named-types), of the kind `TFORW` |
| `shortened(s)` | `s`, or if it has more than 500 bytes, [its hash](../backtypes/identity.md#the-hash) in 64 hexadecimal digits. The first byte of the SHA-256 is xored with ff there: a plain hash gives another name |
| `lastPart(s, x)` | the end of `s` from the last place where `x` begins, or `""` if it is not in `s` |
| `without(s, x)` | `s` without `x` at its end, if it has that |
| `behind(s, x)` | what follows `x` in `s`, which has to begin with it |
| `linkName(s)` | the text of a symbol [in the object file](../contract/names.md#the-name-of-a-function): the [prefix](../backtypes/types.md#names-and-packages) of its package, a dot, the name. Behind the prefix `go` stands a colon in place of the dot |
| `instanceName(s)` | the path of the package of `s`, a byte 0, and its name |
| `value`, `statement`, `typeNode`, `methodType`, `methodExpr`, `typeName` | [typing, 3.18](../reading/typing.md) |
| `addressOf`, `addressNode`, `typeWord`, `whole`, `newClosure`, `captured`, `keptIn`, `after`, `fieldOf`, `declareParams` | [reading a body, 3.20](../reading/expressions.md) |

## The name of an instance

```pseudo | The symbol of the instance with the dictionary d, from the symbol s of the generic object.
mangled(s, d):
    number <- lastPart(s.name, "·")
    method <- ""
    if number = "":
        method <- lastPart(s.name, ".")
    head <- without(s.name,
        number + method)
    close <- lastPart(head, ")")
    head <- without(head, close)
    k <- count(d.targs)
    if method /= "":
        k <- d.receivers
    if k > 0:
        head <- head + "[" + texts(
            cut(d.targs, 0, k),
            d.implicits) + "]"
    name <- head + close + number + method
    if method /= "":
        name <- name + "[" + texts(
            d.targs[k:], 0) + "]"
    return symbolIn(s.pkg, name)

texts(types, implicits):
    out <- ""
    for i from 0 to count(types) - 1:
        if i > 0:
            if i = implicits:
                out <- out + ";"
            else:
                out <- out + ","
        out <- out + linkText(types[i])
    return out

isInstance(d):
    return d /= none and d.targs /= []
```

Without arguments all this gives `s` itself. With them they go behind the name of what they belong to, and that is not always the end.

{{table shapes-names}}

1. A type that is declared in a function has [`·` and a number](../backtypes/types.md#named-types) at its end. The number stays last, for descriptors cut it off when a program prints the name.
2. If there is no number and there is a dot, the object is a method: a generic method, or a method of a generic type that has parameters itself. What stands before the last dot is the type of the receiver, with parentheses for a pointer. The type's arguments go inside the parentheses, and those of the method behind its name. A method without parameters of its own gets an empty pair, `[]`.
3. A function in a function sees the type parameters of the outer one. They come first in `d.targs`, `implicits` of them, and a semicolon stands behind the last. `K[float64;int]` is `K<int>` in the instance of the outer function for `f64`, and another type than `K[float64,int]`, which has two parameters.

There are either `implicits` or `receivers`, never both, for a method is not declared in a function. The texts are those [for symbols](../backtypes/identity.md#three-texts-of-a-type), with the whole path of each package, so `T` of two packages differ. The package of the symbol is that of the generic object: `slices.max` for a type of `main` is in the package `slices`, though `main` compiles it. So whoever makes this instance gives it the same name.

Shared and other instances are named by the same rule. `Best<Point>` is `Best[main.Point]`, and its shared twin has the shapes for its arguments.

## The dictionary of the compiler

A body mentions types that depend on the parameters. The front end does not know the arguments, so it numbers these types, and a body says "derived type 2" for `List<T>`. The list is kept beside the object, in the element with the same number in the section [`ObjDict`](../unit/objects.md), and with it all else that a body needs to know when it runs:

| Field | What it is |
| --- | --- |
| `unit` | where the numbers below count |
| `shaped` | whether `targs` are shapes |
| `mono` | whether the instance [shares nothing](single.md). It is set later |
| `implicits`, `receivers` | how many arguments come from the function around, and how many from the receiver |
| `targs` | all arguments: these first, then those of the object |
| `derived`, `derivedTypes` | for each derived type its element, and the type when it has been read |
| `methodExprs` | the methods of type parameters that the body calls: `parameter`, a number in `targs`, and `method`, a symbol |
| `subdicts` | the instances that the body uses: `index`, an object, and `args`, its arguments |
| `rtypes` | the types whose descriptors the body uses |
| `itabs` | pairs `typ` and `iface`, for the [tables of interfaces](../ref/descriptors.md) that it uses |
| `sym` | the name of the instance |
| `shapedObject` | in the dictionary of a door: the shared instance |

```pseudo | The dictionary of the object index for given arguments. shaped asks for that of the shared instance.
dictionary(u, index, implicit, explicit,
        shaped):
    r <- open(u, ObjDict, index)
    d <- Dictionary(unit: u,
        shaped: shaped)
    d.implicits <- uint(r)
    d.receivers <- uint(r)
    own <- uint(r)
    must(count(explicit) =
        d.receivers + own)
    d.targs <- cut(implicit, 0,
        d.implicits) + explicit
    for i from 1 to count(explicit):
        bound <- typeRef(r)
    d.derived <- [ref(r, Type)
        for i in upTo(uint(r))]
    d.derivedTypes <-
        empty(count(d.derived))
    if any(hasShape(t) for t in d.targs):
        d.shaped <- true
    for i from 0 to count(d.targs) - 1:
        plain <- bool(r)
        if d.shaped:
            d.targs[i] <- shapeOf(
                d.targs[i], plain)
    d.methodExprs <- [MethodOf(
        parameter: uint(r),
        method: selector(r))
        for i in upTo(uint(r))]
    d.subdicts <- [instanceOf(r)
        for i in upTo(uint(r))]
    d.rtypes <- [typeRef(r)
        for i in upTo(uint(r))]
    d.itabs <- [Pair(typ: typeRef(r),
        iface: typeRef(r))
        for i in upTo(uint(r))]
    finish(r)
    return d

instanceOf(r):
    index <- ref(r, Obj)
    return Instance(index: index,
        args: [typeRef(r)
        for i in upTo(uint(r))])

typesAt(u, refs, d):
    return [typeOf(u, a, d) for a in refs]
```

1. The arguments are put together. The outer function's may be more than the object uses, for it can lie in a function in a function, and only the first `implicits` are taken. The list is new: the caller's stays as it is.
2. The bounds of the parameters are skipped. The [checker](../relations/typesets.md) has used them.
3. **One shape makes all of them shapes.** If one argument has a shape, the instance is used in a shared body, and is shared itself. Without this rule there would be `Pair[go.shape.int,main.Point]`, an instance that belongs to neither side.
4. The flag of each parameter, whether its constraint has nothing but methods, comes for the implicit ones too. It decides [what a pointer becomes](sharing.md#which-types-have-the-same-shape).
5. The four lists follow. Nothing in them is looked up yet: `typeRef` gives a number, and `typesAt` turns numbers into types when somebody asks. That matters, for a list may lead back to the object itself.

The order of the four lists is a promise. The body in the unit refers to their items by number, and so does [the table in the program](words.md). The front end adds an item when it comes to the first use in the body, so equal uses have one number.

The body of `both` uses two instances of `boxed`. The descriptor of `T` is there for the list `[x]`: the front end notes it at every list that is written out, though this body never asks for it. `List<any>` depends on nothing and is not in the lists:

{{table shapes-lists}}

A dictionary is read again at each mention of an instance, for its name is needed to find out whether it is there. This is the most frequent work in reading generic code. A cache with the element and the arguments as its key saves it, and changes nothing.

**What goes wrong otherwise.** If the texts had the names of packages and not their paths, `a/list.Node` and `b/list.Node` would give one instance, compiled for one of them. If one argument of several stayed as it is, the name of the shared instance would be another than the one that [calls](calls.md) look for, and the linker would miss a symbol. If the lists were in another order, a body would take a type for a function.
