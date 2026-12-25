title: DWARF numbers and headers
tab: DWARF numbers
chapter: R.29
place: 3
need: Reference, for the optional chapters on debug information. A program that knows only this page's tables reads all debug information of the running program to the last byte.
search: The DWARF tags, attributes, forms, operations and other numbers that the Gloss compiler and linker write, the 49 abbreviations with their attributes for DWARF 5 and 4, and the headers of the units, lines, frames and lists.

[[DWARF]] is what a debugger knows of a program: its functions, lines, variables and types. The *DWARF Debugging Information Format* defines it, version 5 and before it 4. Gloss writes version 5 for Linux and 4 for macOS, where Apple's tools ask for it. [[Chapters 6.16 => 6.16]], [[6.17 => 6.17]] and [[6.18 => 6.18]] say how it is made.

LEB128 is the standard's name for a [[varint]]: a number with 7 bits in each byte, the lowest first, and the highest bit set in all bytes but the last. If the number may be negative, the highest of the last 7 bits is its sign.

A **unit** is a compile unit here, the part of the debug information that describes one object. It has nothing to do with the file of the front end that has the same name.

{{check execs-dwarfsections}}
| Section | What it holds | Version 4 has |
| --- | --- | --- |
| `.debug_abbrev` | the shapes of the entries | the same |
| `.debug_info` | the entries, in a unit for each object | the same |
| `.debug_line` | the lines, in a table for each unit | the same, with version 2 in its header |
| `.debug_frame` | where each frame begins | the same: version 3 in both |
| `.debug_loclists` | where variables are | `.debug_loc` |
| `.debug_rnglists` | the code of scopes | `.debug_ranges` |
| `.debug_addr` | the addresses of functions | nothing |
| `.debug_gdb_scripts` | a byte 1, and the name of a script for gdb | the same |

On Linux each section is compressed if that makes it smaller. A header of 24 bytes comes first: 1 for the format of zlib, 0, the size without compression in 8 bytes, and the alignment in 8. On macOS nothing is compressed.

## The abbreviations

`.debug_abbrev` has a list of **abbreviations**, which all units share. Each has a number, a tag, whether entries may stand below, and its attributes with their forms: all of this as LEB128, but for one byte that says whether entries stand below. Two zero bytes end the attributes, and one more ends the list. An entry in `.debug_info` is the number of its abbreviation and then the values of the attributes, without a word on what they are.

The linker always writes the whole list, whether the program needs it or not.

{{table dwarf-abbrevs}}

The numbers from 36 on are for variables and arguments. The compiler takes the one that has the attributes it wants to write.

## The headers

*Bytes* is the size of a field, or LEB128. A value in the last two columns is the same in every header. *Any* differs. A length does not count its own 4 bytes.

### A unit

{{check execs-header unit}}
| Field | Bytes | DWARF 5 | DWARF 4 |
| --- | --- | --- | --- |
| `unit_length` | 4 | any | any |
| `version` | 2 | 5 | 4 |
| `unit_type` | 1 | `DW_UT_compile` | not there |
| `address_size` | 1 | 8 | not there |
| `debug_abbrev_offset` | 4 | 0 | 0 |
| `address_size` | 1 | not there | 8 |

The entries follow. The first describes the package, and all others stand below it. A zero byte ends the entries below an entry.

{{dump dwarf unit | DW_AT_name | The unit of the package `main`: its header and its first entry, whose attributes are those of the abbreviation 1.}}

### A table of lines

