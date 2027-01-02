title: Instances that share nothing, and instances of others
tab: Single instances
chapter: 3.21
place: 5
need: Optional. Both rules save time, and the second saves size.
search: When the Gloss compiler compiles a generic function for its real type arguments and not for their shapes, how constant parameters are passed, how a package avoids compiling an instance that a package it imports has compiled already, and how to test the instances of a compiler of your own.

Sharing has a price, and once it is too high. This function asks both of its arguments for their area:

```gloss-part
fn larger<T Measured>(a: T, b: T) T {
	if a.area() < b.area() { return b; }
	return a;
}
```

`Point.area` is one multiplication. In a shared body each call loads an address from the dictionary and jumps to it, with the arguments in the registers of a call, and nothing can be [[inlined => 3.25]], because the compiler does not know which function it is. In a loop that added the areas of a thousand points, on one machine, a shared body took about three times as long as one of its own. But the whole point of a constraint is that its methods are called. So `glossc` compiles such a function for its real arguments, as if somebody had written it by hand for `Point`.

## The rule

```pseudo | Whether the instance with the dictionary d is compiled for its arguments themselves. The first question has the depth 3.
wantsMono(d, depth):
    if d.methodExprs /= []:
        return true
    if depth = 0:
        return false
    return any(calleeWants(d.unit,
        i.index, typesAt(d.unit,
        i.args, d), depth - 1)
        for i in d.subdicts)

calleeWants(u, index, explicit, depth):
    s, kind <- nameOf(u, index)
    if kind = "ObjStub":
        return calleeWants(s.reader.unit,
            s.reader.index, explicit,
            depth)
    if kind /= "ObjFunc":
        return false
    d <- dictionary(u, index, [],
        explicit, false)
    return wantsMono(d, depth)
```

1. A function that calls a method of a parameter has something in `methodExprs`, and is a **single instance**.
2. A function that passes its `T` on to such a function would have to give it a dictionary. A single instance takes none. So it becomes one itself, and so does who calls that: three calls deep.
3. A function that stands more than three calls above the method stays shared. In its shared body the next function down is shared as well, for its arguments are shapes there. All of them then work as [the pages before](calls.md) say, and call the method through the dictionary.

None of the arguments has a shape here: `instance` asks for real ones only, and types made of them are real too.

