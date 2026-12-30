title: Less-than or type arguments
tab: The angle question
chapter: 1.6
place: 2
need: Required.
search: How the Gloss parser decides whether a < after a name in an expression compares two values or starts type arguments. It looks ahead to the matching > and at the token behind it. The page has the procedure, the two lists of tokens it uses, traces of it, the cases it decides wrongly, and how to test it.

```decls-scan typeArgsAhead angles | The parser at the `<` behind `a`, marked by the §. It goes through the tokens up to the matching `>`, and then asks what follows. Here a `(` does, so these are type arguments.
f(a §< b, c > (d));
```

`f(a < b, c > (d))` can be read in two ways. One is a call of `f` with one argument, `a<b, c>(d)`, where `b` and `c` are types. The other is a call with two arguments, the comparisons `a < b` and `c > (d)`. Both are correct by the grammar, and they are different trees.

Whoever knows that `a` is a generic function has no doubt. The parser does not know it. It reads one file at a time, before any name has been looked up, and `a` may be declared in another file. So the decision has to come from the tokens alone.

## The rule

A `<` after a name starts type arguments if two things hold:

1. All tokens from there to the matching `>` could stand in a list of types.
2. The token after the `>` is one that can follow a finished value.

The second needs a word. If the angles hold type arguments, then what they belong to is complete at the `>`: `List<int>` in `List<int>()`, or `f<int>` in `g(f<int>, x)`. After it a `(`, a `.`, a `,`, a `)` or a `;` may come. If the `>` compares, an operand comes next, such as a name or a number. A `(`, a `.` and a `{` can do both. There Gloss decides for types.

The question is asked only at a `<` that stands directly after a name. The name may stand alone or behind a dot, `x.map` or `.Some`, it may be a keyword that is used as a name, and a number behind a dot counts as well, `x.0`. In `3 < x` and `f() < x` the `<` can only compare. And the question is only asked in expressions. In [a type](types.md#names), in [a declaration](functions.md#type-parameters) and after the name of a variant in [[a pattern => 1.8]] a `<` never compares, and always opens a list.

## The procedure

These are the steps of [[look-ahead rule 7 => look:7]].

```pseudo | Whether the < at the place lt starts type arguments.
typeArgsAhead(lt):
    typed <- before(lt) is TYPEIDENT
    i <- lt
    angles <- 1
    repeat:
        i <- after(i)
        if i is ( "(" | "[" | "{" ):
            i <- closer(i, typed)
            if i = 0:
                return no
        else if i is "<":
            angles <- angles + 1
        else if i is ( ">" | ">>" ):
            angles <- angles - 1
            if i is ">>":
                angles <- angles - 1
            if angles < 0:
                return no
            if angles = 0:
                return after(i) is
                        AfterTypeArgs
        else if not i is InTypeArgs:
            return no

closer(i, typed):  -- its end, or 0
    if i is "{" and before(i) is
            ( "struct" | "interface" ):
        return closing(i)
    angles <- 0
    repeat:
        i <- after(i)
        if i is ( ")" | "]" | "}" ):
            return i
        if i is ( "(" | "[" | "{" ):
            i <- closer(i, typed)
            if i = 0:
                return 0
        else if i is ( ";" | ":" ):
            angles <- 0
        else if i is "<":
            angles <- angles + 1
        else if i is ( ">" | ">>" ):
            angles <- angles - 1
            if i is ">>":
                angles <- angles - 1
            if angles < 0:
                if not typed:
                    return 0
                angles <- 0
        else if not i is InTypeArgs:
            return 0

closing(i):              -- } for { at i
    depth <- 0
    repeat:
        if i is EOF:
            return 0
        if i is "{":
            depth <- depth + 1
        if i is "}":
            depth <- depth - 1
        if depth = 0:
            return i
        i <- after(i)

before(i):  -- the token before
    repeat:
        i <- i - 1
        if not isTrivia(i):
            return i
```

`angles` counts the angles that are open, the first one included. What stands in round, square or curly brackets is stepped over by `closer`, which has a count of its own: a `>` in there does not end the search. If the first closing bracket comes at the wrong place, as in `(a < b)`, the answer is no.

A `>` inside of brackets for which no `<` is open there is an operator. `Array<int, min(N >> 1, 8)>(xs)` has one, in a constant. But `f(a < g(b >> 1), c > (d))` has one too, and is meant as two comparisons. Here the name before the first `<` decides: with a capital letter it is a type's.

The two lists are sets of the grammar.

**[[rule:InTypeArgs]]** has the tokens that types are made of: names, `.`, `,`, `*`, `?`, `??`, `~`, `|`, `...`, `fn`, `interface`, `struct`, `nil`, `unsafe` and `<-`. Then it has those of constants: `Int` and `Char` literals, `true`, `false`, and the operators `+ - / % <<`. Brackets, angles, `;` and `:` are dealt with before the list is asked.

What is *not* in it decides most cases. `&&`, `||`, `==` and `=` are in no type, so `a < b && c > (d)` is two comparisons. A string is not there either, nor a `Float`.

**[[rule:AfterTypeArgs]]** has the tokens that may follow: `(`, `.`, `?.`, `)`, `]`, `}`, `,`, `;`, `:`, `{`, `=>`, `|>`, and the end of the file.

Three details:

- **`;` and `:`** occur in types only inside of brackets, as in `f<fn(a: int) int>(x)`. Outside of any, they end the search with a no, for they are not in the list.
- **The braces of a struct or an interface** may hold a whole declaration, with words such as `pub` in it. So they are stepped over as a whole. `closing` finds the `}`, counting curly brackets only. Without one the answer is no.
- **`>>` closes two.** If only one is open, `angles` falls below 0, and the answer is no. `>=` and `>>=` are not in the list at all. In a type they can end the arguments, `var x: List<int>= y;`, but in an expression `x = List<int>=y` is read as comparisons.

The procedure only looks. If the answer is yes, [`genericArgs`](types.md#type-arguments) reads the same tokens again from the `<`, and it may still find an error, for the look is not exact: `f<a b>(c)` passes it.

```decls-scan typeArgsAhead angles | The round brackets are stepped over with the `>` in them.
x = f§<fn(a: List<int>) int>(d);
```

```decls-scan typeArgsAhead angles | A comparison. The search ends at the first token that no type has.
x = a §< b && c > (d);
```

## What becomes of it

If the answer is yes, the tree depends on the name in front. If it starts with a capital letter, and nothing but names and dots stands before it in the operand, the whole is a type that stands as a value: a `TypeExpr` with a `NameType` in it, as `List<int>` in `List<int>()` and `a.List<int>` in `a.List<int>()`. After any other name, and in `f().List<int>`, it is an `InstantiateExpr`, with the node of what stands before the `<` and the `GenericArgList` as its children. [[1.7]] has the procedures that ask the question, and says what they do before and after it.

{{check grammar-reads}}
| Input | Read as | A node that shows it |
| --- | --- | --- |
| `f(a < b, c > (d))` | one argument, a call with type arguments | `InstantiateExpr` |
| `f(a < b, c > d)` | two comparisons, for a name follows the `>` | `BinaryExpr` |
| `List<List<int>>()` | types, where one token closes both lists | `TypeExpr` |
| `f(p.0 < b, c > (d))` | type arguments, after a number behind a dot | `InstantiateExpr` |
| `f(g() < b, c > (d))` | two comparisons, for no name stands before the `<` | `BinaryExpr` |
| `f(g().B < b, c > (d))` | type arguments, but no type, for a call stands before the name | `InstantiateExpr` |
| `sum<int>` | type arguments, with the end of the file or a `;` after them | `InstantiateExpr` |
| `a < b > c` | comparisons, which the checker refuses | `BinaryExpr` |

## When the answer is not what was meant

The rule can be wrong, and always in the same direction. Whoever means two comparisons, with a `(`, a `.` or a `{` after the `>`, gets type arguments:

```gloss-part
g(a < b, c > (d + 1))     // read as a<b, c>(d + 1)
g((a < b), c > (d + 1))   // two comparisons
```

The parentheses around the first comparison put a `)` in front of the `,`. That `)` has no opening after the `<`, and it is not in the list, so the answer is no.

A program that means this by accident does not compile to something else in silence. `a` would have to be generic, and `b` and `c` types. The checker reports that they are not.

In the Gloss tree the question is asked {{m decls.angles}} times. In {{m decls.opens}} of them the answer is yes, and in {{m decls.compares}} it is no.

{{check decls-answers typeArgsAhead}}
| Input | Type arguments? | Why |
| --- | --- | --- |
| `x = List§<int>();` | yes | |
| `x = Map§<string, List<int>>();` | yes | the `>>` closes two |
| `f(a §< b, c > (d));` | yes | a `(` after the `>` |
| `f(a §< b, c > d);` | no | a name after it |
| `f((a §< b), c > (d));` | no | the `)` comes too early |
| `x = a §< b \|\| c > (d);` | no | no type has a `\|\|` |
| `x = f§<Array<u8, N * 2>>(d);` | yes | a constant among them |
| `x = f§<int>>(d);` | no | a `>>` with one angle open |
| `x = f§<(int>)(d);` | no | the `>` is in parentheses, and no `<` is |
| `x = A§<g(a >> 1)>(d);` | yes | the same with a capital letter: an operator |
| `f(a §< g(b >> 1), c > (d));` | no | without one: two comparisons |
| `f(a §< g(List<int>), c > (d));` | yes | the `<` in the brackets has its `>` |
| `x = f§<struct { pub a: int; b: T }>(d);` | yes | the braces are stepped over, with the `pub` |
| `x = f§<{ pub }>(d);` | no | these are no struct's |
| `x = f§<fn(a: int) int>(d);` | yes | the `:` is in brackets |
| `x = f§<a: int>(d);` | no | this one is not |
| `x = f§<>(d);` | yes | nothing is in them |
| `x = a §< b;` | no | no `>` comes before the `;` |
| `x = a §< b` | no | nor before the end of the file |
| `x = f§<"s">(d);` | no | a string is in no list |
| `x = f§<a b>(d);` | yes | not a list of types, but that is found later |

## What it costs

The look goes through each token once. In the Gloss tree it takes {{m decls.walk}} turns of the loop on average, and {{m decls.longest}} in the longest case. For a comparison it is {{m decls.less}} on average. It ends at a `;` in {{m decls.atsemi}} of 100 cases, and in nearly all others at a token that no type has, such as `=`, `&&`, `||` or `return`.

In the worst case the time grows with the square of the length. In a call with many comparisons as its arguments, `f(a < b, a < b, a < b)` and so on, every `<` looks to the end of the list. Nobody writes such a call by hand, but a program may, and somebody who wants to stop your compiler will. The compiler has a remedy. One look passes every `<` that a later look would begin at, and can answer for them all: it keeps a stack of the `<` and the brackets that are open. A `>` gives the answer for the `<` on top, and a closing bracket, a `;` or the end of the search says no for those that are still open. If a look was longer than 200 tokens, the parser keeps these answers and does not look again. A call with 40,000 comparisons, which once took 7.5 seconds, is parsed in 0.02.

## Other ways

- **Ask what the name is.** C does so for its casts, and needs the declarations before their uses. Gloss lets a function use another that is declared below it or in another file.
- **Try both.** The parser could read type arguments, and go back if that fails. It would need to undo nodes and cuts. The look costs less, and has no effect if the answer is no.
- **Another sign.** Go writes `f[int](x)`, where the brackets could be an index. It then gives both readings one node, and the checker decides. Rust wants `f::<int>(x)` in an expression, so that nothing has to be decided, and the programmer writes two signs more.

## How to test your own

Test types by themselves first. Take each type that stands in the files of the Gloss tree, and compare the trees as [for declarations](members.md#how-to-test-your-own). The types are in the bodies of functions as well.

For the question of the `<`, the compiler's tree has the right answers. Print it with `gloss run ./grammar -tree FILE`. A `<` that starts type arguments is there as `LAngle "<"`, and one that compares as `Lt "<"`. Ask your procedure at every `<` that follows a name in an expression, and compare. The files alone do not test much: of the {{m decls.compares}} comparisons in them, only {{m decls.atangle}} come to a `>` that decides. So make inputs too. Put `x = f <` in front of one to five tokens of the kinds on this page, then a `>`, `>>` or `>=`, and then one token of any kind. About one of nine should open type arguments. The kind of the `<` in the compiler's tree is the answer even if the rest of the text is an error.

The site's check asks the procedure above at every such `<` of the tree, and at 60,000 that are made in this way.
