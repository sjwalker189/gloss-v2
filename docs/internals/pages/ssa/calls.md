title: The stack at a call
tab: Stack at a call
chapter: 4.1
place: 2
need: Required. The bytes for traces, at the end, can wait: without them a trace shows no arguments.
search: What a caller in Gloss leaves on the stack for the function that it calls, on arm64 and amd64. It covers arguments and results without a register, the spill area for those that came in registers, the older convention that assembly uses, the wrappers between the two, and the bytes that tell a trace of the stack where the arguments are.

{{dump asm calls in running/ssaabi.gl on linux/arm64 :: FSTPQ :: MOVD R6, R0 | FSTPQ, FMOVQ, CALL | A call of `large(b, b, b)`. The first two arguments go in R0 to R11. The third is stored from 8(RSP) on. The second result comes back in R6.}}

Some values have no register: there were too few, or the type [has no parts](convention.md#the-parts-of-a-value). Their place is on the stack of the **caller**, for only the caller has one when the call begins. This page says where exactly, and what else the caller leaves room for.

## The stack of the caller

The [assignment](convention.md#the-assignment) gave each value an offset. The offsets count from the **beginning of the arguments**, which lies at the lower end of the caller's frame:

| Machine | The arguments begin, for the caller at the call | for the function when it begins | Why |
| --- | --- | --- | --- |
| arm64 | at `RSP + 8` | at `RSP + 8` | the function stores the address to return to at `RSP`, below them |
| amd64 | at `SP` | at `SP + 8` | the instruction `CALL` pushes that address |

From there upwards stand the arguments that are on the stack, the results that are on the stack, and the spill area. This is what `calls` has at the end of its frame when it calls `large`, whose first two arguments fit into registers on arm64, and only the first on amd64:

```layout 152 | arm64, from RSP up. No result is on the stack.
8 R30 : the function that is called stores the address to return to here
48 *d : the third argument
48 room for b : the spill area
48 room for c
```

```layout 144 | amd64, from SP up, before the instruction CALL.
48 *c : the second argument
48 *d : the third argument
48 room for b : the spill area
```

The caller makes its frame large enough once, for the largest call it makes. The number of bytes from the beginning of the arguments to the end of the spill area is the `width` of the assignment, here 144 on both machines. Both sides know it: the caller for its frame, and the function for the tables that say [[which of these words are pointers => 5.3]]. A dump shows it behind the call, in brackets:

{{dump ssa calls expand calls in running/ssaabi.gl :: = StaticCall | [144] | The same call in SSA. The twelve arguments in registers are followed by the memory, `v75`, in which the third one has been stored.}}

**Results on the stack** stand behind the arguments, at the next multiple of 8. The function writes them there, and the caller reads them after the call. The function may also write over its arguments: they belong to it.

## The spill area

For each argument that came in registers the caller leaves room as large as its type, and writes nothing into it. It is needed for one thing above all: a function begins by looking whether its stack is large enough. If it is not, the runtime is called to copy the stack to a larger place, and that call overwrites all registers. The function has no frame yet, so there is no other place to save its arguments.

{{dump asm calls in running/ssaabi.gl on linux/arm64 :: STP (R0, R1), 8(RSP) :: JMP | STP, LDP | The end of `calls`. It is reached from the first instructions if the stack is too small. The registers of `b` go to the spill area, `morestack` is called, they come back, and the function starts again.}}

Every part is stored, used or not, at the offset that it has in its type. [[The assembler writes this code => 5.8]]; the compiler gives it a list of registers, offsets and sizes.

Three others use the room, because it is there:

- the register allocator, when [a parameter must leave its register](../regalloc/edges.md): the spill of a parameter needs no place in the function's own frame;
- a parameter whose address is taken, or that is indexed, or that is too large to be handled as values: it is stored whole there at the start of the function, and lives there. In the figure at the top this is `b` of `calls`;
- a trace of the stack, which [prints what it finds there](#what-a-trace-prints). It may be old, or never have been written.

Results that are returned in registers have no room. The function that returns them can put them anywhere in its own frame until the end.

## The older convention

Assembly that people write uses the convention that compiled code had once, [[ABI0]]. In it nothing is in registers. It needs no algorithm of its own: **it is the same assignment with no registers**, `assign(params, results, 0, 0)`. The spill area is then empty.

{{assembly runtime/lib/internal/cpu/cpu_x86.s cpuid | A function in assembly. `eaxArg+0(FP)` is the word at the beginning of the arguments, for `FP` stands for that place on both machines. The two arguments of 4 bytes end at 8, and the results begin there. `$0-24` says that the function has no frame of its own and 24 bytes of arguments and results.}}

The names before `+` are for the reader. Nothing compares them, or the offsets, with the declaration, so a wrong offset is found only when the function runs.

Two registers differ as well. A function of the older convention may change `X15` on amd64, and does not expect the current task in `R14`: it finds the task in the thread's own memory. On arm64 the task is in its register in both.

## From one to the other

The compiler is told which functions are written in assembly, and by which convention, by a [[list that the assembler makes => A.3]] before the package is compiled. A function has the convention in which it is defined, and *its own* is ABIInternal if it is compiled. Whoever calls it by the other one calls a **wrapper**: a function of the same name, marked with the other convention, that takes the arguments one way and passes them on the other way.

{{dump asm cpuid of internal/cpu on linux/amd64 | CALL, XORPS, MOVQ (TLS) | The wrapper by which compiled code of other packages calls `cpuid`. It stores two registers, calls the function in assembly, sets X15 and R14 right, and loads four results.}}

```pseudo | Which wrappers a package gets. A function without a body that is not in the assembler's list is defined elsewhere.
for each function f of the package,
        methods and closures apart:
    n <- the name in @linkname("name");
         else PACKAGE.f
    own <- n's convention in the list of
           definitions; not there:
           ABIInternal
    if n is in that list and f has a body:
        error: defined twice; go on with
        the next f, without a wrapper
    if f has @cgo_unsafe_args: own <- ABI0
    used <- the conventions by which the
            package's assembly calls n
    add ABIInternal to used
    if f has @linkname or @linknamestd,
       with or without a name,
    and has a body or n is in the list:
        add ABI0 to used
    if f is exported to C: go on
    for each convention w of used,
            except own:
        make a function that has f's name
        and the convention w and calls f
```

The wrapper is compiled like any other function, so it needs no code of its own but for two instructions. On amd64, code that goes from ABI0 to ABIInternal sets `X15` to 0 and loads `R14` before the call, and code that goes the other way does both after it.

- A call within the package needs no wrapper: the compiler sees the convention of the function that it calls by its name, and places the arguments by it.
- A wrapper is [[nosplit]]: it does not look whether the stack is large enough. Some are called where the stack must not grow. It may be a [[duplicate symbol]]: the linker keeps one if several packages make the same.
- If the function has neither parameters nor results, the wrapper is a jump. On amd64 it is a call from ABIInternal to ABI0 even then, because of `X15` and `R14`.
- [`@linkname`](../ref/attributes.md) and `@linknamestd` let another package call the function without its declaration. That package cannot know the convention, so both exist.
- `@cgo_unsafe_args` is on functions of the runtime that hand the address of their first argument to C, as if all arguments lay behind it. So they must lie there, and the function has the older convention though it is compiled.
- A function that is [[exported to C => 8.30]] gets none: C is given the one that was written.

[[A.3]] has the files and commands of this. The runtime also calls functions that it knows only by an address and a type, for [[reflection => 8.31]] and [[finalizers => 8.22]]. It works out the assignment again, from the descriptors of the types, in `runtime/lib/reflect/abi.gl`. **If you change the rules in the compiler, change them there too.**

## What a trace prints

When a program fails, the runtime prints the functions that were being called, each with the words of its arguments. A call of `area(Shape.Circle(1.0))` would stand there as `main.area({0x3ff0000000000000, 0x0, 0x0})`: a brace for the struct, and its three words in hexadecimal, the first of them the bits of 1.0. A `?` behind a word says that the place may be old, because the argument was not needed any more and nobody kept it.

It does not know the types. For each function the compiler writes a short row of bytes that says where the words are, as a symbol named `main.structs.arginfo1`. (`1` is the convention.)

{{ssaabi-trace structs | The bytes for `structs(p: Point, n: Name, m: Mixed)`. A `Point` is two `f64`, a `Name` a string and a `u32`, and a `Mixed` a `u8`, an `f64`, a `u16` and an `f32`.}}

```pseudo | The bytes. An offset counts from the beginning of the arguments; for a parameter in registers it is that of its room. The inside of a string or an interface is two words, of a list three, of a complex number two floats, of an array its elements, of a struct its fields.
traceBytes(f):
    n <- 0
    list <- f's parameters
    if f's name has a "[" in it
    and list is not empty:
        drop the first of list
    for each parameter p of list,
            in order:
        if not visit(p.type, p's offset,
                     0):
            leave the loop
    write ff

-- the result says whether to go on
visit(t, at, depth):
    if n >= 10:
        write fc              -- ...
        return false
    if t is a word or a float:
        if at >= f0: write fb -- _
        else: write at, then t's size
        n <- n + 1
        return true
    write fe                  -- {
    if depth + 1 >= 5:
        write fc, fd          -- ...}
        n <- n + 1
        return true
    if t has nothing inside: n <- n + 1
    for each inside s of t, in order:
        if not visit(s.type,
                     at + s.offset,
                     depth + 1):
            leave the loop
    write fd                  -- }
    return true
```

Three limits keep the row short: ten words, a depth of five, and offsets below 240, which fit into a byte with room for the marks. When the ten are used up in the middle of a struct, the braces are closed all the same, and the next parameter writes one more `fc`.

{{check ssaabi-numbers}}
| Name | Value |
| --- | --- |
| `TraceArgsLimit` | `10` |
| `TraceArgsMaxDepth` | `5` |
| `TraceArgsEndSeq` | `0xff` |
| `TraceArgsStartAgg` | `0xfe` |
| `TraceArgsEndAgg` | `0xfd` |
| `TraceArgsDotdotdot` | `0xfc` |
| `TraceArgsOffsetTooLarge` | `0xfb` |
| `TraceArgsSpecial` | `0xf0` |

A compiled function without parameters has no such symbol. One in assembly with the older convention always has it, `NAME.arginfo0`, with nothing but `ff` if there are no parameters: the package that declares the function writes it. A function whose name contains a `[` was made from a generic one, and its first parameter is skipped. This is meant for the [[dictionary]], which no program knows of. It is wrong in two cases: a method has its receiver before the dictionary, so a trace shows the dictionary and leaves the receiver out; and a function that was compiled for a single set of types has no dictionary, and loses its first argument.

## Testing your own

- **The assignment.** `gloss build -a -o prog -gcflags=-S main.gl` prints for each function `args=0x30`, the `width`. `GLOSS_SSAFUNC=f`, as in [the dumps](dump.md), shows `ArgIntReg {s+16} [0]`: the part of `s` at offset 16 is in word register 0. The places on the stack are in the same dump, in the pass "expand calls", as `OffPtr` of the stack pointer. Compare them for functions with structs in structs, arrays of one and two elements, empty structs, and more arguments than registers.
- **With few registers.** Real functions seldom run out of them. Run your assignment with 0 to 4 registers of each sort, and look whether the rules still hold: a value is whole in registers or not at all, nothing on the stack overlaps, and results start again. The check of this site compares 6,000 made signatures with the compiler's own package that way.
- **The bytes for a trace** are in the output of `-S` too, under `.arginfo1`.
- **Both sides at once.** Compile a caller with your compiler and the function with the real one, and the other way round. Each function that adds up its arguments, and returns the sum and one of them, shows a mistake at once.
