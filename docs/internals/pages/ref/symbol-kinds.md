title: Symbol kinds, sections, names
tab: Symbol kinds
chapter: R.27
need: Reference. The numbers are made from the source each time the site is. The sections are held to the running program's executables, and the names to all symbols of its objects and of the library.
search: The kinds that a Gloss object file gives its symbols, the 73 kinds of the linker with the section of each in ELF and Mach-O, and the names that the compiler gives to type descriptors, strings, constants, maps of pointers and other symbols that no program names.

Every [[symbol]] has a kind, which says what it is and so where it goes. An object has 26 kinds. The linker has 73, because it tells more of them apart, by their names, and has symbols of its own. [[Chapter 6.9 => 6.9]] lays out the data in the order of these numbers.

## Kinds in an object

The number is the field `Type` of a [symbol's record](object-file.md#the-records).

{{table symkind-object}}

The compiler tells data with pointers from data without, so that the collector does not have to read the second. It does so by the type of the variable.

## Kinds in the linker

The order matters. Kinds between two marks are tested as a range: code is what is from `STEXT` to `STEXTEND`, what is above `sFirstWritable` can be written, and what is above `sFirstUnallocated` is not in memory as a part of the program. Sections follow each other in memory nearly in this order, too, within what is only read and what is written.

A section on macOS is named `__data` for `.data`: the name has two underscores in place of the dot, and the other dots in it become underscores. Longer names are cut to 16 bytes. *Its name* means that the symbol is a section by itself, with its name.

{{table symkind-link}}

A program that can be loaded anywhere has pointers that the dynamic loader changes before it starts, and they cannot stand among data that is never written. This is why `__DATA_CONST` exists on macOS: it is written once and then protected. In a program for a fixed address, as on Linux, `.go.type` and `.go.func` stand with `.rodata`, and `SRODATARELRO` is not used.

A [[segment]] is what the system maps into memory, with one set of rights for all of it. The sections of the running program are in these, in this order. Those of a debugger are left out:

{{check symkind-segments}}
| Section on Linux | Its segment's flags | Section on macOS | Its segment |
| --- | --- | --- | --- |
| `.note.go.buildid`, `.note.gnu.build-id`, `.text` | `PF_R`, `PF_X` | `__text`, `__symbol_stub1` | `__TEXT` |
| `.rodata`, `.gopclntab`, `.go.type`, `.go.func` | `PF_R` | `__rodata`, `__gopclntab` | `__TEXT` |
| none | none | `__rodata`, `__go_type`, `__go_func`, `__got` | `__DATA_CONST` |
| `.go.buildinfo`, `.go.fipsinfo`, `.go.module`, `.noptrdata`, `.data`, `.bss`, `.noptrbss` | `PF_R`, `PF_W` | `__go_buildinfo`, `__go_fipsinfo`, `__go_module`, `__noptrdata`, `__data`, `__bss`, `__noptrbss` | `__DATA` |

The collector looks for pointers in `.data` and `.bss` of these, and in none of the others.

The marks of the certified cryptography come from Go, and Gloss's own library does not use it. The only symbols of these kinds are three functions that the runtime keeps for it.

### Which kind it becomes

The table above says which kind of the linker's an object's kind is translated to. Then these are changed, by the first line that fits:

{{check symkind-become}}
| Kind | Name | Becomes |
| --- | --- | --- |
| `SNOPTRBSS` | `type:.gcmask.*` | `SGCMASK` |
| `SRODATA` | `go:string.*` | `SGOSTRING` |
| `SRODATA` | `runtime.gcbits.*` | `SGCBITS` |
| `SRODATA` | `*·f` | `SGOFUNC` |
| `SRODATA` | `type:*` | `STYPE` |
| `SRODATA` | any, if the symbol has the flag `Itab` | `STYPE` |
| `SRODATA` | any, if it has a relocation and the program can be loaded anywhere | `SRODATARELRO` |

The linker makes the contents of four variables of the runtime itself, and gives them a kind that fits: `runtime.firstmoduledata` becomes `SMODULEDATA`, `runtime.runtime_inittasks` and `runtime.lastmoduledatap` become `SNOPTRDATA`, and `runtime.buildVersion` becomes `SDATA`. So does `runtime.disableMemoryProfiling`, a `SNOPTRDATA`, if nothing in the program asks for a profile.

### If two objects define one name

This is for symbols that are known by their names, and of one calling convention: a function for assembly and one for Gloss may have the same name. A symbol of `SymbolDefs` has its name looked up here too, and all of these are read before the first of `NonPkgDefs`. A symbol that is known by its contents is there once for each hash. Of two with the same short hash the larger is taken, since zeros at the end do not change it.

1. If one has the flag `Dupok` and the other has not, the other is taken. If both have it, the larger is taken, or the first of two that are as large.
2. If one has contents and the other is zero, the one with contents is taken. A variable that is declared in one package and defined in another, with `@linkname` or in assembly, is joined so. A function is taken before a variable of its name.
3. If both are zero, the larger is taken.
4. If both have contents, the linker stops.

If in step 2 the one that is zero is larger, the symbol gets its size.

## Names

A function, a variable or a method has the path of its package, a dot and its name: `main.area`, `runtime.(*mspan).base`. Most other names contain a character that no name in Gloss has, so they cannot be the same as one from a program. Those with an ending such as `.arginfo1` could be the name of a method, but nothing looks for these symbols by their names. A `*` stands for any text, and the first line that fits counts.

*Blocks* says which [list of the object](object-file.md#the-blocks) has them: `own` is `SymbolDefs`, `short hash` is `Hashed64Defs`, `hash` is `HashedDefs` and `by name` is `NonPkgDefs`.

{{table symkind-names}}

A name in the symbol table of the executable has a dot in place of the `·`. If a function is there for both [[calling conventions]], `.abi0` is added to the name of the one for assembly. On macOS every name begins with an underscore. What has a `type:`, a `go:string.` or one of the other names of the table [above](#which-kind-it-becomes) is not in the symbol table one by one. One symbol stands for all of a group: `type:*`, `go:string.*`, `go:funcdesc`, `runtime.gcbits.*` and `runtime.gcmask.*`.

### Where the parts begin

The linker defines these, so that the runtime finds the sections.

{{check relocread-marks}}
| Symbol | Where |
| --- | --- |
| `runtime.text`, `runtime.etext` | the start and the end of the code |
| `runtime.rodata`, `runtime.erodata` | of the data that is only read |
| `runtime.types`, `runtime.etypes` | of the type descriptors |
| `runtime.pclntab`, `runtime.epclntab` | of the tables of functions |
| `runtime.noptrdata`, `runtime.enoptrdata` | of `.noptrdata` |
| `runtime.data`, `runtime.edata` | of `.data` |
| `runtime.bss`, `runtime.ebss` | of `.bss` |
| `runtime.noptrbss`, `runtime.enoptrbss` | of `.noptrbss` |
| `runtime.end` | the end of all that is written |

[[Chapter 6.10 => 6.10]] says how they get into the record that the runtime reads.

## How the page is checked

The reader of [object files](object-file.md#how-the-page-is-checked) finds the kind of every symbol, and the first pattern for every name, in the objects of the running program for three machines. The kinds and blocks of a pattern have to be just those of the table, and *Seen* has to be right. The objects of the whole library may have no others.

The program that follows [the relocations](relocations.md#how-the-page-is-checked) knows the address of each symbol, and holds the section there to the table of the linker's kinds, with the changes that it reads from the table [above](#which-kind-it-becomes), each of which has to occur. This proves the rows with *yes* under *Seen*. The choice between two definitions is written in the program as it is here in words, and a wrong one leads to bytes that differ. The table of segments has to have every section of the executables, and no other. Each section in memory also has to be on the page. For the rest, the sections are read from the linker's code. The same goes for the changes to the linker's own variables and for step 4.
