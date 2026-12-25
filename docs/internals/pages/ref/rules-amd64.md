title: amd64 rules
tab: Rules for amd64
chapter: R.18
place: 1
need: Reference, made from the text of the rules. A back end for amd64 needs the rules of the next page; the others make its code better.
search: The rewrite rules that turn the operations of the Gloss compiler into amd64 instructions: how they are ordered over the pages, which are required, how the machine's operations are named, and an index of all operations with rules.

The pass [[passes:lower]] turns the general operations into those of the machine, and improves what comes out in the same go. The pages keep the two apart:

- [From operations to instructions](rules-amd64-lower.md): the rules for general operations. One for each operation is what a first back end needs.
- [Arithmetic, shifts and addresses](rules-amd64-arithmetic.md), [flags and branches](rules-amd64-flags.md), [loads and stores](rules-amd64-memory.md): the rules for the machine's own operations. They only make the code faster and shorter.
- [Late rules, and splitting loads](rules-amd64-late.md): two small sets that other passes apply. The second is required together with the rules that fold a load into a comparison.
- Vector rules, which are not used: [masks, loads and stores](rules-amd64-vectors.md), [one operation for each](rules-amd64-vectors-operations.md), [masks inside instructions](rules-amd64-vectors-masks.md), [loads inside instructions](rules-amd64-vectors-loads.md).

[General rules](rules-generic.md) says how to read a rule and which one is applied, and [[4.17]] explains what is special about the machine.

## Names of operations

General operations are written `Add64`, those of the machine in capitals, `ADDQ`. A letter says how many bits an operation works on: `Q` 64, `L` 32, `W` 16 and `B` 8. `SS` and `SD` are floating point of 32 and 64 bits, and `O` is 128 bits.

| Name | Meaning |
| --- | --- |
| `ADDQconst [c] x` | the second operand is the number `c`, of at most 32 bits, with its sign |
| `ADDQload [off] {sym} x p mem` | the second operand is loaded from memory |
| `ADDQmodify [off] {sym} p x mem` | adds `x` to a word in memory. `ADDQconstmodify` adds a constant |
| `MOVQstoreconst [vo] {sym} p mem` | stores a constant. `vo` holds two numbers of 32 bits, the constant and the offset; `makeValAndOff` puts them together |
| `MOVBQZX`, `MOVBQSX` | the lower 8 bits, extended to 64 with zeros or with the sign |
| `MOVLload` | loads 32 bits and clears the upper half; loads of 8 and 16 bits clear all bits above, too |
| `LEAQ8 [c] {s} x y` | the address `x + 8*y + c` of the variable `s`, which is only arithmetic. `LEAQ1`, `LEAQ2` and `LEAQ4` are the others |
| `SETL f` | 1 or 0 for "less" by the flags `f`. `CMOVQLT a b f` is `b` if so, and otherwise `a` |
| `BTQconst [n] x` | puts bit `n` of `x` into the carry flag. `BTS` sets the bit, `BTR` clears it, `BTC` flips it |
| `MOVQf2i`, `MOVQi2f` | the bits of a floating-point register moved to a general one, and back |
| `Lowered...` | several instructions, which are written when the code is |

In names of conditions, `L`, `LE`, `G`, `GE` compare with a sign and `B`, `BE`, `A`, `AE` without, for below and above. `CMOV` has `CS`, `LS`, `HI`, `CC` for these four, and blocks have `ULT`, `ULE`, `UGT`, `UGE`.

A value of fewer than 64 bits lies in the lower part of its register, and what stands above it is anything at all.

`buildcfg.AMD64` is the level of the processor that the code is for, 1 to 4, from the variable `GLOSS_AMD64`. It is 1 unless something else is asked for, so rules with `buildcfg.AMD64 >= 3` are not applied in a usual build.

## The operations

Every operation, or kind of block, that a rule for amd64 has as its root, with the number of its rules when they are written out, and the headings that they stand under. The rules of the other two sets are counted too. The vector rules are left out. Six of these operations have a few of those as well, which come after the ones here: `Load`, `Store`, `MOVBstore`, `MOVWstore`, `MOVLstore` and `MOVQstore`.

{{table rules-amd64}}
