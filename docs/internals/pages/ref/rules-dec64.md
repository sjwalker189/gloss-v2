title: Rules for halves of 64 bits
tab: Rules: 32-bit machines
chapter: R.16
place: 2
need: Not needed. Neither machine of Gloss applies these rules.
search: The rewrite rules of the Gloss compiler that split numbers of 64 bits into halves of 32, for machines with registers of 32 bits. Gloss has no such machine, so they are never applied.

A machine with registers of 32 bits holds a number of 64 bits in two of them. These rules cut every operation on such a number into operations on its halves, `Int64Make hi lo`. The compiler has them from Go, whose machines include some of 32 bits. In Gloss `config.regSize` is always 8, the pass [[passes:decompose builtin]] never applies them, and a rebuild leaves them out. They show how a new machine of that kind would start.

[General rules](rules-generic.md) says how to read the rules. The [table of operations](rules-parts.md#the-passes-and-their-files) has a link to each group.

## The halves, and memory

A load becomes two, and which half is at the lower address depends on the order of bytes.

{{rules dec64 | Int64Hi Int64Lo Load Store Arg Last Select(0|1)}}

## Arithmetic

Sums and differences hand a carry from the lower half to the upper. `Last` is only a way to write a rule: its other arguments name values that are used more than once, and the last is the result.

{{rules dec64 | Add64 Sub64 Mul64 Mul64uhilo Hmul64 Hmul64u Avg64u Neg64}}

## Bits

Each half by itself, where that is possible. `Zeromask x` has every bit set unless `x` is 0.

{{rules dec64 | And64 Or64 Xor64 Com64 Ctz64 Ctz64NonZero BitLen64 Bswap64 Or32}}

## Widths

A truncation is the lower half. An extension without a sign has 0 as its upper half, and one with a sign has the sign in all bits, `Signmask x`.

{{rules dec64 | SignExt* ZeroExt* Trunc*}}

## Shifts

The distance may have 64 bits as well. If its upper half is not 0, all bits are shifted out.

{{rules dec64 | Lsh* Rsh*}}

## Rotations

By 32 the halves change places. By another constant, each half is made of bits of both.

{{rules dec64 | RotateLeft*}}

## Constants and comparisons

A comparison looks at the upper halves first, and at the lower ones only if those are equal.

{{rules dec64 | Const64 Eq64 Neq64 Less64* Leq64*}}