{{check execs-header table of lines}}
| Field | Bytes | DWARF 5 | DWARF 4 |
| --- | --- | --- | --- |
| `unit_length` | 4 | any | any |
| `version` | 2 | 5 | 2 |
| `address_size` | 1 | 8 | not there |
| `segment_selector_size` | 1 | 0 | not there |
| `header_length` | 4 | any | any |
| `minimum_instruction_length` | 1 | 1 | 1 |
| `maximum_operations_per_instruction` | 1 | 1 | not there |
| `default_is_stmt` | 1 | 1 | 1 |
| `line_base` | 1 | -4 | -4 |
| `line_range` | 1 | 10 | 10 |
| `opcode_base` | 1 | 11 | 11 |
| operands of `DW_LNS_copy` | 1 | 0 | 0 |
| of `DW_LNS_advance_pc` | 1 | 1 | 1 |
| of `DW_LNS_advance_line` | 1 | 1 | 1 |
| of `DW_LNS_set_file` | 1 | 1 | 1 |
| of `DW_LNS_set_column` | 1 | 1 | 1 |
| of `DW_LNS_negate_stmt` | 1 | 0 | 0 |
| of `DW_LNS_set_basic_block` | 1 | 0 | 0 |
| of `DW_LNS_const_add_pc` | 1 | 0 | 0 |
| of `DW_LNS_fixed_advance_pc` | 1 | 1 | 1 |
| of `DW_LNS_set_prologue_end` | 1 | 0 | 0 |

`header_length` counts from the next field to the first operation. The directories and the files stand between. In version 5 each of the two lists says first how many parts an entry has and, for each part, a `DW_LNCT_` and a form; then the number of entries, and the entries. The first file is `?` and stands for none, since the files count from 1. In version 4 a directory is its name, a file is a name, the number of its directory and two zeros, and an empty name ends each list.

An operation of 11 or more is a step in both the address and the line, and marks a row: with n for the operation less 11, the address goes up by n / 10, and the line by n % 10 - 4. A zero byte begins a longer one: its length as LEB128, a `DW_LNE_`, and the rest. The address and the line start at 0 and 1 for each function.

{{dump dwarf lines :: unit_length :: main.gl | line_base | The start of the table of lines of `main`: the header, the directories and the first three files.}}

{{dump dwarf lines main :: DW_LNE_set_address :: DW_LNS_advance_pc +2 | | The first operations of the function `main`. On the right is where the machine is after each: how far from the start of the function, and at which line.}}

### The common record of frames

It is there once, at the start of `.debug_frame`.

{{check execs-header common record of frames}}
| Field | Bytes | DWARF 5 | DWARF 4 |
| --- | --- | --- | --- |
| `length` | 4 | any | any |
| `CIE_id` | 4 | -1 | -1 |
| `version` | 1 | 3 | 3 |
| `augmentation` | 1 | 0 | 0 |
| `code_alignment_factor` | LEB128 | 1 | 1 |
| `data_alignment_factor` | LEB128 | -4 | -4 |
| `return_address_register` | LEB128 | any | any |

The last is the link register on arm64. On amd64 it is a number that stands for the place on the stack. The operations that hold at the start of every function follow, and then zeros, which are `DW_CFA_nop`, up to a length that is fixed:

{{check execs-cie}}
| Machine | `length` | `return_address_register` | The operations |
| --- | --- | --- | --- |
| arm64 | 32 | 30 | `0c 1f 00 08 1e 14 1f 00` |
| amd64 | 16 | 16 | `0c 07 08 05 10 02` |

{{dump dwarf frame | | The whole common record, on arm64.}}

The operations on arm64 say that the frame's base is register 31, the stack pointer, plus 0; that register 30 still has its value; and that register 31 was the base plus 0 before the call. Those on amd64 say that the base is register 7, the stack pointer, plus 8, and that register 16 is saved at the base less 8, which is 2 times -4.

### The record of a function's frame

