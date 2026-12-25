title: Relocation types
tab: Relocation types
chapter: R.25
need: Reference. The numbers are made from the source each time the site is. What each type computes is written by hand and held to the bytes of the running program's executables.
search: The types of relocations in Gloss objects for arm64 and amd64: number, size, the formula, the bits of the instruction that get the value, the limits, and who uses each. The markers that change no bytes, the types that only the linker has, weak references, and the numbers for other machines.

A [[relocation]] says that some bytes of a symbol depend on an address that is not known yet. It has a place, a size, a type, a symbol and a number to add. The type says what to compute from these and which bits get it. [[Chapter 5.2 => 5.2]] explains how the assembler makes them, and [[chapters 6.7 => 6.7]] and [[6.9 => 6.9]] how the linker has the addresses to work them out. The record is on the page on [object files](object-file.md#the-records).

{{dump asm main :: rel 116 :: $ | R_ARM64_PCREL_LDST64 | The relocations of `main`: the place and its size, the type, the symbol and the number.}}

## The notation

V is the number that a relocation computes.

| Term | Meaning |
| --- | --- |
| `S` | the address of the symbol |
| `A` | the number to add, from the relocation |
| `P` | the address of the place: that of the symbol the relocation belongs to, and its offset |
| `N` | the size of the place in bytes |
| `Page(x)` | x with its lowest 12 bits set to 0 |
| `Sect(S)` | the start of the section that `S` is in. For code it is the start of the first section of code |
| `Unit(S)` | the address of the function that is first in the linker's list for the object that `S` is from, where its unit of debug information begins |
| `Index(S)` | the number of the function `S` in the list of its unit in `.debug_addr`, from 0 |

*Bits* says where V goes. `all = V` means the place is a number of its size, with the lowest byte first. For an instruction, `1:` stands for the first word of 4 bytes and `2:` for the second, and `23-5 = V 32-14` puts the bits 32 to 14 of V into the bits 23 to 5 of the word. The other bits stay as they are, and the assembler has left zeros where V goes. `LEB128 = V` writes 7 bits to a byte, the lowest first, with the highest bit set in all bytes but the last, and fills up the size: 1 in 3 bytes is `81 80 00`.

If V is outside of *Limits*, the linker stops with an error. Both ends belong to them.

## Types that change bytes

{{table reloc-types}}

*On* names the machines whose objects have the type, for the running program and the packages it imports.

```bits 32 | `adrp`, and the bits of V that go into it.
31 = 1
30-29 V13-12
28-24 = 10000
23-5 V32-14
4-0 Rd : the register
```

An address in arm64 code takes two instructions. `adrp` gives the start of a page of 4096 bytes, by its distance from the page that the instruction is in, and the second instruction adds the last 12 bits. In a load or store these bits count in units of its size, so the lowest are not there and have to be zero. A single relocation of 8 bytes covers both instructions, which stand side by side.

On amd64 a distance counts from the end of the place, since the processor adds it to the address of the next instruction. If bytes of the instruction follow the place, as a constant does in `CMPL $0, x(SB)`, the assembler has made `A` smaller by their number.

`R_ADDROFF` counts from the start of the section. A type descriptor thus needs 4 bytes for a reference to another, and no change if the program is moved. The linker also makes some of 8 bytes, in the debug information. In `R_ARM64_TLS_LE` the 16 is the size of what the system keeps at the start of a thread's block. In `R_TLS_LE` the 8 is the size of the variable, which is the last thing before the block that FS points at.

The limit 32677 is what the source has. The instruction could take 65535, and 32767 may have been meant. The one variable that uses it is at 16.

## Weak references

The highest bit of the type, 0x8000, makes a [[weak relocation]]: it does not keep its symbol in the program. If nothing else does, the linker puts something harmless into the place.

{{check reloc-weak}}
| Type | Used for | What V is made from, if the symbol was left out |
| --- | --- | --- |
| `R_ADDR` | the methods in an interface's table of a type | the address of `runtime.unreachableMethod`, which stops the program |
| `R_ADDROFF` | from a type to the type of a pointer to it | `0` in place of V |
| `R_CALL` | on amd64, the call that fills in a global map | the address of `runtime.mapinitnoop`, which returns |
| `R_CALLARM64` | on arm64, the same | the address of `runtime.mapinitnoop` |

## Symbols of shared libraries

The address of a function in a shared library is known only when the program starts. Of the three machines only macOS has such functions in every program. The linker makes an entry of 8 bytes for each in the section `__got`, which the dynamic loader fills in, and for each that is called a **stub** of 12 bytes in `__symbol_stub1`, which jumps to where the entry says:

{{check reloc-stub}}
| Word | Instruction | Its relocation |
| --- | --- | --- |
| `90000010` | `adrp x16, entry` | `R_ARM64_GOT` |
| `f9400211` | `ldr x17, [x16, entry]` | `R_ARM64_GOT` |
| `d61f0220` | `br x17` | none |

Then it changes the relocation that led there. `A` has to be 0 in the first two:

- `R_CALLARM64` gets the address of the stub in place of `S`.
- `R_ADDRARM64` in code becomes `R_ARM64_PCREL_LDST64` with the address of the entry in place of `S`, since the address has to be read. So the second instruction, an `add`, becomes `ldr`: its highest byte 0x91 becomes 0xf9, bit 22 is set, and the bits below stay.
- `R_ADDR` in data stays. The place goes into [the list of pointers to fill in](mach-o.md#pointers-for-the-dynamic-loader).

If two packages give one name to functions with different names in the library, the first package that the linker reads decides for both, and no error is said.

## Types that change nothing

These have the size 0 and are read before the addresses are known, by the search for [[what is reachable => 6.5]] and some others.

{{table reloc-markers}}

## Types that no object of the tree has

The linker knows these on the three machines. It makes some itself, and others come from an object in C or from an assembler with other flags. Their formulas are read from the linker's code. Of these, the executables of the running program have only `R_ARM64_GOT`.

{{table reloc-rare}}

An object in C brings types of its own system. The linker adds 256 to a number of ELF's, and 512 to twice a number of Mach-O's and one more for a distance, and turns each into one of the types above, or refuses it.

## The other numbers

Each has a number, so that the numbers of the types above are what they are. Nothing in Gloss makes them.

{{table reloc-others}}

## How the page is checked

The notation is read by a program, `docs/internals/gen/relocread.gl`. It does the linker's work backwards, on the executables of the running program for the three machines. It begins with each function and variable whose address the symbol table gives. For each relocation it takes V out of the place, by *Bits*, and works out S by *V*. At S have to be the bytes that the symbol has in its object, except those of its own relocations, and so on from there. Every symbol has to be at one address, however many lead to it. For each machine 49,000 to 62,000 relocations are followed so. A call into a shared library is followed through its stub and the entry to the name that the file gives them. The descriptions of types, which the linker makes, have to begin with the name of the type.

A wrong term, a wrong bit or a wrong size in the first table makes this fail, and so does a row that no relocation was found for. The same goes for `R_ARM64_GOT`, by the stubs. *Limits* is compared with the tests in the linker's code, and so are the bits of `R_ARM64_LDST8` and its four relatives. The other rows of the later tables, and the changes to `R_ADDRARM64` and `R_ADDR` above, are read from the code only.
