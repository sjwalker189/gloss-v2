title: Checking a package, step by step
tab: Steps of checking
chapter: 2.6
place: 1
need: Required. The step for older forms, the questions about C and the warnings can be left out at first.
search: The order in which the Gloss checker goes through a package. It gives what comes in and what goes out, what the order of the files decides, the steps as pseudocode, how names are entered, a table of samples that proves the order, why the steps stand so, how a mistake is kept from being reported many times, and how the messages are sorted.

{{check package-says}}
| Package | Files | All that is said, in this order |
| --- | --- | --- |
| `main` | `b.gl`: `fn main() { show(area(2.0)); }\n@inlined\nfn show(a: f64) {}` `a.gl`: `fn area(r: f64) Real { 3.14 * r * r }\nfn half(a: f64) f64 { a / two }` | `a.gl:1:17: undefined: Real` `a.gl:2:27: undefined: two` `b.gl:2:1: unknown attribute @inlined` |

Two files with three mistakes, and all three are reported in one run. They were found in another order than they are shown. `@inlined` was first, for an attribute can be judged by looking at one file. `Real` came next: all names of the package had to be known, and the message says that there is none. Last came `two`, inside a function, when the types of all functions were known.

A package is checked as a whole. Its files see one another's names without any import, and a function may call one that stands below it or in another file. So no single walk from the first line to the last can do it. The checker goes over the package many times. Each time it asks one sort of question, and may use the answers to all the earlier ones.

This page has the list of these steps and their order. What happens inside most of them is told in the chapters up to [[2.18]]. The [next two pages](attributes.md) have the first step whole, which asks each file by itself.

## What comes in, and what goes out

The [front end](../tree/front.md) calls the checker once, with three things: the [[import path]] of the package, its files, and the [[importer => 3.4]], which reads compiled packages. A file has been parsed before, and is this record:

| Of the file | What it holds |
| --- | --- |
| its name | as it was given on the command line. Every message begins with it |
| the text | what was parsed, the tree with the errors of the lexer and the parser, and the offsets at which lines begin |
| the names of its imports | a scope of its own. It is empty until step 3 |

