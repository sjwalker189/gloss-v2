title: Checking a package, step by step
tab: Steps of checking
chapter: 2.6
place: 1
need: Required. The step for older forms, the questions about C and the warnings can be left out at first.
search: The order in which the Gloss checker goes through a package. It gives what comes in and what goes out, what the order of the files decides, the steps as pseudocode, how names are entered, why the steps stand so, and which questions wait until the types are known.

{{check package-says}}
| Package | Files | All that is said, in this order |
| --- | --- | --- |
| `main` | `b.gl`: `fn main() { show(area(2.0)); }\n@inlined\nfn show(a: f64) {}` `a.gl`: `fn area(r: f64) Real { 3.14 * r * r }\nfn half(a: f64) f64 { a / two }` | `a.gl:1:17: undefined: Real` `a.gl:2:27: undefined: two` `b.gl:2:1: unknown attribute @inlined` |

Two files with three mistakes, and all three are reported in one run. They were found in another order than they are shown. `@inlined` was first, for an attribute can be judged by looking at one file. `Real` came next: all names of the package had to be known, and the message says that there is none. Last came `two`, inside a function, when the types of all functions were known.

A package is checked as a whole. Its files see one another's names without any import, and a function may call one that stands below it or in another file. So no single walk from the first line to the last can do it. The checker goes over the package many times. Each time it asks one sort of question, and may use the answers to all the earlier ones.

This page has the list of these steps and their order. What happens inside most of them is told in the chapters up to [[2.18]]. [The next page](messages.md) is about the messages, and [the one after it](attributes.md) has the first step whole, which asks each file by itself.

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
    say which other names of imports hide
        a declaration of the package, by
        files
    say which declarations have the name
        that a pub function beside a type
        is given for the linker, by names
    -- 6 to 12: what the declarations are
    work out each alias, by names
    say which aliases are made of
        themselves
    work out each other type, by names,
        and those called "_"
    look for types that contain
        themselves, by names
    look at the head of each impl block,
        and enter its methods with their
        signatures, by files
    for each impl I for T, by files:
        add I's default methods to T, and
            test that T has all of I
    test that no method that extends a
        type has a name of the type's own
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
    say which types that have been written
        are constraints, in the order in
        which they were read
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
        put it, with f, on the list of
            nameless ones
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

The two questions at the end of step 5 are asked when all names are entered, and [the page on order](../resolve/order.md) has them.

So a constant that is `pub` and has a small letter is told of it in step 3, before it is entered in step 5. In the list of nameless declarations the constants `_` come last. Step 8 works out the types in it after all others, and step 14 looks at the rest.

The bodies have an order of their own, and it is not the one a reader would guess:

```pseudo | Steps 13 to 18.
bodies():
    -- 13
    for each fn init, by files:
        its signature, and its body
    -- 14
    for each var _ = v and fn _, by files,
            and then each const _ = v, by
            files:
        its type, and the value v or the
            body
    for each struct _, by files:
        the default values of its fields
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

## Where the order shows

The messages are sorted at the end, so the order of the steps cannot be seen in them, with one exception. Messages of *one* place stay in the order in which they were found. [A table on the reference page](../ref/check-steps.md#a-mistake-for-each-step) has a mistake for each step, and proves the order by this exception.

In a program that people write, two messages hardly ever have one place. So why does the order matter? For four reasons:

- A step can only use what is there already.
- A step that finds a mistake repairs it, and so decides what the later ones say.
- Messages of one place are few but do occur, and whoever compares two compilers line for line meets them.
- What the back end gets is in some of these orders too. The names of a package are written in the order of the names.

## Why this order

**Names before types, types before bodies.** `area` may stand above `Shape`. When its signature is worked out, `Shape` must be known to be a type, and to be known it only has to be entered. When its body is looked at, `Circle` must be known to have an `r`, so the type has to be worked out. Each of the three walks needs what the one before it has done for all files.

**[[Aliases => alias]] before the other types.** `type Pair<T> = (T, T);` is only another way to write a tuple. A struct with a field of the type `Pair<int>` needs to know at once what is behind it, and how many parameters it has. The other types can be used while they are still empty, for they are records that are filled later, and nobody looks into them in these steps. An alias is looked into wherever it is used.

**Constants after all other names.** The word `const` covers two things. `const Max = 8;` is a number for the compiler, and `const None = errors.new("none");` is a variable that is set at the start and never changed. Which of the two a declaration is depends on its value. `const A = f(1);` is the second if `f` is a function, and the first if `f` is a type: `const A = u8(1);`. So the checker has to know every other name before it can enter a constant as the one or the other. [[2.7]] has the rule.

**Cycles directly after the types.** `struct S { s: S }` has no size, and a program that asks for its size, or goes through what it contains, never ends. All later steps do such things. So the cycles are found and broken before anybody else looks: the field becomes [invalid](messages.md), and there is no cycle any more.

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

In the same way step 8 works out `B` first when it comes to `type A B;`. If both `B` and another type are interfaces with default methods, step 15 goes by this order too, and not by the names alone. Of any other type that is named, only [what others have to know](../resolve/order.md#a-type-that-is-needed-early) is worked out before its turn, in step 6 as in step 8: its type parameters, and what an alias stands for. An alias that is made of itself is found, and cut, as soon as it has been read. Step 7 only says it.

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

**The order.** Put two files with the same *name* in two directories, and make a mistake of another step in each, at the same line and column. Give both to your checker under that one name. What comes first was found first. [The reference page](../ref/check-steps.md) has a mistake for each step, and the step of every other message.

**Broken trees.** Give the checker files in which a token is left out, doubled or exchanged. It has to come to an end, and it must say nothing where only the parser is to blame.
