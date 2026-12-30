title: The text of a type
tab: Types as text
chapter: 2.1
place: 3
need: Required. Messages and tests need the text of a type, and so does the test whether a match has an arm for each member of a union.
search: How the Gloss checker writes a type as text, in messages and wherever two types are compared by their texts. The rule for each of the sixteen kinds as pseudocode, a table of examples in two packages, what two different types can have the same text, and how to test a type model against the compiler.

{{check types-prints}}
| Written | In a program | In the package `kit` |
| --- | --- | --- |
| `Point` | `Point` | `kit.Point` |
| `?Point` | `Option<Point>` | `Option<kit.Point>` |
| `List<?*Node>` | `List<Option<*Node>>` | `List<Option<*kit.Node>>` |
| `Id` | `Id` | `kit.Id` |
| `time.Duration` | `time.Duration` | `time.Duration` |
| `byte` | `u8` | `u8` |
| `void` | `struct {}` | `struct {}` |

A type error names two types: "cannot use w (variable of type string) as f64 value". The words come from the records, and not from the program, for the types may not stand in the program at all. Three uses need them:

- **messages**, nearly all of them,
- **`match` on a union**: whether every member has an arm is found by [comparing texts](#two-types-with-one-text), so the text is a part of what the language accepts,
- **tests**, yours above all: two checkers can be compared by what they print.

So a rebuild has to print types as the compiler does, to the letter.

## The rule for each kind

```pseudo | The text of the type t. Between two items of a list stands what is given in brackets, and nothing before the first or after the last.
text(t):
    Basic: t.name
    Pointer: "*" text(t.elem)
    Slice: "List<" text(t.elem) ">"
    Array: "Array<" text(t.elem) ", "
           length(t) ">"
    MapType: "Map<" text(t.key) ", "
             text(t.elem) ">"
    Chan: "chan ", or "chan<- " for
          SendOnly, or "<-chan " for
          RecvOnly; then text(t.elem)
    Signature: "fn" head(t)
    Tuple: "(" the texts [", "] ")"
    Struct: "struct {}" without fields,
            else "struct { " for each
            field name ": " text ["; "]
            " }"
    Enum: "enum { " the names of the
          variants ["; "] " }"
    Union: the texts of the members, and
           at the end "nil" if hasNil,
           [" | "]
    Interface: see below
    Named, Alias: see below
    TypeParam: t.obj.name
    ConstArg: the number in decimal; for
              a bool "false" if it is 0,
              else "true"

length(t):
    if lenOf is there: its name
    if len < 0: "_"
    else: len in decimal
```

{{check types-prints}}
| Written | Its text |
| --- | --- |
| `Array<int, 3>` | `Array<int, 3>` |
| `Array<T, N>` | `Array<T, N>` |
| `Map<string, ()>` | `Map<string, ()>` |
| `(int, string)` | `(int, string)` |
| `(int,)` | `(int)` |
| `nil \| int \| string` | `int \| string \| nil` |
| `struct { a: int, b: List<int> }` | `struct { a: int; b: List<int> }` |

An enum's text has the names of its variants without their fields. One sees it rarely, because an enum always has a name of its own in front.

### Functions

```pseudo | What follows the word fn. The same follows the name of a method in the text of an interface.
head(t):
    if t has tparams:
        "<" their names [", "] ">"
    "("
    for each parameter p [", "]:
        if p.name is not empty:
            p.name ": "
        if p is the last, t is variadic,
                and p's type is a Slice:
            "..." text(p.typ.elem)
        else:
            text(p.typ)
    ")"
    if there is one result:
        " " its text
    if there are more:
        " (" their texts [", "] ")"
```

{{check types-prints}}
| Written | Its text |
| --- | --- |
| `fn()` | `fn()` |
| `fn(int, string) bool` | `fn(int, string) bool` |
| `fn(n: int, _: string)` | `fn(n: int, _: string)` |
| `fn(string, ...List<int>) (int, bool)` | `fn(string, ...List<int>) (int, bool)` |
| `fn(int) (n: int, ok: bool)` | `fn(int) (int, bool)` |
| `fn(fn(T) bool) T` | `fn(fn(T) bool) T` |

The parameters keep the names that they are declared with, `_` too, and the results lose theirs. Neither the constraints of the type parameters nor default values are shown, and the receiver of a method is not either. The names of parameters are only shown: `fn(a: int)` and `fn(b: int)` are the same type.

### Interfaces

An interface without methods, without embedded interfaces and without terms is `any`, or `comparable` if it has that mark. Every other is `interface { `, then its parts with `; ` between them, then ` }`. The parts are, in this order:

1. for each method its name and the `head` of its signature,
2. the text of each embedded interface,
3. if there are terms, one part with all of them, ` | ` between them, and a `~` before a type whose mark `tilde` is set.

If an interface with parts has the mark `comparable`, the text does not say so.

{{check types-prints}}
| Written | Its text |
| --- | --- |
| `any` | `any` |
| `interface {}` | `any` |
| `interface { fn area(self) f64 }` | `interface { area() f64 }` |
| `interface { fn put(self, xs: ...int); fn end(self) }` | `interface { put(xs: ...int); end() }` |

### Names

```pseudo | The text of a Named or an Alias.
name(t):
    s <- t.obj.name
    p <- t.obj.pkg
    if p is there, and p.name is neither
            empty nor "main", and p.path
            is neither gloss/prelude
            nor internal/core:
        s <- p.name "." s
    if t is a Named:
        if t has targs:
            s "<" their texts [", "] ">"
        else if t has tparams:
            s "<" their names [", "] ">"
    return s
```

A package is shown by its [name](objects.md#packages), and not by the path that is imported. The types of the prelude and of the package below it look as a program writes them: `Option<int>`. The package `main` cannot be imported, so nothing else can be meant by a bare name. In every other package its own types have the package in front, as the third column of the first table shows. A type that a function declares looks like one of the package.

An alias has its name and no parameters. It is met only in one that has none, because [an alias with arguments is replaced at once](named.md#aliases).

The names stop the recursion. The text of `Node` is the word `Node`, whatever is in it. So the text of a type ends, although the type may contain itself.

## Messages leave the package out

In a package `kit` a message like "no arm for kit.Point" would be odd, as the programmer has written `Point`. So some messages use a second form. It takes the text, and deletes every occurrence of the package's name with a dot after it.

That is wrong. The deletion does not look at where a name begins. If a program, whose package is `main`, has a union with a `domain.X`, then `main.` stands inside that text, and the message says

```text
match typeof(u) is not exhaustive: missing case doX
```

The same can be seen in a package with the name `e`, for the text `time.Duration` has an `e.` in it:

{{check types-finds}}
| Program | Name | What the compiler says |
| --- | --- | --- |
| `package e; import std.time; fn f(u: int \| time.Duration) { match typeof(u) { int => {} } }` | `u` | refused: `missing case timDuration` |

A rebuild should pass the package to `text`, and leave out the prefix there, where the name is known. The texts are otherwise the same.

## Two types with one text

The text is not a name for a type. Different types can have one text:

{{check types-prints}}
| Written | Its text |
| --- | --- |
| `(fn() int) \| string` | `fn() int \| string` |
| `fn() int \| string` | `fn() int \| string` |
| `(int, string)` | `(int, string)` |
| `fn() (int, string)` | `fn() (int, string)` |
| `fn() ((int, string),)` | `fn() (int, string)` |

The first two are a union with a function in it, and a function whose result is a union. No parentheses are added to tell them apart. The last two are a function with two results, and one with a tuple as its only result. Two packages with one name are a third case: `a/time` and `b/time` both print `time.Point`. Two types of one name in two functions are a fourth.

So nothing may take a text for the type itself. Where the checker needs to know whether two types are the same, it [[compares the records => 2.3]]. There is one place where it does not. A `match` on a union has to have an arm for each member, and the checker makes the text of each arm's type and looks for the text of each member among them. That goes wrong only for two members with one text, which hardly happens. A rebuild can compare types there and be right always.

## How to test your own

Compare texts. The compiler prints any type if you make it complain. Declare a parameter of the type and return it as something else:

{{check diagnostics}}
| Program | What the compiler says |
| --- | --- |
| `struct P {} fn f(x: ?List<P>) int { x }` | `cannot use x (variable of type Option<List<sample.P>>) as int value` |

(The site's check calls the package `sample`. In a program it is `main`, and the text is `Option<List<P>>`.)

1. **The tables of this chapter.** Each row was given to the compiler.
2. **The library.** Read the declarations of std, make their types, and print each with its name. A test of the compiler does this with a package checked from its source and with the same package as an importer sees it, and the two lists have to be equal. Once you have [[an importer => 3.4]], do the same.
3. **Made types.** The declarations of std have no arrays with a length of -1 and few channels, and their unions are short. Make types at random from the records, some with a name and in circles, and compare the texts, the underlying types and the methods.

The site's check has the rules of this chapter a second time, over types as lines of data like those of the figures. It compares each type of std, and twenty thousand made ones, with what the compiler's records answer.

{{check tests}}
| Test | What it holds |
| --- | --- |
| `testZZAPIUI` in `compiler/lib/check` | the printed declarations of a package, read from its source and from its export data, are the same |
| `testStd` in `compiler/lib/check` | every package of the library is checked from its source, without a message |
