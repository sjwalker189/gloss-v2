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

arm64 has instructions that move a field of bits, given by its lowest bit and its width. `armBFAuxInt(lsb, width)` packs them as `lsb << 8 | width`, and `x.lsb()` and `x.width()` take them out. The mask of a field is a run of ones from bit 0 on:

{{check rulesch-gives ARM64}}
| Code | Value | Why |
| --- | --- | --- |
| `isARM64BFMask(0, 255, 0)` | `true` | 8 bits |
| `isARM64BFMask(56, 255, 0)` | `false` | 56 + 8 is not below 64 |
| `isARM64BFMask(0, -1, 1)` | `false` | 63 ones |
| `arm64BFWidth(-1, 60)` | `4` | shifted without a sign |

 The parameters of a conditional comparison are [packed too](../ref/ops.md#what-an-operation-keeps), but the pass that makes such operations is off.

## What else the code reads

Besides functions the code in a rule has names with a dot. An engine needs them before it can read a whole file of rules. These are all that stand in the files that an ordinary program meets: the general rules with `dec`, `divisible` and `divmod`, the two files of arm64 and the three of amd64. (Those for vectors and `dec64`, for machines with registers of 32 bits, read a few more.) The first column says what is read.

{{check rulesch-names}}
| Of | Written | What it is |
| --- | --- | --- |
| a value, a block | `.op` `.Type` `.args` `.uses` `.auxInt` `.aux` `.block` `.pos` `.Func` `.entry` | of a value: its operation, type, arguments (`x.args[1]` is the second), count of uses, number in 64 bits, reference, block and position; of a block its function, and of that the entry |
| a value, a block | `.rematerializeable(` | whether a value can be made again: its operation says so, and those of all its arguments have the flag `fixedReg` |
| a value, a block | `v.block.Func.pass.name` | the name of the pass: `opt`, `middle opt`, `late opt` and so on. The rules compare it with `opt` alone |
| a value, a block | `v.block.Func.ownAux.Fn.abi(` `obj.abiInternal` | whether the function has the ordinary convention for calls. An assembly function's wrapper may have another |
| a value, a block | `.useFMA(` | whether a product and a sum may be one instruction: true |
| a value, a block | `obj.LSym` | `fn_.(*obj.LSym)` is `fn_`, seen as a symbol |
| a type | `.size(` `.alignment(` `.numElem(` | of a type: its size and alignment in bytes, and the length of an array |
| a type | `.elem(` `.ptrTo(` | what a pointer points to, or a list or an array has; and `*T` for T |
| a type | `.fieldType(` `.fieldOff(` | the type and the offset of the field with this number. A pair and the results of a call have fields too |
| a type | `.hasPointers(` | whether a pointer is somewhere in it. A text, a list, a map, a channel, a function and an interface have one |
| a type | `.isInteger(` `.isSigned(` | a whole number, `uintptr` among them; one with a sign |
| a type | `.isPtr(` `.isPtrShaped(` | `*T` alone; and `*T`, `unsafe.Pointer`, a map, a channel or a function |
| a type | `.isBoolean(` `.isFloat(` `.isComplex(` `.isString(` `.isSlice(` `.isArray(` `.isStruct(` `.isInterface(` `.isFlags(` `.isSIMD(` | what the names say. No type of Gloss is complex |
| a type | `.compare(` `types.cmPeq` | `t.compare(u) == types.cmPeq`: whether the back end takes the two for one type. That is so if they are made in the same way from the same parts; a declared type is equal only to itself |
| common types | `.uInt8` `.uInt16` `.uInt32` `.uInt64` `.int8` `.int16` `.int32` `.int64` `.int` `.uintptr` `.bool` `.float32` `.float64` `.string` `.bytePtr` `.bytePtrPtr` `.intPtr` `.float32Ptr` `.float64Ptr` `.vec128` | after `typ`: the types `u8` to `string`, then `*u8`, `**u8`, `*int`, `*f32`, `*f64`, and 16 bytes in a register for vectors |
| common types | `types.types` `types.tuint8` `types.tuint32` `types.tuint64` | `types.types[types.tuint8]` is another way to write `typ.uInt8`, the same record |
| common types | `types.typeFlags` `types.typeMem` | the types of flags and of memory |
| common types | `types.newTuple(` | the type of a pair |
| a record | `.m` `.s` `.k` `.a` `.max` `.hi` `.lo` `.sum` `.carry` `.c` | parts of the records that [functions](#all-functions) give, with the types that stand there; and `.c` the number in the reference of kind `PanicBoundsC`, an `i64` |
| a record | `.val(` `.val8(` `.val16(` `.val64(` `.off(` `.canAdd32(` `.addOffset32(` `.lsb(` `.width(` | [packed numbers](#two-numbers-in-one) |
| a record | `.eq(` `.ne(` `.lt(` `.le(` `.gt(` `.ge(` `.ult(` `.ule(` `.ugt(` `.uge(` `.ltNoov(` `.leNoov(` `.gtNoov(` `.geNoov(` | [of known flags](#flags-and-conditions), what the conditions ask: `Equal`, `NotEqual`, `LessThan` and so on. `leNoov` is Z or N, `gtNoov` neither |
| numbers | `math.MinInt8` `math.MaxInt8` `math.MinInt16` `math.MaxInt16` `math.MinInt32` `math.MaxInt32` `math.MinInt64` `math.MaxInt64` | the smallest and the largest number of a type with a sign |
| numbers | `math.isNaN(` `math.sqrt(` `math.floor(` `math.ceil(` `math.trunc(` `math.roundToEven(` `math.copysign(` | as in `std.math` |
| numbers | `math.f32Bits(` `math.f64Bits(` `math.float32bits(` `math.float64bits(` `math.float32frombits(` `math.float64frombits(` | the bits of a floating-point number, and the number of bits |
| numbers | `bits.bitLength(` `bits.onesCount(` | the number of bits up to the highest one, and of ones, in the width of the argument |
| the machine | `config.ptrSize` `config.regSize` | 8 on both machines |
| the machine | `config.ctxt_.arch.byteOrder` | the lowest byte first. Only `readN` gets it |
| the machine | `config.ctxt_.flag_dynlink` | false, as Gloss makes no shared libraries |
| the machine | `buildcfg.AMD64` | the [level](../ref/settings.md) of the processor that the program is for, 1 if nothing is said |
| the machine | `repMoveThreshold` `repZeroThreshold` | 1408 bytes: larger pieces are copied or cleared by one instruction that repeats itself, on amd64 |
| the compiler | `base.convertHash.matchPos(` | false. It belongs to a way of finding mistakes in conversions |
| the compiler | `fe.debug_checknil(` | false: whether to print the nil checks that are removed |
| the compiler | `fe.stringData(` | [the symbol of a constant text](memory.md#what-is-in-a-symbol) |
| the compiler | `ir.syms.zerobase` | the symbol `runtime.zerobase`, the address of everything without a size |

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

{{check rulesch-ops isNonNegative}}
| Operation | Not negative if |
| --- | --- |
| `Const8` `Const16` `Const32` `Const64` | the number is at least 0, in its width |
| `StringLen` `SliceLen` `SliceCap` | always |
| `ZeroExt8to16` `ZeroExt8to32` `ZeroExt8to64` `ZeroExt16to32` `ZeroExt16to64` `ZeroExt32to64` | always |
| `Ctz8` `Ctz16` `Ctz32` `Ctz64` `Ctz8NonZero` `Ctz16NonZero` `Ctz32NonZero` `Ctz64NonZero` `BitLen8` `BitLen16` `BitLen32` `BitLen64` | always |
| `Rsh64Ux64` `Rsh32Ux64` | the count is a `Const64` above 0 |
| `Rsh64x64` `Rsh32x64` `Rsh16x64` `Rsh8x64` `Rsh64x32` `Rsh32x32` | the first argument is not negative |
| `SignExt8to32` `SignExt8to64` `SignExt16to32` `SignExt16to64` `SignExt32to64` | the argument is not negative. (`SignExt8to16` is missing) |
| `And8` `And16` `And32` `And64` | one of the two is not |
| `Or8` `Or16` `Or32` `Or64` `Xor8` `Xor16` `Xor32` `Xor64` `Div8` `Div16` `Div32` `Div64` `Mod8` `Mod16` `Mod32` `Mod64` | both are not |

Anything else gives false, which says "not known". Asking whether the type has a sign would be wrong: a value of SSA may have a type with a sign where the program had one without. The list could be longer. It stops where the pass that [[follows branches => 4.24]] finds more.

**Zero.** `isConstZero(v)` is true if v is nil, 0 or false, or is made of such parts, or is a part of such a value:

{{check rulesch-ops isConstZero}}
| Operation | Zero if |
| --- | --- |
| `ConstNil` | always |
| `Const8` `Const16` `Const32` `Const64` `ConstBool` `Const32F` `Const64F` | `auxInt` is 0. So -0.0 is not zero here, though `[0]` in a rule fits it |
| `StringMake` `IMake` `SliceMake` `ComplexMake` | all arguments are |
| `StringPtr` `StringLen` `SlicePtr` `SliceLen` `SliceCap` `ITab` `IData` `ComplexReal` `ComplexImag` | the argument is |

Constants of whole strings, lists and interfaces are not in it. The rules make them of parts before, `ConstInterface` an `IMake` of two `ConstNil`. Nor is `StructMake`.

**The upper bits are 0.** On both machines an operation of 32 bits makes the upper half of its register 0. Then an instruction that does so again can go. `zeroUpper32Bits(x, 3)` says whether the upper 32 bits of the register are known to be 0. `zeroUpper48Bits` and `zeroUpper56Bits` say the same of more bits, and are only asked on amd64.

All three are false at once if the type of x has a sign and less than 8 bytes. The register allocator may store such a value on the stack and load it again, with its sign. Otherwise the operation of x decides. An empty cell is false, and so is what is not in the table for the machine:

{{check rulesch-ops AMD64 zeroUpper32Bits zeroUpper48Bits zeroUpper56Bits}}
| Operation of amd64 | 32 | 48 | 56 |
| --- | --- | --- | --- |
| `MOVLconst` | yes | number 0 to 65535 | number 0 to 255 |
| `MOVQconst` | number 0 to 2^32 - 1 | number 0 to 65535 | number 0 to 255 |
| `MOVLQZX` `MOVLload` `MOVLloadidx1` `MOVLloadidx4` `CVTTSD2SL` | yes | | |
| `MOVWload` `MOVWloadidx1` | yes | yes | |
| `MOVWQZX` `MOVWloadidx2` | | yes | |
| `MOVBload` `MOVBloadidx1` | yes | | yes |
| `MOVBQZX` | | | yes |
| `ADDL` `SUBL` `ANDL` `ORL` `XORL` | yes | | |
| `ADDLconst` `SUBLconst` `ANDLconst` `ORLconst` `XORLconst` | yes | | |
| `ADDLload` `SUBLload` `ANDLload` `ORLload` `XORLload` | yes | | |
| `NEGL` `NOTL` `SHLL` `SHRL` `SARL` `SHLLconst` `SHRLconst` `SARLconst` | yes | | |
| `Arg`, which is loaded from the stack without a sign | 4 bytes | 2 bytes | 1 byte |
| `Phi` `Select0` `Select1` | see below | see below | see below |

{{check rulesch-ops ARM64 zeroUpper32Bits}}
| Operation of arm64 | 32 |
| --- | --- |
| `REV16W` `REVW` `RBITW` `CLZW` `EXTRWconst` `MULW` `MNEGW` `MADDW` `MSUBW` `UDIVW` `DIVW` `UMODW` `RORW` `RORWconst` | yes |
| `Arg` | no, whatever its size: it may be loaded with its sign |
| `Phi` `Select0` `Select1` | see below |

`MOVWload` and `MOVBload` are names on both machines. On arm64 they copy the sign, and are not in its table. Neither are its loads without a sign: rules of their own drop an extension behind those.

`Phi`, `Select0` and `Select1` are true if the second argument of the function is above 0, and the function is true of every argument of x with a number one less. Phis can use each other, so there has to be an end.

**An order for two operands.** `x < y` and `y > x` are the same comparison. If a function has both, one instruction should serve. So the rules bring each comparison into one order, with `canonLessThan(x, y)`:

1. If the operations are different, the one with the [smaller number](../ref/ops.md#the-order-of-the-numbers) is less.
2. Else, if their [positions](driver.md#the-result) are not of one file and line, the file with the smaller number, and in one file the earlier line. The files have their numbers in the order in which the compiler met them.
3. Else the value with the smaller number.

The last step is why the [numbers of new values](driver.md#the-result) matter to someone who compares with the compiler. Nothing depends on them otherwise.

## All functions

*Rules* counts the rules, as written, that call a function, in the files that an ordinary program meets. A name with N stands for one function for each width, and `iN` for the type of that width. The arguments and the result have the types of the compiler's source: the rules divide and compare with them. `T` is the type of the argument, whatever whole number that is.

{{table rulesch-helpers}}

`canSSA(t)` is `canBe` of [the builder](../build/state.md#which-variables-are-values), ten lines that ask for the size, the number of fields and arrays: whether a value may have this type at all. Rules that make a load or a `StructMake` ask it first.

## Testing your own

A function of one or two numbers of 8 bits can be tried with all of them, against a loop that says the same in the simplest way: count bits one by one, add in 32 bits and look whether the sum fits. What holds for 8 bits then holds for 64 if the width is the only thing that changes. For the constants of logical instructions make the list of all 5,334 from the definition, and try each of them and all their neighbours with one bit changed.
