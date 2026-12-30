title: Whether a type implements an interface
tab: Implementing an interface
chapter: 2.5
place: 2
need: Required. Go's names and the notes on fields can wait until packages are read from export data and values are printed.
search: How the Gloss checker decides that a type has the methods of an interface, finds the method for each, compares names, types, pub and &self, and words the reason if it does not. With which names count as the same across packages, and the notes on the fields of a struct that keep a name as it was declared.

{{check relations-answers implements}}
| The type | The interface | Answer |
| --- | --- | --- |
| `Shape` | `HasArea` | yes |
| `Point` | `Drawn` | yes |
| `Shape` | `Drawn` | Shape does not implement Drawn: missing method name |
| `Vector` | `HasArea` | Vector does not implement HasArea: method area has type fn() int, not fn() f64 |
| `Point` | `Scaled` | Point does not implement Scaled: scale takes &self, so it is a method of *Point |
| `*Point` | `Scaled` | yes |
| `Drawn` | `HasName` | yes |
| `HasName` | `Drawn` | HasName does not implement Drawn: missing method area |
| `A` | `HasArea` | yes |
| `f64` | `any` | yes |
| `Iterator<int>` | `HasArea` | Iterator<int> does not implement HasArea: missing method area |

`Shape` has a method `area`, and nowhere does the program say that `Shape` is meant to fit `HasArea`. It does so all the same. A type **implements** an interface if it has the methods, whether or not somebody who wrote the type knew of the interface. An `impl HasArea for Shape` says it openly. [[2.17]] has what that adds: the checker asks this page's question at once, and reports what is missing there.

What comes in is a type `v` and an interface `t`. What goes out is `ok` or the reason. The reason names the first method that is wrong.

## One method after the other

