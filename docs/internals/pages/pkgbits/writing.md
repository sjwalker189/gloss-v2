title: Writing the container
tab: Writing the container
need: Required with the page before it. The sync markers are optional, and worth having while you write.
search: How a unit or export data is written, one element inside another, with the numbers of elements and strings given in a fixed order. The page shows every call that writes a small file, how elements are moved from one file to another, what the fingerprint is for, and how sync markers find a reader that has lost its place.
chapter: 3.1
place: 2

```graph right | A struct with a pointer to its own kind, as elements of a unit. An arrow is a reference, and the way leads back to where it began. `Obj 0` is the declaration, `Type 0` the struct with its field, and `Type 3` the type that has the name. Left out is the object `Option`, to which `Type 1` refers too.
obj -> str
str -> opt
opt -> ptr
ptr -> named
named -> obj
*obj : Obj 0 / Node
str : Type 0 / {next}
opt : Type 1 / ?*Node
ptr : Type 2 / *Node
named : Type 3 / Node
```

`struct Node { next: ?*Node }` is a declaration of one line, and none of its five elements can be written first. Each has the number of the next in it, and the last has the number of the first. A writer that wrote an element only when all others that it needs are there would never begin.

The answer is to give an element its number when it is *begun*, and not when it is finished. A number is all that a reference needs.

