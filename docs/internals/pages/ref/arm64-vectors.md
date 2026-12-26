title: arm64: scalable vectors
tab: arm64 scalable vectors
chapter: R.22
place: 1
need: Reference, and optional: nothing in the compiler, the runtime or std uses these instructions. The tables are made from the assembler's source each time the site is, and every instruction is assembled and read back.
search: The 1,395 instructions for scalable vectors (SVE and SVE2) in the Gloss assembler for arm64, with their constant bits, their operands, and the rules by which each operand becomes bits, an example of each with its word and its text in ARM's syntax. This is the assembler's second encoder, which is driven by data.

A scalable vector register, `Z0` to `Z31`, has as many bits as the processor was built with, from 128 to 2048, and a program is written without knowing how many. A predicate register, `P0` to `P15`, has one bit for each byte of a vector, and says which elements take part.

These instructions do not go through [the table of rows](arm64.md). The assembler has a second encoder for them, which knows nothing about any instruction: all is in its tables. It is switched on by the experiment `simd`, with `GLOSS_EXPERIMENT=simd`; without it the names are known, and every use is refused.

## How an instruction is encoded

Each instruction has **fixed bits** and a list of operands. Each operand has a class, and a rule for every value in it. A rule gives some bits of the word, or refuses the value. The word is the fixed bits with the bits of all rules added:

```pseudo
encode(op, operands):
  for each instruction i of op, in order:
    if every operand has its class in i:
      word = fill(i, operands)
      if word: return word
  refuse

fill(i, operands):
  word = i.fixed
  fields = {}
  for each value v of each operand:
    bits, name = rule(v)
    if the rule refuses v: return none
    if v is a size:
      if not agrees(i, bits): return none
    if name in fields:
      if fields[name] != bits: return none
    fields[name] = bits
    word = word | bits
  return word
```

The names of the fields matter. In `ZADD Z1.H, Z3.H, Z3.H` both the second and the third operand give the field `Zdn`, so they have to be one register, and all three give `size`, so they have to have elements of one size. That is how the table says what belongs together, with no code for it. A rule with the bits `nothing` takes no part in this, and one without a field, such as `0 where v == H`, only looks.

The first instruction that takes the operands is used.

A rule sees the number of a register, and `P3.B` has the same as `Z3.B`. The name of the field says which kind is meant: one that begins with `Z` takes scalable vectors only, with `P` predicates and with `V` vectors of 128 bits.

An instruction may be for one size only, though the rules of its operands are for all. `agrees` finds that out. If the fixed bits have some of the bits that the rule of a size can give, the rule has to give the same: `ZDUP` has the size D in its fixed bits, so `ZDUP R1, Z3.B` is refused. Two cases cannot be seen in the bits, and the assembler has a list of the opcodes:

- The size B has no bits. So `ZANDVB`, `ZCLASTAB`, `ZCLASTBB`, `ZCPYB`, `ZEORVB`, `ZINSRB`, `ZLASTAB`, `ZLASTBB`, `ZORVB`, `ZSMAXVB`, `ZSMINVB`, `ZUMAXVB` and `ZUMINVB` take B only.
- The register of `ZCLASTAW`, `ZCLASTBW`, `ZCPYW`, `ZDUPW`, `ZINDEXW`, `ZINSRW`, `ZLASTAW` and `ZLASTBW` has 32 bits. It goes with B, H and S, and not with D.

## The values of an operand

The classes, the way an operand is written, and its values in the order in which the rules stand:

| Class | Written | Values |
| --- | --- | --- |
| `ARNG` | `Z1.H`, `P1.B`, `V1.B16` | register, size |
| `PREG`, `ZREG` | `P1`, `PN8`, `Z1` | register |
| `PREGZM` | `P1.Z`, `P1.M` | register, `Z` or `M` |
| `ARNGIDX` | `Z1.H[3]` | register, size, index |
| `PREGIDX`, `ZREGIDX` | `PN8[1]`, `Z1[1]` | register, nothing, index |
| `SPZGREG`, `VREG` | `R1`, `RSP`, `V1` | 0, register |
| `IMM` | `$3`, `$(0.5)` | the constant |
| `REGLIST1` to `REGLIST4` | `[Z1.B, Z2.B]` | register and size of the first, then of the next, and so on |
| `REGLIST_RANGE` | `[Z4.B-Z7.B]` | register and size of the first, then of the last |
| `SPECIAL` | `VLx2`, `PLDL1KEEP` | the name |
| `MEMOFF` | `8(R1)`, `8(Z1.D)` | base register, its size, offset |
| `MEMOFFMULVL` | `(VL*2)(R1)`, `(-VL*2)(R1)` | base register, its size, how many times the length of a vector |
| `MEMEXT` | `(R2<<1)(R1)`, `(Z2.D.UXTW<<2)(R1)` | base register, its size, index register, its size, kind of extension, shift |