It has a few fields more, and [the reference page](../ref/check-steps.md#the-record-of-a-file) has all of them with the step that fills each.

Three things come out:

1. **the package**, a record with a scope of all that it declares, as [[2.2]] describes it;
2. **the tables** of what was found out about each expression and each name, which [[2.18]] goes through. Later stages read these and never decide such a question again;
3. **the diagnostics**, a sorted list.

The first two come out even if something is wrong. An editor uses them then. The compiler does not.

The name of the package is needed at once, since messages have it in them:

```pseudo | The name of the package with the import path.
packageName(path, files):
    for each file, in order:
        if it has a package clause:
            return the name in it
    if any file declares a fn main at its
            top: return "main"
    return the part of path behind the
        last '/', with '_' for each '-'
```

### What the order of the files decides

The files are taken in the order of the command line, in every step that goes "in order of files". `gloss build` gives them sorted by name. Who calls the compiler by hand decides it, and it shows in these places:

{{check package-says}}
| Package | Files | All that is said, in this order |
| --- | --- | --- |
| `main` | `b.gl`: `fn show() {}` `a.gl`: `fn show() {}` | `a.gl:1:4: show redeclared in this package (other declaration at b.gl:1:4)` `b.gl:1:1: function main is undeclared in the main package` |
| `main` | `a.gl`: `fn show() {}` `b.gl`: `fn show() {}` | `a.gl:1:1: function main is undeclared in the main package` `b.gl:1:4: show redeclared in this package (other declaration at a.gl:1:4)` |

- The second declaration of a name is the wrong one, and the first is kept.
- That `main` is missing is said of the first file.
- The name of the package is that of the first package clause.
- The program does things in this order too. The functions `init` run by files, and so are variables set whose values do not need one another.

## The steps

```pseudo | All of it. "In order of names" is by the bytes of the names, over all names of the package's scope. "In order of files" is by the files as they came, and in a file from the top down.
check(path, files):
    pkg <- a package with this path and
        name, and an empty scope
    said <- an empty list
    late <- an empty list of questions
    -- 1
    for each file f, in order:
        say all errors of f's tree
        say all of f's foreignErrors
        look at f's attributes
        look at f's # forms
        look at f's opaque types
        look at f's older forms
    -- 2
    find the prelude, and put its names
        around the package's scope
    -- 3
    for each file, in order:
        enter the names of its imports
            in the scope of the file
        for each declaration d, from the
                top down:
            declare(f, d)
    -- 4
    warn of each pub function or type
        with the name of one of the
        language, in any order
    -- 5
    for each constant of the list for
            this step, with its file f:
        enter(f, its name)
    take from the files' scopes each name
        that an import with .* gave, and
        that the package declares itself
    -- 6 to 12: what the declarations are
    work out each alias, by names
    look for aliases that are made of
        themselves, by names
    work out each other type, by names
    look for types that contain
        themselves, by names
    look at the head of each impl block,
        and enter its methods with their
        signatures, by files
    for each impl I for T, by files:
        add I's default methods to T, and
            test that T has all of I
    work out the signature of each
        function, the members of each set
        of functions, and the written type
        of each variable and constant,
        by names
    -- 13 to 18: what is inside of them
    look at the bodies; see below
    -- 19
    look for instances without end
    -- 20
    answer the questions in late, in the
        order in which they were put
    -- 21, 22
    test that foreign and exported
        functions have C's types, by
        files; then the fields of extern
        structs, by files
    -- 23
    test that a file with @linkname
        imports std.unsafe, by files
    -- 24
    if said is empty:
        look for variables whose values
            need themselves
    -- 25
    if path is "main", there are files,
            and pkg has no function main:
        say it at 1:1 of the first file
    -- 26
    sort said; make each text one line
```

Steps 3 and 5 put the names into the scope of the package:

```pseudo | Entering names. The lists are of the package, and empty at first. What is said is said at the name.
declare(f, d):
    if d is an impl block:
        put it on the list for step 10
        return
    if d is a const:
        for each name N of d, in order:
            capital(d, N)
        put the names of d, with f, on the
            list for step 5
        return
    for each name N of d, in order:
        if d is a var:
            capital(d, N)
        enter(f, N)

capital(d, N):
    if d is pub, and N begins with one of
            a to z:
        say "name the pub WHAT N2:
            constants and package
            variables start with a capital
            letter"

enter(f, N):
    if N is "_":
        if it is of a var or a const:
            put it on the list for step 14
        return
    if N is "init", and of an fn:
        put it on the list for step 13
        return
    if the scope of the package has an N:
        say "N redeclared in this package
            (other declaration at PLACE)"
        return
    put N in the scope
    if it would have the name of another
            for the linker:
        say "N and M differ only in the
            case of the first letter, and
            K is pub: name one of them
            otherwise (other declaration
            at PLACE)"
```

WHAT is `constant` or `variable`, and N2 is N with a capital. PLACE is that of the first declaration, `FILE:LINE:COLUMN`, with the last part of the file's name only. For [the linker](../ref/carriers.md#how-a-name-is-spelled) a `pub fn div` is called `Div`. So beside a function or a set K that is `pub` and begins with a small letter, there may be no M that is the same but for a capital, unless M is a type.

So a constant that is `pub` and has a small letter is told of it in step 3, before it is entered in step 5. In the list for step 14 all variables `_` come before the constants `_`.

The bodies have an order of their own, and it is not the one a reader would guess:

```pseudo | Steps 13 to 18.
bodies():
    -- 13
    for each fn init, by files:
        its signature, and its body
    -- 14
    for each var _ = v, by files, and then
            each const _ = v, by files:
        its type, and the value v
    -- 15
    for each default method of an
            interface, in the order in
            which step 8 worked out the
            interfaces:
        its body
    -- 16
    for each impl block, by files:
        the bodies of its functions
            without self, and those of
            methods that extend a type of
            another package
    -- 17
    for each impl block of a type of this
            package, by files:
        the bodies of its methods
    -- 18
    for each name of the package:
        a function: its body
        a struct: the default values of
            its fields
        a type with @default: that value
        an interface: the default values
            of its methods' parameters
        a variable or constant: its value
```

In the running program step 3 enters `Shape`, `area` and `main` in the package's scope, and `fmt` in the file's. Step 8 gives `Shape` its two variants. Step 12 gives `area` the type `fn(s: Shape) f64`, for which `Shape` only has to be a type, and `main` the type `fn()`. Step 18 looks into `area` and then into `main`, because `a` is less than `m`. There is nothing to do in the others, and there is nothing to say.

## The proof of the order

The messages are sorted at the end, so the order of the steps cannot be seen in them, with one exception. Messages of *one* place stay in the order in which they were found. The table uses this. Two files with the same name are made. In one a mistake of one row is moved to line 1, column 90, and in the other a mistake of another row. Both messages are said of one place then, and the first is of the earlier step. The site's check does this for every two rows, and for every row with itself.

Where the table says *names*, `abe` in the second file comes before `zed` in the first. Where it says *files*, the first file does. In step 1 all is said of the first file before anything is said of the second.

{{check package-order}}
| Step | What is done | Goes by | A file that is wrong there | What is said |
| --- | --- | --- | --- | --- |
| 1 | the parser's errors | files | `fn zed() { _ = 1 + ; }` | `expected an expression` |
| 1 | attributes | files | `@zed fn zed() {}` | `unknown attribute @zed` |
| 1 | # forms | files | `#zed` | `unknown #zed` |
| 1 | opaque types | files | `opaque struct Zed {}` | `opaque goes on a pub type` |
| 1 | older forms | files | `struct Zed { fn zed = { a } }` | `fn zed = { ... } names a set of functions` |
| 3 | imports | files | `import std.fmt.{noZed};` | `std.fmt has no noZed` |
| 3 | declarations | files | `var zed = 1; var zed = 2;` | `zed redeclared in this package` |
| 5 | constants | files | `const zed = 1; const zed = 2;` | `zed redeclared in this package` |
| 6 | aliases | names | `type Zed = NoZed;` | `undefined: NoZed` |
| 7 | aliases made of themselves | names | `type Zed = Zed \| f64;` | `invalid recursive type Zed: an alias` |
| 8 | the other types | names | `struct Zed { a: NoZed }` | `undefined: NoZed` |
| 9 | types that contain themselves | names | `struct Zed { a: Zed }` | `invalid recursive type Zed` |
| 10 | heads of `impl` blocks | files | `impl NoZed { fn f(self) {} }` | `undefined: NoZed` |
| 11 | `impl I for T` | files | `struct Zed {} interface Zeds { fn f(self); } impl Zeds for Zed {}` | `sample.Zed does not implement sample.Zeds` |
| 12 | signatures | names | `fn zed(a: NoZed) {}` | `undefined: NoZed` |
| 13 | `fn init` | files | `fn init() { noZed; }` | `undefined: noZed` |
| 14 | values without a name | files | `var _ = noZed;` | `undefined: noZed` |
| 15 | default methods | names | `interface Zed { fn f(self) { noZed; } }` | `undefined: noZed` |
| 16 | static functions | files | `struct Zed {} impl Zed { fn new() Self { noZed } }` | `undefined: noZed` |
| 16 | extension methods | files | `impl int { fn zed(self) { noZed; } }` | `undefined: noZed` |
| 17 | methods | files | `struct Zed {} impl Zed { fn f(self) { noZed; } }` | `undefined: noZed` |
| 18 | bodies of functions | names | `fn zed() { noZed; }` | `undefined: noZed` |
| 18 | values of variables | names | `var zed = noZed;` | `undefined: noZed` |
| 18 | defaults of fields | names | `struct zed { a: int = noZed }` | `undefined: noZed` |
| 19 | instances without end | found | `fn zed<T any>(x: T) { zed([x]); }` | `instances without end` |
| 20 | late questions | found | `struct Zed {} impl Zed { pub fn String(self) string { "" } }` | `String is not the method` |
| 21 | functions for C | files | `import std.c; export fn zed() string { "" }` | `export fn zed returns string` |
| 22 | structs for C | files | `extern struct Zed { a: string }` | `extern struct Zed: field a` |
| 23 | `@linkname` | files | `@linkname("zed") fn zed();` | `@linkname is for a file` |

*Found* is the order in which earlier steps came to the thing. The questions of steps 21 and 22 are [with the foreign code](../errors/foreign.md#what-the-checker-asks), in the order in which they are asked of one function. The rows of one number are one walk: in step 3 the imports of a file come before its declarations, and both before the next file.

In a program that people write, two messages hardly ever have one place. So why does the order matter? For four reasons, and the table is a test of the third:

- A step can only use what is there already.
- A step that finds a mistake repairs it, and so decides what the later ones say.
- Messages of one place are few but do occur, and whoever compares two compilers line for line meets them.
- What the back end gets is in some of these orders too. The names of a package are written in the order of the names.

## Why this order

**Names before types, types before bodies.** `area` may stand above `Shape`. When its signature is worked out, `Shape` must be known to be a type, and to be known it only has to be entered. When its body is looked at, `Circle` must be known to have an `r`, so the type has to be worked out. Each of the three walks needs what the one before it has done for all files.

**[[Aliases => alias]] before the other types.** `type Pair<T> = (T, T);` is only another way to write a tuple. A struct with a field of the type `Pair<int>` needs to know at once what is behind it, and how many parameters it has. The other types can be used while they are still empty, for they are records that are filled later, and nobody looks into them in these steps. An alias is looked into wherever it is used.

**Constants after all other names.** The word `const` covers two things. `const Max = 8;` is a number for the compiler, and `const None = errors.new("none");` is a variable that is set at the start and never changed. Which of the two a declaration is depends on its value. `const A = f(1);` is the second if `f` is a function, and the first if `f` is a type: `const A = u8(1);`. So the checker has to know every other name before it can enter a constant as the one or the other. [[2.7]] has the rule.

**Cycles directly after the types.** `struct S { s: S }` has no size, and a program that asks for its size, or goes through what it contains, never ends. All later steps do such things. So the cycles are found and broken before anybody else looks: the field becomes [invalid](#one-mistake-one-message), and there is no cycle any more.

**`impl` after the types.** The methods of a type are added to its record, and each is compared with the fields: beside a `pub` field `side` there may be no method `Side`, since [both would have one name](../ref/carriers.md#how-a-name-is-spelled) for the linker. So the fields have to be there. Step 11 comes after all of step 10, since the methods of one type may be in several blocks and files. Step 12 could as well stand before both: what a signature asks about the methods of a type is [a late question](#some-questions-are-late).

### Some questions are late

`Map<K, int>` asks whether two values of `K` can be compared, and if `K` is a struct, the answer depends on its fields. They may not be known when the map is met, in step 8 or even in step 6. The checker does not try to be clever about it. It puts the question on a list, and goes on as if the answer were yes. Step 20 goes through the list. These are all questions that wait:

{{check package-late}}
| The question | A file for which the answer is bad | What is said | It is put |
| --- | --- | --- | --- |
| can the key of a map be compared? | `fn f(m: Map<K, int>) {} struct K { a: List<int> }` | `cannot be a map's key` | wherever a type `Map<K, V>` is read |
| do type arguments satisfy the constraints? | `fn f(b: Box<S>) {} struct Box<T comparable> {} struct S { a: List<int> }` | `is not comparable` | wherever type arguments are given |
| is an array too large for the machine? | `fn f(a: Array<S, 4611686018427387904>) {} struct S { a: i64 }` | `is larger than the address space` | wherever a type `Array<T, N>` is read |
| is a struct that has arrays too large? | `struct S { a: Array<i64, 100000000000000>, b: Array<i64, 100000000000000> }` | `struct S is larger than the address space` | step 8, when the fields of the struct are known |
| has a type with a method `String` one named `string` too? | `struct S {} impl S { pub fn String(self) string { "" } }` | `String is not the method fmt and ${} call` | step 10, when the method is added |

Each question remembers the file that it was asked for, because a message needs it. The last is asked of a few names more, such as `Error`: of each method that the library looks for in a value.

*Read* is in the step that reads the type as it is written: for a field that is step 8, for the parameters of a method step 10, for those of a function step 12, and inside of functions step 13 or later.

### What waits for the bodies

**Endless [[instances]].** `fn f<T any>(x: T) { f([x]); }` would need an `f` for `int`, one for `List<int>`, one for `List<List<int>>`. While the bodies are looked at, the checker notes which [[type parameter]] is given to which other. Only when every body has been seen is the picture whole. [[2.8]] has the search.

**Cycles of values,** and only when all is well. Step 24 follows each variable's value through the functions that it calls, by the tables that the bodies have filled. If there was a mistake, the tables have holes, and the search could find a cycle that is none, or miss one. So the checker does not ask. The user mends the first mistakes, and is told of the cycle in the next run.

### What does not wait for its turn

One thing breaks the neat order. `var a = b; var b = 1;` needs the type of `b` to give one to `a`. The checker does not sort the variables first. When it meets the name of a variable or a constant of the package whose type is not known, it leaves what it is doing, works out that value, and comes back. It remembers for each one that this was done, so step 18 does not do it again. The place, the scope and the function that it was in are kept aside meanwhile, and put back. A variable that is met while its own value is being worked out gets no type there: that is a cycle, which step 24 may report.

In the same way step 8 works out `B` first when it comes to `type A B;`. If both `B` and another type are interfaces with default methods, step 15 goes by this order too, and not by the names alone.

## One mistake, one message

`fn f(a: NoSuch) { g(a + 1); }` has one mistake, and could give three messages: there is no `NoSuch`, `a` cannot be added to, and `g` wants something else. A checker that reports all three is no help. The rule is:

> Whoever finds a mistake says so, and gives what is wrong the type `Invalid`. Whoever meets a value of the type `Invalid` says nothing, and gives its own result this type too.

`Invalid` is one record, a [[basic type => 2.1]] that is in no program. It fits everywhere, so no test of it fails. The rule is simple, and each function of the checker has to keep it. The compiler has places where one forgot, such as a field or a method of an invalid value:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `fn g(n: int) {} fn f(a: NoSuch) { g(a + 1); }` | `a.gl:1:25: undefined: NoSuch` |
| `kit` | `fn f(a: NoSuch) { a.b; }` | `a.gl:1:9: undefined: NoSuch` `a.gl:1:21: a.b undefined (type invalid type has no field or method b)` |

The second is a mistake of the compiler. A rebuild should be silent there.

The rule covers the tree too. The parser has reported a missing expression, so whoever finds [that a part is not there](../tree/views.md#how-a-part-is-found) says nothing.

Some pieces of a program are looked at twice, a pattern once as a pattern and once as a type. They would be reported twice. The functions for such pieces use another way to say something, which is silent if the *last* message has the same place and the same text. It looks at no earlier one. The pieces are the types and values that an arm of a `match` is tested with, type arguments against their constraints, a number that is too large, and a `nil` without a type.

```pseudo | The two ways to say something of a node of the file f.
say(f, node, text):
    append (the place of node in f, text)
        to said

sayOnce(f, node, text):
    p <- the place of node in f
    if said is empty, or its last entry
            has another place than p or
            another text:
        append (p, text) to said
```

Three things more keep a message out of the list:

- `N is a reserved word, and cannot name a variable, ...` is left out if any *error* has the same place, however long ago it was said.
- `N is deprecated: ...` is left out if another warning of this sort has the same place.
- Some expressions are looked at only to learn their type, before their turn. What is said meanwhile is taken off the list again.

The place is the file's name, the line and the column of the node's first byte. Lines and columns count from 1, and a column counts bytes. [The way from an offset to a column](../errors/foreign.md#back-to-the-column) goes through what the rewriting of foreign code has added.

## What a message is

{{check fields compiler/lib/check/check.gl Diagnostic}}
| Field | Type | What it means |
| --- | --- | --- |
| `pos` | `types.Pos` | the place. A message about the whole package has an empty one, and it is printed as `-` |
| `msg` | `string` | the text |
| `warning` | `bool` | the package compiles all the same |
| `deprecated` | `bool = false` | it is about the use of a deprecated name. An editor strikes the name out |
| `ownOnly` | `bool = false` | only who may change this package can do something about it. [The compiler leaves it out](../tree/front.md#what-is-printed) for a package that belongs to somebody else |

Everything is an error but these six. The list is complete:

{{check package-flags}}
| A file | What is said | Marks |
| --- | --- | --- |
| `import std.unsafe; fn f() { unsafe { val x = 1; _ = x; } }` | `unsafe block with nothing unsafe in it` | `warning` |
| `import std.fmt; fn f() { val fmt = 1; _ = fmt; }` | `fmt hides package std.fmt` | `warning` |
| `struct S {} impl S { pub fn String(self) string { "" } }` | `String is not the method fmt and ${} call: that is string` | `warning` |
| `import std.iter; fn f(q: iter.Seq<int>) { _ = q; }` | `iter.Seq is deprecated: use Iterator<V>` | `warning`, `deprecated` |
| `pub fn len() {}` | `len is the predeclared function inside this package` | `warning`, `ownOnly` |
| `pub struct max {}` | `max is the predeclared function in this package's expressions` | `warning`, `ownOnly` |

The second and the last two are said only of files outside of Gloss's own tree. There a local name such as `src` hides a package in many places, and nobody wants to read of it.

No message stops the checker, and there is no limit on their number.

### Sorted, and on one line

```pseudo | Step 26. The sort is stable: two entries that are equal by this order stay as they were.
sort said, by
    first: the file's name, byte by byte
    then: the line
    then: the column
for each entry of said:
    if its text has a line feed in it:
        cut the text at white space, and
            join the pieces with one
            space between each two
```

White space is here what has Unicode's property `White_Space`, and that is more than the six bytes that [the lexer](../lexer-loop.md) knows: also U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F and U+3000.

An entry without a place has the empty name and the line 0, and so comes first. A text gets a line feed in it when it quotes a piece of the program that goes over several lines. Then each run of white space becomes one space, also the runs that were in no line's end:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `fn g(a: int) string { "" }\nfn f() int { g(\n    1  +  2) }` | `a.gl:2:14: cannot use g( 1 + 2) (value of type string) as int value in return statement` |

## What the compiler does wrong

**A warning hides a cycle.** Step 24 asks whether *anything* was said, and a warning is something. This program is wrong, and the compiler finds it only when the method with the capital letter is taken away:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `var a: int = f(); fn f() int { a }` | `a.gl:1:5: initialization cycle: the value of a uses a itself, which is not set until it has its value: give it that value in fn init()` |
| `kit` | `var a: int = f(); fn f() int { a } struct S {} impl S { pub fn String(self) string { "" } }` | `a.gl:1:64: warning: String is not the method fmt and ${} call: that is string (a method is found by the name it is declared with)` |

The second package is compiled, and `a` is 0. A rebuild should ask whether there was an *error*.

**`main` may have parameters.** Step 25 asks only whether there is a function of this name:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `main` | `var main = 1;` | `a.gl:1:1: function main is undeclared in the main package` |
| `main` | `fn main(a: int) int { a }` | accepted |

Nobody gives `main` an argument, and it finds in `a` whatever was in the register. A rebuild should refuse parameters and results, as is done for `fn init`.

**A function called `_` is not looked at.** `_` declares nothing, and `enter` keeps only variables and constants of this name. A function, a struct or an alias with it is parsed, and forgotten:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `fn _() { noSuch; } struct _ { a: NoSuch }` | accepted |
| `kit` | `var _: NoSuch = 1;` | `a.gl:1:8: undefined: NoSuch` |

A rebuild should refuse the name for all but variables and constants.

## Cost

Each step is a walk over the names or over the files. None goes back to the start, so the time grows with the size of the package, but for the search for cycles. The steps through the names sort them each time. It would be enough to do that once, after step 5.

A large package could look at its bodies side by side. After step 12 nothing that several bodies read is changed any more, except by the values that [do not wait for their turn](#what-does-not-wait-for-its-turn). The compiler does not do it. It runs once for each package, and the [[build => B.4]] runs many compilers at once.

## What to leave out at first

- The older forms of step 1. Nobody has written such code since the end of 2026.
- Steps 4 and 21 to 23, and all warnings.
- The late questions, if you trust the programs that you compile. They only refuse.
- Step 19 can *not* be left out without a limit in its place: a later stage would not come to an end.

You cannot leave out step 7 or 9, for the same reason. If you leave out step 24, a wrong program starts with a 0 where it should have been refused.

## How to test your own

**The messages.** `compiler/tests` in the tree has more than a hundred programs that are wrong, with names that end in `_err.gl`. In each a comment on the line of a mistake has a part of the message after the word `ERROR`. Your checker has to say something on each of these lines, and nothing on any other. The real one says it when it is called by hand:

```run | The files are named in the other order, and the list is sorted. The messages go to the standard error.
printf 'fn main() { x; }\n' >b.gl
printf 'fn f() int { "a" }\n' >a.gl
"$T/glossc" -p main b.gl a.gl 2>&1 || true
```

**The order.** Put two files with the same *name* in two directories, and make a mistake of another step in each, at the same line and column. Give both to your checker under that one name. What comes first was found first. The table above has a mistake for each step, and [the reference page](../ref/check-steps.md#messages-by-step) has the step of every other message.

**Broken trees.** Give the checker files in which a token is left out, doubled or exchanged. It has to come to an end, and it must say nothing where only the parser is to blame.