The [file](container.md#the-file) itself has the same difficulty in front: it begins with the ends of all sections and all elements, and none of them is known until the last element is written. That is easily solved. The writer keeps everything in memory, and writes the file at the end.

## What the writer keeps

The writer has one record for the file.

{{check fields compiler/lib/internal/pkgbits/encoder.gl PkgEncoder}}
| Field | What it holds |
| --- | --- |
| `version` | the version it writes: 4 |
| `elems` | for each of the ten sections, a list of its elements as finished bytes |
| `stringsIdx` | a map from each text that is in the file to its number in the section `String` |
| `syncFrames` | how many lines of the writer's own source go with each [sync marker](#sync-markers); below 0 for no markers, which is what the compiler uses |

And one for each element that is begun and not finished. Many can be open at a time.

{{check fields compiler/lib/internal/pkgbits/encoder.gl Encoder}}
| Field | What it holds |
| --- | --- |
| `p` | the file it belongs to |
| `Relocs` | its list of references so far, each a section and a number |
| `RelocMap` | a map from a reference to its place in that list |
| `Data` | the bytes of its fields so far |
| `encodingRelocHeader` | whether the list of references is being written now: sync markers are shorter there |
| `k` | its section |
| `Idx` | its number |

The source calls a reference in the list a *relocation*. It has nothing to do with the [[relocations => relocation]] of machine code.

## The calls

```pseudo | The writer. elems and strings are of the file, refs, places and data of the element e.
begin(section k) gives e:
    e.k <- k
    e.number <- length of elems[k]
    append an empty element to elems[k]

uint, int, bool(e, x):
    append its bytes to e.data

ref(e, section k, number i):
    if (k, i) is not in e.places:
        e.places[k, i] <- length of e.refs
        append (k, i) to e.refs
    uint(e, e.places[k, i])

string(e, text s):
    if s is not in strings:
        strings[s] <- number of strings
        append s to elems[String]
    ref(e, String, strings[s])

finish(e):
    elems[e.k][e.number] <-
        uint length of e.refs,
        for each (k, i) of e.refs:
            uint k, uint i
        then e.data
```

A reference to a section that is not below 10, or to a number that was never given out, is a mistake of the caller, and the writer does not see it. The fields go to `data` while the list of references still grows, so the list can only be written in front of them at the end. The empty element that `begin` appends keeps the number free until then.

When all elements are finished, the file is written from the front:

```pseudo | Writing the file. Every number here has four bytes, the lowest first.
write 4, the version
write the flags: 1 with markers, else 0
sum <- 0
for each section k, from 0 to 9:
    sum <- sum + length of elems[k]
    write sum
sum <- 0
for each element, by section and number:
    sum <- sum + its length in bytes
    write sum
write the bytes of all elements
write the first 8 bytes of the SHA-256
        of all that was written
```

Before this is done all elements have to be finished. One that was begun and never finished would be written as no bytes at all. That is not an empty element, which has the byte 0 for its empty list, and a reader fails on it. Count the open elements, and stop if some are left at the end. The compiler does not.

## Each thing once

A hundred declarations use the type `f64`, and it should be written once. So before an element is begun the caller looks in a map from the thing, in memory, to its number. There is a map for each of types, objects, packages and files.

```pseudo | A thing t of the section k gets its number.
if t is in numbers:
    return numbers[t]
e <- begin(k)
numbers[t] <- e.number
write the fields of e, which may
        ask for the numbers of others
finish(e)
return e.number
```

**The number is entered before the fields are written.** The circle in the figure is the reason. To write the fields of `Obj 0` the caller asks for the number of the struct, and so on round to `Node` by name, which asks for the number of `Obj 0` again. It has to be in the map by then. Otherwise a second `Obj` is begun, and a third, until the stack is full.

**A type with a type parameter in it** goes into another map, one for each object, because its number is of use only [beside the type parameters](../ref/unit-codes.md#whose-dictionary) of that object. Find out which types these are before you begin them, by a walk over the type.

The compiler does not do this walk. It learns that a type has a type parameter only by writing its fields, and so it enters every type when it is *finished*. This still ends: a pointer or a list cannot contain itself without a name in between, a name is an object, and objects are entered at once. But a type may come out twice. If a struct `Graph` with a field of the type `Node` is written first, its fields ask for the type `Node`. This asks for the object `Node`, the object for its fields, and at the end of that way is the type `Node` again, which is not in the map yet. It is begun a second time. The file is a little larger than it has to be, and right.

So a reader cannot tell from their numbers that two types differ. There is a second cause of this: the map knows a thing in memory, and not what it is. If the checker has made two objects in memory for the `List<int>` of two declarations, they become two elements. A reader that compares types has to compare what they are.

**An object** is four elements with one number. All four are begun together, in the order `Obj`, `ObjExt`, `Name`, `ObjDict`, before a field of any of them is written. Since no other code begins an element of these sections, the four numbers are always equal.

## A file, call by call

These are all calls that make the 204 bytes of the unit of `tau`, which the page before takes apart. The site's check makes them, and compares the file with the one that the front end writes.

{{dump pkgbits calls | String 0, String 1, String 2, String 3, String 4, String 5 | Every call, with the element it is for, the number that is given out, and the bytes that are added to the fields.}}

Read it for the order. `Meta 0` and `Meta 1` are begun first, so that they have the numbers 0 and 1, and are finished last. `Pkg 0` is begun when `Meta 0` asks for the number of the package, and is finished before `Meta 0` goes on. The strings have the order in which they were first asked for: the name `Tau` comes after the value, because the element `Name 0` was begun early and written late.

## The same input, the same bytes

The build cache [[names a compiled package by a hash of its bytes => B.2]]. If compiling the same source twice gave two different files, everything that imports the package would be compiled again for nothing. So the order of the calls may depend on the source only. The numbers follow from the order in which elements are begun, and that is the order of the walk over the package: names sorted by their bytes, fields as they are declared.

What must not happen is a loop over a map, which in Gloss goes in another order each time. Where the compiler has a map, as for the bodies that go into export data, it makes a list of it and sorts that first.

Which order you choose is free, because every reader follows references. Only if you want your file to equal the compiler's byte for byte do you need its order. It is given with the fields, in [[3.3]], [[3.5]] and [[3.42]].

## Moving elements to another file

The importer of a package reads one file and no other. So the export data of `main` contains what `main` declares, and every type of another package that these declarations use, whole. The back end copies those elements out of the unit and out of the files of the other packages. For nearly all of them it does not know their fields.

What it has to know is how to see that something is in the new file already. A string is the same if its bytes are, a package if its path is, and an object if its package and its name are. The path and the name are in two kinds of elements, and these are the only fields that a program that moves elements reads:

| Element | Its fields |
| --- | --- |
| `Pkg` | a string, the path; empty for the package that the file is about. Then others |
| `Name` | a reference to the `Pkg`; a string, the name; a code, the kind. The kind 5, `ObjStub`, says that the object is declared in another package, and that this file has nothing more of it |

The new file has a map of the paths that are in it, `out.packages`, and one of the objects, `out.objects`. Each old file has a map `moved` from its elements to their new numbers.

```pseudo | Moving the element i of the section k from the file in to the file out. It returns the number there.
move(in, k, i):
    if in.moved has (k, i):
        return in.moved[k, i]
    if k is String:
        n <- the number of its text in
             out, added if it is not there
    else if k is Pkg:
        n <- movePackage(in, i)
    else if k is Obj:
        n <- moveObject(in, i)
    else if k is PosBase, Type or Body:
        e <- begin(k) in out
        n <- e.number
        in.moved[k, i] <- n
        fill(e, in, k, i)
    else:
        the file is wrong; stop
    in.moved[k, i] <- n
    return n

fill(e, in, k, i):
    moveRefs(e, in, k, i)
    e.data <- the bytes after the list
    finish(e)

moveRefs(e, in, k, i):
    for each (k2, i2) of the list of
            the element k, i of in:
        n2 <- move(in, k2, i2)
        append (k2, n2) to e.refs
```

- **The order.** The new number is in the map before the references are moved, for the reason above.
- **The list keeps its length.** Each reference is appended, even if the same one is in the list already. The bytes behind the list are copied as they are, and hold places in it. A list that is shorter by one makes every later place wrong.
- **What nothing refers to.** No list has a `Name`, an `ObjExt` or an `ObjDict` in it. They are reached only through the number that they share with their object, and so `moveObject` has to bring them.

```pseudo | Moving an object, and a package.
moveObject(in, i):
    path, name, kind <- of Name i of in,
            with the path of its Pkg
    if out.objects has (path, name):
        return its number
    if kind is ObjStub, and path is
            neither builtin nor unsafe:
        in, i <- the file and the number
                of the object itself
    a <- begin(Obj)
    b <- begin(ObjExt)
    c <- begin(Name)
    d <- begin(ObjDict)
    out.objects[path, name] <- a.number
    fill(a, in, Obj, i)
    fill(c, in, Name, i)
    fill(d, in, ObjDict, i)
    fill(b, in, ObjExt, i)
    return a.number

movePackage(in, i):
    path <- the first field of Pkg i of
            in, or if that is empty the
            path of the package of in
    if out.packages has path:
        return its number
    e <- begin(Pkg)
    out.packages[path] <- e.number
    if the first field was not empty:
        fill(e, in, Pkg, i)
        return e.number
    moveRefs(e, in, Pkg, i)
    uint(e, length of e.refs)
    append (String, number of path in out)
            to e.refs
    append the bytes after the first field
            to e.data
    finish(e)
    return e.number
```

**A stub.** The unit of `main` names `Println` of `std.fmt`, and has a stub for it: a `Name` with the kind 5, an `Obj` and an `ObjExt` without a field, and an `ObjDict` of eight zeros. The object itself is in the export data of `std.fmt`, and in that of every package that passes it on. Before you begin, read the names of all objects in the files of the imported packages, and keep the file and the number of each that is no stub. Which of several files you take is free. What `builtin` and `unsafe` declare is in no file, so their stubs are moved as they are.

**The path of a package.** In a unit the package itself has an empty path. In export data it needs its own, for others will read it. So the path is written anew: it is put *at the end* of the list of references, and the first field becomes the place of that. The old path stays in the list, and nothing uses it.

{{dump export Pkg 0 | reference 3 | The package `main` in its own export data. The reference 0 is the empty path from the unit, and the first field is now 3.}}

This one element of a file is the exception to the [three rules](container.md#references) for lists. All other packages have their path already, and are moved like any other element. Do not write their paths anew too: each file on the way would put the same string into the list once more.

**The whole file.** The export data of a package is made in this order:

1. Begin `Meta 0` and `Meta 1`.
2. Move the package that `Meta 0` of the unit names first.
3. Move the objects that `Meta 0` of the unit lists, in their order. The compiler leaves out those that are not `pub`. If a `pub` declaration uses one, it comes along with it.
4. Write `Meta 0`: the reference to the package, the number of objects in `out`, and for each, by its number, a reference and a 0.
5. Write `Meta 1`, the list of the bodies that others may inline. If there are none it has no references, and its fields are a bool 1, a uint 0 and a uint 0.

[[3.42]] has the other fields of `Meta 1`, and what is written anew in `ObjExt` for the functions, types and variables of the package itself, once they have been compiled. For a package that declares only constants there is nothing of this, and the steps above are all. These are the moves for `tau`:

{{dump pkgbitsmove | Pkg 0, Obj 0 | Steps 2 and 3 for the unit of `tau`. What stands further in is moved for the element above it. All numbers stay the same here, because the walk meets the elements in the order in which they were written.}}

The site's check does this for `tau`, and for a package with a constant of the type `time.Duration`, which brings that type and its methods from the file of `std.time`. Both files are the compiler's to the byte.

The compiler enters a type here too when it is finished, and not when it is begun, so it may write one twice. And everything but strings, packages and objects is moved once from *each* file that it comes from. A file that takes objects that use `int` from ten others has ten elements for this type, and more if some of the ten have several. Of all types in the export data of the tree, {{m pkgbits.sameTypes}} % are the same, byte for byte, as an earlier one in the same file.

## The fingerprint

The last 8 bytes are the first 8 of the SHA-256 of everything before them. In export data they are the [[fingerprint]] of the package.

They guard the link. Compiled code may refer to a function of another package by its number in that package's object. If that package is then compiled again from another source, and the importer is not, the number means another function. So the object of a package has its own fingerprint in it, and beside the name of each package that it imports the fingerprint which that package had then. [[The linker compares => 6.3]] the two, and stops with `fingerprint mismatch` if they differ. The numbers that others may use are written in `ObjExt`, so when they change, the hash does.

In a unit the hash is written too, and nobody reads it.

## Sync markers

The format says nothing of itself. If the writer writes a field that the reader does not expect, the reader takes the next byte for something else, and goes on. A `uint` read as a `bool` may even be a valid one. The mistake shows many fields later, as a type where a string should be or as a crash, and there is no trace of where it began.

A **sync marker** is a number that the writer puts before a field, to say what the field is. The reader knows what it expects, reads the marker and compares. The flag 1 in the header says that the file has them, all or none. A marker is

1. a uint, the number of the marker;
2. a uint, how many strings follow;
3. for each, a uint: the place of the string in the element's list of references. The strings are the lines of the writer's source from which it was called, the innermost first. Their number is the writer's choice, and 0 is enough.

Only three markers have a value after them: `Bool` 2 a bool, `Int64` 3 an int, and `Uint64` 4 a uint. They stand before the three simple fields. All others say what the fields after them are together, and the next thing after such a marker is another marker. So several may stand before one byte. The marker `EOF`, 1, says that a list of fields is at its end, and has nothing after it.

{{check pkgbits-marks}}
| Before | Markers, in this order |
| --- | --- |
| a bool | `Bool` 2 |
| an int | `Int64` 3 |
| a uint, and the length of a list | `Uint64` 4 |
| a code | the marker of its kind, such as `Type` 19 or `Expr` 36, and `Uint64` 4 |
| a reference | `UseReloc` 10, `Uint64` 4 |
| a string | `String` 5, `UseReloc` 10, `Uint64` 4 |
| the value of a constant | `Value` 6, and then those of its bool; before the code `Val` 7, `Uint64` 4 |
| the length of the list of references | `Relocs` 8, `Uint64` 4 |
| each reference in the list | `Reloc` 9, then `Uint64` 4 before the section, and again before the number |
| the first field of an element | one that says what the element is, such as `Object1` 15 |
| nothing: the fields are at their end | `EOF` 1 |

In the list of references the number of strings is always 0. The strings of a marker are themselves references, and would make the list longer while it is written. All 69 markers, and what each of them stands before, are on [the page of codes](../ref/unit-codes.md#sync-markers).

This is an element of the running program with markers. Without them it is six bytes long.

{{dump pkgbits marked Meta 0 | Uint64 | The fields of the public root of `main`, in export data written with `-d=syncframes=0`. The columns are the offset, the marker, the bytes of the value, the name of the marker and the value.}}

{{dump export Meta 0 | the element | The same element in an ordinary file.}}

The first of the two dumps was made without knowing any field. A program that knows only the three markers with a value can take every element of such a file apart, and with the list of names it says what each value is. That is the best tool for finding out what a writer wrote.

### Finding where a reader lost its place

1. Write the file with markers, and read it with the same reader.
2. At the first marker that is not the one expected, stop. Print the section and the number of the element, the offset, the marker that was found and the one that was expected.
3. The mistake is between the last marker that was right and this one. Usually a field is missing on one side, or stands in another place.
4. Compare the two sides at that point: the lines of the writer, if they are in the file, and the reader's own calls.

The compiler's reader does the second step. To see its report a file is needed that is wrong, and that is easily made. With `-d=syncframes=0` the compiler puts markers into the unit and into the export data, but elements that come from the files of other packages are copied as they are. So the flag has to be given for every package, `gloss build -gcflags=all=-d=syncframes=0`. Here it is given for one only.

```run | A package is compiled with markers, while the prelude, whose `Option` it uses, has none. Then it is imported. It is named as a package of the library, so that std.lib finds it.
mkdir lib
printf 'package lib;\npub fn one() ?int { return Some(1); }\n' >lib/lib.gl
printf 'import std.lib;\nfn main() { _ = lib.one(); }\n' >use.gl
gloss list -deps -export -f '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' gloss/prelude >cfg
"$T/glossc" -p gloss/std/lib -importcfg cfg -pack -d=syncframes=0 -o lib.a lib/lib.gl
echo "packagefile gloss/std/lib=$PWD/lib.a" >>cfg
"$T/glossc" -p main -importcfg cfg -pack -o use.a use.gl 2>&1 | grep -E '^(export|found)'
```

```output
export data desync: package "gloss/std/lib", section 4, index 1, offset 21
found SyncMarker(0), written at:
```

This is how to read it. Section 4 is `Name`, and `Name 0`, which is `one`, was read without complaint. At the start of `Name 1` the reader wants a marker and finds a 0, which is none. So this element has no markers and the one before has them: it was copied from another file. It is the name of `Option`.

Without markers, four tests find most mistakes, and they cost nothing: a bool that is not 0 or 1, a reference to another section than the one expected, a reference that breaks the [order of first use](container.md#references), and bytes that are left over at the end of an element.

## Versions

The version is a number for the whole file. Each change of the format makes the next one, and every place that differs asks for the version. So a reader can read all versions up to its own, and it refuses a newer one, whose fields it cannot know.

{{check pkgbits-versions}}
| Part | From version | Up to | What it is |
| --- | --- | --- | --- |
| `Flags` | 1 | 4 | the second number of the header |
| `HasInit` | 0 | 1 | a bool in the public root, after the package |
| `DerivedFuncInstance` | 0 | 1 | a bool before each reference to an object, always 0 |
| `AliasTypeParamNames` | 2 | 4 | the names of the type parameters of an alias |
| `DerivedInfoNeeded` | 0 | 1 | a bool after each type that a dictionary lists |
| `CompactCompLiterals` | 3 | 4 | the short form of the values in a literal of a list, a map or a struct |
| `GenericMethods` | 4 | 4 | methods with type parameters of their own |

The versions before 4 come from Go. Gloss has written nothing but 4, and its back end stops at a unit of another version. Leave the older ones out: read and write 4, and refuse everything else, as [the page before](container.md#opening-a-file) does. What is worth keeping is the number itself. Raise it with every change, and a compiler never misreads a file from an older one.

## What a first version can leave out

- **Moving elements, and the fingerprint**, as long as a program is one package. The back end needs the 8 bytes to be there, and not to be right.
- **The sections `ObjDict` and `Body`** cannot be left out, but a constant and a function without type parameters have a dictionary of eight zeros, and a file without functions has no bodies.
- **Constants of the codes `ValBigInt` and `ValBigFloat`.** The first is needed for numbers from 2^63 on, the second almost never.
- **All of it**, if your front end and your back end are one program and compile one package. Then the graph can stay in memory. You lose the possibility to test one of the two against the compiler's.

## Testing your own

1. **Numbers.** The two tables on [the page before](container.md#numbers-and-bools), both ways, and random numbers written and read again.
2. **A file by hand.** Make the calls of [the table above](#a-file-call-by-call). The file has 204 bytes, and the fingerprint is that of [the dump](container.md#the-file). A mistake in the order of the calls, in the list of references or in the ends changes the fingerprint.
3. **Every file there is.** `gloss list -deps -export -f '{{.Export}}' gloss/... cmd/...` prints the archive of each package of the toolchain and the library. Find the export data in it, take every element apart into its list and the bytes behind it, and write a new file from the parts. It has to be the same to the byte. Keep each list as it is, or the elements of `Pkg` differ.
4. **Broken files.** Cut a file short at each of its bytes, change each byte in turn, and give a reference to a number that the section does not have. The reader has to say what is wrong and not crash. The hash finds every changed byte, and hides what the other tests do. So change each byte once more, and make the hash right after it. Now many changes go unseen, and have to: if the end between two strings moves by one byte, the file is still a good one. What must not happen is a crash or a loop without end.
5. **Moving.** Move each file of the third test into an empty one, by filling `Meta 0` and `Meta 1` from the old roots. The new file has as many elements in each section as the old one, and each has the old fields and a list of the old length, in which every reference is to what the old element became. Only the elements of `Pkg` have one reference more. If a type is entered only when it is finished, {{m pkgbits.moreTypes}} of the files get a type more.
6. **The compiler as the reader.** Put your container under a writer of the [[objects => 3.3]] and the [[bodies => 3.5]], and give the unit to the real back end: `$T/glossc -p main -glossunit copy.unit -importcfg importcfg -pack -o main.a main.gl`, where `$T` is `pkg/tool/` and the name of the machine. With `-glossunit` the front end does nothing: of `main.gl` only the name is used, for the debug information, and the unit stays where it is. If the back end cannot read it, it says so and why, in one line. `GLOSS_ICE_TRACE=1` gives the place in the compiler too.

The site has a reader and a writer made from these two pages, `gen/pkgbits.gl`. Its check does the third and the fifth test with {{m pkgbits.files}} files, and holds the tables of constants to the compiler. A second reader, on [the page of codes](../ref/unit-codes.md#how-the-page-is-tested), reads every field of all these files.
