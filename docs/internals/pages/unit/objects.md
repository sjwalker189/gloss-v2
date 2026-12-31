title: Writing export data: objects and methods
tab: Writing objects
search: How the Gloss compiler writes the objects of a package into its export data: the four elements of one number, the fields of constants, variables, functions, types and overload sets, methods inside a type and methods as functions, stubs, and the dictionary of type parameters and derived types.
need: Required, together with the page before.
chapter: 3.3
place: 2

An object is what a name at the top of a package stands for: a constant, a variable, a function, a set of functions with one name, a type or an alias. The [public root](export.md#the-order-of-the-elements) lists them, and types name them: a field of the type `Shape` leads to the object `Shape`.

{{dump unitform Obj area | | The object of `area`: its place, no receiver, one parameter with its place, name and type, one result.}}

## Four elements of one number

An object is spread over four sections, and has the same number in each:

| Section | What is there | Who needs it |
| --- | --- | --- |
| `Name` | package, name and kind | whoever looks for a name. It can be read without the rest |
| `Obj` | the declaration | the checker of an importing package |
| `ObjExt` | what the back end needs: symbol, the body, flags | the [[back end => 3.19]]. Empty in the front end's export data |
| `ObjDict` | type parameters' constraints and derived types | whoever reads one of the others. It is the object's [[dictionary]] |

```pseudo | A use of an object with type arguments, and the number of an object.
writeObject(e, o, targs):
    rs <- [typeNumber(t, e.owner)
            for t in targs]
    n <- objectNumber(o)
    ref(e, Obj, n)
    uint(e, size(rs))
    for r in rs:
        writeRef(e, r)

objectNumber(o):
    if o in objects:
        return objects[o]
    owner <- Owner()
    e <- open(Obj, owner)
    ext <- open(ObjExt, owner)
    name <- open(Name, owner)
    dict <- open(ObjDict, owner)
    objects[o] <- e.number
    kind <- writeObj(e, o)
    finish(e)
    finish(ext)
    writeName(name, o.pkg, nameOf(o))
    code(name, kind)
    finish(name)
    writeDict(dict, owner)
    finish(dict)
    return e.number
```

**The arguments come before the object.** `typeNumber` for each argument may begin elements, and they are begun before the object is. The object's number is entered before `writeObj` is called: a type whose method has the type as its parameter comes back here, and gets the number. The key is the object's record. An instance has the `obj` of its generic type, so all instances lead to one object.

The owner is new for each object. In `writeObject`, on the other hand, the arguments belong to the *user*: `List<T>` in a function `f<T>` is a use of `List` with a derived argument of `f`. The writer switches from one owner to the other in the middle of a type, which is why the owner is a field of the element and not a global variable.

`ObjExt` is begun and finished with nothing in it, because the four sections have to stay in step.

## The kinds

```pseudo | The fields of an object. The code for its kind is returned, and stands in Name.
writeObj(e, o):
    if (o.pkg ?? builtin).path
            /= package.path:
        return ObjStub
    e.here <- o.pos
    if o is Func and o.of /= none:
        return writeOwnMethod(e, o)
    writePos(e, o.pos)
    if o is Const:
        writeTyp(e, o.typ)
        value(e, o.value)
        return ObjConst
    if o is Var:
        writeTyp(e, o.typ)
        return ObjVar
    if o is OverloadSet:
        uint(e, size(o.funcs))
        for f in o.funcs:
            writeObject(e, f, [])
        return ObjOverload
    if o is Func:
        e.owner.tparams <- o.sig.tparams
        bool(e, false)
        writeTparams(e, o.sig.tparams)
        writeSignature(e, o.sig)
        writePos(e, o.pos)
        return ObjFunc
    e.owner.tparams <- o.typ.tparams
    writeTparams(e, o.typ.tparams)
    if o.typ is Alias:
        writeTyp(e, o.typ.rhs)
        return ObjAlias
    writeDeclared(e, o.typ)
    return ObjType

writeTparams(e, ps):
    for p in ps:
        writePos(e, p.obj.pos)
        name <- p.obj.name
        if p.constOf /= none:
            name <- name + "$"
                    + p.constOf.name
        writeName(e, p.obj.pkg, name)
```

**Objects of other packages are stubs.** The file says only that there is `std.fmt.Println`, and the name says where to look: the package's own export data has the rest. The back end [replaces most stubs](../pkgbits/writing.md#moving-elements-to-another-file) by the objects themselves when it makes the archive.

**A place that has no value of its own is that of the object.** `e.here` is set for this.

**A function** says whether it has a receiver, then its type parameters, its signature, and the place once more: that of the declaration, which in Go could be another than the name's.

**A set of functions**, `fn area = { ofCircle, ofRect };`, has a code of Gloss, 6, and names the functions. They are objects of their own, listed or not.

**A type parameter** is a name with a place. If it is a const parameter, the kind follows the name after a `$`: `N$int`. Its constraint is not here but in the dictionary. That the names are written before the constraints lets `<S ~List<E>, E any>` name `E` in the constraint of `S`.

**An alias** has type parameters and the type that it stands for.

## Types and their methods

```pseudo | A type that is declared: what it stands for, then its methods, in two groups.
writeDeclared(e, t):
    writeTyp(e, t.under)
    inside <- [m for m in t.methods
            if not standsAlone(m, t)]
    uint(e, size(inside))
    for m in inside:
        e.here <- m.pos
        writePos(e, m.pos)
        writeName(e, packageOf(m),
                methodName(m))
        writeTparams(e, t.tparams)
        writeParam(e, m.sig.recv)
        writeSignature(e, m.sig)
        writePos(e, m.pos)
    alone <- [m for m in t.methods
            if standsAlone(m, t)]
    uint(e, size(alone))
    for m in alone:
        m.of <- t
        ref(e, Obj, objectNumber(m))

standsAlone(m, t):
    if size(m.sig.tparams) > 0:
        return true
    n <- t.obj.name
    p <- package.path
    if p = "gloss/std/sync"
            and n in ["Channel", "Task"]:
        return true
    if isCore(p) and n in ["List", "Map",
            "Iterator", "Option",
            "Result"]:
        return true
    return (isCore(p)
            or p = "gloss/std/sync")
            and size(t.tparams) > 0
            and m.name
            not in ["string", "error"]

writeOwnMethod(e, m):
    e.owner.tparams <- m.of.tparams
            + m.sig.tparams
    e.owner.receivers
            <- size(m.of.tparams)
    writePos(e, m.pos)
    bool(e, true)
    writeName(e, packageOf(m),
            aloneName(m))
    writeTparams(e, m.of.tparams)
    writeParam(e, m.sig.recv)
    writeTparams(e, m.sig.tparams)
    writeSignature(e, m.sig)
    writePos(e, m.pos)
    return ObjFunc
```

The first group are methods as Go has them: their elements are a part of the type's. For each there is a place, the name, the type parameters of the *type* once more, the receiver, the signature, and a place. The constraints are not repeated.

A method with type parameters of its own, `fn map<U>(self, f: fn(T) U) List<U>`, has no place in this. Go has no such methods. So Gloss writes it as an object of its own, a function with the kind `ObjFunc` whose bool for "has a receiver" is 1, and the type has only its number. In the pseudocode `m.of` tells `objectNumber` that `m` is one of these. The back end compiles it as a function that takes the receiver as its first argument, and the [name](names.md#the-spelling) of the object is `Shape.Scaled`, or `(*Shape).Grow` for a receiver `&self`.

The same is done for all methods of some types of the prelude and of `gloss/std/sync`, so that each is only compiled into a program that calls it. The methods that Go calls by name stay inside, `string` and `error`, because an interface may ask for them. The rule for `isCore`, [the prelude and what stands under it](../ref/path-rules.md), is in `standsAlone`. Your compiler can have a simpler one: all methods inside, except those with type parameters. It has to be the same for the writer and the back end; a reader takes both.

The groups are in the order of the declaration, each for itself, and the reader does not get back how they were mixed.

## The dictionary

The dictionary of an object has two uses. The reader needs it to know what "derived type 3" is. The back end fills it for each instance, [[3.21]], with the real types.

```pseudo | The dictionary: how many type parameters, their constraints, the derived types, and four empty lists.
writeDict(d, owner):
    ps <- owner.tparams
    uint(d, 0)
    uint(d, owner.receivers)
    uint(d, size(ps) - owner.receivers)
    for p in ps:
        writeTyp(d, p.constraint)
    uint(d, size(owner.derived))
    for n in owner.derived:
        ref(d, Type, n)
    for p in ps:
        bool(d, onlyMethods(p.constraint))
    uint(d, 0)
    uint(d, 0)
    uint(d, 0)
    uint(d, 0)

onlyMethods(c):
    u <- under(c)
    return u is Interface
            and size(u.terms) = 0
            and not u.comparable
```

The three numbers at the front are the type parameters of a surrounding function, which only types declared in functions have, and never here; those of the receiver; and the object's own. The constraint of each follows, as a use of a type. Writing the constraints can still add derived types: `~List<E>` is one. That is why the constraints come before `derived` in the element, and why the dictionary is written last of the four.

The bool for each parameter says that its constraint is an interface with methods only. The back end keeps a table of methods for it then. The four numbers at the end are the lengths of lists that belong to bodies, [[3.5]]: without bodies they are 0.

An object without type parameters has a dictionary all the same. It is eight zeros.

## An example with all of it

{{code docs/internals/running/unit/rings.gl Ring}}

{{dump unitsite names in running/unit/rings.gl | Ring | The objects at the top. `map` is not among them: only the type names it.}}

The type has a method of each sort: `size` is a part of the type, and `map` has a type parameter of its own.

The elements are begun in this order. `Meta 0`, `Meta 1`, the package. Then `Obj 0` with its three companions for `Ring`, and as its fields need them: the file, the type `T`, derived type 0; `List<T>`, 1; the struct, 2. For the methods `*Ring<T>` or `Ring<T>`, 3: this names the object `Ring`, whose number is known. `Obj 1` is the function `Ring.Map`. Its owner is new. It has two type parameters, of which one belongs to the receiver, and its own derived types: `T` is 0 again, `U` is another, and `Ring<U>` a use of object 0 with a derived argument.

## What can go wrong

- **A wrong order** gives a file that every reader takes, with other bytes. Compare the files element by element, section by section, and look at the *first* element that differs in the section `Name` or `Type`: the later ones are only shifted.
- **An owner that is not switched** writes a derived type as "the type 0 of `f`" that is "the type 0 of `List`". With one type parameter everywhere, both mean `T`, and all small tests pass.
- **A method that is in no group or in both** is not seen until a program calls it, or implements an interface with it.