A register is its number, 0 to 31. `PN0` to `PN15` are 16 to 31, and `RSP` is 63, so that its lower five bits are 31 too and it is not `ZR`. The kind of extension is 1 for `UXTW`, 2 for `SXTW`, 4 for a shift without one, and 0 for neither. In a `MEMEXT` a rule for a field that begins with `R` takes general registers only, and one that begins with `Z` scalable ones only. A few loads may be written without the index register of their `MEMEXT`, as `ZLDFF1B (R1), P1.Z, [Z2.B]`: then its value is `none`, for which their rule gives `ZR`, and the three values after it are not looked at. For `ZFCPY` and `ZFDUP` the constant is first made into its [8 bits](arm64-cases.md#helpers); for the few others with a constant such as `$(0.5)` it is the 32 bits of the number, written in hexadecimal in the rules.

Operands are written in the opposite order to ARM's, as everywhere: the result is last. The opcodes are ARM's names with a `Z` in front if the instruction has a vector, or a `P` if only predicates, and some have a letter at the end for the size of a register that is not a vector.

## How to read a rule

`Zm: v<<16 where v <= 7` fills the field `Zm`, and refuses a register above 7. In `size: B => 0, H => 1<<22` any other size is refused. The rule `0` takes any value, and gives nothing. Of several rules with a semicolon between them, the first that takes the value counts.

A few rules are too long for a line, and have a name here. `T` is the size of the operand's own elements, 0 for B to 4 for Q, and `next` that of the operand after it.

```arm64-def | The index of an element, above the 1 that says its size: `T` is the size of the operand's elements, 0 for B to 4 for Q.
def place(v, z) {
	must 0 <= v && v < 16>>z
	v<<(17 + z)
}
```

```arm64-def | The same for an index into 512 bits. The lower five bits and the two above them stand apart.
def place512(v, z) {
	must 0 <= v && v < 64>>z
	w = v<<(1 + z)
	(w & 31)<<16 | w>>5<<22
}
```

```arm64-def | A shift by a constant. `next` is the size of the elements of the next operand. The opcodes that narrow count in elements of half that size.
def shift3(v, lo, mid, top) {
	must 0 <= next && next <= 3
	must 0 <= v && v < 8<<next
	narrows = op in [ZRSHRNB, ZRSHRNT, ZSHRNB, ZSHRNT, ZSQRSHRNB, ZSQRSHRNT, ZSQRSHRUNB, ZSQRSHRUNT, ZSQSHRNB, ZSQSHRNT, ZSQSHRUNB, ZSQSHRUNT, ZUQRSHRNB, ZUQRSHRNT, ZUQSHRNB, ZUQSHRNT]
	right = narrows || op in [ZASR, ZLSR, ZURSHR, ZASRD, ZSRSHR, ZURSRA, ZUSRA, ZXAR, ZSRI, ZSRSRA, ZSSRA]
	e = if narrows { 4<<next } else { 8<<next }
	must !right || v != 0
	c = if right { 2*e - v } else { e + v }
	(c & 7)<<lo | (c>>3 & 3)<<mid | (c>>5 & top)<<22
}
```

```arm64-def | A narrowing shift of two registers.
def narrow(v) {
	must next == 1 || next == 2
	e = 4<<next
	must 1 <= v && v <= e
	(2*e - v & 31)<<16
}
```

```arm64-def | A bit mask, repeated to 64 bits first.
def mask(v) {
	must 0 <= next && next <= 3
	must next == 3 || -(1<<((8<<next) - 1)) <= v && v < 1<<(8<<next)
	x = match next {
		0 => (v & 0xff) * 0x0101010101010101
		1 => (v & 0xffff) * 0x0001000100010001
		2 => (v & 0xffffffff) * 0x0000000100000001
		3 => v
	}
	must bitmask(x, 64) >= 0
	bitmask(x, 64)>>5
}
```

```arm64-def | A number of 32 bits for floating point as one of 64, if it is not 0.
def wide(b) {
	(b>>31 & 1)<<63 | ((b>>23 & 255) + 896)<<52 | (b & 0x7fffff)<<29
}
```

## The operands

An operand is named by its class and a number, in the order of their first use. The names are this page's: the source has longer ones, and several copies of the same rules. The rules of one operand are separated by `/`, one for each value of the class.

{{table arm64-vector-operands}}

## The instructions

The text in the first column is that of the source, in ARM's manner with the operands turned around: `<T>` is a size, `{ }` a list, and what stands in `{, }` may be left out. The operands are named by the table above; the box there finds one, and the instructions that have it. The example has been found by the rules: the first registers and sizes that fit together.

The last column was read by LLVM 22. It knows a dozen of them that LLVM 21 does not.

{{table arm64-vectors}}
