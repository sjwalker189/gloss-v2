title: Runtime functions the compiler calls
tab: Runtime functions
chapter: R.10
need: Reference. The numbers and signatures are made from the source each time the site is; what each function is called for is written by hand, and a program shows it for 125 of them.
search: The functions and variables of the Gloss runtime that compiled code refers to, by the number that they have in object files, with the piece of a program that calls each, its signature, its calling convention, and the file of the runtime that has it.

`m[k] = v` is one line of Gloss and a hundred instructions. The compiler does not write them. It writes a call of `runtime.mapassign_fast64`, or of one of five others, and which one follows from the type of the key. Someone who replaces the compiler has to know these names, what they take and give, and when each is meant. Someone who replaces the runtime has to have them all.

[[3.17]] teaches the contract, and [[3.34]] and the chapters after it the steps that put most of the calls in. The chapter in the last column teaches what is called.

## The numbers

The first 297 symbols have a **number**. An object refers to a symbol by a package and an index. For these the package is 2147483644, a number that no package has, and the index is the number of the row, so that no object needs to have their names. The last 36 are descriptors of types, whose names begin with `type:` and not with `runtime.` The linker has the same list, and finds the name there.

So the order is a part of the format of objects. A symbol that is put in the middle changes the meaning of every object that was made before, and the linker cannot see it. New ones belong at the end, and the compiler, the linker and all packages have to be built again.

A reference is written so if

- the object does not define the symbol itself, as the object of the package `runtime` does with those that are written in Gloss;
- the full name is in the list, with the calling convention that the list has;
- and the symbol does not come from a `@linkname` in the package.

Else it is written like any other, and that is not wrong, only longer. The object of the runtime does it for some of its functions in assembly, `memmove` among them, and has numbers for others, such as `morestack_noctxt`.

## How to read the table

- *Called for* is the piece of a program that the compiler makes the call for. "Nothing" is said of a function that no program calls for these reasons: the list was made for more machines and tools than Gloss has. Nothing that the compiler makes of the tree refers to one of those, though the runtime's own assembly may. Channels, `uintptr` and complex numbers are types that only some packages of the tree can name.
- *Declared as* is the type that the compiler checks its own calls with. `T` stands for a type that is put in for each call: the element, the key. `*byte` stands for a pointer to something that the compiler does not look into, most often the descriptor of a type. The first 227 have a declaration, in `typecheck/builtin.gl`. The code generator calls the others without one, and for these the column has the runtime's own.
- *Convention* is "registers" for functions that take their arguments as [[4.1]] says, and "its own" for those in [the last table](#functions-with-rules-of-their-own). It is empty for variables and descriptors.
- *In the runtime* is where it is declared, below `runtime/lib/`. For a function in assembly this is the file with its Gloss declaration, if it has one.

{{table runtime-calls}}

## Symbols without a number

These are asked for by their names, and an object that refers to one has the name in it. `panicBounds` is the most frequent: it is called for every index that is out of bounds, and finds out what was wrong from [[a table => 5.16]], by the address of the call.

{{table runtime-names}}

Beside these, there is a function for each small size class *n*. `&T(...)`, a parameter that moves to the heap, and several variables that move there together call it, for up to 80 bytes: `mallocgcSmallScanNoHeaderSC`*n* if it has pointers, and `mallocgcSmallNoScanSC`*n* if it has none. [Size classes](size-classes.md) has the numbers. The table has the one for the smallest, `mallocgcTinySC2`. A variable of less than 16 bytes without pointers that moves there alone calls `newobject`, and so does everything in a package of the runtime.

One more symbol of the runtime is in nearly every object, and is no function: `runtime..inittask`, with two dots. A package that has work to do before `main` has a record of that name, and refers to the records of the packages that it imports. [[8.2]] has it.

## Functions with rules of their own

They are called where nothing may be saved first, or where the arguments may be anywhere. What is not said to change is as before after the call.

{{check runtimecalls-own}}
| Function | On arm64 | On amd64 |
| --- | --- | --- |
| `gcWriteBarrier`*n* | gives the address of room for *n* pointers in `R25`. Changes `R27`, the return address in `R30`, the flags, and the registers for floats | gives it in `R11`. Changes the flags and the registers for floats, but not `X15`, which stays 0 |
| `panicBounds` | takes the index and the length in any two of `R0` to `R15`, or as constants. The value of the table `PCDATA_PanicBounds` at the call says which | the same, with any whole registers but `SP` and `R14` |
| `morestack` | takes the return address of the function that calls it in `R3`, and its closure in `R26`. The code after the call starts the function again | takes the closure in `DX`; the return address is on the stack |
| `morestack_noctxt` | the same without a closure: it sets `R26` to 0 | it sets `DX` to 0 |
| `memequal_varlen` | two pointers as other functions do, and the size at 8 bytes from the closure, whose address is in `R26` | the same, with the closure's address in `DX` |
| `retpolineAX` | - | goes to the address in the register of its name |

`memhash_varlen` finds the size as `memequal_varlen` does. The registers of arguments are saved before `morestack` is called, and loaded again after it, by the function that calls it.

## How the page is tested

- The names and numbers come from `goobj/builtinlist.gl`, and the signatures are worked out from `typecheck/builtin.gl`, whose types are made one of another by their places in a list. Each file says how many it has, and the check compares.
- Each signature is compared with the runtime's declaration. The types differ, `*byte` here and `*_type` there, so what is compared is where each argument and each result is: the number of registers, whole or floating, and the bytes used of each. A pointer in place of a number of 8 bytes is not seen. What the runtime does not have at all is a list in the check.
- The programs `running/main.gl` and `running/unitform.gl` are compiled for the three machines, and the names that the numbers in their objects give are compared with those that the compiler prints for the same relocations.
- `running/runtimecalls.gl` has a function `mapassign_fast64` that has `m[k] = v` in it, and so on for 125 names. The check compiles it for both processors and looks for the call in each. What depends on the processor is looked for on that one, and four names that need `-d=checkptr` are compiled with it.
- The other rows of *Called for* were written by reading the compiler. Of these the check knows less: something in the objects of the tree, or of the pages' programs, refers to the symbol, but not from which construct. No object that it can make has `printhex`, `printquoted`, `printuintptr`, `printcomplex64`, `printcomplex128`, `chanlen`, `chancap`, `block`, `c64equal`, `c64hash`, `c128hash`, `complex128div`, `memhash0`, `f32hash`, `morestackc`, five of the descriptors of types, or a `retpoline` but that of `CX`.
- Each row of the last table is held to an instruction of the runtime's assembly that uses the register. What a function leaves unchanged is from the comments there.

Here is one of them, to see how your own compiler's output can be compared:

```gloss-part
fn mapassign_fast64(m: Map<int, int>, k: int) { m[k] = 1; }
```

{{dump asm mapassign_fast64 in running/runtimecalls.gl :: rel :: $ | mapassign_fast64 | What the code of it refers to.}}