An interface may be a [[constraint]] too, with a list of types or the word `comparable`. `implements` asks about those first, and [the next page](typesets.md#one-type-among-the-listed) has that part. What is left is to look at the methods, in the order of [`allOf`](lookup.md#the-search):

```pseudo | Whether v has all methods of the interface t, whose underlying type is i. hasMethod is about one of them. The questions that it asks about names, sameName, shown, own and upper, stand further below.
hasMethods(v, t, i):
    for m in allOf(i):
        r <- hasMethod(v, t, m)
        if r /= ok: return r
    return ok

hasMethod(v, t, m):
    no <- text(v) + " does not implement "
        + text(t) + ": "
    r <- methodFor(v, m)
    if r = none or static(v):
        return no + "missing method "
            + shown(m)
    h <- r.method
    if not sameName(h, m):
        return no + "missing method "
            + shown(m) + " (it has "
            + shown(h) + ": a method is "
            + "named as it is declared)"
    if h.sig.variadic /= m.sig.variadic
            or not same(
                typesOf(h.sig.params),
                typesOf(m.sig.params))
            or not same(
                typesOf(h.sig.results),
                typesOf(m.sig.results)):
        return no + "method " + m.name
            + " has type " + text(h.sig)
            + ", not " + text(m.sig)
    if own(h) and upper(m)
            and not upper(h):
        return no + "method " + h.name
            + " must be pub, as "
            + text(t) + "'s is"
    if own(h) and own(m) and upper(h)
            and not upper(m):
        return no + "method " + h.name
            + " is pub and " + text(t)
            + "'s is not: make both pub, "
            + "or neither"
    vu <- under(v)
    if h.mut and not r.pointer
            and vu is not Pointer
            and vu is not Interface:
        return no + m.name + " takes "
            + "&self, so it is a method "
            + "of *" + text(v)
    return ok
```

Each condition stands for a mistake that a program can make:

| Condition | Without it |
| --- | --- |
| the method is there | a call through the interface would have no function to go to |
| it has the name that was declared | see [below](#which-names-are-the-same) |
| the types of the parameters are [identical](identical.md), and those of the results | the caller would put the arguments where the function does not look for them. Assignable is not enough, for nobody converts anything on the way |
| both are `pub`, or neither is | the program and the runtime would not find the method: a `pub` method is stored under another name. [Below](#whether-the-method-of-an-interface-is-pub) is when that of an interface is |
| a method with `&self` is there only for a pointer | the interface holds a copy of the value, and the method would change the copy |

The last condition has three exceptions. `v` may be a pointer. It may be an interface, whose methods are called through what it holds. Or the method may be that of an embedded field, and a pointer was on the way to it. If the *interface* has written `&self` in a method, that asks for nothing: a type whose method takes `self` implements it too.

`variadic` has to be compared by itself. The last parameter of `fn log(self, xs: ...string)` has the type `List<string>`, and so a method with a list in this place has the same types. But whoever calls `log` through the interface may give three strings, or none.

```pseudo | The types whose methods never count: lists, options and the other generic types of the prelude, and channels and locks.
static(v):
    n <- unalias(v)
    if n is Pointer: n <- unalias(n.elem)
    return n is Named and n.targs /= []
        and n.pkg /= none
        and n.pkg.path in
            ["gloss/prelude",
            "internal/core",
            "gloss/std/sync"]
```

The methods of `List<int>` or `Option<int>` are functions that the compiler calls by their names. They have no entry in the type's [[descriptor => 3.39]], so a call through an interface could not find them. The checker says that the method is missing. The types of the prelude without parameters, and all types of other packages, have such entries.

### Whether the method of an interface is `pub`

The record of an interface's method has a `pub` like any other, and it does not always say what stands before the method:

| Where the method stands | `pub` of the record |
| --- | --- |
| in `interface I { ... }` | whether `pub` stands before the method |
| in `pub interface I { ... }` | true |
| in an interface without a name, `interface { fn area(self) f64; }` as a type | true |

So a private method never fits an interface without a name, though nothing in it says `pub`:

{{check diagnostics}}
| The program | What the checker says |
| --- | --- |
| `struct C { x: int } impl C { fn a(self) int { 1 } } fn f(x: interface { fn a(self) int; }) {} fn g(c: C) { f(c); }` | `method a must be pub, as interface { a() int }'s is` |
| `struct C { x: int } impl C { fn a(self) int { 1 } } pub interface I { fn a(self) int; } fn g(c: C) I { return c; }` | `method a must be pub, as` |
| `struct C { x: int } impl C { pub fn a(self) int { 1 } } interface I { fn a(self) int; } fn g(c: C) I { return c; }` | `make both pub, or neither` |
| `struct C { x: int } impl C { pub fn a(self) int { 1 } } interface I { pub fn a(self) int; } fn g(c: C) I { return c; }` | accepted |

## Finding the method

[`lookup`](lookup.md) will not do, for it may answer with a field. This search is for methods only, and it notes whether *any* pointer was on the way.

```pseudo | The method with exactly this name, by the name in the source or in the export data.
exactMethod(v, name, depth):
    if depth > 8: return none
    b, via <- base(v)
    if b is TypeParam:
        return exactMethod(b.constraint,
            name, depth + 1)
    ms <- ownMethods(b)
    m <- first(m for m in ms
            if m.name = name and m.pub)
        ?? first(m for m in ms
            if m.goName = name
            and name /= "")
        ?? first(m for m in ms
            if m.name = name)
    if m /= none:
        return Method(method: m,
            pointer: via)
    u <- under(b)
    if u is not Struct: return none
    for f in u.fields:
        if f.embedded:
            r <- exactMethod(f.typ, name,
                depth + 1)
            if r /= none:
                return Method(
                    method: r.method,
                    pointer: r.pointer
                        or via)
    return none

ownMethods(b):
    u <- under(b)
    if u is Interface: return allOf(u)
    if b is Named: return methods(b)
    return []
```

Fields are looked through after the methods, one embedded field after the other, and the first that has the method ends the search. The method of a field that is nearer does not come first if it stands in a later field. For a type of a program `u.fields` has no embedded field, and the search is over after the methods.

If there is no such method, the search goes on with other spellings, as that for `x.name` does. For a method of a package from Go the name in the export data is tried first:

```pseudo | The method of v that the method m of an interface asks for. The result may have another name than m: sameName, below, decides whether it is the one.
methodFor(v, m):
    if m.goName /= "":
        r <- findMethod(v, m.goName)
        if r /= none
                and sameName(r.method, m):
            return r
    return findMethod(v, m.name)

findMethod(v, name):
    return exactMethod(v, name, 0)
        ?? otherMethod(v, name, 0)

otherMethod(v, name, depth):
    if depth > 8: return none
    b, via <- base(v)
    if b is TypeParam:
        return otherMethod(b.constraint,
            name, depth + 1)
    ms <- ownMethods(b)
    m <- first(m for m in ms if m.pub
            and fold(m.name, name))
        ?? first(m for m in ms
            if fold(m.name, name) or
            norm(m.name) = norm(name))
    if m /= none:
        return Method(method: m,
            pointer: via)
    u <- under(b)
    if u is not Struct: return none
    for f in u.fields:
        if f.embedded:
            r <- otherMethod(f.typ, name,
                depth + 1)
            if r /= none:
                return Method(
                    method: r.method,
                    pointer: r.pointer
                        or via)
    return none
```

```relations-steps implements methodFor hasMethod | `Point` and `Drawn`: two interfaces inside, with one method each. For a method the figure shows its name.
Point ; Drawn
```

## Which names are the same

In a program `run` and `Run` are two methods, and a type with the one does not implement an interface with the other. In a package from Go, `Read` in the source and `read` in a program are one. An interface may come from here and a type from there. So the question depends on both packages.

| Package | A method that was declared as | In the export data | It is for others |
| --- | --- | --- | --- |
| a program, `std` | `pub fn next` | `Next` | `next` |
| a program, `std` | `fn next` | `next` | `next` |
| a program, `std` | `pub fn Next` | `Next~` | `Next` |
| with Go's names | `fn Next` | `Next` | `next` |

The [[linker's symbols and the tables of methods => 3.39]] use the names of the third column. A method without `~` and one with it are never the same: the program that runs compares these texts and nothing else.

```pseudo | Whether h, found for the method m of an interface, has its name. The others are the questions about names on this page.
sameName(h, m):
    if h.name /= m.name and asDeclared(h)
            and asDeclared(m):
        return false
    return marked(h) = marked(m)

asDeclared(m):
    return m.pkg /= none
        and not goNamedPath(m.pkg.path)
        and not startsWith(m.name,
            "Gloss_")
        and not startsWith(m.name,
            "gloss_")

marked(m):
    if m.goName /= "":
        return endsWith(m.goName, "~")
    return ascii(m.name)
        and asDeclared(m)

ascii(name):
    return name /= "" and name[0] >= "A"
        and name[0] <= "Z"

upper(m):
    if m.goName /= "":
        return ascii(m.goName)
    return m.pub or ascii(m.name)

own(m):
    return m.pkg /= none
        and shrunkPath(m.pkg.path)
        and not basePath(m.pkg.path)

shown(m):
    if m.name = "" or asDeclared(m):
        return m.name
    return lower(m.name[:1]) + m.name[1:]
```

`goNamedPath`, `shrunkPath` and `basePath` ask about [the path of a package](../ref/path-rules.md), and that page has the functions. `asDeclared` is true for the methods of ordinary code, which are called as they were declared. The two prefixes belong to helpers of the prelude that the compiler calls by name. `upper` says whether the method is stored with a capital letter, and `own` leaves out the packages from Go, where a capital letter may stand for either. `shown` changes the first byte alone, as [`fold`](lookup.md#other-spellings) does, which would spoil a name like `É`. It does so only for packages with Go's names, and none of them has such a method.

{{check relations-answers implements}}
| The type | The interface | Answer |
| --- | --- | --- |
| `*Point` | `interface { fn Name(self) string; }` | *Point does not implement interface { Name() string }: missing method Name (it has name: a method is named as it is declared) |
| `Point` | `interface { pub fn name(self) string; }` | Point does not implement interface { name() string }: method name must be pub, as interface { name() string }'s is |

Without the hint in brackets the message would be a riddle, for the programmer sees a method `name` there.

## Names of fields in the running program

A field has the same difficulty, and another solution. A program can print a struct with its fields' names, and write it as JSON. It reads them from the [[descriptor => 3.39]], where a `pub` field is stored with a capital letter: `pub owner` as `Owner`. Then `pub Owner` would be the same text. So the checker adds a note to each field of a struct and of a variant whose name does not say how it was declared. The notes stand beside those that the program writes, such as `json:"id"`:

```pseudo | The notes of a field: what the program wrote, with one more in front if it is needed.
withTag(name, pub, tag):
    if name = "" or name = "_"
            or name[0] >= "a"
            and name[0] <= "z":
        return tag
    mark <- ""
    if pub and ascii(name):
        mark <- 'gloss:"cap"'
    else if pub:
        mark <- 'gloss:"pub"'
    else if capital(name):
        mark <- 'gloss:"private"'
    if mark = "" or tag = "":
        return mark + tag
    return mark + " " + tag
```

{{check relations-tags}}
| Declared | Notes |
| --- | --- |
| `pub owner` | none |
| `owner` | none |
| `pub Owner` | `gloss:"cap"` |
| `Owner` | `gloss:"private"` |
| `pub _id` | `gloss:"pub"` |
| `_id` | none |
| `pub été` | `gloss:"pub"` |
| `Été` | `gloss:"private"` |

`ascii` asks for `A` to `Z`, and `capital` for a capital letter of any script, by Unicode's category Lu, in the first character of the name. The runtime takes a field whose name begins with a capital for a `pub` one, so a private `Owner` needs its mark. `pub _id` has no first letter that could become a capital, and the back end sets the mark for `pub` by the note. In a variant all fields count as `pub`.

The note is put first because the runtime reads notes from the left and stops at the first text that has not the form `key:"value"`.

## What can wait

For a program with its own prelude and nothing from export data, `methodFor` is a search by the name, `sameName` is an equality, and `upper(m)` is `m.pub`. The notes on fields are for printing. `static` is needed from the first use of an `Option` in an interface on, unless you give all types their entries.

## How to test your own

Take all types and all interfaces of some packages, and compare the reasons for all pairs. Most pairs differ in the first method, which tests little. So make types with a method that nearly fits: private in place of `pub`, with `&self`, with another result, with a capital letter. Ask for each of them itself, for a pointer to it, and for an interface with the same methods. `val x: I = v;` asks the compiler.
