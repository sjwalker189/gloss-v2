title: Writing the container
tab: Writing the container
need: Required with the page before it. The sync markers are optional, and worth having while you write.
search: How a unit or export data is written, one element inside another, with the numbers of elements and strings given in a fixed order. The page shows every call that writes a small file, how elements are moved from one file to another, what the fingerprint is for, and how sync markers find a reader that has lost its place.
chapter: 3.1
place: 2

{{dump pkgbits calls :: element :: +14 | Obj 0, Pkg 0 | The first calls that write the unit of `tau`. The object `Tau` has its number before anything of it is written.}}

The [file](container.md#the-file) begins with the ends of all sections and all elements, and none of them is known until the last element is written. That alone is easily solved: keep everything in memory, and write the file at the end. The harder question is how an element can refer to another that does not exist yet, or that in turn refers back to it.

The answer is to give an element its number when it is *begun*, and not when it is finished. A number is all that a reference needs.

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

The fields go to `data` while the list of references still grows, so the list can only be written in front of them at the end. The empty element that `begin` appends keeps the number free until then.

{{code compiler/lib/internal/pkgbits/encoder.gl Encoder.rawReloc}}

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

An element that was begun and never finished would be written as no bytes at all. That is not an empty element, which has the byte 0 for its empty list, and a reader fails on it. Count the open elements, and stop if some are left at the end. The compiler does not.

## Each thing once

The type `f64` is one element, however many declarations use it. So before an element is begun the caller looks in a map from the thing, in memory, to its number. There is a map for each of types, objects, packages and files.

```pseudo | A thing t of the section k gets its number.
if t is in numbers:
    return numbers[t]
e <- begin(k)
if t is a package or an object:
    numbers[t] <- e.number
write the fields of e, which may
        ask for the numbers of others
finish(e)
numbers[t] <- e.number
return e.number
```

**When the number is entered** decides whether this ends. A named type has methods whose parameters have that type. Its number has to be in the map *before* the fields are written. Otherwise the type asks for the method, the method for the type, and so on until the stack is full. For an object the number is therefore entered at once. For the other types it is entered at the end, and that is enough: a pointer or a list cannot contain itself without a name in between, and a name is an object. So every cycle goes through an object.

An object is four elements with one number. All four are begun together, in the order `Obj`, `ObjExt`, `Name`, `ObjDict`, before a field of any of them is written. Since no other code begins an element of these sections, the four numbers are always equal.

## A file, call by call

These are all calls that make the 204 bytes of the unit of `tau`, which the page before takes apart. The site's check makes them, and compares the file with the one that the front end writes.

{{dump pkgbits calls | String 0, String 1, String 2, String 3, String 4, String 5 | Every call, with the element it is for, the number that is given out, and the bytes that are added to the fields.}}

Read it for the order. `Meta 0` and `Meta 1` are begun first, so that they have the numbers 0 and 1, and are finished last. `Pkg 0` is begun when `Meta 0` asks for the number of the package, and is finished before `Meta 0` goes on. The strings have the order in which they were first asked for: the name `Tau` comes after the value, because the element `Name 0` was begun early and written late.

## The same input, the same bytes

The build cache [[names a compiled package by a hash of its bytes => B.2]]. If compiling the same source twice gave two different files, everything that imports the package would be compiled again for nothing. So the order of the calls may depend on the source only. The numbers follow from the order in which elements are begun, and that is the order of the walk over the package: names sorted by their bytes, fields as they are declared.

What must not happen is a loop over a map, which in Gloss goes in another order each time. Where the compiler has a map, as for the bodies that go into export data, it makes a list of it and sorts that first.

Which order you choose is free, because every reader follows references. Only if you want your file to equal the compiler's byte for byte do you need its order. It is given with the fields, in [[3.3]], [[3.5]] and [[3.42]].

## Moving elements to another file

The importer of a package reads one file and no other. So the export data of `main` contains what `main` declares, and every type of another package that these declarations use, whole. The back end copies those elements out of the files of the other packages. It does so without knowing their fields.

```pseudo | Moving the element i of the section k from the file in to the file out. It returns the number there.
move(in, k, i):
    if in.moved has (k, i):
        return it
    if k is String:
        n <- the text's number in out; it
             is added if it is not there
    else if k is Pkg or Obj, and out has
            that package or object:
        n <- its number
    else:
        e <- begin(k) in out
        for each (k2, i2) of the list of
                references in in:
            append (k2, move(in, k2, i2))
                    to e.refs
        e.data <- the bytes after the list
        finish(e)
        n <- e.number
    in.moved[k, i] <- n
    return n
```

The bytes behind the list are copied as they are. They hold places in the list, and the list keeps its order, so they still mean the same.

- A **string** is the same if its bytes are, a **package** if its path is, and an **object** if its package and name are. Everything else is moved once from each file that it comes from. So a type such as `List<int>` may be in the new file several times, and a reader that compares types has to compare what they are, and not their numbers.
- An **object** is again four elements that are begun together, and `out` has to know it before its references are moved, for the reason above.
- An object of a file that only stands for one of another package is moved from the file of that package instead. [[3.42]] has this, and what is written anew in `ObjExt`.

**The path of a package.** In a unit the package itself has an empty path. In export data it needs its own, for others will read it. The path is the first field. So the new path is put *at the end* of the list of references, the first field becomes the place of that, and the other bytes are copied. The old path stays in the list, and nothing uses it.

{{dump export Pkg 0 | reference 3 | The package `main` in its own export data. The reference 0 is the empty path from the unit, and the first field is now 3.}}

The compiler does this each time it moves a package, even when the path was right already. A package that has come through four files has the same string in its list four times too often. Nothing is wrong with such a file, but it is the exception to the [three rules](container.md#references) for lists. To avoid it, read the path, and if it is the right one move the element like any other.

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

The three simple fields have a marker each, and so has everything that is made of them, so that several may stand before one byte.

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

In the list of references the number of strings is always 0. The strings of a marker are themselves references, and would make the list longer while it is written. All 69 markers, and what each of them stands before, are on [the page of codes](../ref/unit-codes.md#sync-markers).

This is an element of the running program with markers. Without them it is six bytes long.

{{dump pkgbits marked Meta 0 | Uint64 | The fields of the public root of `main`, in export data written with `-d=syncframes=0`. The columns are the offset, the marker, the bytes of the value, the name of the marker and the value.}}

{{dump export Meta 0 | the element | The same element in an ordinary file.}}

The first of the two dumps was made without knowing any field. A file with markers can be printed by a program that knows only this page, because in it each value says what it is. That is the best tool for finding out what a writer wrote.

### Finding where a reader lost its place

1. Write the file with markers, and read it with the same reader.
2. At the first marker that is not the one expected, stop. Print the section and the number of the element, the offset, the marker that was found and the one that was expected.
3. The mistake is between the last marker that was right and this one. Usually a field is missing on one side, or stands in another place.
4. Compare the two sides at that point: the lines of the writer, if they are in the file, and the reader's own calls.

The compiler's reader does the second step. It has to be tried on a file that is wrong, and the compiler itself makes one:

```run | A package is compiled with markers in its export data, and then imported. It is named as a package of the library, so that std.lib finds it.
mkdir lib
printf 'package lib;\npub fn one() int { return 1; }\n' >lib/lib.gl
printf 'import std.lib;\nfn main() { _ = lib.one(); }\n' >use.gl
gloss list -deps -export -f '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' gloss/prelude >cfg
"$T/glossc" -p gloss/std/lib -importcfg cfg -pack -d=syncframes=0 -o lib.a lib/lib.gl
echo "packagefile gloss/std/lib=$PWD/lib.a" >>cfg
"$T/glossc" -p main -importcfg cfg -pack -o use.a use.gl 2>&1 | grep -E '^(export|found|expected)'
```

```output
export data desync: package "gloss/std/lib", section 3, index 0, offset 38
found EOF, written at:
expected String, reading at:
```

The front end never writes markers, and the back end only into elements that it writes itself. Those that it moves from the unit are copied without. So no file made by the compiler with `-d=syncframes` can be read, and the flag is of use only for looking at what is written. The message shows the first such place: in a `Pkg` the path is written anew and the name is copied, and the byte 1 of the copied field was taken for the marker `EOF`.

Without markers, four tests find most mistakes, and they cost nothing: a bool that is not 0 or 1, a reference to another section than the one expected, a reference that breaks the [order of first use](container.md#references), and bytes that are left over at the end of an element.

## Versions

The version is a number for the whole file. Each change of the format makes the next one, and every place that differs asks for the version. A reader so reads all versions up to its own, and refuses a newer one, whose fields it cannot know.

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

The versions before 4 come from Go. Gloss has written nothing but 4, and a unit of another version is refused. Leave the older ones out: read and write 4, and refuse everything else. What is worth keeping is the number itself. Raise it with every change, and a compiler never misreads a file from an older one.

## What a first version can leave out

- **Moving elements, and the fingerprint**, as long as a program is one package. The back end needs the 8 bytes to be there, and not to be right.
- **The sections `ObjDict` and `Body`** cannot be left out, but a constant and a function without type parameters have a dictionary of eight zeros, and a file without functions has no bodies.
- **Constants of the codes `ValBigInt` and `ValBigFloat`.** The first is needed for numbers from 2^63 on, the second almost never.
- **All of it**, if your front end and your back end are one program and compile one package. Then the graph can stay in memory. You lose the possibility to test one of the two against the compiler's.

## Testing your own

1. **Numbers.** The two tables on [the page before](container.md#numbers-and-bools), both ways, and random numbers written and read again.
2. **A file by hand.** Make the calls of [the table above](#a-file-call-by-call). The file has 204 bytes, and the fingerprint is that of [the dump](container.md#the-file). A mistake in the order of the calls, in the list of references or in the ends changes the fingerprint.
3. **Every file there is.** `gloss list -deps -export -f '{{.Export}}' gloss/... cmd/...` prints the archive of each package of the toolchain and the library. Find the export data in it, take every element apart into its list and the bytes behind it, and write a new file from the parts. It has to be the same to the byte. Keep each list as it is, or the elements of `Pkg` differ.
4. **Broken files.** Cut a file short, change a byte in the ends, and give a reference to a number that the section does not have. The reader has to say what is wrong and not crash.
5. **The compiler as the reader.** Put your container under a writer of the [[objects => 3.3]] and the [[bodies => 3.5]], and give the unit to the real back end: `$T/glossc -p main -glossunit copy.unit -importcfg importcfg -pack -o main.a main.gl`, where `$T` is `pkg/tool/` and the name of the machine. Give it a copy, for the compiler removes the file when it has read it. The front end runs too, so `main.gl` has to be there and be correct, but what is compiled is your unit.

The site has a reader and a writer made from these two pages, `gen/pkgbits.gl`. Its check does the third test with {{m pkgbits.files}} files, and holds the tables of numbers and constants to the compiler. A second reader, on [the page of codes](../ref/unit-codes.md#how-the-page-is-tested), reads every field of all these files.
