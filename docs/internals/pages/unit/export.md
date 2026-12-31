title: Writing export data: packages and types
tab: Writing types
search: The first half of the writer of export data of the Gloss compiler: the records of a checked package, the order in which elements are begun, the public root, packages, files and places, and the thirteen codes of types with their fields, as pseudocode that gives the compiler's bytes.
need: Required as soon as one package imports another. A compiler in one piece can keep the records in memory; it needs the format to be compared with Gloss's, and to use its library.
chapter: 3.3
place: 1

{{dump unitsite names | area, Shape | What the export data of the running program lists: name, kind, value.}}

When `main` calls `std.fmt.println`, the checker needs to know that there is such a function, and what it takes and returns. It could read the source of `fmt` again, and that of everything `fmt` imports. For the running program this would be {{m unitsite.behind}} packages, for each build and each package. So the compiler leaves a second file behind with every package it has compiled, or rather a part of the archive: the **[[export data]]**, which says what the package declares. Nothing of the source is needed any more, and the reader can take out one declaration without the others.

Files of this kind have the form of the [container](../pkgbits/container.md), ten sections of elements that name each other by numbers. This chapter says what is written into the elements, in which order, and under which names. This page has packages and types, [the next](objects.md) objects, and [the third](names.md) the names.

Three files of this form must not be mixed up:

