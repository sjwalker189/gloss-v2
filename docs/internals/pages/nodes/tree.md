title: The tree of the back end
tab: The back end's tree
chapter: 3.15
place: 1
need: Required. All of part 3 after this page works on this tree, and the way to SSA begins with it.
search: The tree that the back end of the Gloss compiler makes of a function. It says what a node is, which record holds each of the 149 operations, what every node has and what it answers, how a node is made, which nodes may stand in several places, and what the statements are that run before an expression.

{{dump ir area before devirtualize-and-inline :: AS tc(1) # main.gl:11 :: NAME-main.r Class:PAUTO Offset:0 OnStack Used float64 tc(1) # main.gl:11:10 +1 | AS, MUL, LITERAL, NAME | The statement that the first arm of `area` has become: `.t1 = 3.14 * r * r`. Each line is a node, and what is indented below it belongs to it.}}

The front end leaves the back end a file, [[the unit => 3.5]]. It has the functions of the package as rows of codes: here an assignment, then a variable, then a product. A row of codes is good for a file and bad for work. A step that wants to replace `x * 2` by a shift has to find where the operands end. A step that wants to know whether `r` is ever changed has to find every place where `r` stands.

So the back end reads the unit into a **tree** in memory. Each thing that computes or does something is a **node**, and points to the nodes that it is made of. The steps of this part then change the tree: calls are replaced by the bodies of what they call, a loop over a list becomes a loop over a number, a `match` becomes comparisons. [[The last of them => 4.8]] reads the tree of a function once and makes [[SSA]] of it.

This is another tree than [[the one the parser makes => 1.4]], whose [kinds](../ref/node-kinds.md) and [views](../ref/node-views.md) have reference pages of similar names. That one has every comma of the source, and a node for `(r)` that says nothing about its type. This one is small and typed. It has no enums, matches or templates, for the front end has put simpler things in their place. In `area` the enum has become a struct with the fields `_tag`, `_0` and `_1`, and the `match` a switch over `_tag`.

## What comes in and what goes out

- **In:** [[the reader of function bodies => 3.20]] makes a tree for each function of the unit, by the rules of this page. Later steps make more nodes by the same rules.
- **Out:** the same tree, changed in place by each step up to [[the way to SSA => 4.8]]. Nothing of it is written to a file.

The tree of one function is worked on by one step at a time. Steps that run for several functions side by side may read what belongs to all of them, and change nothing of it. What that is stands [below](#nodes-that-stand-in-several-places).

## An operation and a struct

A node has to say what it does, and has to have room for its parts. A sum has two operands, a call has a function and any number of arguments, a `return` has a list. The two questions have two answers.

The **operation** is a number from 1 to 149. `OADD` is `x + y`, `OCALLFUNC` a call of a known function or function value, `ORETURN` a `return`. The text of this chapter and the dumps leave out the `O`. The number 0, `OXXX`, is what a node has before anyone has set it. No finished node has it.

The **struct** is the record in memory. One struct serves many operations if they have the same parts: `BinaryExpr` has the fields `x` and `y`, and may hold 24 of them, from `OADD` to `OCOPY`. So there are {{m nodes.structs}} kinds of record for 149 operations. An operation nearly always has one struct. Three are found in two: `OTYPE` and `OLITERAL` are a `Name` when the type or the constant has a name, and `OCASE` is a `CaseClause` in a switch and a `CommClause` in a select. A fourth, `OADDSTR`, is allowed in a `BinaryExpr`, but whoever makes one makes an `AddStringExpr`.

[The reference page](../ref/tree-operations.md) has all operations with what they mean and the struct of each, and every field of every struct. This chapter does not repeat it.

A program that works on the tree asks for the operation, and then takes the node as the struct that the operation has:

```pseudo | How every step looks at a node.
what is n.op?
    ADD:
        b = n as a BinaryExpr
        ... b.x, b.y ...
    CALLFUNC:
        c = n as a CallExpr
        ... c.fun, each of c.args ...
    any other:
        nothing to do here
```

It does not ask for the struct first. A `BinaryExpr` may be a sum, or `copy(x, y)`, which changes memory, and a step that treats all of them alike is wrong for some.

**An operation may change while the node stays.** Typing makes an `ODOTPTR` of an `OXDOT`, once it knows that the left side is a pointer. The new operation has to be one of those that the struct may hold. `setOp` is the only way to change it, and it stops the compiler if the operation is not one of the struct's. In a language that has no such check, write it: a wrong operation in a record is found, if at all, many steps later, as a field that is read as another.

## What every node has

{{check fields compiler/lib/backend/ir/mini.gl MiniNode}}
| Field | Type | What it holds |
| --- | --- | --- |
| `pos_` | `src.XPos` | [[the place in the source => 3.12]] |
| `op_` | `Op` | the operation, a byte |
| `bits` | `Bitset8` | the state of typing in the lowest two bits, and in the third, of the value 4, whether [[the step walk => 3.34]] has done its work here |
| `esc_` | `u16` | what [[escape analysis]] found |

```layout 12 of=compiler/lib/backend/ir/mini.gl:MiniNode | The twelve bytes that every node begins with.
8 pos_ : two numbers of 32 bits, see [[3.12]]
1 op_
1 bits
2 esc_
```

**The place** is needed for messages, for the lines that a debugger shows, and for what an inlined body belongs to. It is a value of 64 bits, and a node that is made in place of another takes the other's. It may be missing: a type, a constant symbol and `nil` often have none.

**The state of typing** is 0 for a node that has no type yet, 2 while it is being worked out, and 1 when it is finished. 2 is there so that a type that depends on itself is noticed. Most nodes come out of the unit finished, since the front end knows every type. [[Later steps => 3.18]] make nodes with 0 and have them typed. A few operations are often left at 0 for good: `ODCL`, `OLABEL`, `OCASE`, `OKEY`, `OSTRUCTKEY`, `OINLMARK` and `OTYPESW`. They have no value and are only a mark, or a part of the node above them. After the step walk many statements have 0 too, for nobody asks any more. An expression has 1 there, since the maker of SSA relies on its type.

**The mark of walk** is set on calls, switches, selects and on the function of a closure. Walk replaces the parts of a node by simpler ones, and doing it twice to the same node would be wrong. It stops at a node with the mark.

**Escape analysis** writes 1 if a value stays in its function, 2 if it has to be in the heap, 3 for a variable made by the compiler that never leaves. 0 is what a node has before, or that it was not asked about.

## Expressions and statements

A node that has a value is an **expression**. Its struct begins with `MiniExpr`, which begins with the twelve bytes above:

```layout 48 of=compiler/lib/backend/ir/expr.gl:MiniExpr | What every expression begins with.
12 MiniNode
1 flags
3 -
8 typ : [[its type => 3.13]], or nil
24 init : a list of nodes: address, length, capacity
```

A node that only does something is a **statement**, and begins with `MiniStmt`:

```layout 40 of=compiler/lib/backend/ir/stmt.gl:MiniStmt | What every statement begins with.
12 MiniNode
4 -
24 init
```

A call has a value and may stand as a statement, so it is both: a `CallExpr` begins as an expression and is taken where a statement may stand. Three structs begin with the twelve bytes alone. They are `Decl`, `TypeSwitchGuard` and `TypeNodeImpl`, a type without a name, and they are small because there are many. `Func`, the function itself, is the fourth.

The `flags` of an expression are five facts. Each is a promise by the step that set it to the steps after it, and each may be missing though it is true. A step that does not know leaves it at 0.

| Bit | Flag | The promise, and who uses it |
| --: | --- | --- |
| 1 | `NonNil` | the value is a pointer that is not nil: no check before it is followed |
| 2 | `Transient` | a closure, a method value or a list of arguments that is gone after the statement: [[its place on the stack may serve the next => 3.33]] |
| 4 | `Bounded` | the index, the shift or the pointer is a good one: no check |
| 8 | `Implicit` | the compiler has put the node there and not the program: messages leave it out |
| 16 | `CheckPtr` | a conversion that a debugging switch wants checked |

`Implicit` is only used on `OADDR`, `OPTRLIT`, `ODEREF`, the conversions, composite values, `ODOT` and its kin, and `OPAREN`.

## What a node answers

A step that walks over a tree does not know which struct it will meet next. So all structs answer the same few questions, and one that has nothing to say gives the empty answer. In Gloss this is an interface, `Node`. Whatever it is in your language, a table with a row for each struct will do.

The table has for each question the empty answer, and the structs that answer something else.

{{check nodes-answers}}
| Question | The empty answer | Who answers otherwise |
| --- | --- | --- |
| `Init` | an empty list | those with `init`: all that begin with `MiniExpr` or `MiniStmt` |
| `Type` | nil | those that begin with `MiniExpr`; `TypeNodeImpl`, the type itself; `Func`, the type of its name |
| `name` | nil | `Name`, itself |
| `sym` | nil | `Name` and `Ident`, their own; `Func`, that of its name; `TypeNodeImpl`, that of the type; `SelectorExpr`, that of the field or method; `StructKeyExpr`, that of the field; `BranchStmt` and `LabelStmt`, the label |
| `val` | none: asking is a mistake | `BasicLit` and `Name`, their constant |
| `nonNil` | no | those that begin with `MiniExpr`, by the flag |

To these come the operation, the place, the state of typing and `esc`, which every node has, and the walks over its parts, which are [a page of their own](walks.md).

A question that makes no sense, such as the constant of a sum, stops the compiler with an error. Do it the same way. The other choice, an answer that looks like a real one, hides the mistake.

A **symbol**, `Sym`, is a name together with its package. There is one record for each pair, made when the pair is first asked for, so two symbols are the same if their addresses are. [[3.13]] has more about it.

## What nil means

- A part that is not there is nil: the condition of an endless loop, `y` of an `OAS` that sets the zero value, the default of a slice's limit. Each field of the [reference table](../ref/tree-operations.md) that may be missing says so.
- An empty list and nil are the same thing. No step may tell them apart.
- A list has no nil in it. Of the {{m nodes.trees}} trees of the library and the runtime that were looked at for this page, before and after each of the steps that are printed, none has one. The walks step over one nevertheless.
- A statement has no type, and neither has a call without a result. The type is nil then, and not some type for "nothing".

Do not confuse them with the *value* `nil` of a program. This is a node of its own, `ONIL`, with the type of the pointer, list or map that it is the nil of.

## Making a node

To make a node is to fill its struct: the operation and the place, and the parts that are at hand. Everything else is 0, nil and empty. The type comes later, from [[3.18]], and then the state is 1.

Some nodes are finished when they are made, because all is known. Whoever makes one sets the type and the state 1 at once:

{{check nodes-typed}}
| Made by | The node | Its type |
| --- | --- | --- |
| `newNameAt` | a variable or function | what is given. Without one it stays untyped |
| `newConstAt` | a constant with a name, an `OLITERAL` in a `Name` | what is given |
| `newBuiltin` | the name of a builtin such as `append` | none |
| `newBasicLit` | a constant without a name | what is given |
| `newNilExpr` | `ONIL` | what is given, never none |
| `newTypeNode` | a type as a node | the type itself |
| `newAddrExpr` | the address of something | a pointer to the type of the operand |
| `newLinksymOffsetExpr` | a place in a global variable. It is the one node that does not keep the place in the source that it is given: it has none | what is given, never none |
| `newFunc` | a function | that of its name |
| `newClosureFunc` | the `OCLOSURE` for a function without a name | that of the function |
| `initExpr` | a conversion that only carries `init`, [see below](#statements-that-run-first) | that of the operand |

**An address** does more than the others, and forgetting it makes wrong code: a variable whose address is taken may change without an assignment that names it, so it cannot live in a register. The maker of the address leaves that in the flag `Addrtaken` of the variable.

```pseudo | newAddrExpr: the address of x. outerValue finds the variable that x is a part of, and canonical the one that a closure's copy stands for.
newAddrExpr(place, x):
    x must be typed (1)
    if x.op is ARRAYLIT, MAPLIT,
            SLICELIT or STRUCTLIT:
        n = a PTRLIT of x, at place
    else:
        n = an ADDR of x, at place
        v = outerValue(x)
        if v.op is NAME:
            v.Addrtaken = yes
            o = canonical(v)
            if v.IsClosureVar, and
                    not o.Byval:
                o.Addrtaken = yes
    n.type = pointer to x.type
    n.typecheck = 1
    return n
```

`OPTRLIT` is a new value and its address in one, so no variable is marked. [`outerValue`](walks.md#the-variable-behind-a-place) goes from `v.f[2]` to `v`. [`canonical`](names.md#variables-of-a-closure) gives a variable itself, unless it is the copy that a closure has of a variable around it: then it gives the original. That one is marked as well, for the closure then has to hold its address. If the closure is already known to hold the value, `Byval`, only the copy is marked.

{{check nodes-address}}
| `x` | The node | `Addrtaken` is set |
| --- | --- | --- |
| `v`, a variable | `OADDR` | of `v` |
| `v.f` | `OADDR` | of `v` |
| `v[1]`, `v` an array | `OADDR` | of `v` |
| `v[1]`, `v` a list | `OADDR` | no |
| `p.f`, `p` a pointer | `OADDR` | no |
| `*p` | `OADDR` | no |
| `T(f: 1)`, a struct | `OPTRLIT` | no |
| `c`, a closure's copy of `v` | `OADDR` | of `c` and `v` |
| `c`, and `v` is taken by value | `OADDR` | of `c` |

**A constant** has a value and a type, and the two have to fit. The table is checked when the node is made:

| The value | The types |
| --- | --- |
| true or false | `bool` |
| text | `string` |
| a whole number | the integers of all sizes, `uintptr` among them |
| a real number | `f32`, `f64` |
| a complex number | `complex64`, `complex128` |

A type that a program declared with one of these beneath it is meant too, and so are the untyped kinds. A value is exact: `0.1` is one tenth, and not the nearest `f64`. The number 1 with the type `f64` is stored as a *real* number. Rounding to the type is done where the constant is typed.

**The zero value** of a type, `newZero`, is `ONIL` for a pointer, function, list, map, channel, interface or unsafe pointer, and a constant for a number, for `bool` and for `string`. For an array or a struct it is an `OCOMPLIT` without elements, which is typed later.

**A block** that is given no place takes that of its first statement, and an empty one the place that is being worked on.

**The empty name** `_` is one `ONAME` for the whole compiler, with the type `blank`, no class and no place. An assignment to it computes the right side and drops it.

## Nodes that stand in several places

The variable `r` stands in `3.14 * r * r` twice, and in the tree it is the same node twice. This is so for every variable: there is one `ONAME` for it, and each use points there. Whoever finds the use has found the variable, with all that is known of it, and two uses are of one variable if they are the same node.

```graph right | The product of the first arm. Two arrows lead to the one node of `r`.
as.1 -> t1 : x
as.2 -> mul : y
mul.1 -> mul2 : x
mul.2 -> r : y
mul2.1 -> lit : x
mul2.2 -> r : y
as : AS / x / y
mul : MUL / x / y
mul2 : MUL / x / y
t1 : NAME .t1
*r : NAME r
lit : LITERAL 3.14
```

So the tree is not quite a tree. Four operations may have any number of parents: `ONAME`, `OLITERAL`, `ONIL` and `OTYPE`. For them three rules hold.

1. **They are never changed for the sake of one use.** To write another type into the `OLITERAL` of one place would change all others. A new node is made.
2. **They have no `init`.** It would run at every use.
3. **They are not copied** when a tree is copied.

All other nodes have one parent, and a step may change them where they are. The functions that [[compare two values of a type => 3.38]] are an exception: when they compare an interface, one node for its type stands in two comparisons. No step changes that one. When a step needs an expression twice, it copies it, or, better, puts its value into a new variable and uses that twice. Only near the end the compiler is less strict: walk lets some finished nodes, a field of a struct or the length of a list in a variable, stand in two places, because nothing after it changes them. If your walk changes nodes in place, copy there too.

## Statements that run first

Some expressions cannot be computed without a statement before them. The call `area(s)` in `main` has been replaced by the body of `area`. The body needs its parameter, and somebody has to set it. But the call stands in the middle of `total += area(s)`, where there is no room for an assignment.

This is what `init` is for, the **init list**. It has statements that run directly before the node itself is computed, each time that it is.

{{dump ir main before order :: ASOP-ADD :: INLCALL float64 | INLCALL-init, AS2, INLMARK | The right side of `total += area(s)` after inlining. Its `init` sets the parameter `s` to the loop's variable `s`, and marks where the inlined body begins.}}

Statements have an `init` as well. A loop has its first assignment there, a declaration `var x = 1` its `ODCL`, and a `return` whatever its values need.

```pseudo | What it means to compute a node.
compute n:
    run each statement of n.init, in order
    do what n.op says, computing its parts
        when it needs them
```

The parts come after `init`, not before it. In `a + b`, where `b` has an `init`, that runs after `a` has been computed. If it changes `a`, the two orders differ, and [[the step order => 3.33]] sorts that out.

For `a && b` the `init` of `b` runs only if `a` is true. That is why `&&` and `||` have a struct of their own although it looks like that of `+`: a step that collects the `init` of all parts and puts it before the whole statement is right for a sum and wrong for these two. The same goes for the condition of a loop. Its `init` runs before each test.

**To put statements before an expression** there is one function, and all steps use it, so that the shared nodes stay as they are:

```pseudo | initExpr: statements that shall run before an expression. The result takes the place of the expression.
initExpr(list, n):
    if list is empty:
        return n
    if the struct of n has no init, or
            n.op is NAME, LITERAL, NIL or
            TYPE:
        make c, a CONVNOP of n,
            at the place being worked on,
            with the type of n, typed (1)
        n = c
    n.init = list, then n.init
    return n
```

An `OCONVNOP` is a conversion that changes nothing. Here it is only a node with an `init`. The new statements come before those that are there, for the old ones may rely on them.

**To take them away** a step reads the list, empties the field, and puts the statements where it wants them. If it forgets to empty the field, they run twice. If it moves an expression and forgets the list, they do not run. Both are common mistakes. What is still there at the end is no mistake: [[the maker of SSA => 4.9]] runs the `init` of each node before the node, by the rule above.

## The tree of area

```tree | The function `area`, as it is read from the unit. Fields stand after the node.
DCLFUNC area : the function; its field `body` has three statements
  AS .t1 : no value: the zero. In its `init` the `DCL` of `.t1`
  SWITCH : in its `init`: `.t2 := s`
    DOT _tag : `tag`
      NAME .t2 : `x`
    CASE : `cases`, the first
      LITERAL 0 : `list`
      AS r := .t2._0 : `body`, and `DCL r` in its `init`
      AS .t1 = 3.14 * r * r : `body`
    CASE : `cases`, the second
      LITERAL 1 : `list`
      AS w := .t2._0 : `body`
      AS h := .t2._1 : `body`
      AS .t1 = w * h : `body`
  RETURN : `results` is `.t1`
```

`.t1` and `.t2` are variables that [[the front end => 3.6]] has made: the value of the `match`, and a copy of what it looks at. A name that begins with a dot cannot be written in a program, so it meets no other. [The dump](dump.md) of the same tree has {{m nodes.areaLines}} lines, and [the walk](walks.md#the-order-of-the-parts) comes to its nodes in this order.

## Why it is made so

**One struct for all operations** would be simpler: an operation, a type, a list of children. Many compilers do it so. But then `x[i]` and `x.f` differ in what the second child means, and no reader of `n.children[1]` can see it. With fields that have names the code says what it means, and a call has room for the seven things that only calls have.

**One struct for each operation** would be the other end. The 24 operations of `BinaryExpr` are treated alike by most steps, and would need 24 times the same code.

**Why the operation is not told by the struct.** It could be, but the operation changes while the node stays, and other nodes point to it. A number can be written over. A record cannot become a record of another kind.

## Cost

A node takes {{m nodes.smallest}} bytes at least, for a declaration, and {{m nodes.largest}} at most, for a loop over a value. A name takes {{m nodes.name}}, and the function {{m nodes.func}}. `area` has {{m nodes.area}} nodes as it comes from the unit, {{m nodes.areaNames}} of them names. All nodes of a function are thrown away together, once its machine code is made. The compiler makes them one by one with the ordinary allocator and lets the collector free them. An allocator that hands out memory in blocks and frees a function's blocks at once would be faster, and nothing in the tree is against it.

## What can be left out

- `OJUMPTABLE`, `OINTERFACESWITCH`, `OMAKESLICECOPY`, `OBYTES2STRTMP`, `OSTR2BYTESTMP` and `OMOVE2HEAP` only make programs faster. Without channels and `select` seven more can wait: `OSEND`, `ORECV`, `OSELECT`, `OSELRECV2`, `OAS2RECV`, `OCLOSE`, `OMAKECHAN`, and with them the struct `CommClause`.
- All flags of expressions but `Implicit` may stay 0. Without `Bounded` and `NonNil` there are more checks, without `Transient` more stack. Without `Implicit` messages show what no one has written.
- [[Inlining => 3.25]] needs `OINLCALL` and `OINLMARK`. Without it neither exists.
- The state 2 of typing is only for finding mistakes in the compiler.

## How to test your own

The tree is made by [[the reader => 3.20]], and there is no use in testing it before there is one. What can be tested before is what this page is about, with trees that you make by hand:

- for each struct that can change its operation, set each number from 0 to 150. Those that the [reference table](../ref/tree-operations.md#the-operations) names have to be taken, and all others refused;
- `initExpr` on each of the four shared operations, on a name twice, and on a node that has an `init` already;
- the address of a variable, of a field of a variable, of an element of an array, of an element of a list, and of a struct written out. The first three set `Addrtaken`, the last two do not.

As soon as there is a reader, write [the dump](dump.md) and compare. `gloss build -a -o /dev/null -gcflags=-W=2 main.gl` prints the trees of the real compiler, and the first of them, `before devirtualize-and-inline`, is what the reader has made, with nothing changed.
