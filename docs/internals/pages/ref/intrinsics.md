title: Intrinsics
tab: Intrinsics table
chapter: R.20
need: Reference. The list is made from the source each time the site is, and compared with the one in the compiler's own test; what takes the place of a call is written by hand.
search: Every function whose call the Gloss compiler replaces by SSA operations, for arm64 and amd64, with the operations it uses. The page also says how a function is found by its name, what happens when the processor may lack an instruction, and which entries no function in the tree has.

A call of some functions is not compiled as a call. The builder of [[SSA]] finds the function in a table by the machine, the path of its package and its name, and puts [[operations]] in the place of the call. Such a function is an [[intrinsic]]. Some are there for speed, such as `math.Floor`, which arm64 has as an instruction. Others could not be written in Gloss at all: an [[atomic operation]], or `GetClosurePtr`, which has no body.

[The builder's part](ops-general.md) of this is the general operations in the columns *arm64* and *amd64*. Each function of the table has the arguments of its operation in the same order, and the memory is added as the last.

## The function's name

The name is the one that the function has in the compiled package: one that is `pub` begins with a capital there, whatever the source says. So `pub fn sqrt` of `std.math` is looked for as `gloss/std/math.Sqrt`.

The older packages, with paths such as `math/bits`, are the runtime's own. The packages of the standard library have the same functions under other names, and the compiler gives them the same entries when it starts:

{{code compiler/lib/backend/ssagen/intrinsics.gl glossStdIntrinsics}}

A name in `glossGeneric` is left out, because the function of that name in `std` is generic, and an operation is for one size.

Where the column *In the tree* says `none`, the package has no function of that name, so the entry never does anything. Most of these are the names of the other kind that this function makes for every entry. One is a loss: `std.math` has a function `fma`, whose compiled name is `Fma`, and the entry is for `FMA`. A call of it stays a call, and works the result out in many steps, although arm64 has an instruction for it.

## When a call is replaced

The table is asked when SSA is built. A pass before it must leave these calls alone: the [[inliner => 3.25]] does not put the body of such a function in the place of its call, and counts the call as one node, as if it were an operator.

Only a call that names the function is replaced. If the function is stored in a variable, its ordinary body is what runs. `GetClosurePtr`, `GetCallerPC` and `GetCallerSP` have no body, neither in Gloss nor in assembly, so the compiler gives them one that calls the function itself, and that call is replaced.

The option `-d=ssa/intrinsics/off` leaves every call a call, but for those three. A package of your own must do the same with it, which makes it a test of the operations. The runtime cannot be compiled so: a program with such a runtime crashes at its start, in `KeepAlive`, which is then called before there is a task.

## A test of the processor

Every arm64 processor and every amd64 processor has a common set of instructions. An operation that needs one outside the set stands behind a test of a switch, which the runtime sets when it starts:

```pseudo
if the switch says yes
    x = the operation
else
    x = what the older processors can do
```

On amd64 the switches are `x86HasSSE41`, `x86HasFMA` and `x86HasPOPCNT`, and the other way is a call of the function itself. It is an ordinary function, which works the result out without the instruction. A build for a higher level than v1 would leave the test out.

On arm64 the switch is `arm64HasATOMICS`, for the LSE extension. Both ways are operations there: `AtomicAdd32Variant` with the one instruction of the extension, and `AtomicAdd32` with a loop that every processor has. The table has both in the column of arm64.

## The functions

The operations are in the order in which the source names them. An operation that begins with `MOVQ`, `P` or `V` is one of [amd64's own](ops-amd64.md). Where a column is empty, that machine has no entry, and the call is a call. A function whose operation depends on a size or on the processor has all of them. *The same as* names the function whose entry this one was given.

{{table intrinsics}}

The compiler has more entries, for a package `simd/archsimd` with functions on vectors. They are made only for an experiment that is off, and the tree has no such package.

To test your own table, compile a function that calls each of these once, and look for the operations in its [[SSA]] before the first pass. No call may be left, but for the ones behind a test and the panics of `Div64`. The check of this site does that for the functions that a program can be made to call.
