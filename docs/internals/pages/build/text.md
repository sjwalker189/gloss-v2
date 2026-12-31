title: The tree and the SSA as text
tab: Both as text
chapter: 4.8
place: 2
need: Required. The words of the tree are the fields that all later steps ask for, and without the text form nothing can be compared.
search: The text form in which the Gloss guide gives the tree of a function to a builder of SSA, with every word that a line may have, and the form in which it writes what was built, with the numbering that makes two builders comparable.

To compare two builders, both must get the same tree, and what they make must be written in one way. The compiler can show [its tree](../nodes/dump.md) and [its SSA](../ssa/dump.md), but its tree leaves out much that the builder asks for. So the chapters use a form of their own. `docs/internals/running/build/record.gl` writes it: a program that is the back end of the compiler, stopped after the lowering.

## The tree

{{dump buildtree area :: func :: results | n0, n7 | The head of `area` in this form. `.t1` holds the result of the `match`, `.t2` the shape that it looks at, and `.autotmp_7` the tag.}}

A line `func` has the name, the type, and the positions of the head and of the closing bracket. A position is a line in brackets, with a mark `+` or `-` before it and `@` and the number of an inlined call behind it: `(-14)`, `(356@2)`. `(?)` is none.

`flags` has words about the function:

{{check build-words}}
| Word | Meaning |
| --- | --- |
| `defers N returns M` | it has N `defer` statements, and M places where it returns |
| `noopen` | its defers cannot be [open](defers.md#open-defers) |
| `closure` | it has captured variables |
| `runtime` | its package belongs to the runtime |
| `nonilchecks`, `unsafeargs`, `abi0` | no nil checks; somebody goes from one parameter to the next by their addresses; it takes its arguments in memory |

A line `name` is a variable: its number for this text, its name, type, class and position, and then words. The class is `param`, `result`, `auto` for a local variable, or `captive` for one that a closure holds by its address.

{{check build-words}}
| Word | Meaning |
| --- | --- |
| `heap` | it outlives the function |
| `addrtaken`, `temp`, `nonnil`, `blank` | somebody takes its address; the compiler made it; it is never nil; it is `_` |
| `unmergeable` | its place in the frame may not be shared |
| `regs [R:T:O ...]` | of a parameter: register number R brings a part of type T at offset O. Floats have numbers of their own |
| `inregs` | of a result: it is returned in registers |
| `captured O slot T byval` | of a captured variable: where it lies in the closure, as what, and whether as a copy |

`params` and `results` list them in order, with `-` for one that has no name.

A text in quotes, here and in all that follows, is escaped. `\"` and `\\` are the character itself; `\a`, `\b`, `\f`, `\n`, `\r`, `\t` and `\v` are the usual ones; `\xNN` is a byte, `\uNNNN` and `\UNNNNNNNN` a character, in hexadecimal. Take this away from the names, types and symbols when you read them, for the SSA is written without it. Only a literal of the kind `string` stays as it is, quotes and all: that is how the SSA shows it. `byteAt` has to take the escapes away.

Under `body` stands a node on each line, two spaces deeper than the node it belongs to. First comes the field that holds it (`x`, `cond`), or `-` for an element of the list named above it. Then come the operation, the type, the position, and words:

{{check build-words}}
| Word | Of | Meaning |
| --- | --- | --- |
| `int`, `bool`, `float`, `string` | a literal | the value; a float as its bits, a string in quotes |
| `named` | a literal | it is a declared constant: its position is that of the declaration |
| `field N offset M` | `DOT`, `DOTPTR` | which field, and where |
| `offset M` | `DOTINTER` | where the method is in the table of the interface's methods, 8 bytes for each |
| `bounded` | an index, a slice, a pointer | [no check is needed](places.md#bounds) |
| `nonnil` | any expression | it is a pointer that is not nil |
| `same` | `CONVNOP` | both types are the same one |
| `inlen` | a slice | its end may not be beyond the length |
| `likely` | `IF` | the way of yes is the usual one |
| `stack` | `DEFER` | [its record can be in the frame](defers.md) |
| `local` | `APPEND` | the list does not outlive the function |
| `alive [n1 n2]` | a call | these variables are used until it returns |
| `reshape` | a call | the result has another type of the same form |
| `nilpanic` | `DOTTYPE` | [a nil interface panics as a nil pointer does](assertions.md) |
| `descriptor S` | `DOTTYPE` | the symbol that describes the question to the runtime |
| `cases`, `targets` | `JUMPTABLE` | numbers in rising order, as 64 bits with a sign, and their labels |
| `index N` | `RESULT`, `INLMARK` | which result; which inlined call |

`NAME n3` is a variable from above. `NAME func "S"` is a function with the symbol S, where `abi0` says how it takes its arguments, `helper` that the compiler itself has put in the call, and `called "S"` that the source has another name for it. Without that word `f.called` is the same as `f.sym`. `NAME global "S"` is a variable of a package, and `NAME blank` is `_`. All lines with one symbol S are the same name, so one record. A label is a text in quotes. The nodes are those of [the tree's reference](../ref/tree-operations.md).

{{dump buildtree area :: - IF :: - LABEL | cond EQ | The tests of the `match`, from the body of `area`.}}

At the end stand the types: a number, a kind, `size` and `align` with the bytes that a value takes and is aligned to, then words, then the text that a dump shows. `link` has the name in the whole program, if that is another. The kinds are `BOOL`, `INT` and `UINT` with or without a size in bits, `UINTPTR`, `FLOAT32`, `FLOAT64`, `STRING`, `SLICE`, `ARRAY`, `STRUCT`, `INTER`, `PTR`, `FUNC`, `MAP`, `CHAN`, `RAWPTR` for a pointer without a type, and `BLANK` for what `_` has.

{{check build-words}}
| Word | Meaning |
| --- | --- |
| `pointers` | it has a pointer in it that the garbage collector follows |
| `direct` | it is one pointer: [an interface holds it in its second word](assertions.md) |
| `outside` | it is a pointer to memory that is not in the heap |
| `empty` | it is an interface without methods |
| `value` | it is an enum or a tuple |
| `elem T`, `len N` | what a pointer, a list, an array or a string is made of |
| `fields [T:O ...]` | the types and offsets of the fields |
| `params`, `results`, `inregs` | of a function; `inregs` says for each result whether it comes in a register |
| `area N`, `area0 N` | the bytes that a call needs in the frame, with the usual convention and with the one of assembly |

Only types that a node or a variable has are described with all words.

Two types are the same if they have the same name in the whole program: `link`, or the text if there is no `link`. This holds for types that the steps make too. `ptr(t)` is named `*` and the name of t, and if the tree has a type of this name, it is that one. In the same way `int` is the tree's `int`. `go.shape.int`, which the code for several types has, is not `int`.

The pages use the words as fields: `n.bounded`, `t.elem`. A few more follow: `t.bits` is `size` times 8, and from the kind come `t.signed`, `t.integer`, `t.float`, and `t.pointer` for `PTR`, `RAWPTR`, `FUNC`, `MAP` and `CHAN`.

## What the chapters leave out

A tree may have more than the steps can build. If one of these stands in it, let the builder stop with a message:

{{check build-outside}}
| Word | What it is |
| --- | --- |
| `COMPLEX` | in the kind of a type or in an operation: complex numbers. Gloss has none, but the compiler still knows them, for `internal/strconv` |
| `intrinsic` | of a call: the machine has [[an instruction for it => 4.11]] |
| `INTERFACESWITCH`, `DYNAMICDOTTYPE` | questions about types, [explained with the assertions](assertions.md#what-the-pages-leave-out) |
| `MOVE2HEAP`, `usebuf` | a list that is built in the frame and moved to the heap [when it is returned](append.md#what-can-be-left-out) |

## The SSA

Every value and every block gets the number that it has in this order: the blocks as they were made, and in each block the values as they were made. The compiler's own numbers go by time across all blocks, and so are others.

{{build-ssa area :: b2: | The rest of what is built of `area`. `v14` reads memory: nobody has set it in `b2`.}}

- A value has its position, its number, the operation, the type, then `{symbol}`, `[number]` unless it is 0, and its arguments. A type and a symbol are written as their text, and `{a#0+8}` is the part of the parameter `a` at offset 8. A read has the variable that it reads.
- A variable has its name, `#` and its place in `fn.names`, for two may be called `s`. At first `fn.names` has the variables of the tree without the captured ones, and their places are counted without those. Captured ones that become values, and all that the steps make, come behind. The first temporary that the steps make in a function with 9 variables is `.autotmp_9`, at place 9. A captured variable that is held by its address is never in `fn.names`; it has `!` and its name, as in `!total`.
- `!mem` is memory. The other variables of the builder are `!1`, `!2` and so on. They are counted as they are first read in this text, from top to bottom, not in the order of the steps.
- The last line of a block has its position, its kind, what it decides on, and the ways out, with `(likely)` or `(unlikely)` for the first.
- `name` has the `notes` of a variable, `def` one entry of a block's `defs`, and `start` where a block begins. The entries of a block are sorted by the text of the variable, byte by byte: `x#10` stands before `x#9`. A variable of the builder that nobody reads is left out, but for `!mem`, which is always there.

What the compiler shows in the column `before insert phis` of [its page](../ssa/dump.md) is this without `def` and `start`.
