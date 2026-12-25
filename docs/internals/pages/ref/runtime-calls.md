title: Runtime functions the compiler calls
tab: Runtime functions
chapter: R.10
need: Reference. The numbers and signatures are made from the source each time the site is; what each function is called for is written by hand, and a program shows it for 86 of them.
search: The functions and variables of the Gloss runtime that compiled code refers to, by the number that they have in object files, with the piece of a program that calls each, its signature, its calling convention, and the file of the runtime that has it.

`m[k] = v` is one line of Gloss and a hundred instructions. The compiler does not write them. It writes a call of `runtime.mapassign_fast64`, or of one of five others, and which one follows from the type of the key. Someone who replaces the compiler has to know these names, what they take and give, and when each is meant. Someone who replaces the runtime has to have them all.

[[3.17]] teaches the contract, and [[3.34]] and the chapters after it the steps that put most of the calls in. The chapter in the last column teaches what is called.

## The numbers

The first 299 symbols have a **number**. An object refers to a symbol by a package and an index. For these the package is 2147483644, a number that no package has, and the index is the number of the row, so that no object needs to have their names. The linker has the same list, and finds the name there.

So the order is a part of the format of objects. A symbol that is put in the middle changes the meaning of every object that was made before, and the linker cannot see it. New ones belong at the end, and the compiler, the linker and all packages have to be built again.

Three things decide whether a reference is written so: the symbol is in the package `runtime`, it is in the list, and its calling convention is that of the list. In the package `runtime` itself the symbol is the package's own, and has no such number.

## How to read the table

- *Called for* is the piece of a program that the compiler makes the call for. "Nothing" is said of a function that no program calls for these reasons: the list was made for more machines and tools than Gloss has. Nothing in the objects of the tree refers to one of those.
- *Declared as* is the type that the compiler checks its own calls with. `T` stands for a type that is put in for each call: the element, the key. `*byte` stands for a pointer to something that the compiler does not look into, most often the descriptor of a type. The first 228 have a declaration, in `typecheck/builtin.gl`. The code generator calls the others without one.
- *Convention* is "registers" for functions that take their arguments as [[4.1]] says. The others are variables, or functions in assembly that keep to rules of their own.
- *In the runtime* is where it is declared, below `runtime/lib/`. For a function in assembly this is the file with its Gloss declaration, if it has one.

{{table runtime-calls}}

## Symbols without a number

These are asked for by their names, and an object that refers to one has the name in it. `panicBounds` is the most frequent: it is called for every index that is out of bounds, and finds out what was wrong from [[a table => 5.16]], by the address of the call.

{{table runtime-names}}

Beside these, there is a function for each small size class *n*. `&T(...)`, a parameter that moves to the heap, and several variables that move there together call it, for up to 80 bytes: `mallocgcSmallScanNoHeaderSC`*n* if it has pointers, and `mallocgcSmallNoScanSC`*n* if it has none. [Size classes](size-classes.md) has the numbers. The table has the one for the smallest, `mallocgcTinySC2`. A variable that moves there alone, and `&f()`, call `newobject` whatever their size.

## How the page is tested

- The names and numbers come from `goobj/builtinlist.gl`, and the signatures are worked out from `typecheck/builtin.gl`, whose types are made one of another by their places in a list. Each file says how many it has, and the check compares.
- Each signature is compared with the runtime's declaration. The types differ, `*byte` here and `*_type` there, so what is compared is where each argument and each result is: the number of registers, whole or floating, and the bytes used of each. A pointer in place of a number of 8 bytes is not seen. What the runtime does not have at all is a list in the check.
- The programs `running/main.gl` and `running/unitform.gl` are compiled for the three machines, and the names that the numbers in their objects give are compared with those that the compiler prints for the same relocations.
- `running/runtimecalls.gl` has a function `mapassign_fast64` that has `m[k] = v` in it, and so on for 86 names. The check compiles it for both processors and looks for the call in each. The other rows of *Called for* were written by reading the compiler.

Here is one of them, to see how your own compiler's output can be compared:

```gloss-part
fn mapassign_fast64(m: Map<int, int>, k: int) { m[k] = 1; }
```

{{dump asm mapassign_fast64 in running/runtimecalls.gl :: rel :: $ | mapassign_fast64 | What the code of it refers to.}}