The question is asked **only for functions**. Of a generic method with parameters of its own, [`instance`](calls.md#an-instance-is-made) sees nothing but the shared twin, since nobody asks for another. (As a callee such a method counts like any function, for its object is an `ObjFunc` too. So who calls `t.with(x)` stands alone if `with` calls a method of a parameter, and gains nothing by it.) A method is reached through its type, and [`shapedMethod`](calls.md#methods) looks for it in the shared twin. For a method to stand alone, the choice would have to be made for all methods of the type at once. So `Best<Point>.offer` calls `area` through a word of its dictionary:

{{table shapes-single}}

A single instance has a dictionary for the compiler and none for the program. `r.dict.mono` is the flag that all procedures ask which would read a word: they take the descriptor, the method or the instance by its name.

A deeper limit would find more functions, and each question would cost more: at each step all instances are looked up that a function mentions. Nothing else depends on the number, but all packages of a program have to use the same one.

## A constant parameter

`struct Row<T any, N const int> { items: Array<T, N> }` has a parameter that is a number. The back end has only types for arguments. So the front end writes 3 as an array of three structs that no program can write, with [one field called `Const$int`](../backtypes/types.md), and all goes on as with types:

- The [text for symbols](../backtypes/identity.md#three-texts-of-a-type) of this array is `3`. `Row<int, 3>` is `Row[int,3]`.
- Its shape is `go.shape.3`. Each number has its own shape, and must have: `Row<int, 3>` and `Row<int, 4>` differ in size.
- Where a type needs the number, in `Array<T, N>`, the reader takes [the length of the argument](../reading/unit.md#types). Where the body needs it as a value, [`exprGlossConstParam`](../reading/expressions.md) makes a constant of the length. For a bool the array has the length 0 or 1, the field is called `Const$bool`, and the text is `false` or `true`: `Switch[true]`.

Constant parameters came late to a back end that knew nothing of them. It had to learn one form of a type, one expression, and how to print the text.

## Instances of an imported package

`List<int>` is used in nearly every package, and so are its methods. By [the name](names.md) the linker finds that all copies are one and keeps the first. The compile of the others was for nothing. The export data of a package therefore has a list of the instances that it has, and who imports it leaves them out.

```pseudo | The end of the export data of an imported package, and an instance of our own whose body is read.
instancesOf(r):
    for i from 1 to uint(r):
        path <- string(r)
        name <- string(r)
        body <- ref(r, Body)
    for i from 1 to uint(r):
        append string(r) to now.compiled
    finish(r)

ownInstance(f):
    name <- instanceName(f.nname.sym)
    append name to now.instances
    if name in now.compiled:
        f.others <- true
```

1. `instancesOf` reads on in the [second element of `Meta`](../reading/unit.md#the-start), behind the flag for the initialization: first the bodies for the inliner, which are passed over here, and then the names. `instanceName(s)` is what stands there for a symbol: the path of its package, a byte 0, and its name.
2. [`readBodies`](../reading/unit.md#the-private-root) calls `ownInstance` for each instance when it has read the body. If an imported package has it, the function is marked with `others`.
3. A marked function goes through the first steps with the rest, for its calls can be inlined, and [[escape analysis => 3.31]] has to know what becomes of its arguments. Then it is dropped: no code is made for it, nor for the closures in it.
4. The list `now.instances` is sorted by bytes and written into [[the export data => 3.42]] of our package. It has the marked ones too. So whoever imports us, and not the package that has the code, knows of them as well.
5. **The list is a promise**, so it is written last, when all code is made, and has only the instances whose code is in our object file or was promised to us. A later step may drop an instance: the back end puts [[functions made for the type => 3.28]] in the place of `clone` and `matches`, and `Gloss_clone<List<int>>` is then called by nobody and not compiled. One that is read only while [[a call is inlined => 3.25]] is not compiled here either: the package that the inlined body is from has it, or has dropped it. An importer that is promised such an instance leaves it out as well, and the linker finds it nowhere.

This is right because an importer's program always contains the packages that are imported, at any distance. The list has the doors and the shared bodies, but no dictionary. A dictionary is written by every package that mentions it.

{{table shapes-others}}

`-d=shareinsts=0` turns the rule off, and `-d=shareinsts=2` prints for each package how many instances it has and how many of them are others'.

## How to test yours

Take a package whose instances you know, and compare four things with `glossc -l -W=2 -S`. The flag `-l` turns inlining off, which would add instances from the bodies that it copies.

- **The instances.** `-W=2` prints a tree for each under `before devirtualize-and-inline` and its name. All instances are there, the marked ones too.
- **Who compiles them.** `-S` has a line `STEXT` for each function that is compiled here.
- **The dictionaries.** `-S` has a line `SRODATA` for each symbol with `..dict.` in its name, with its size, and below it a line `rel 8+8 t=R_ADDR` with the symbol for each word that is not 0.
- **The bodies**, as [in the chapter before](../reading/bodies.md#how-to-test-yours).

The site's check does this for the programs of these pages, for programs that are made at random, for the language tests, and for the packages of the library. Small programs find more than large ones. Write one for each of these: a pointer as the argument, with and without methods in the constraint; an interface as the argument; an instance with itself as its argument; two functions that call each other with `List<T>` and `T`; four functions in a row above a method of `T`; a generic method on a generic type; and a generic function of another package with a type of this one.

Two symptoms and their causes: a symbol that the linker does not find is an instance whose name was made with shapes in one place and with types in another, or a mark `others` for a package that only mentions the name. A program that prints `go.shape` somewhere has taken a descriptor from the body.
