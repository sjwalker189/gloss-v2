title: arm64: system registers and operations
tab: arm64 system registers
chapter: R.22
place: 2
need: Reference. The tables are made from the assembler's source each time the site is.
search: The system registers that the Gloss assembler knows by name for arm64, with their five numbers and whether they are read or written; the operations on address tables and caches for TLBI and DC; and the numbers of the prefetch hints.

`MRS TPIDR_EL0, R4` reads a register of the system, and `MSR R4, TPIDR_EL0` writes one. The instruction names it by five numbers, 16 bits in all, and the assembler has a table from the names to the numbers. The assembly of the tree names few of them: the clock, `CNTVCT_EL0` and `CNTFRQ_EL0`; what the processor can do, `ID_AA64ISAR0_EL1`, `ID_AA64ISAR1_EL1`, `ID_AA64PFR0_EL1`, `MIDR_EL1` and `DCZID_EL0`; and `NZCV`, `FPSR` and `DIT`, which are saved and put back. A rebuild needs only these. A name from a newer manual is not known here. Such an instruction can be written as a word, as the runtime does for the register with the address of the thread's data: `WORD $0xd53bd040` is `MRS TPIDR_EL0, R0`.

## The bits

```bits 32 d53bd044 | `MRS TPIDR_EL0, R4`: the name gives the bits from 20 to 5
31-22 = 1101010100
21 L = 1 : 1 reads the register, 0 writes it
20-19 op0 = 11
18-16 op1 = 011
15-12 CRn = 1101
11-8 CRm = 0000
7-5 op2 = 010
4-0 Rt = 00100 : `R4`
```

*Bits* in the table is the five numbers in their places, `op0<<19 | op1<<16 | CRn<<12 | CRm<<8 | op2<<5`. The word for a read is `0xd5300000 | bits | Rt`, and for a write `0xd5100000 | bits | Rt`. Bit 20, the upper one of `op0`, is set in both constants, for only `op0` 2 and 3 are registers.

A register that is only read is refused in `MSR`, and one that is only written in `MRS`. A bit of the processor's state can also be set by a constant: `MSR $3, DAIFSet` is [case 37](arm64-cases.md#the-system), and `DAIFSet` and `DAIFClr` are names for that form alone.

## The registers

The numbers of all but one agree with those that LLVM has for the names. `GMID_EL1` is wrong: ARM's number is op0 3, op1 1, CRn 0, CRm 0 and op2 4, or `0x190080`. For the names `AMEVCNTR04_EL0` to `AMEVCNTR015_EL0` and `AMEVTYPER04_EL0` to `AMEVTYPER015_EL0` LLVM has none. `ICV_` registers have the numbers of the `ICC_` ones, and are what a virtual machine finds there.

{{table arm64-registers}}

## Operations by name

`TLBI` discards entries of the tables of addresses, and `DC` works on the caches. Each operation is a system instruction, with *Bits* in the places above and op0 1: the word is `0xd5080000 | bits | Rt`, where `Rt` is 31 if no register follows. [Case 107](arm64-cases.md#the-system) checks that the operation fits the opcode, and that there is a register exactly if one is needed.

`AT` and `IC` have no names for their operations. They are written with the bits as a constant, `IC $0x37520, R4`, which is [case 50](arm64-cases.md#the-system).

{{table arm64-operations}}

## Hints

`PRFM` tells the processor that memory will be used, and `RPRFM` the same of a range. Neither changes what a program does. `PLD` is for a load, `PST` for a store and `PLI` for instructions; `L1` to `L3` is the cache, and `STRM` says that the data is used once.

{{table arm64-hints}}
