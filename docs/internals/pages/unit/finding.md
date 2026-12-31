title: Finding a package and its objects
tab: Finding objects
search: How the Gloss compiler reads an importcfg file, finds the export data in the archive of a package, lists its names, and reads objects on first use, so that every name stands for one object in the whole run, whichever file it is met in.
need: Required, with the writer. If you read the archives of Gloss's own library, it is the first thing to write: the library can then be used before your compiler can compile it.
chapter: 3.4
place: 1

A program that imports `std.fmt` names perhaps one function of it. Its export data lists {{m unitsite.fmt}} names, and it mentions types of `io`, `os` and others. An importer that reads everything would read half of the library for "Hello". So the rule is: **read names at once, and what they stand for when it is asked for**.

This makes one thing difficult. An object can be met in several files. The type `io.Reader` is in the export data of `io`, and also in that of `fmt`, where a function takes one. For the checker two records are two types, and `fmt`'s reader would not be `io`'s. So there must be **one record for a name, in the whole run**.

These words come from elsewhere, beside those of the pages before:

{{check unitsite-words}}
| Word | What it gives | Where |
| --- | --- | --- |
| `trim(s)`, `linesOf(s)` | without white space at the ends; cut at line breaks | |
| `cutAt(s, t)` | two texts, before and after the first `t`; `s` and `none` if there is none | |
| `ends(s, t)`, `wholeOf(s)` | whether `s` ends with `t`; the number that the digits say | |
| `openData(b)`, `read(d, k, n)` | the container; the element `n` of the section `k`, to be read from the front | [3.1](../pkgbits/container.md) |
| `uintOf(r)`, `boolOf(r)`, `stringOf(r)`, `codeOf(r, T)`, `valueOf(r)`, `refOf(r)` | the next field; `T` is the table of the code, `refOf` gives the number without the section | [3.1](../pkgbits/container.md) |
| `bytesFor(p)`, `canImport(p)` | the bytes of the file that `fileFor` finds for the path; whether there is one | [below](#which-file) |
| `builtins()`, `unsafe()`, `predeclared(p, n)` | the two packages without a file; a type of one of them: `any`, `comparable` and `error` of `builtin`, `Pointer` of `unsafe` | [[2.2]] |

## Which file

The compiler does not search for packages. The [[build command => B.2]] hands it a file, the [[importcfg]], with a line for each package that it may need:

{{dump unitsite config :: packagefile gloss/std/io= :: packagefile gloss/std/fmt= | gloss/std/fmt | What the build command writes for the running program: the end of its {{m unitsite.behind}} lines. The folders are left out here, and `HASH` stands for 64 hexadecimal digits.}}

```pseudo | Reading the file, and finding the archive of a path.
readConfig(text):
    c <- Config(files: {}, maps: {})
    for line in linesOf(text):
        l <- trim(line)
        if l = "" or starts(l, "#"):
            next
        verb, rest <- cutAt(l, " ")
        a, b <- cutAt(trim(rest), "=")
        if a = "" or b = none or b = "":
            stop "an incomplete line"
        if verb = "packagefile":
            c.files[a] <- b
        else if verb = "importmap":
            c.maps[a] <- b
        else:
            stop "an unknown line"
    return c

fileFor(c, path):
    if path in c.files:
        return c.files[path]
    if c.maps[path] /= none
            and c.maps[path] in c.files:
        return c.files[c.maps[path]]
    stop "no export data"
```

Blank lines are passed over, and lines that begin with `#`. `importmap a=b` says that the path `a` in the source means the package `b`, which is how [vendored](../ref/path-rules.md) packages of the toolchain are found. If a path has both, the file wins. All behind the first `=` is the name of the file, blanks too: a `#` begins a comment only at the start of a line.

{{check unitsite-config}}
| Lines | Import | File |
| --- | --- | --- |
| `packagefile gloss/std/kit=/x/kit.a` | `gloss/std/kit` | `/x/kit.a` |
| `# a comment` `packagefile gloss/std/kit=kit.a` | `gloss/std/kit` | `kit.a` |
| `packagefile gloss/std/kit=a=b.a` | `gloss/std/kit` | `a=b.a` |
| `packagefile gloss/std/kit=k.a # x` | `gloss/std/kit` | `k.a # x` |
| `importmap gloss/std/kit=gloss/std/other` `packagefile gloss/std/other=o.a` | `gloss/std/kit` | `o.a` |
| `importmap gloss/std/kit=gloss/std/other` `packagefile gloss/std/kit=k.a` `packagefile gloss/std/other=o.a` | `gloss/std/kit` | `k.a` |
| `importmap gloss/std/kit=gloss/std/other` | `gloss/std/kit` | refused |
| `packagefile gloss/std/other=o.a` | `gloss/std/kit` | refused |
| `packagefile gloss/std/kit` | `gloss/std/kit` | refused |
| `packagefile =kit.a` | `gloss/std/kit` | refused |
| `packageshlib gloss/std/kit=k.a` | `gloss/std/kit` | refused |

The path of a [[dotted import => 2.2]] is made into one with `/` before: `std.fmt` is `gloss/std/fmt`.

## Which part of the file

The file is an [[archive]], and its first member has the export data. The linker does without it.

```layout | The start of an archive. The header of the member has 60 bytes, all text.
8 signature : `!<arch>` and a line break
16 name : `__.PKGDEF` and blanks
12 date : 0
6 owner : 0
6 group : 0
8 mode : 644
10 size : the length of the member in decimal digits
2 end : a backquote and a line break
? *text : `go object`, the system, the machine and the version, and a line break
? *text : lines such as `build id "..."`, then an empty line
5 mark : `$$B` and a line break, then the letter `u`
? *export data : the container
4 mark : a line break, `$$`, a line break
```

```pseudo | The bytes of the export data in an archive.
exportPart(b):
    if b[:8] /= "!<arch>\n":
        stop "no archive"
    if size(b) < 68:
        stop "the file ends too early"
    head <- b[8:68]
    if trim(head[:16]) /= "__.PKGDEF":
        stop "not a package"
    n <- wholeOf(trim(head[48:58]))
    if size(b) < 68 + n:
        stop "the file ends too early"
    b <- b[68:68 + n]
    if not starts(b, "go object "):
        stop "no object file"
    while not starts(b, "$$"):
        line, rest <- cutAt(b, "\n")
        if rest = none:
            stop "no export data"
        b <- rest
    if not starts(b, "$$B\nu"):
        stop "another format"
    if not ends(b, "\n$$\n"):
        stop "the end is missing"
    return b[5:size(b) - 4]
```

The mark `$$` has to stand at the beginning of a line, and the search looks at whole lines. The `B` says that the data are bytes and not text, and `u` that they have the [container's](../pkgbits/container.md) form. The end is found by the size of the member, not by a search for `$$`, which may well occur in the data.

The first line has the version of the compiler. The [version of the format](../pkgbits/writing.md#versions) inside is what counts for reading.

## The package

| Record | Fields that the reader adds |
| --- | --- |
| `File` | `data`, the opened container; `path`, by which it was asked for; `types`, the types that were read, by the number of their element |
| `Package` | `objects`, by name, those that have been read; `unread`, by name, the file and the number of the others; `called`, by the name that a program uses, the exported names that it may mean; and from the additional constants `private`, `shown`, `hidden`, `fixed`, `functions`, `members` and `fields` |

```pseudo | Importing. loaded has the packages whose export data was opened, known also those that were only mentioned.
loaded <- {}
known <- {}

importPackage(path):
    if path in loaded:
        return loaded[path]
    part <- exportPart(bytesFor(path))
    f <- File(data: openData(part),
            path: path, types: {})
    r <- read(f.data, Meta, 0)
    p <- packageAt(f, refOf(r))
    loaded[path] <- p
    for i from 1 to uintOf(r):
        n <- refOf(r)
        uintOf(r)
        q, name, kind <- nameAt(f, n)
        if q = p and "." not in name:
            p.unread[name] <- [f, n]
            calledSo(p, name, kind)
    readCarriers(p)
    return p

calledSo(p, name, kind):
    alsoCalled(p, name, name)
    if kind not in [ObjType, ObjAlias]
            or p.path = "gloss/std/c":
        alsoCalled(p, small(name), name)

alsoCalled(p, name, shown):
    if name not in p.called:
        p.called[name] <- []
    if shown not in p.called[name]:
        append shown to p.called[name]

lookup(p, name):
    best <- none
    for x in p.called[name] ?? []:
        o <- exported(p, x)
        if best = none
                or (o.pub
                and not best.pub)
                or (o.pub = best.pub
                and o.name = name):
            best <- o
    return best

exported(p, name):
    if name not in p.objects
            and name in p.unread:
        f, n <- p.unread[name]
        objectAt(f, n)
    return p.objects[name]
```

The loop reads the element `Name` of every object in the root, and no `Obj`. Of an archive that the back end wrote, the root also lists objects of other packages that were moved in, and those are passed over. So are names with a dot, the functions that methods became: they are reached through their type.

`called` turns names back. A program writes `fmt.println`, and the file has `Println`. Both are entered, since types keep their capital, and a program may have declared one. If two exported names are possible for one name, `lookup` prefers the one that is `pub`, and among equals the one that is spelled as it was asked for. The function `shape` and the type `Shape` do not get into each other's way: `Shape_` is called `shape` only, and `Shape` is a type and is called by nothing else.

A static function is asked for by its whole name: for `kit.T.new` the checker looks up `GlossStatic_T_new`, which is in `called` as it stands. The small form of such a name is asked for by nobody.

```pseudo | The package and the name that an element stands for.
packageAt(f, n):
    r <- read(f.data, Pkg, n)
    path <- stringOf(r)
    if path = "":
        path <- f.path
    if path = "builtin":
        return builtins()
    if path = "unsafe":
        return unsafe()
    if path not in known:
        p <- Package(path: path,
                name: stringOf(r),
                objects: {}, unread: {},
                called: {}, private: {},
                shown: {},
                hidden: {}, fixed: {},
                functions: {},
                members: {}, fields: {})
        known[path] <- p
        for i from 1 to uintOf(r):
            append packageAt(f, refOf(r))
                    to p.imports
    return known[path]

nameAt(f, n):
    r <- read(f.data, Name, n)
    p <- packageAt(f, refOf(r))
    name <- stringOf(r)
    return p, name, codeOf(r, Objects)
```

A package that is only mentioned gets a record with its path and its name. If it is imported later, the *same* record is filled. `builtins()` and `unsafe()` are the two packages without a file.

## One object for a name

```pseudo | The object of an element.
objectAt(f, n):
    p, name, kind <- nameAt(f, n)
    if kind = ObjStub:
        if p in [builtins(), unsafe()]:
            return predeclared(p, name)
        return lookup(importPackage(
                p.path), name)
    if kind = ObjType and p.path /= f.path
            and canImport(p.path):
        importPackage(p.path)
    if p.objects[name] = none:
        o <- readObject(f, n, p, name,
                kind)
        p.objects[name] <- o
        calledSo(p, name, kind)
    return p.objects[name]
```

This is the heart of the importer. Step by step:

1. Package and name are read, not the object.
2. A stub leads to the package that has the object. It is imported now, if it was not. The compiler's own importer does not do this, and has the type `Invalid` there: it only reads files that the back end has gone over, and those have no stubs of other packages.
3. A *type* of another package is also looked for in its own package first, if there is a file for it. Then the record has the methods that are not exported and the notes about names, which the copy in this file does not have.
4. If the package has an object of the name already, that is the one, wherever it was read. If not, it is read from this file, and entered.

The third step costs something: importing `fmt` opens the files of all packages whose types it mentions. Opening is cheap, it reads names. The compiler does it for packages of Gloss's own spelling only, and leaves out Go's, for the same result.

In step 4 `readObject` enters a type *itself*, before it reads what the type stands for. See [the next page](turning.md#an-object).

**What goes wrong otherwise.** If the map is kept for each file and not for the whole run, everything works until a value of `io.Reader` from one package is given to a function of another. The message then says that `io.Reader` is not `io.Reader`.

## Cost, and a first version

Opening a file costs a step for each name, and each object is read once. The names are strings of the container, and need no copy. To know what `println` is, the reader reads {{m unitsite.read}} of the {{m unitsite.fmt}} objects of `fmt`.

A first version can read a whole package at once, and still needs `objectAt` as it is, because types lead to each other in circles. `importmap` is needed only for the toolchain itself.

## Testing your own

Damage an archive and see that it is refused with a message: cut it off after each of its first bytes and in the middle, change the signature, the name of the member, the letter `u`, take away the last mark. The site's check gives {{m unitsite.damaged}} files, a few of them whole, to the pseudocode and the compiler. For the names, ask each package for each name that it has, in the order of the file and in the opposite one: the answers have to be the same.
