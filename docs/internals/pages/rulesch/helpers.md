title: What the code in a rule can ask
tab: Helpers of the rules
chapter: 4.7
place: 1
need: Required are the functions that the rules of your first version call. The table at the end says how many rules call each.
search: The functions that the rewrite rules of the Gloss compiler call in their conditions and results, each with what it gives. It explains how numbers are kept and packed, which constants an instruction of arm64 can hold, flags that are known, and when a value is known not to be negative.

```text
(MOVDload [off1] {sym} (ADDconst [off2] ptr) mem)
	&& is32Bit(i64(off1)+off2)
	&& (ptr.op != opSB || !config.ctxt_.flag_dynlink)
	=> (MOVDload [off1+i32(off2)] {sym} ptr mem)
```

The left side of this rule says that an address is a sum with a constant. Whether the two constants together still fit into the instruction it cannot say, and that is what conditions are for. About a hundred functions do the asking. Most are a line long. This page and the next two have those that are not, and [the table](#all-functions) has all.

A mistake in one of them is worse than one in a rule. It is met only for some numbers, such as the smallest of a type, and the program that is compiled is wrong without a word. So where the numbers are few, the definitions of these pages are tried with all of them.

## The number of an operation

Every number beside an operation is kept in 64 bits. A narrower one is extended with its sign, although its type may have none. In a rule it has [its own type](language.md#names). So reading cuts, and writing extends:

| Type in the rule | Read from `auxInt` | Written to `auxInt` |
| --- | --- | --- |
| `bool` | whether it is not 0 | 1 or 0 |
| `i8` `i16` `i32` `i64` | its lowest bits, as that type | extended with the sign |
| `u8` | its lowest 8 bits | the bits as an `i8`, extended with the sign: 200 becomes -56 |
| `f64` | the 64 bits as an `f64` | its bits |
| `f32` | the 64 bits as an `f64`, made an `f32` | the bits of the same number as an `f64` |

There is no type without a sign but `u8`. Only instructions for vectors have a number of that type. A rule that means one says so: `u32(c) < u32(d)`.

Everything in between is Gloss's arithmetic in the type of the number. It wraps round, and a shift by the whole width or more gives 0, or -1 for a negative number shifted to the right. The width can decide:

{{check rulesch-gives}}
| Code | Value | Why |
| --- | --- | --- |
| `oneBit(i8(-128))` | `true` | -128 - 1 is 127 in 8 bits, and `-128 & 127` is 0 |
| `oneBit(i64(-128))` | `false` | in 64 bits many bits are set |
| `isPowerOfTwo(i8(-128))` | `false` | not above 0 |
| `isPowerOfTwo(u8(128))` | `true` | |
| `log8u(u8(128))` | `7` | |
| `nlz16(i16(1))` | `15` | |
| `nlz8(i8(0))` | `8` | |
| `ntz32(i32(0))` | `32` | |
| `ntz64(i64(0))` | `64` | |
| `is32Bit(i64(1) << 31)` | `false` | the largest `i32` is one less |
| `is32Bit(-(i64(1) << 31))` | `true` | |
| `uaddOvf(i64(-1), i64(1))` | `true` | -1 is the largest number without a sign |
| `i32(-1) << 32` | `0` | |
| `i32(-8) >> 40` | `-1` | |

An engine that keeps all numbers in 64 bits, and forgets the width for `oneBit`, gets nearly every function of std right. Four of 14,581 are wrong: those with a table of hashes, whose bytes are compared with 128.

## Two numbers in one

An operation has one number. amd64 has instructions that store a constant at an address with an offset, and need two. Both are packed into `auxInt`, the value in the upper 32 bits and the offset in the lower. In rules this is a `ValAndOff`:

| Written | Gives |
| --- | --- |
| `makeValAndOff(val, off)` | `val << 32` plus `off` as a number of 32 bits without a sign |
| `x.val()` `x.val64()` | the upper 32 bits with their sign, as `i32` or `i64` |
| `x.val16()` `x.val8()` | the lowest 16 or 8 bits of the value |
| `x.off()` `x.off64()` | the lower 32 bits with their sign |
| `x.canAdd32(n)` `x.canAdd64(n)` | whether offset plus n fits into 32 bits |
| `x.addOffset32(n)` `x.addOffset64(n)` | the same value with the offset n larger. An error if it does not fit: `canAdd` is asked first |

{{check rulesch-gives}}
| Code | Value |
| --- | --- |
| `makeValAndOff(-1, -8).val()` | `-1` |
| `makeValAndOff(-1, -8).off()` | `-8` |
| `makeValAndOff(300, 0).val8()` | `44` |
| `makeValAndOff(1, 2147483647).canAdd32(1)` | `false` |

If the offset were added with its sign, a negative one would take 1 from the value.

arm64 has instructions that move a field of bits, given by its lowest bit and its width. `armBFAuxInt(lsb, width)` packs them as `lsb << 8 | width`, and `x.lsb()` and `x.width()` take them out. The parameters of a conditional comparison are [packed too](../ref/ops.md#what-an-operation-keeps), but the pass that makes such operations is off.

## What an instruction can hold

An `ADD` of arm64 has room for a constant of 12 bits, which may be shifted by 12. `isARM64addcon(n)` is true for 0 to 4095 and for the multiples of 4096 up to 4095 times 4096. A negative one is not, and becomes a `SUB` by a rule.

`AND`, `ORR` and `EOR` have a stranger rule. Their constant is a **run of ones**, turned round by any number of bits, in a unit of 2, 4, 8, 16, 32 or 64 bits that is repeated until it fills the register. All zeros and all ones are not possible. There are 5,334 such numbers.

```pseudo | Whether a logical instruction of arm64 can hold the 64 bits x.
if x is 0, or all ones: return false
size <- 64
while size > 2 and
        x turned by size / 2 is x:
    size <- size / 2
unit <- the lowest size bits of x
if the highest bit of unit is set:
    turn over each of the size bits
            of unit
shift unit right until its lowest bit is 1
return whether unit and unit + 1 have no
        bit in common
```

If the highest bit of the unit is set, a run of ones may go over its edge. Then the zeros are a run that does not, so the unit with its bits turned over is looked at. A run of ones from bit 0 on is one less than a power of two.

{{check rulesch-gives ARM64}}
| Code | Value | |
| --- | --- | --- |
| `isARM64bitcon(u64(0xff))` | `true` | eight ones |
| `isARM64bitcon(u64(0xff00ff00ff00ff00))` | `true` | units of 16 bits |
| `isARM64bitcon(u64(0x8000000000000001))` | `true` | two ones, over the edge |
| `isARM64bitcon(u64(0x5555555555555555))` | `true` | units of 2 bits |
| `isARM64bitcon(u64(5))` | `false` | two runs |
| `isARM64addcon(i64(4096))` | `true` | 1 shifted by 12 |
| `isARM64addcon(i64(4097))` | `false` | |

How the bits of the instruction are found is [the assembler's work](../ref/arm64-cases.md). Here only the answer yes or no is needed. If it is no, the constant goes into a register first.

## Flags and conditions

If both operands of a comparison are constants, its [[flags]] are known. On arm64 they are then the number of an operation `FlagConstant`, four bits: N is 1, Z is 2, C is 4 and V is 8.

```pseudo | The flags of x - y and of x + y, in 32 or 64 bits. r is the result in that width.
of x - y:
    N <- r < 0
    Z <- r = 0
    C <- y <= x, both without a sign
    V <- x >= 0 and y < 0 and r < 0, or
            x < 0 and y >= 0 and r >= 0
of x + y:
    N, Z as above
    C <- r < x, both without a sign
    V <- x >= 0 and y >= 0 and r < 0, or
            x < 0 and y < 0 and r >= 0
```

`x + y` and `x - (-y)` do not give the same flags: with y = 0 they differ in C, and with the smallest number for y in V. `logicFlags64(x)` has N and Z of x, and the others 0.

A condition is an operation with flags as its argument. These are the conditions with what they ask, their opposite, and what they become when the two operands are exchanged:

{{check rulesch-conditions}}
| Condition | Holds if | `arm64Negate` | `arm64Invert` |
| --- | --- | --- | --- |
| `Equal` | Z | `NotEqual` | `Equal` |
| `NotEqual` | not Z | `Equal` | `NotEqual` |
| `LessThan` | N is not V | `GreaterEqual` | `GreaterThan` |
| `LessEqual` | Z, or N is not V | `GreaterThan` | `GreaterEqual` |
| `GreaterThan` | not Z, and N is V | `LessEqual` | `LessThan` |
| `GreaterEqual` | N is V | `LessThan` | `LessEqual` |
| `LessThanU` | not C | `GreaterEqualU` | `GreaterThanU` |
| `LessEqualU` | Z, or not C | `GreaterThanU` | `GreaterEqualU` |
| `GreaterThanU` | not Z, and C | `LessEqualU` | `LessThanU` |
| `GreaterEqualU` | C | `LessThanU` | `LessEqualU` |
| `LessThanNoov` | N | `GreaterEqualNoov` | |
| `GreaterEqualNoov` | not N | `LessThanNoov` | |
| `LessThanF` | | `NotLessThanF` | `GreaterThanF` |
| `LessEqualF` | | `NotLessEqualF` | `GreaterEqualF` |
| `GreaterThanF` | | `NotGreaterThanF` | `LessThanF` |
| `GreaterEqualF` | | `NotGreaterEqualF` | `LessEqualF` |
| `NotLessThanF` | | `LessThanF` | `NotGreaterThanF` |
| `NotLessEqualF` | | `LessEqualF` | `NotGreaterEqualF` |
| `NotGreaterThanF` | | `GreaterThanF` | `NotLessThanF` |
| `NotGreaterEqualF` | | `GreaterEqualF` | `NotLessEqualF` |

The opposite of `LessThanF` is not `GreaterEqualF`. If one of the numbers is a NaN neither of the two holds, and the opposite of a condition must hold whenever it does not. So there are conditions `Not...F` of their own.

`Noov` conditions are for the flags of a sum that is compared with 0, as a number that has wrapped round: V says nothing there.

Exchanged operands are the operation `InvertFlags`. A comparison with a constant wants it on the right, so `5 < x` becomes a comparison of x with 5 and an `InvertFlags`. Then a rule for each condition takes that away. It never reaches an instruction. It turns the condition round for another order of the operands, and not into its opposite.

## What is known of a value

**Not negative.** `isNonNegative(v)` looks at the operation of v:

| Operation | Not negative if |
| --- | --- |
| `Const8` to `Const64` | the number is at least 0, in its width |
| `StringLen` `SliceLen` `SliceCap`, every `ZeroExt`, `Ctz` and `BitLen` | always |
| `Rsh64Ux64` `Rsh32Ux64` | the count is a `Const64` above 0 |
| `Rsh64x64` `Rsh32x64` `Rsh16x64` `Rsh8x64` `Rsh64x32` `Rsh32x32`, and every `SignExt` but `SignExt8to16` | the first argument is not negative |
| `And8` to `And64` | one of the two is not |
| `Or`, `Xor`, `Div` and `Mod` of 8 to 64 bits with a sign | both are not |

Anything else gives false, which says "not known". Asking whether the type has a sign would be wrong: a value of SSA may have a type with a sign where the program had one without. The list could be longer. It stops where the pass that [[follows branches => 4.24]] finds more.

**The upper bits are 0.** On both machines an operation of 32 bits makes the upper half of its register 0. Then an instruction that does so again can go. `zeroUpper32Bits(x, 3)` is true in these cases, and false for any other:

- never, if the type of x has a sign and less than 8 bytes. The register allocator may store such a value on the stack and load it again, with its sign;
- for these operations of amd64: `MOVLconst`, `MOVLQZX`, `CVTTSD2SL`, the loads `MOVLload`, `MOVWload` and `MOVBload` and these with `idx1`, `MOVLloadidx4`, the five operations `ADDL`, `SUBL`, `ANDL`, `ORL` and `XORL`, each also with `const` and with `load`, `NEGL`, `NOTL`, and `SHLL`, `SHRL` and `SARL`, each also with `const`; and for a `MOVQconst` whose number has no higher bits;
- for these of arm64: `REV16W`, `REVW`, `RBITW`, `CLZW`, `EXTRWconst`, `MULW`, `MNEGW`, `MADDW`, `MSUBW`, `UDIVW`, `DIVW`, `UMODW`, `RORW` and `RORWconst`;
- for an `Arg` of 4 bytes on amd64, which is loaded from the stack;
- for a `Phi`, a `Select0` or a `Select1`, if the 3 has not been counted down to 0 and it is true of all arguments with a number one less. Phis can use each other, so there has to be an end.

`zeroUpper48Bits` and `zeroUpper56Bits` are only asked on amd64. The first is true for `MOVWQZX`, `MOVWload` and that with `idx1` and `idx2`, the second for `MOVBQZX`, `MOVBload` and that with `idx1`. Both are true for a `MOVLconst` or `MOVQconst` whose number is small enough, for an `Arg` of 2 or 1 bytes, and through phis as above.

**An order for two operands.** `x < y` and `y > x` are the same comparison. If a function has both, one instruction should serve. So the rules bring each comparison into one order, with `canonLessThan(x, y)`:

1. If the operations are different, the one with the [smaller number](../ref/ops.md#the-order-of-the-numbers) is less.
2. Else, if their lines in the source are different, the file with the smaller number, and in one file the earlier line.
3. Else the value with the smaller number.

The last step is why the [numbers of new values](driver.md#the-result) matter to someone who compares with the compiler. Nothing depends on them otherwise.

## What else the code reads

Besides functions the code in a rule has names with a dot. This is all of them, in the files that an ordinary program meets.

{{check rulesch-names}}
| Written | What it is |
| --- | --- |
| `.op` `.Type` `.args` `.uses` `.auxInt` `.aux` `.block` `.pos` `.Func` `.entry` | of a value: its operation, type, arguments (`x.args[1]` is the second), count of uses, number in 64 bits, reference, block and position; of a block its function, and of that the entry |
| `.rematerializeable(` | whether a value can be made again: its operation says so, and those of all its arguments have the flag `fixedReg` |
| `.uInt8` `.uInt16` `.uInt32` `.uInt64` `.int8` `.int16` `.int32` `.int64` `.int` `.uintptr` `.bool` `.float32` `.float64` `.string` `.bytePtr` `.bytePtrPtr` `.intPtr` `.float32Ptr` `.float64Ptr` `.vec128` | after `typ`: the types `u8` to `string`, then `*u8`, `**u8`, `*int`, `*f32`, `*f64`, and 16 bytes in a register for vectors |
| `types.types` `types.tuint8` `types.tuint32` `types.tuint64` | `types.types[types.tuint8]` is another way to write `typ.uInt8`, the same record |
| `types.typeFlags` `types.typeMem` | the types of flags and of memory |
| `types.newTuple(` | the type of a pair |
| `.size(` `.alignment(` `.numElem(` | of a type: its size and alignment in bytes, and the length of an array |
| `.elem(` `.ptrTo(` | what a pointer points to, or a list or an array has; and `*T` for T |
| `.fieldType(` `.fieldOff(` | the type and the offset of the field with this number. A pair and the results of a call have fields too |
| `.hasPointers(` | whether a pointer is somewhere in it. A text, a list, a map, a channel, a function and an interface have one |
| `.isInteger(` `.isSigned(` | a whole number, `uintptr` among them; one with a sign |
| `.isPtr(` `.isPtrShaped(` | `*T` alone; and `*T`, `unsafe.Pointer`, a map, a channel or a function |
| `.isBoolean(` `.isFloat(` `.isComplex(` `.isString(` `.isSlice(` `.isArray(` `.isStruct(` `.isInterface(` `.isFlags(` `.isSIMD(` | what the names say. No type of Gloss is complex |
| `.compare(` `types.cmPeq` | `t.compare(u) == types.cmPeq`: whether the back end takes the two for one type |
| `.m` `.s` `.k` `.a` `.max` `.hi` `.lo` `.sum` `.carry` `.c` | parts of the records that functions give, see below; and `.c` the number in the reference of kind `PanicBoundsC` |
| `.val(` `.val8(` `.val16(` `.val64(` `.off(` `.canAdd32(` `.addOffset32(` `.lsb(` `.width(` | [packed numbers](#two-numbers-in-one) |
| `.eq(` `.ne(` `.lt(` `.le(` `.gt(` `.ge(` `.ult(` `.ule(` `.ugt(` `.uge(` `.ltNoov(` `.leNoov(` `.gtNoov(` `.geNoov(` | [of known flags](#flags-and-conditions), what the conditions ask: `Equal`, `NotEqual`, `LessThan` and so on. `leNoov` is Z or N, `gtNoov` neither |
| `math.MinInt8` `math.MaxInt8` `math.MinInt16` `math.MaxInt16` `math.MinInt32` `math.MaxInt32` `math.MinInt64` `math.MaxInt64` | the smallest and the largest number of a type with a sign |
| `math.isNaN(` `math.sqrt(` `math.floor(` `math.ceil(` `math.trunc(` `math.roundToEven(` `math.copysign(` | as in `std.math` |
| `math.f32Bits(` `math.f64Bits(` `math.float32bits(` `math.float64bits(` `math.float32frombits(` `math.float64frombits(` | the bits of a floating-point number, and the number of bits |
| `bits.bitLength(` `bits.onesCount(` | the number of bits up to the highest one, and of ones, in the width of the argument |
| `config.ptrSize` `config.regSize` | 8 on both machines |
| `config.ctxt_.arch.byteOrder` | the lowest byte first. Only `readN` gets it |
| `config.ctxt_.flag_dynlink` | false, as Gloss makes no shared libraries |
| `buildcfg.AMD64` | the [level](../ref/settings.md) of the processor that the program is for, 1 if nothing is said |
| `repMoveThreshold` `repZeroThreshold` | 1408 bytes: larger pieces are copied or cleared by one instruction that repeats itself, on amd64 |
| `v.block.Func.pass.name` | the name of the pass, `opt` or `late opt` |
| `.useFMA(` | whether a product and a sum may be one instruction: true |
| `v.block.Func.ownAux.Fn.abi(` `obj.abiInternal` | whether the function has the ordinary convention for calls. An assembly function's wrapper may have another |
| `base.convertHash.matchPos(` | false. It belongs to a way of finding mistakes in conversions |
| `fe.debug_checknil(` | false: whether to print the nil checks that are removed |
| `fe.stringData(` | [the symbol of a constant text](memory.md#what-is-in-a-symbol) |
| `ir.syms.zerobase` | the symbol `runtime.zerobase`, the address of everything without a size |
| `obj.LSym` | `fn_.(*obj.LSym)` is `fn_`, seen as a symbol |

## All functions

*Rules* counts the rules, as written, that call a function, in the files that an ordinary program meets. A name with N stands for one function for each width.

{{table rulesch-helpers}}

## Testing your own

A function of one or two numbers of 8 bits can be tried with all of them, against a loop that says the same in the simplest way: count bits one by one, add in 32 bits and look whether the sum fits. What holds for 8 bits then holds for 64 if the width is the only thing that changes. For the constants of logical instructions make the list of all 5,334 from the definition, and try each of them and all their neighbours with one bit changed.
