title: The tree as source text
tab: Tree as source text
chapter: 3.16
place: 2
need: Optional. Messages with an expression in them need it, and those of -m. No program is compiled differently without it.
search: How the Gloss back end writes an expression or a statement of its tree as text for a message, such as "x.y + 1 escapes to heap". It gives the form of every operation, how tightly each binds and when parentheses are written, how names, types and constants look, and which nodes are left out.

{{dump inline can inline area | {, switch statement, <nil> | What `-m=2` says of `area`. After `as:` stands the type of the function, and then its tree, written as if it were a program.}}

A message about an expression has to say which one. The place helps, but `r * r` in the message helps more. The text of the source is not at hand: the back end has read only the unit. And the expression may not be from the source at all, but from another function that was inlined here. So the text is made from the tree.

It is meant for people. It is close to the language that the tree is in, which is not quite Gloss: `[]Shape` is a `List<Shape>`, and `*p` stands where Gloss would follow the pointer by itself. Nobody reads it back, so where a full text would be long, a few words stand in its place.

A node is written as a **statement** if its operation has the level *none* in the first table below, and as an expression otherwise.

## When parentheses are needed

`(a + b) * c` is a tree in which the sum is a part of the product. The tree has no parentheses, and the text needs them. Each operation has a number that says how tightly it binds. A part is put in parentheses if it binds less tightly than its place asks for.

{{check nodes-levels}}
| Level | Operations |
| --: | --- |
| none | `OAS` `OAS2` `OAS2DOTTYPE` `OAS2FUNC` `OAS2MAPR` `OAS2RECV` `OASOP` `OBLOCK` `OBREAK` `OCASE` `OCONTINUE` `ODCL` `ODEFER` `OFALL` `OFOR` `OGO` `OGOTO` `OIF` `OLABEL` `ORANGE` `ORETURN` `OSELECT` `OSWITCH` |
| 1 | `OOROR` |
| 2 | `OANDAND` |
| 3 | `OSEND` |
| 4 | `OEQ` `ONE` `OLT` `OLE` `OGE` `OGT` |
| 5 | `OADD` `OSUB` `OOR` `OXOR` |
| 6 | `OMUL` `ODIV` `OMOD` `OLSH` `ORSH` `OAND` `OANDNOT` |
| 7 | `OPLUS` `ONOT` `OBITNOT` `ONEG` `OADDR` `ODEREF` `ORECV` |
| 8 | `OAPPEND` `OARRAYLIT` `OBYTES2STR` `OBYTES2STRTMP` `OCALL` `OCALLFUNC` `OCALLINTER` `OCALLMETH` `OCAP` `OCLEAR` `OCLOSE` `OCOMPLIT` `OCONV` `OCONVIFACE` `OCONVNOP` `OCOPY` `ODELETE` `ODOT` `ODOTINTER` `ODOTMETH` `ODOTPTR` `ODOTTYPE` `ODOTTYPE2` `OGETG` `OINDEX` `OINDEXMAP` `OLEN` `OLITERAL` `OMAKE` `OMAKESLICE` `OMAKESLICECOPY` `OMAPLIT` `OMAX` `OMETHEXPR` `OMETHVALUE` `OMIN` `ONAME` `ONEW` `ONIL` `ONONAME` `OPANIC` `OPAREN` `OPRINT` `OPRINTLN` `ORUNES2STR` `ORUNESTR` `OSLICE` `OSLICE2ARR` `OSLICE2ARRPTR` `OSLICE3` `OSLICE3ARR` `OSLICEARR` `OSLICEHEADER` `OSLICELIT` `OSLICESTR` `OSTR2BYTES` `OSTR2BYTESTMP` `OSTR2RUNES` `OSTRINGHEADER` `OSTRUCTLIT` `OTYPE` `OUNSAFEADD` `OUNSAFESLICE` `OUNSAFESLICEDATA` `OUNSAFESTRING` `OUNSAFESTRINGDATA` `OXDOT` |

*None* is below 0: a statement in the place of an operand always gets parentheses. An operation that is in no row has the level 0. There are {{m nodes.zero}}, among them `OADDSTR`, `OCLOSURE` and `OPTRLIT`. A type, `OTYPE`, that is a pointer has the level 7, for its text begins with a `*`.

```pseudo | An expression. least is how tightly it has to bind where it stands: 0 at the top.
expr(n, least):
    while n.op is ADDR, DEREF, CONV,
            CONVNOP or CONVIFACE, and
            n is Implicit:
        n = n.x
    if n is nil: write "<nil>"; return
    own = level of n    -- none is -1
    if least > own:
        write "("
        text(n)
        write ")"
        return
    write the form of n, where
        a part marked < is
            expr(part, own)
        a part marked > is
            expr(part, own + 1)
        any other part is
            text(part)

text(n):
    if n is nil: write "<nil>"
    else if n is a statement:
        write the form of the statement
    else: expr(n, 0)
```

The two marks differ for a part of the same level. For `a - b - c` the left part of the outer `-` is `a - b`. It is marked `<`, so it needs 5, and it has 5. In `a - (b - c)` the right part is marked `>`. It needs 6 and has 5, so it gets its parentheses.

**What the program has not written** is left out: an `&`, a `*` or a conversion with the flag `Implicit` is passed over, and its operand stands there. The *levels* are then those of the operand.

## How an operation is written

{{check nodes-written}}
| Written | Operations |
| --- | --- |
| `+` | `OADD` `OADDSTR` `OPLUS` |
| `-` | `OSUB` `ONEG` |
| `*` | `OMUL` `ODEREF` |
| `/` | `ODIV` |
| `%` | `OMOD` |
| `&` | `OAND` `OADDR` |
| `&^` | `OANDNOT` |
| `\|` | `OOR` |
| `^` | `OXOR` `OBITNOT` |
| `<<` | `OLSH` |
| `>>` | `ORSH` |
| `==` | `OEQ` |
| `!=` | `ONE` |
| `<` | `OLT` |
| `<=` | `OLE` |
| `>` | `OGT` |
| `>=` | `OGE` |
| `&&` | `OANDAND` |
| `\|\|` | `OOROR` |
| `!` | `ONOT` |
| `<-` | `ORECV` `OSEND` |
| `=` | `OAS` `OAS2` |
| `append` | `OAPPEND` |
| `cap` | `OCAP` |
| `clear` | `OCLEAR` |
| `close` | `OCLOSE` |
| `complex` | `OCOMPLEX` |
| `copy` | `OCOPY` |
| `delete` | `ODELETE` |
| `imag` | `OIMAG` |
| `len` | `OLEN` |
| `make` | `OMAKE` |
| `max` | `OMAX` |
| `min` | `OMIN` |
| `new` | `ONEW` |
| `panic` | `OPANIC` |
| `print` | `OPRINT` |
| `println` | `OPRINTLN` |
| `real` | `OREAL` |
| `recover` | `ORECOVER` |
| `unsafe.Add` | `OUNSAFEADD` |
| `unsafe.Slice` | `OUNSAFESLICE` |
| `unsafe.SliceData` | `OUNSAFESLICEDATA` |
| `unsafe.String` | `OUNSAFESTRING` |
| `unsafe.StringData` | `OUNSAFESTRINGDATA` |
| `break` | `OBREAK` |
| `case` | `OCASE` |
| `continue` | `OCONTINUE` |
| `defer` | `ODEFER` |
| `fallthrough` | `OFALL` |
| `for` | `OFOR` |
| `goto` | `OGOTO` |
| `if` | `OIF` |
| `inlmark` | `OINLMARK` |
| `range` | `ORANGE` |
| `return` | `ORETURN` |
| `select` | `OSELECT` |
| `switch` | `OSWITCH` |
| `function call` | `OCALL` |

An operation that is not here is written by its own name without the `O`: `GO`, `SELRECV2`. The word at the beginning of a statement is given by [its form](#the-forms-of-statements), and not by this table.

## Names and types

A **symbol** is written without its package if that is the one that is compiled, or if the name is predeclared. Otherwise the package's name and a dot come first. If the program has imported two packages of that name, a path in double quotes stands there instead, `"a/rand".Int`, or the reader could not tell which is meant. This is where [the dump](dump.md#names-and-types) differs, which always has the package's name. A symbol that is missing is `<S>`, but behind the dot of a field it is `<nil>`.

A **type** follows the same rule, and has no kind before it: `Shape`, `[]Shape`, `io.Writer`. A type that is missing is `<T>`. [[3.13]] has the forms.

## Constants

An `OLITERAL` that has a symbol, a declared constant, is written by it. Otherwise:

1. If the type is `rune` or an untyped rune, and the number is from 0 to `0x10ffff`: the character in single quotes, with the signs of [the dump](dump.md#constants), and `\'` for the quote. A number that is no character, from `0xd800` to `0xdfff`, is written as `'�'`.
2. If the type is the one that a constant of this kind has when nothing else is said, or the untyped one of its kind: the constant as in the dump. These types are `bool`, `string`, `int`, `float64` and `complex128`.
3. Otherwise the type, and the constant in parentheses: `uint8(48)`, `float32(0.5)`.

`rune` here is that type itself, and not `int32`, which is identical to it: a character that comes from a `rune` in the source has the type `int32` after inlining, and is then written `int32(48)`.

## The forms of expressions

In this table a word is the text of the field with that name, and `T` the type of the node. `op` stands for [how the operation is written](#how-an-operation-is-written). A list is written with `, ` between its nodes. The third column says when the form is used: with a flag or a field that is true, or with *no* and a field that is nil or empty. If several rows of an operation fit, take the one with the most conditions, and of two with as many the upper one.

{{check nodes-forms}}
| Operations | Form | When |
| --- | --- | --- |
| `OADDR` `ODEREF` `OCONV` `OCONVNOP` `OCONVIFACE` | `x` | `Implicit`, as [above](#when-parentheses-are-needed) |
| `OADD` `OSUB` `OMUL` `ODIV` `OMOD` `OAND` `OANDNOT` `OOR` `OXOR` `OLSH` `ORSH` `OEQ` `ONE` `OLT` `OLE` `OGT` `OGE` `OANDAND` `OOROR` | `x op y` | *x* is <, *y* is > |
| `OSEND` | `Chan <- value` | *Chan* is <, *value* is > |
| `OADDSTR` | `list` | with ` + ` between, each < |
| `ONEG` | `-x` | *x* is >, and perhaps a space, see below |
| `OPLUS` | `+x` | the same |
| `OBITNOT` | `^x` | the same |
| `ONOT` | `!x` | the same |
| `ORECV` | `<-x` | the same |
| `OADDR` | `&x` | the same |
| `ODEREF` | `*x` | *x* is >. Never a space, `**x` |
| `OPAREN` | `(x)` | |
| `OXDOT` `ODOT` `ODOTPTR` `ODOTINTER` `ODOTMETH` `OMETHVALUE` `OMETHEXPR` | `x.sel` | *x* is <, and `sel` is without a package |
| `ODOTTYPE` `ODOTTYPE2` | `x.(T)` | *x* is < |
| `OINDEX` `OINDEXMAP` | `x[index]` | *x* is < |
| `OSLICE` `OSLICEARR` `OSLICESTR` | `x[low:high]` | *x* is <. A bound that is nil is left out |
| `OSLICE3` `OSLICE3ARR` | `x[low:high:max]` | the same |
| `OCALL` `OCALLFUNC` `OCALLINTER` `OCALLMETH` `OGETG` | `fun(args)` | *fun* is < |
| `OCALL` `OCALLFUNC` `OCALLINTER` `OCALLMETH` `OGETG` | `fun(args...)` | `isDDD`. *fun* is < |
| `OAPPEND` `ODELETE` `OMAKE` `OMAX` `OMIN` `ORECOVER` `OPRINT` `OPRINTLN` | `op(args)` | |
| `OAPPEND` `ODELETE` `OMAKE` `OMAX` `OMIN` `ORECOVER` `OPRINT` `OPRINTLN` | `op(args...)` | `isDDD`. Of these eight only `append` has it in a real tree |
| `OREAL` `OIMAG` `OCAP` `OCLEAR` `OCLOSE` `OLEN` `ONEW` `OPANIC` | `op(x)` | |
| `OCOMPLEX` `OCOPY` `OUNSAFEADD` `OUNSAFESLICE` | `op(x, y)` | |
| `OCONV` `OCONVIFACE` `OCONVNOP` `OBYTES2STR` `OBYTES2STRTMP` `ORUNES2STR` `OSTR2BYTES` `OSTR2BYTESTMP` `OSTR2RUNES` `ORUNESTR` `OSLICE2ARR` `OSLICE2ARRPTR` | `T(x)` | for a type without a name `(T)(x)`, as in `([]uint8)(s)` |
| `OMAKESLICE` `OMAKEMAP` `OMAKECHAN` | `make(T, len, cap)` | |
| `OMAKESLICE` `OMAKEMAP` `OMAKECHAN` | `make(T, len)` | `no cap`. But if a map's or a channel's *len* still has an untyped type, the next form |
| `OMAKESLICE` `OMAKEMAP` `OMAKECHAN` | `make(T)` | `no cap` `no len` |
| `OMAKESLICECOPY` | `makeslicecopy(T, len, cap)` | |
| `OSLICEHEADER` | `sliceheader{ptr,len,cap}` | |
| `OSTRUCTLIT` `OARRAYLIT` `OSLICELIT` `OMAPLIT` `OCOMPLIT` | `... argument` | `Implicit`, with elements or without: the list that a call with any number of arguments makes |
| `OSTRUCTLIT` `OARRAYLIT` `OSLICELIT` `OMAPLIT` `OCOMPLIT` | `T{...}` | |
| `OSTRUCTLIT` `OARRAYLIT` `OSLICELIT` `OMAPLIT` `OCOMPLIT` | `T{}` | `no list` |
| `OPTRLIT` | `&x` | |
| `OKEY` | `key:value` | a part that is nil is left out |
| `OCLOSURE` | `func literal` | |
| `ONIL` | `nil` | |
| `OLINKSYMOFFSET` | `(T)(linksym@0)` | the number is `offset_` |
| `OINLCALL` | `returnVars` | one result. Otherwise `(.` and the results with `; ` between, and `)` |
| `ONAME` | `sel` | the symbol. `_` if its name begins with `~b` |
| `ONONAME` | `sel` | the symbol, whatever its name |
| `OLITERAL` | `sel` | the symbol of a declared constant. Any other is written [as above](#constants) |
| `ODCLFUNC` | `nname` | |
| `OTYPE` | `T` | |

**The space after a sign.** For the six rows from `-x` to `&x`: if the operation of *x* is the same as that of the node, a space follows the sign. So two in a row are `- -x` and not a decrement. This looks at *x* itself, before a sign that is left out is passed over.

Every operation that is in neither of these tables is written as `<node`, a space, how it is written or its own name, and `>`. `<node SELRECV2>` in a message means that somebody has forgotten a form.

## The forms of statements

{{check nodes-forms}}
| Operations | Form | When |
| --- | --- | --- |
| `OAS` | `x = y` | |
| `OAS` | `x := y` | `def` |
| `ODCL` | `var x T` | `T` is the type of *x* |
| `OASOP` | `x *= y` | the operation is *asOp*, [as it is written](#how-an-operation-is-written), and the `=` directly after it |
| `OASOP` | `x--` | `incDec`. `x++` if *asOp* is `OADD` |
| `OAS2` `OAS2FUNC` `OAS2MAPR` `OAS2DOTTYPE` `OAS2RECV` | `lhs = rhs` | |
| `OAS2` `OAS2FUNC` `OAS2MAPR` `OAS2DOTTYPE` `OAS2RECV` | `lhs := rhs` | `def` |
| `OIF` | `if cond { body }` | `no Else` |
| `OIF` | `if cond { body } else { Else }` | |
| `OFOR` `ORANGE` | `for loop` | |
| `OSWITCH` | `switch statement` | |
| `OSELECT` | `select statement` | |
| `OCASE` | `case list: body` | |
| `OCASE` | `default: body` | `no list` |
| `OBLOCK` | `list` | |
| `ORETURN` | `return results` | |
| `OGO` | `go call` | |
| `ODEFER` | `defer call` | |
| `OGOTO` `OBREAK` `OCONTINUE` `OFALL` | `op label` | without a label only *op* |
| `OLABEL` | `label: ` | with the space |

`lhs`, `rhs`, `results` and the `list` of a case are expressions, with `, ` between them. `body`, `Else` and the `list` of a block are statements, with `; `. An empty list is nothing, and the spaces around it stay: `if cond {  }` has two, and `return` without results is `return ` with one at the end. Besides the table:

- `init` is not written, with one exception. If the list of an `OIF` has exactly one statement, and that one has no `init` itself, it stands after the `if`: `if x := f(); cond { body }`. An `init` anywhere else is lost in the text. In the message above, `r := .t2._0` and all else that is in the switch is left out with it.
- A case of a `select` cannot be written, and neither can a field of a composite value by itself. Nothing in the compiler asks for either.

## With the type

Many messages say of an operand what it is and of which type: `x (type int)`. This form is

- the text of the node alone if it has no type;
- `nil` if its type is that of the untyped nil;
- `string value`, the type and a word, for a variable that the compiler has made, one with the flag `AutoTemp`. Its name would say nothing;
- otherwise the text, a space, and `(type T)`.

## Examples

{{nodes-source main before devirtualize-and-inline in running/nodes.gl | The statements of `main`, as the reader has made them. The arguments of `println` are a list that the front end has made, `... argument`, and the dots after it are those of `isDDD`: the list is passed as it is. The `var` of `n` is in the `init` of the assignment, and is lost.}}

{{dump inline can inline scale.func1 in running/nodes.gl | *n += 1, max(most, p.x + p.y) | The function that is given to `each`. The pointer `p` is followed without a sign, for `x` is an `ODOTPTR`. The one of `n` is an `ODEREF`.}}

`<nil>` in the message about `area` is the missing right side of an assignment. The program did not say what `.t1` begins with, and the tree has nil there.

## What can be left out

Everything that no message of yours uses. The compiler's own steps print expressions in the messages of `-m`, which say what was inlined and what escapes. If you want to compare those with the real ones line by line, and [[inlining => 3.25]] and [[escape analysis => 3.31]] are tested in this way, the text has to be the same. For a compiler that prints no such messages the place is enough. The body of a loop, of a `switch` and of a function is left out by the real one too: for a message the words "for loop" are better than thirty lines.

## How to test your own

`gloss build -a -o /dev/null -gcflags=-m=2 main.gl` writes the body of each function that is small enough to be inlined. Its tree is the one that `-W=2` shows before inlining. So one run with both flags gives a tree and its text:

1. Take the lines with `can inline NAME with cost`, and in each what stands after `as:`.
2. Write your tree of the same function in the braces, its statements with `; ` between them, and the type before them. For a function that is `func(int) int`, for a method the receiver comes first: `method(*Point) func() int`.

Functions that are small have few loops and no closures of their own, so the rarer forms do not occur. Test them with nodes made by hand from the tables. Test also a difference as the left and as the right part of another, `!` before a comparison, two signs in a row, a pointer type in a conversion, and an implicit conversion between two operators.

This site's check does this for five packages and the programs of the site, and the tables above are held to the compiler's own.
