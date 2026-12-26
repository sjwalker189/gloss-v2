title: ELF numbers and headers
tab: ELF numbers
chapter: R.29
place: 1
need: Reference. The values are made from the source each time the site is, and the headers are those of the running program.
search: The ELF constants that the Gloss linker writes for Linux on arm64 and amd64, each with its value and what it is for, and the ELF header, segments, sections and symbols of the running program byte by byte.

An executable for Linux is an [[ELF]] file. The format is a public standard, the *System V Application Binary Interface*, with a supplement for each processor. This page has the part of it that the linker writes, and [[chapter 6.14 => 6.14]] says how. The numbers have their lowest byte first, and all records are those for 64 bits.

## The header

It is the first 64 bytes of the file.

{{dump elf header | | The header of the running program, for arm64.}}

## The segments

Right behind the header stands a record of 56 bytes for each [[segment]]. They are what the system reads to put the program into memory.

{{dump elf segments | | The segments. The first describes the records themselves.}}

{{dump elf segment 2 | | The record of the first with code, which begins with the start of the file.}}

The address and the offset have to be equal modulo `align`, because the system maps whole pages of the file. The linker leaves 4096 bytes at the start of the file for the header, the records of segments and sections, and the notes.

## The sections

A record of 64 bytes for each [[section]] stands right behind the records of the segments. The header has the offset of the first. The system does not read them. Debuggers do, and other tools.

{{dump elf sections | | The sections. The first record is empty in every file.}}

{{dump elf section .symtab | | The record of the symbol table. `link` is the number of the section with the names, and `info` that of the first symbol that others may see.}}

A record in the symbol table has 24 bytes:

{{check execs-elfsym}}
| Offset | Size | Field |
| --- | --- | --- |
| 0 | 4 | the offset of the name in `.strtab` |
| 4 | 1 | the binding, `STB_`, times 16, and the type, `STT_` |
| 5 | 1 | who sees it, `STV_` |
| 6 | 2 | the number of its section, or `SHN_` |
| 8 | 8 | its address |
| 16 | 8 | its size |

## The build IDs

There are two **notes**, side by side, each a section of the type `SHT_NOTE`. A note has three numbers of 4 bytes, the length of the name, the length of the contents and a type. The name and the contents follow, each filled up with zeros to a multiple of 4.

{{check execs-notes}}
| Section | Name | Type | In a segment `PT_NOTE` | Contents |
| --- | --- | --- | --- | --- |
| `.note.go.buildid` | `Go\x00\x00` | 4 | yes | the ID that the build command made, as text |
| `.note.gnu.build-id` | `GNU\x00` | 3 | no | the first 20 bytes of [a hash](object-file.md#hashes) of that text |

The linker has one segment for both and sets its place twice, so only the note that it does last is covered. This is a mistake: a tool that reads the segments, and not the sections, does not find the second. Both are in memory with the code all the same.

## The names and values

*Seen* says whether the executable of the running program has it, for arm64 or amd64. That program calls no shared library, so it has nothing for the dynamic loader and no relocation. What is written for these is in the table all the same.

{{table elf-constants}}

The linker also knows numbers for other systems and machines, and one for each relocation that it finds in an object in C but refuses. They are left out.

## How the page is checked

The table has every name of these groups that the linker's code uses, with the value that the source gives it. A name without a group fails the check. `docs/internals/gen/execsread.gl` reads the headers, the sections, the notes and the symbols of the two executables, and looks up every type, flag, binding, machine and version in the table. One that is not there fails, and so does a wrong word under *Seen*. The values that no executable has are compared with the source only.