{{check execs-header record of a function's frame}}
| Field | Bytes | DWARF 5 | DWARF 4 |
| --- | --- | --- | --- |
| `length` | 4 | any | any |
| `CIE_pointer` | 4 | 0 | 0 |
| `initial_location` | 8 | any | any |
| `address_range` | 8 | any | any |

The operations follow, and zeros fill them up to a multiple of 8.

{{dump dwarf frame main | address_range | The record of the function `main`. After 16 bytes of code the frame is 128 bytes, 32 times 4.}}

### The lists

`.debug_loclists` and `.debug_rnglists` have one header for the whole section, and the lists of all units behind it.

{{check execs-header lists}}
| Field | Bytes | DWARF 5 | DWARF 4 |
| --- | --- | --- | --- |
| `unit_length` | 4 | any | not there |
| `version` | 2 | 5 | not there |
| `address_size` | 1 | 8 | not there |
| `segment_selector_size` | 1 | 0 | not there |
| `offset_entry_count` | 4 | 0 | not there |

In version 4 there is no header. A list is pairs of offsets of 8 bytes, a pair of zeros ends it, and in `.debug_loc` a length of 2 bytes and the place stand behind each pair. If the first of a pair has all bits set, the second is the address from which the offsets after it count.

### The table of addresses

{{check execs-header table of addresses}}
| Field | Bytes | DWARF 5 | DWARF 4 |
| --- | --- | --- | --- |
| `unit_length` | 4 | any | not there |
| `version` | 2 | 5 | not there |
| `address_size` | 1 | 8 | not there |
| `segment_selector_size` | 1 | 0 | not there |

Addresses of 8 bytes follow. Those of one unit stand together, and `DW_AT_addr_base` of the unit says where.

## What follows a number

A form says how many bytes the value of an attribute has, and an operation how many bytes its operands have. The table has every form and operation of the next section.

{{check execs-operands}}
| Form or operation | What follows |
| --- | --- |
| `DW_LLE_end_of_list`, `DW_RLE_end_of_list`, `DW_OP_reg0`, `DW_OP_deref`, `DW_OP_call_frame_cfa`, `DW_LNS_negate_stmt`, `DW_LNS_const_add_pc`, `DW_LNS_set_prologue_end`, `DW_LNE_end_sequence`, `DW_CFA_advance_loc` | nothing |
| `DW_FORM_data1`, `DW_FORM_flag`, `DW_CFA_advance_loc1` | 1 byte |
| `DW_LNS_fixed_advance_pc`, `DW_CFA_advance_loc2` | 2 bytes |
| `DW_FORM_data4`, `DW_FORM_ref_addr`, `DW_FORM_sec_offset`, `DW_CFA_advance_loc4` | 4 bytes |
| `DW_FORM_addr`, `DW_OP_addr`, `DW_LNE_set_address` | 8 bytes |
| `DW_FORM_sdata`, `DW_FORM_udata`, `DW_FORM_addrx`, `DW_OP_regx`, `DW_OP_fbreg`, `DW_OP_piece`, `DW_LLE_base_addressx`, `DW_RLE_base_addressx`, `DW_LNS_advance_pc`, `DW_LNS_advance_line`, `DW_LNS_set_file`, `DW_CFA_undefined`, `DW_CFA_same_value`, `DW_CFA_def_cfa_offset_sf` | a LEB128 |
| `DW_CFA_offset_extended`, `DW_CFA_offset_extended_sf`, `DW_CFA_def_cfa`, `DW_CFA_val_offset` | two LEB128 |
| `DW_LLE_offset_pair`, `DW_RLE_offset_pair` | two LEB128; in `.debug_loclists` a third that is a length, and a place of so many bytes |
| `DW_FORM_string` | the characters, and a zero byte |
| `DW_FORM_block1` | 1 byte that is a length, and a place of so many bytes |

The numbers of `DW_FORM_sdata`, `DW_OP_fbreg`, `DW_LNS_advance_line` and `DW_CFA_def_cfa_offset_sf` have a sign, and so has the second of `DW_CFA_offset_extended_sf`.

## The names and values

{{table dwarf-constants}}

The attributes from 0x2900 on are not in the standard. Go has given them these numbers, and Gloss keeps them. A unit has no `DW_AT_language`: debuggers have no number for Gloss, and with one that they do not know, some show no variables.

`DW_TAG_`, `DW_AT_` and `DW_FORM_` count as seen if an entry of the running program uses them.

## How the page is checked

The table has every name of these groups that the code uses, with the value of the source. The abbreviations are read from the source, and the check compares them with the bytes of `.debug_abbrev`, all 49 in both versions. `docs/internals/gen/execsdebug.gl` then reads the debug information of the running program for the three machines with the sizes, numbers and operands of the tables on this page. Every unit, table, record, list and section has to end where its length says, and every number has to have a name. So a form of the wrong size, a missing attribute or a wrong number of operands is found at once. It also works out the addresses of the lines: those of each function have to go from its first byte to its end, as `.debug_frame` has them, and no line may be below 1. What an attribute means is prose, and so is whether its value is right for the program.
