title: Mach-O numbers and headers
tab: Mach-O numbers
chapter: R.29
place: 2
need: Reference. The values are made from the source each time the site is, and the headers are those of the running program.
search: The Mach-O constants that the Gloss linker writes for macOS on arm64, with the header, the load commands and their words, segments, sections, symbols, and the lists of pointers for the dynamic loader, shown with the bytes of the running program.

An executable for macOS is a [[Mach-O]] file. Apple's header files `mach-o/loader.h`, `mach-o/nlist.h` and `mach-o/reloc.h` define it. This page has the part that the linker writes, and [[chapter 6.12 => 6.12]] says how. The numbers have their lowest byte first.

## The header

{{dump macho header | | The first 32 bytes of the running program.}}

## The load commands

The commands stand behind the header, one after the other. Each has its number and its size in bytes first, and the size is a multiple of 8.

{{dump macho commands | | The commands of the running program.}}

*Words* counts the words of 4 bytes after these two. A number of 8 bytes takes two words, the lower one first.

{{table macho-commands}}

{{dump macho command LC_BUILD_VERSION | | One of them. Word 2 is 13.0.0 and word 3 is 26.2.0.}}

### A segment and its sections

`LC_SEGMENT_64` has a record of 72 bytes for the segment, and 80 bytes more for each of its sections.

{{dump macho segment __DATA_CONST | | The segment that the dynamic loader writes once. The flag 0x10 makes it read-only after that.}}

{{dump macho section __got | | The record of one of its sections.}}

The six segments are `__PAGEZERO`, which is 4 GB without any right to touch them, `__TEXT`, `__DATA_CONST`, `__DATA`, `__DWARF`, which takes no memory, and `__LINKEDIT` with the tables behind all sections. The protection is a sum: 1 to read, 2 to write, 4 to execute.

The stubs' section `__symbol_stub1` has the size of a stub in *reserved 2*, which is 12: three instructions. By it, tools such as `otool` tell which entry of `__got` a stub is for.

## The symbols

A record has 16 bytes: the offset of the name, 4 bytes; a type, 1 byte; the number of the section, counted from 1 through all segments, 1 byte; a description, 2 bytes, always 0; and the address, 8 bytes. The names begin with a space and a zero byte, so that no name has the offset 0.

{{check execs-symbols}}
| Type | Made of | For | Seen |
| --- | --- | --- | --- |
| `0x0e` | `N_SECT` | a symbol of this file | yes |
| `0x0f` | `N_SECT` and `N_EXT` | a function that the program exports, so that others may see it | no |
| `0x1f` | these and `N_PEXT` | a function that C code in the same program may see | no |
| `0x01` | `N_EXT` | one from a shared library. It has the section 0 | yes |

The symbols of this file come first in the table, then those for others, then those that are missing.

## Pointers for the dynamic loader

The program may be loaded at any address, so every pointer in its data has to have the distance added, and the entries of `__got` have to be filled in. Two lists of commands of one byte each say where. The upper 4 bits are the command and the lower 4 a small number. The loader keeps a type, a segment, an offset, and for the second list a library and a symbol, and each command changes one of them or acts on the place they give.

The linker does not use the shorter ways to write this. For each pointer it sets the segment and the offset, and then says to act once. The list of pointers to move is filled up with zeros to a multiple of 8, and that of pointers to fill in to a multiple of 16.

## The names and values

{{table macho-constants}}

The last group is for objects that Apple's linker reads.

## How the page is checked

The table has every name of these groups that the linker's code for arm64 uses, with the value that the source gives it. `docs/internals/gen/execsread.gl` reads the header, the commands, the sections, the types of all symbols and both lists of pointers of the running program's executable. It looks up every number in these tables, counts the words of each command, runs the lists to their ends, and finds an address of the program at each place of the first. The second has to fill in each entry of `__got` once, with the symbol that the entries of `LC_DYSYMTAB` name for it. The UUID is worked out from the build ID. The values that the executable does not have are compared with the source only, and the prose is not checked.
