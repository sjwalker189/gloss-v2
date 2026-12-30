title: Calls that become operations
tab: Intrinsic calls
chapter: 4.11
need: Required for the functions without a body, and for atomic operations unless they are written in assembly. All else is speed.
search: How the Gloss compiler replaces the call of an intrinsic by SSA operations. It says how the function is recognized, how its arguments are given over, the four forms in which an operation gives back its value and the memory, with the type of each operation, the two tests of the processor that arm64 and amd64 need, and the few functions with steps of their own.

{{dump ssa wide start in running/phis.gl | Mul64uhilo, Select0, Select1 | The function `wide` returns `bits.mul64(a, b)`, the whole product of two numbers of 64 bits, as two halves. No call is left: the operation gives a pair, and the two results are taken out of it.}}

Nearly every processor can multiply two numbers of 64 bits and give all 128 bits of the result. Gloss has no operator for that, so there is a function, `bits.mul64`. Written with the operators that there are, it takes four multiplications and some additions. As a call it costs that and the call.

The compiler knows such functions. When it builds [[SSA]] and meets a call of one, it makes the operation in place of the call. The function is an [[intrinsic]]. For a few this is the only way to say something at all: no program can ask for the address to which its function returns.

**In** comes a call in the tree of a function, at the moment when [[the builder => 4.9]] makes values of it. **Out** go one or several values, and perhaps a new memory. This page has how that is done. [The reference page](../ref/intrinsics.md#the-functions) has which functions there are, with the operations of each for both machines, and this page does not repeat them.

## Which calls

```pseudo | Whether a call is replaced. `table` has a recipe for a machine, a package and a name.
recipe(call):
    if call does not name a function that
    is known when it is compiled:
        return none
    p <- the path of its package, which is
         "runtime" for the runtime itself
    n <- its name in the compiled package
    if -d=ssa/intrinsics/off was given,
    and not (p is "internal/runtime/sys"
         and n is GetCallerPC, GetCallerSP
         or GetClosurePtr):
        return none
    return table[machine, p, n], or none
```

[The name](../ref/intrinsics.md) is that of the compiled package, with a capital letter if the function is `pub`. A function value is not looked through, even if it can only be one function.

Four stages ask this question, and must agree:

| Who | What it does with an intrinsic |
| --- | --- |
| [[inlining => 3.25]] | does not copy the body in, and counts the call as one node |
| [[walk => 3.36]], for a call whose several results are assigned | leaves the assignment as it is. Other calls are taken apart into the call and an assignment for each result |
| the builder | makes the operations |
| [the queue of functions](../backend/queue.md) | gives a function without a body one that calls the function itself. That call is replaced, so the function can be used as a value too |

## Its arguments

The arguments are made into values from the first to the last, as for a call: `args[0]`, `args[1]` and so on. Nothing is stored and no register is chosen. Their types stay what they are. So `atomic.Xadd` gives its operation a pointer to a `u32` and an `i32`, and `AtomicLoad64` may get a pointer to an `i64`. Operations look at sizes only, and those are right.

## Four forms

An operation gives back one of four things. The memory is [a value that is handed on](../ssa/values.md#memory): the operation takes the present one as its last argument, and where it changes memory, what it leaves is the present one from then on.

```pseudo | What stands for the call. `mem` is the present memory. The result is what the call gives, if it gives something.
apply(op, args):
    t <- the type of op in the table below
    if op gives a value:
        return newValue(op, t, args)
    if op gives a value, from the memory:
        return newValue(op, t, args + mem)
    if op gives two values:
        return newValue(op, (t, t), args)
    if op gives the memory:
        mem <- newValue(op, mem,
                        args + mem)
        return nothing
    if op gives a value and the memory:
        v <- newValue(op, (t, mem),
                      args + mem)
        mem <- newValue(Select1, mem, [v])
        if the function has no result:
            return nothing
        return newValue(Select0, t, [v])
```

{{check phiscalls-types}}
| Operation | What comes out | Its type |
| --- | --- | --- |
| `Sqrt`, `Floor`, `Ceil`, `Trunc`, `Round`, `RoundToEven`, `Abs`, `FMA` | a value | `float64` |
| `Ctz8`, `Ctz16`, `Ctz32`, `Ctz64`, `BitLen8`, `BitLen16`, `BitLen32`, `BitLen64`, `PopCount16`, `PopCount32`, `PopCount64` | a value | `int` |
| `Bswap32`, `BitRev32`, `RotateLeft32` | a value | `uint32` |
| `Bswap64`, `BitRev64`, `RotateLeft64` | a value | `uint64` |
| `BitRev16`, `RotateLeft16` | a value | `uint16` |
| `BitRev8`, `RotateLeft8` | a value | `uint8` |
| `GetCallerPC`, `GetClosurePtr` | a value | `uintptr` |
| `GetCallerSP` | a value, from the memory | `uintptr` |
| `Mul64uhilo`, `Add64carry`, `Sub64borrow`, `Div128u` | two values | `uint64` |
| `Mul64uover` | two values | `uint` |
| `AtomicLoad8`, `AtomicExchange8`, `AtomicAnd8value`, `AtomicOr8value` | a value and the memory | `uint8` |
| `AtomicLoad32`, `AtomicExchange32`, `AtomicAdd32`, `AtomicAnd32value`, `AtomicOr32value` | a value and the memory | `uint32` |
| `AtomicLoad64`, `AtomicExchange64`, `AtomicAdd64`, `AtomicAnd64value`, `AtomicOr64value` | a value and the memory | `uint64` |
| `AtomicLoadPtr` | a value and the memory | `*uint8` |
| `AtomicCompareAndSwap32`, `AtomicCompareAndSwap64` | a value and the memory | `bool` |
| `AtomicStore8`, `AtomicStore32`, `AtomicStore64`, `AtomicStorePtrNoWB`, `AtomicAnd8`, `AtomicAnd32`, `AtomicOr8`, `AtomicOr32`, `PrefetchCache`, `PrefetchCacheStreamed` | the memory | |

**The type is that of the operation, and not that of the function.** `atomic.Loadint32` returns an `i32`, and its value has the type `uint32`, for it was given the entry of `Load`. The value is stored into an `i32` later, and nobody minds, for the size is the same. The one exception is `math/bits.Reverse`, whose `BitRev64` has the type `uint`.

The order in which `Select1` and `Select0` are made means nothing. For the four operations `And` and `Or` of 32 and 64 bits that give the old value, the source makes `Select0` first on amd64.

**Two results** are taken out where they are assigned: a `Select0` with the type of the first variable, and a `Select1` with that of the second. For `Mul64uover` the second is a `bool`, though the operation says `uint`: whether the product was too large.

Behind a value that gives the memory stands [[an operation => 7.4]] that no load or store may be moved over. In SSA nothing special is needed for that. The operation takes the memory and gives a new one, so all loads and stores stay on their side of it.

## If the processor may lack the instruction

[Some instructions](../ref/intrinsics.md#a-test-of-the-processor) are not there on every processor. Then a branch asks a switch that the runtime has set at its start:

```pseudo | A test before the operation. `other` is what to do without the instruction.
tested(yes, op, other, args):
    b <- the present block, which ends
         here as an If with the control
         yes, likely
    b1, b2, b3 <- new blocks, Plain
    edges b to b1, b to b2
    go on in b1:
        x1 <- apply(op, args)
        edge to b3
    go on in b2:
        x2 <- other(args)
        edge to b3
    go on in b3
    return the phi of x1 and x2
```

The builder does not make the phi itself. It treats the call as [a variable](simple.md#what-the-builder-leaves) that both blocks set, and reads it in the last. The type of this variable, and so of the phi, is that of the operation in the table above, and not that of the function: for `atomic.Xaddint32` on arm64 it is `<uint32>`. Memory is a variable anyway. So the phis come out of [the chapter before](simple.md), that of the result and that of the memory.

b1, b2 and b3 are made in this order, before anything is built in them, and b1 is the first way out of b.

{{dump ssa down start on linux/amd64 in running/phis.gl :: b1: :: v17 | HasCPUFeature, Floor, StaticLECall, Phi | The function `down` returns `math.floor(x)`. Without SSE4.1 it is called as if it were no intrinsic, and its body does the work. The `[8]` behind the call says how many bytes it needs on the stack: here [the spill area](../ssa/calls.md#the-spill-area) of one argument in a register, so `FMA` with three has `[24]`.}}

**On amd64** the switch is a value `HasCPUFeature <bool>` in the entry, with the switch's symbol as `aux`. The other way is an ordinary call of the function that the program named.

{{check phiscalls-switches}}
| Switch | Operations |
| --- | --- |
| `x86HasSSE41` | `Floor`, `Ceil`, `Trunc`, `RoundToEven` |
| `x86HasFMA` | `FMA` |
| `x86HasPOPCNT` | `PopCount16`, `PopCount32`, `PopCount64` |

If the build is for a higher level of the processor, there is no test: from `GLOSS_AMD64=v2` on for the first and the third, from `v3` on for `FMA`.

**On arm64** the switch is a byte in memory. `Addr <*bool> {runtime.arm64HasATOMICS} SB` stands in the entry, and a `Load <bool>` with the present memory where the call is. Both ways are operations: the one whose name ends in `Variant`, an instruction of the LSE extension, and the one without, which becomes [a loop](../ref/ops-arm64.md). They have the same form and type. All functions that change memory atomically are so, but not the loads and stores. If the build is for a processor that has LSE, only the `Variant` is made, without a test.

On arm64 `And`, `Or`, `And8` and `Or8` give no result, but there is no operation without one. The old value is made and never taken out.

## Functions with steps of their own

`bits.div64` on amd64 divides 128 bits by 64. The instruction stops the program if the divisor is 0 or the result does not fit, so both are asked first:

```pseudo | `div64(hi, lo, y)` on amd64.
zero <- Const64 <uint64> [0]
check(Neq64 <bool> y zero,
      runtime.panicdivide)
check(Less64U <bool> hi y,
      runtime.panicoverflow)
return Div128u <uint64,uint64> hi lo y
```

[[`check` => 4.9]] ends the block with a likely branch on its first argument. It makes two blocks: first the one for the rest, the way for yes, then the one that stops the program. That one has a `StaticLECall <mem>` of the function given, with the present memory as its only argument, and ends in `Exit` with this call as its control. A function has one such block for each function called and each line of the source: a second `check` for the same leads into the block that is there. Here the two functions differ, so there are two blocks.

The other functions with a recipe of more than one step belong to the runtime. The table has the last part of each package's path. a, b and c are the arguments, m is the memory, and each line is a value. The first seven are on amd64 only, and are how [a map looks at eight control bytes at once](../maps/groups.md). The last six are on both machines, but for `memequal` and `publicationBarrier`, which are on arm64 only.

{{check phiscalls-steps}}
| Function | Values |
| --- | --- |
| `maps.ctrlGroupMatchH2` | `v1 = MOVQi2f <int128> a`; `v2 = MOVQi2f <int128> b`; `v3 = PUNPCKLBW <int128> v2 v2`; `v4 = PSHUFLW <int128> [0] v3`; `v5 = PCMPEQB <int128> v4 v1`; `v6 = PMOVMSKB <uint8> v5`; `v7 = ZeroExt8to64 <uint64> v6` |
| `maps.ctrlGroupMatchEmpty` | `v1 = MOVQi2f <int128> a`; `v2 = Const64 <uint64> [-9187201950435737472]`; `v3 = MOVQi2f <int128> v2`; `v4 = PCMPEQB <int128> v3 v1`; `v5 = PMOVMSKB <uint8> v4`; `v6 = ZeroExt8to64 <uint64> v5` |
| `maps.ctrlGroupMatchFull` | `v1 = MOVQi2f <int128> a`; `v2 = PMOVMSKB <uint8> v1`; `v3 = Com8 <uint8> v2`; `v4 = ZeroExt8to64 <uint64> v3` |
| `maps.ctrlGroupMatchEmptyOrDeleted` | `v1 = MOVQi2f <int128> a`; `v2 = PMOVMSKB <uint64> v1` |
| `maps.bitsetRemoveBelow` | `v1 = Const64 <uint64> [1]`; `v2 = Lsh8x8 <uint64> [false] v1 b`; `v3 = Sub64 <uint64> v2 v1`; `v4 = Com64 <uint64> v3`; `v5 = And64 <uint64> a v4` |
| `maps.bitsetLowestSet` | `v1 = Const64 <uint64> [1]`; `v2 = And64 <uint64> a v1`; `v3 = Eq64 <bool> v2 v1` |
| `maps.bitsetShiftOutLowest` | `v1 = Const64 <uint64> [1]`; `v2 = Rsh64Ux64 <uint64> [false] a v1` |
| `runtime.KeepAlive` | `v1 = IData <*uint8> a`; `v2 = KeepAlive <mem> v1 m`: the memory from then on |
| `runtime.publicationBarrier` | `v1 = PubBarrier <mem> m`: the memory from then on |
| `runtime.memequal` | `v1 = MemEq <bool> a b c m` |
| `runtime.slicebytetostringtmp` | `v1 = StringMake <string> a b` |
| `constanttime.Select` | `v1 = Const64 <int> [0]`; `v2 = Neq64 <bool> v1 a`; `v3 = CondSelect <int> b c v2` |
| `constanttime.boolToUint8` | `v1 = CvtBoolToUint8 <uint8> a` |

The constant in `ctrlGroupMatchEmpty` is `0x80` in each byte. `Lsh8x8` with 64 bits is odd but works: the shift is by less than 64, and the instruction for it has the size of the type. `ctrlGroupMatchH2` has fewer steps in a build for v2 or v4, [as the reference page says](../ref/intrinsics.md#the-functions).

A list of bits has one bit for each byte here, while the functions written in Gloss have eight for each. This is why all of them are replaced or none: `-d=ssa/intrinsics/off` turns off all at once.

## Which are required

- `GetClosurePtr`, `GetCallerPC` and `GetCallerSP` have no body, in Gloss or in assembly. The first gives the register in which [a closure](../ssa/convention.md) finds its variables when it is called.
- The present task, `getg()`, is not in the table. It is [a kind of node](../ref/node-kinds.md) of its own, and the builder makes `GetG <*g> mem` of it.
- For an atomic operation there is a function in assembly beside the table's entry. A first version can call that.
- All others have a body in Gloss that does the same more slowly. Their entries can come one by one.

If `KeepAlive` is really called, it must have the attribute [`@nosplit`](../ref/intrinsics.md#when-a-call-is-replaced).

## Testing your own

1. Write a function for each intrinsic that does nothing but call it with its parameters and return what comes. Look at its [dump](../ssa/dump.md) before the first pass. The check of this site does so for all that a program can be made to call, 120 at least on each machine. It makes the same values from the table and the steps of this page, and compares every operation, type, argument and branch.
2. Run each function twice in one program, once called and once through a variable that holds it. Give both the same arguments, the least and the greatest among them. The answers have to agree.
3. Compile the library with `-gcflags=all=-d=ssa/intrinsics/off` and run its tests, and then without it. On arm64 the tests of `std.math` see one difference: for the root of a negative number the instruction gives a NaN with other bits, `7ff8000000000000`, than the function, `7ff8000000000001`.
4. For amd64 set `GLOSS_DEBUG=cpu.sse41=off` when you start the program of step 2. Then the other way of the test is taken.