| | Who writes it | What is in it |
| --- | --- | --- |
| the [[unit]] | the front end | all declarations, with the bodies of all functions and the *private root* that lists them. [[3.5]] |
| the front end's export data | the front end, if there is no back end behind it | what these pages say: the declarations, no bodies |
| the export data in the archive | the back end | the same declarations out of the unit, with new numbers, and with what [inlining and generic functions](../ref/unit-codes.md#export-data) need: bodies, and objects of other packages moved in whole. [[3.42]] |

The second is the smallest that a checker can work with, and it is the one that your own writer should give first. The front end's function for it is `exportData`, and the bytes in this chapter are compared with it.

## What the writer gets

The checker leaves a graph of records. These have all that is written, and the site's check gives them to the pseudocode in this form:

{{check unitsite-records}}
| Record | Fields |
| --- | --- |
| `Package` | `path` `name` `dir` `imports` `objects` `open` `opaque` `cores` `deprecated` |
| `Note` | `name` `text` |
| `Const` | `name` `pkg` `pos` `pub` `typ` `value` |
| `Var` | `name` `pkg` `pos` `pub` `typ` `embedded` `tag` `default` `fixed` |
| `Func` | `name` `pkg` `pos` `pub` `sig` |
| `OverloadSet` | `name` `pkg` `pos` `pub` `funcs` |
| `TypeName` | `name` `pkg` `pos` `pub` `typ` `local` `default` `defaultVariant` |
| `Default` | `zero` `value` `typ` `pos` |
| `Pos` | `file` `line` `col` |
| `Basic` | `kind` |
| `Named` | `obj` `tparams` `targs` `origin` `under` `methods` |
| `Alias` | `obj` `tparams` `rhs` |
| `TypeParam` | `obj` `constraint` `constOf` `needsZero` |
| `ConstArg` | `typ` `value` |
| `Pointer` `Slice` | `elem` |
| `Array` | `elem` `len` `lenOf` |
| `MapType` | `key` `elem` |
| `Chan` | `dir_` `elem` |
| `Signature` | `params` `results` `variadic` `recv` `tparams` |
| `Interface` | `methods` `embeddeds` `terms` `comparable` `predeclared` |
| `Term` | `tilde` `typ` |
| `Struct` | `fields` |
| `Enum` | `variants` |
| `Variant` | `name` `kind` `fields` `boxed` |
| `Union` | `hasNil` `members` |
| `Tuple` | `elems` |

Most fields say what they are. These do not:

- `cores` of a package are its types that are declared from the prelude's `Option` or `Result`, as `type Found ?int` is, with `Option` or `Result` as the text of each.
- `objects` of a package are those at the top of its files, sorted by name as bytes. A [[static function => 2.17]] `T.new` is among them, as a `Func` with the name `GlossStatic_T_new`, or `glossStatic_T_new` if it is not `pub`, and so are extension methods and the functions that [default methods](../methods/defaults.md) become. [Which name each gets](../ref/carriers.md) was decided by the checker.
- `imports` are the packages that the source imports, in the order in which its files name them first. `dir` is the folder of the source.
- `sig.recv` is the parameter `self`. `sig.tparams` has the type parameters of the function itself, and those of its type are at the type.
- `origin` of a `Named` is the generic type whose instance it is, and `targs` its arguments. The methods and `under` are those of `origin` then.
- `constOf` is `int` or `bool` for a const parameter `N const int`, else `none`. A `ConstArg` is the argument for one: a number and its type. `lenOf` is the parameter in `Array<T, N>`.
- `terms` are the types that a constraint lists, `~List<T> | string`. `embeddeds` are other interfaces in it. `predeclared` is `any` or `comparable` for these two.
- `default` is that of a parameter or a field, `n: int = 4`, or a type's, `pos` the place of the expression. `zero` says that it is `T()`, the zero value of a type parameter; `value` is the constant if it is one, and `typ` the type of the expression. The `value` and the `typ` of an expression that is not constant are not needed by anybody but [the names](names.md#defaults).
- `tag` of a field is its note. The checker has put the word [`gloss:"cap"`, `"private"` or `"pub"`](../relations/implements.md#names-of-fields-in-the-running-program) into it where the spelling does not tell what the program wrote. The writer copies the text.
- `fixed` says that a variable is a computed constant, `const Limit = f();`, which nobody may assign to. `needsZero` says that a type parameter's [zero value is used](../relations/comparable.md#types-without-a-zero-value) in the body.

## The order of the elements

The number of an element is the number of elements of its section that were begun before it. So the bytes depend on the *order of begin*, and the pseudocode's order is meant exactly. A reader does not need it. Two compilers that are to give equal files do, and one compiler does, too: the [[build command => B.2]] compares the bytes of the export data to see whether the packages behind have to be compiled again.

```pseudo | What the writer remembers. Each thing is written once, and has its number here.
package <- none
packages <- {}
files <- {}
types <- {}
objects <- {}
builtin <- Package(path: "builtin")
```

```pseudo | The whole of it. Owner() is the record of an object whose dictionary is filled; the two roots have an empty one.
writeExport(p):
    addCarriers(p)
    root <- open(Meta, Owner())
    private <- open(Meta, Owner())
    ref(root, Pkg, packageNumber(p))
    uint(root, size(p.objects))
    for o in p.objects:
        writeObject(root, o, [])
    finish(root)
    finish(private)

open(section, owner):
    e <- begin(section)
    e.owner <- owner
    e.derived <- false
    e.here <- none
    return e
```

[`begin`](../pkgbits/writing.md#the-calls) gives the element its number. `Meta 0` is the public root, `Meta 1` the private one, which has nothing here but has to exist. The root is not finished before all else is written, because the list in it grows as objects get their numbers.

`uint`, `bool`, `string`, `ref` and `code` append a field. `ref(e, Obj, n)` enters the pair of section and number in the element's list of references, if it is not there yet, and writes its place in the list. `code` writes the number that [the table of codes](../ref/unit-codes.md#the-codes) has for the name.

`addCarriers` comes first, since it [adds objects](names.md#what-has-no-place) to the package.

These words are not defined in the chapter:

{{check unitsite-words}}
| Word | What it gives | Where |
| --- | --- | --- |
| `begin(k)`, `finish(e)` | begins an element, and ends it | [3.1](../pkgbits/writing.md#the-calls) |
| `uint(e, n)`, `bool(e, b)`, `string(e, s)`, `code(e, c)`, `value(e, v)`, `ref(e, k, n)` | append a field; `value` a constant with its codes | [3.1](../pkgbits/container.md) |
| `inDir(d, f)` | `f` in the folder `d`, with a `/` between them, unless `f` begins with `/` | |
| `universe(n)` | the object of a predeclared name that is written as a declared type: `any`, `comparable` or `error` | [[2.2]] |
| `placeOf(t, l)` | the place of a type parameter in the list, from 0 | |

## Packages and files

```pseudo | The number of the element of a package. An object without a package belongs to builtin.
packageNumber(p):
    path <- (p ?? builtin).path
    if path in packages:
        return packages[path]
    e <- open(Pkg, none)
    packages[path] <- e.number
    if path in ["builtin", "unsafe"]:
        string(e, path)
    else:
        own <- path = package.path
        string(e, if own: "" else: path)
        string(e, p.name)
        uint(e, size(p.imports))
        for i in p.imports:
            ref(e, Pkg, packageNumber(i))
    finish(e)
    return e.number
```

**The path of the package itself is left empty.** The file does not know under which path it will be imported: `main` is `command-line-arguments` for the build command, and a package of a project may get the version into its path. The reader has asked for a path and puts it there. The map has to have the entry *before* the imports are written, though packages cannot import each other in a circle: `unsafe` and a stub of the package itself come back here.

```pseudo | A place: whether there is one, the file, the line and the column.
writePos(e, at):
    p <- at ?? e.here
    bool(e, p /= none)
    if p /= none:
        ref(e, PosBase,
                fileNumber(p.file))
        uint(e, p.line)
        uint(e, p.col)

fileNumber(name):
    if name not in files:
        e <- open(PosBase, none)
        string(e, inDir(package.dir,
                name))
        bool(e, true)
        finish(e)
        files[name] <- e.number
    return files[name]
```

A place in another package's file is left out, for example that of a method taken over from an interface there. Such places are `none` in the records already. If a field or a parameter has no place, that of the object around it is taken, `here`. `inDir` puts the folder in front of a name that does not begin with `/`, and the build command cuts the folder away by the flag `-trimpath`. The bool after the name says that this is a file and not a place that a comment claims, which Go has. In Gloss it is always 1.

Line and column of a declaration are those of its *name*. They serve messages such as "declared here", and the editor.

## References to types

A field that has a type does not say what the type is. It says where to find it.

```pseudo | Naming a type. The owner is the object that is being written.
writeTyp(e, t):
    writeRef(e, typeNumber(t, e.owner))

writeRef(e, r):
    bool(e, r.derived)
    if r.derived:
        uint(e, r.number)
        e.derived <- true
    else:
        ref(e, Type, r.number)

typeNumber(t, owner):
    if t in types:
        return Ref(derived: false,
                number: types[t])
    if t in owner.places:
        return Ref(derived: true,
                number: owner.places[t])
    e <- open(Type, owner)
    writeType(e, t)
    finish(e)
    if not e.derived:
        types[t] <- e.number
        return Ref(derived: false,
                number: e.number)
    n <- size(owner.derived)
    owner.places[t] <- n
    append e.number to owner.derived
    return Ref(derived: true, number: n)
```

A record without type parameters in it has one element for the whole file. It is entered in `types` when it is finished. That still ends for a type that contains itself: the circle passes a declared type, whose number is entered before its fields are written, [as chapter 3.1 has it](../pkgbits/writing.md#each-thing-once).

A type with a type parameter in it, such as `List<T>`, is different. An element of the section `Type` cannot say whose `T` it means. It has only "the parameter 0", and in another object the parameter 0 is another one. So these types are entered at their object, the *owner*: `derived` lists the numbers of the elements, and a field names a type by its place in this list, with the bool 1 before it. The list becomes a part of the [object's dictionary](objects.md#the-dictionary). Such a type is called a **[[derived type]]**.

Whether a type is derived is not asked beforehand. `writeType` sets `derived` when it comes to a type parameter, and every element that names a derived type becomes derived itself. If the writer comes back to a record before it is finished, it is written a second time. `struct A { p: C, q: C }` begins an element for the use of `C`. That writes the object `C`, and a method of `C` with a parameter `C` needs this use again, which is not entered yet. So there are two elements. The object names the inner one. The outer one is finished last and replaces it in `types`, so `p`, `q` and all that follow name that.

Note that `places` is filled at the end too. For `Map<T, List<T>>` the order in `derived` is `T`, `List<T>`, `Map<T, List<T>>`: what is inside comes first.

### Which types share an element

`t in types` asks for the *record*, and not whether an identical type was written. Two records with the same contents become two elements, which a reader takes for the same type. So the bytes depend on where the checker makes a new record:

- **Every type that is written out in the source** is a new record: `*int`, `List<int>`, `?int`, `(int, string)`, `fn()`, `i64 | string`. So is every `Struct(...)` or `Array(...)` in the pseudocode.
- **Putting in type arguments** makes new records for all that is around a parameter, each time that it is done. So each `?int` in a source is an instance of its own.
- **A name leads to one record**: a basic type, `any`, `comparable`, `error`, `void`, which is also `()`, a declared type that is not generic, an alias, a type parameter. `float` and `f64` are one, and so are `byte` and `u8`.
- **What is declared together shares.** `<A, B int | string>` has one constraint for both. `const C = A;` has the record of `A`.

{{check unitsite-types}}
| Declared | Elements of the section `Type` |
| --- | --- |
| `fn f(a: *int, b: *int) {}` | `TypePointer` `Int` `TypePointer` |
| `fn f(a: any, b: any) {}` | `TypeNamed` |
| `pub struct P {} fn f(a: P, b: P) {}` | `TypeStruct` `TypeNamed` |
| `fn f(a: void, b: void) {}` | `TypeStruct` |
| `fn f(a: (), b: ()) {}` | `TypeStruct` |
| `fn f(a: (int,), b: (int,)) {}` | `TypeStruct` `Int` `TypeStruct` |
| `pub struct S<T> { a: T, b: T, c: *T, d: *T }` | `TypeStruct` `TypeTypeParam` `TypePointer` `TypePointer` `TypeNamed` |
| `pub struct A { p: C } pub struct C {} impl C { fn m(self, o: C) {} }` | `TypeStruct` `TypeNamed` `TypeStruct` `TypeNamed` |
| `pub enum E { A, B }` | `TypeStruct` `TypeArray` `TypeStruct` `TypeStruct` `U8` |

In the last row the two variants without values share the one `void()`. A compiler that need not give Gloss's bytes can use one element for all identical types. The file gets shorter, and every reader takes it.

## The types

```pseudo | The element of a type: a code and what belongs to it.
writeType(e, t):
    while t is Alias and t.obj.local:
        t <- t.rhs
    if t is Basic:
        code(e, TypeBasic)
        code(e, t.kind)
    else if t is Alias:
        code(e, TypeNamed)
        writeObject(e, t.obj, [])
    else if t is Named:
        g <- t.origin ?? t
        code(e, TypeNamed)
        writeObject(e, g.obj, t.targs)
    else if t is TypeParam:
        e.derived <- true
        code(e, TypeTypeParam)
        uint(e, placeOf(t,
                e.owner.tparams))
    else if t is Pointer:
        code(e, TypePointer)
        writeTyp(e, t.elem)
    else if t is Slice:
        code(e, TypeSlice)
        writeTyp(e, t.elem)
    else if t is Array and t.lenOf
            /= none:
        code(e, TypeGlossArrayOf)
        writeTyp(e, t.lenOf)
        writeTyp(e, t.elem)
    else if t is Array:
        code(e, TypeArray)
        uint(e, t.len)
        writeTyp(e, t.elem)
    else if t is ConstArg:
        code(e, TypeArray)
        uint(e, t.value)
        writeTyp(e, constMark(t.typ))
    else if t is MapType:
        code(e, TypeMap)
        writeTyp(e, t.key)
        writeTyp(e, t.elem)
    else if t is Chan:
        code(e, TypeChan)
        uint(e, if t.dir_ =
                SendOnly: 1 else:
                if t.dir_ = RecvOnly: 2
                else: 0)
        writeTyp(e, t.elem)
    else if t is Signature:
        code(e, TypeSignature)
        writeSignature(e, t)
    else if t is Interface:
        writeInterface(e, t)
    else if t is Terms:
        code(e, TypeUnion)
        uint(e, size(t.terms))
        for x in t.terms:
            bool(e, x.tilde)
            writeTyp(e, x.typ)
    else:
        code(e, TypeStruct)
        writeFields(e, fieldsOf(t))

fieldsOf(t):
    if t is Struct:
        return t.fields
    if t is Tuple:
        return tupleFields(t)
    if t is Union:
        return unionFields(t)
    return enumFields(t)

writeFields(e, fs):
    uint(e, size(fs))
    for f in fs:
        writePos(e, f.pos)
        writeName(e, f.pkg ?? package,
                fieldName(f))
        writeTyp(e, f.typ)
        string(e, f.tag)
        bool(e, f.embedded)

writeName(e, p, name):
    ref(e, Pkg, packageNumber(p))
    string(e, name)
```

The [thirteen codes](../ref/unit-codes.md#the-codes) are twelve of Go and one of Gloss. The back end has no enums, unions and tuples, and they are written as the structs of [chapter 3.2](enums.md). Some of the lines need a word:

- **An alias is not replaced** by what it stands for, so that messages can show it. An alias that is declared inside a function cannot be named from outside, and is.
- **A declared type** is the code 1 and a use of its [object](objects.md). `byte` and `rune` do not come here: they are other names of the basic types.
- **A type parameter** is its place among all of the owner, those of the receiver first.
- **A const argument** has no code. `Ring<int, 4>` is written as if the second argument were the type `Array<M, 4>`, where `M` is a mark that no program can write: the struct with the one field `Const$int`. The number is the length. `Array<T, N>` with the parameter `N` has a code of its own, for its length is a type parameter and not a number.
- **A channel's direction** is 0 for both ways, 1 for sending only and 2 for receiving only. Programs have channels of the library, and only the runtime's packages use these.
- **The numbers of the kinds** `t.kind` are in [the table of basic types](../ref/unit-codes.md#the-basic-types).

A field has its name in the [exported spelling](names.md), its note, and whether it is embedded: a field without a name of its own, as Go has them. In Gloss only packages with [Go's names](../ref/path-rules.md) may have such fields. The package before the name matters for names that are not exported: `x` of one package is not `x` of another.

```pseudo | The mark. There is one record for int and one for bool, so that each is written once.
nothing <- Struct()
marks <- {}

constMark(t):
    if t.name not in marks:
        f <- Var(name: "Const$" + t.name,
                typ: nothing)
        marks[t.name]
                <- Struct(fields: [f])
    return marks[t.name]
```

```pseudo | A function's parameters and results. There are no names of type parameters here: the object has them.
writeSignature(e, s):
    uint(e, size(s.params))
    for v in s.params:
        writeParam(e, v)
    uint(e, size(s.results))
    for v in s.results:
        writeParam(e, v)
    bool(e, s.variadic)

writeParam(e, v):
    writePos(e, v.pos)
    writeName(e, v.pkg, v.name)
    writeTyp(e, v.typ)
```

A type `fn(x: int) int` has the names of its parameters too, though they do not count for the identity. Each record is written with its own names. The receiver is not a part of the type.

```pseudo | An interface.
writeInterface(e, t):
    if t.predeclared /= none:
        code(e, TypeNamed)
        writeObject(e,
                universe(t.predeclared),
                [])
        return
    n <- size(t.embeddeds)
    if size(t.terms) > 0:
        n <- n + 1
    code(e, TypeInterface)
    uint(e, size(t.methods))
    uint(e, n)
    if size(t.methods) = 0 and n = 1:
        bool(e, false)
    for m in t.methods:
        writePos(e, m.pos)
        writeName(e, packageOf(m),
                methodName(m))
        writeSignature(e, m.sig)
    for x in t.embeddeds:
        writeTyp(e, x)
    if size(t.terms) > 0:
        writeTyp(e, Terms(terms: t.terms))
```

`any` and `comparable` are declared types of the package `builtin`, and are written as uses of them. For all others the numbers of methods and of embedded types come first. The methods are sorted by name. A list of types, `int | string`, is one embedded type more, the last one, with the code 10, whose fields are a list of types with a bool for `~`. If there is only this one and no method, there is a bool, always 0 here: it says whether the source had the constraint without the word `interface`, which matters to the texts of messages in Go.

`interface { comparable; fn f(self); }` has `comparable` among its `embeddeds`, and its own field `comparable` is false. The field is true only in the predeclared one.

## The size of it

This is the struct that `Shape` stands for, as an element. It is the same in the unit and in the export data:

{{dump unit Type 1 | 08 04 | The element: its list of references, and then the fields. A field names a reference by its place in the list.}}

The last lines are read like this. `08` is `TypeStruct`, and `04` the number of fields. Each field has seven bytes. `00 00 01 00 02 03 00` is: no place; the package, reference 0; the name, reference 1, `_`; the bool 0, so the type is not derived; the type, reference 2; the note, reference 3; not embedded. In the next field the package is reference 0 again, the name is reference 4, `_0`, the type reference 5, and the note reference 6, the empty text. The third field names the same type, `f64`, by the same reference.

| The packages of the library and the compiler | |
| --- | --- |
| packages | {{m unitsite.packages}} |
| export data of the front end, on average | {{m unitsite.average}} bytes |
| the same in the archives, with bodies | {{m unitsite.archived}} bytes |

A type costs one look into a map with the address of its record as the key. Nothing is compared. The largest package has {{m unitsite.types}} types.

What to leave out first: `Chan`, `TypeUnion` as long as there are no constraints, and `ConstArg` with `TypeGlossArrayOf` as long as there are no const parameters. Places can be `none` everywhere, and only messages suffer.
