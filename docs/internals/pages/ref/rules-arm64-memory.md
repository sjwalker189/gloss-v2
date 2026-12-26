title: arm64 rules: addresses, loads and stores
tab: arm64 rules: memory
chapter: R.17
place: 5
need: Reference, made from the text of the rules. All of them are optional.
search: The rewrite rules of the Gloss compiler that move the arithmetic of an address into the load or store of arm64, with offsets, symbols, indexes and scaled indexes.

A load or store of arm64 takes its address in one of three forms: a register and a constant, two registers, or a register and one that is shifted by the size of what is loaded. The rules move the sum that makes the address into the instruction.

The offset in `[off]` may have up to 32 bits. If it is too large for the instruction, the assembler adds an instruction of its own. A symbol in `{sym}` is the variable that the address belongs to: `canMergeSym` says that at most one of two is there, and `mergeSym` gives that one. Where code is linked at run time (`flag_dynlink`), the address of a global variable is itself loaded, and takes no offset. [arm64 rules](rules-arm64.md) explains the names. The rules further up are tried first.

## Loads

A load of what a store of the other kind of register has just written is a move between the registers. A load from memory that is never written is a constant.

{{rules ARM64 | MOVBload MOVBUload MOVHload MOVHUload MOVWload MOVWUload MOVDload FMOV(S|D|Q)load LDP FLDPQ}}

## Loads with an index

An index that is a constant becomes an offset, and one that is shifted by the size of the element is left to the instruction.

{{rules ARM64 | MOVBloadidx MOVBUloadidx MOVHloadidx* MOVHUloadidx* MOVWloadidx* MOVWUloadidx* MOVDloadidx* FMOVSloadidx* FMOVDloadidx*}}

## Stores

A store writes the lower bits of a register, so an extension before it does nothing.

{{rules ARM64 | MOVBstore MOVHstore MOVWstore MOVDstore FMOV(S|D|Q)store STP FSTPQ}}

## Stores with an index

As for loads: a constant index becomes an offset, a shifted one is left to the instruction, and an extension of what is stored goes.

{{rules ARM64 | MOVBstoreidx MOVHstoreidx* MOVWstoreidx* MOVDstoreidx* FMOVSstoreidx* FMOVDstoreidx*}}
