title: Which table answers which question
tab: Reference tables
search: The way into the reference section, by questions such as which registers an operation takes or what a byte in an object file means. It ends with a list of every table that is made from the source, with the number of its rows.

A chapter teaches how a table is made and read, and a reference page has all of it. Look for your question below, or for a name in the search box, which knows the name of every row: `ADDSD`, `newobject`, `-race`, the start of a message. A page with a long table has a box above it that keeps only the rows with the words you type. Every row has an address, the link in its first cell; a rewrite rule has none, and is found from the heading of its operation.

## The language

{{check reference-asked}}
| You ask | Look in |
| --- | --- |
| Which kinds of tokens are there, and which words are kept for the language? | [Tokens and keywords](ref/tokens.md) |
| What may stand here in a program? | [The rules of the grammar](ref/grammar-rules.md), and [the grammar](ref/grammar.md) for how they are written and what is not in them |
| How does the parser choose between two readings? | [The look-ahead rules](ref/grammar-lookahead.md) |
| Which node does this text give, and with which children? | [Node kinds](ref/node-kinds.md); [typed views](ref/node-views.md) for how the later stages read it |
| What is this name that no file declares? | [Predeclared names and functions](ref/predeclared.md) |
| In which type are the methods of `string` and `int`, and what is this function `Gloss_...`? | [The rest of the prelude](ref/prelude.md) |
| May a value of this type be converted to that one, and what happens to it? | [Conversions](ref/conversions.md) |
| Which text has this message about a pattern, and what does this word of the pseudocode on patterns give? | [Messages and words on patterns](ref/patterns-messages.md) |
| When is this message given, and for which program? | [Every diagnostic](ref/diagnostics.md) |
| Which text has this message about a statement, and what does this word of the pseudocode on statements give? | [Messages and words of statements](ref/stmts-messages.md) |
| Which step of the checker says it, and what does the checker keep between two steps? | [Which step says what](ref/check-steps.md) |
| How was this written before 2027, and what is said of it now? | [Older forms, and words out of place](ref/older-forms.md) |
| What is said of a wrong import, type or declaration, and under which name do the steps of 2.7 and 2.8 have it? | [Messages of declarations](ref/declaration-messages.md) |
| Which text has this message about a call, and what does this word of the pseudocode on calls give? | [Messages and words of calls](ref/callsch-messages.md) |
| What does this `@name` or `#name` do, and where may it stand? | [Attributes and # forms](ref/attributes.md) |
| Why may one package do what another may not? | [Rules by path](ref/path-rules.md) |

## Between the front end and the back end

{{check reference-asked}}
| You ask | Look in |
| --- | --- |
| Which bytes stand for this expression or type in a unit or in export data? | [Export data and unit codes](ref/unit-codes.md) |
| What is this `Gloss…_` name in the export data? | [Names that carry declarations](ref/carriers.md) |
| What is this `O…` in a dump of the tree? | [Tree operations](ref/tree-operations.md) |
| Which function of the runtime does the compiler call for this, and with which number? | [Runtime functions the compiler calls](ref/runtime-calls.md) |
| What does this flag, `-d` setting or variable do? | [Compiler flags and -d settings](ref/flags.md); [Runtime settings](ref/settings.md) for those that a finished program reads |

## Operations, rules and passes

{{check reference-asked}}
| You ask | Look in |
| --- | --- |
| How is a row of these tables read, and what does its formula mean? | [Operations: how the tables are read](ref/ops.md) |
| What does this operation of SSA compute, before the machine is chosen? | [General operations](ref/ops-general.md), and [those on vectors](ref/ops-general-vectors.md) |
| What does an operation of the machine compute, in which registers, with which instruction? | arm64: [operations](ref/ops-arm64.md), [vectors](ref/ops-arm64-vectors.md). amd64: [operations](ref/ops-amd64.md), vectors of [128](ref/ops-amd64-vectors-128.md), [256](ref/ops-amd64-vectors-256.md) and [512 bits](ref/ops-amd64-vectors-512.md) |
| How is this value simplified on every machine? | [General rules](ref/rules-generic.md), which leads from an operation to its rules: [arithmetic](ref/rules-generic-arithmetic.md), [shifts](ref/rules-generic-shifts.md), [conditions](ref/rules-generic-tests.md), [memory](ref/rules-generic-memory.md) |
| How are structs, strings and lists taken apart, and divisions by a constant made cheap? | [Rules for aggregates and division](ref/rules-parts.md); [halves of 64 bits](ref/rules-dec64.md) are for machines of 32 bits only |
| Which operation of arm64 is made of this one? | [arm64 rules](ref/rules-arm64.md), by operation: [lowering](ref/rules-arm64-lower.md), [arithmetic](ref/rules-arm64-arithmetic.md), [flags](ref/rules-arm64-flags.md), [memory](ref/rules-arm64-memory.md), [late rules](ref/rules-arm64-late.md), [vectors](ref/rules-arm64-vectors.md) |
| Which operation of amd64 is made of this one? | [amd64 rules](ref/rules-amd64.md), by operation: [lowering](ref/rules-amd64-lower.md), [arithmetic](ref/rules-amd64-arithmetic.md), [flags](ref/rules-amd64-flags.md), [memory](ref/rules-amd64-memory.md), [late rules](ref/rules-amd64-late.md), [vectors](ref/rules-amd64-vectors.md) with their [operations](ref/rules-amd64-vectors-operations.md), [masks](ref/rules-amd64-vectors-masks.md) and [loads](ref/rules-amd64-vectors-loads.md) |
| In what order do the passes run, and which can be left out? | [Passes and their order](ref/passes.md) |
| Which calls become an instruction? | [Intrinsics](ref/intrinsics.md) |

## Instructions

{{check reference-asked}}
| You ask | Look in |
| --- | --- |
| Which bits does this arm64 instruction have? | [arm64 instructions](ref/arm64.md) finds the row and its case, [the bits of each case](ref/arm64-cases.md) has the formula, and [the opcodes](ref/arm64-opcodes.md) the base word |
| And one for scalable vectors? | [arm64: scalable vectors](ref/arm64-vectors.md) |
| Which number has this system register, hint or barrier? | [arm64: system registers and operations](ref/arm64-system.md) |
| Which bytes does this amd64 instruction have? | [From operands to bytes](ref/amd64.md) has the method, [the tables](ref/amd64-table.md) the rows, and [the examples](ref/amd64-examples.md) one instruction of each form |
| And one whose name begins with `V`? | [VEX and EVEX](ref/amd64-vex.md) has the method. The rows are in two parts: [floating point, masks and general registers](ref/amd64-vex-table.md), and [integers](ref/amd64-vex-integers.md) |

## Files

{{check reference-asked}}
| You ask | Look in |
| --- | --- |
| What does the linker put where this relocation stands? | [Relocation types](ref/relocations.md) |
| What does this byte of an archive or of an object mean? | [Object file records](ref/object-file.md) |
| In which section does this symbol end up, and what does its name say? | [Symbol kinds, sections, names](ref/symbol-kinds.md) |
| Which number have the compiler, the linker and the runtime agreed on? | [Shared numbers](ref/shared-numbers.md) |
| What does this field of an executable hold? | On Linux [ELF](ref/elf.md), on macOS [Mach-O](ref/mach-o.md), and for debuggers [DWARF](ref/dwarf.md) |

## The runtime and the system

{{check reference-asked}}
| You ask | Look in |
| --- | --- |
| What does the compiler write about a type, and at which offset? | [Type descriptors, field by field](ref/descriptors.md) |
| How does the runtime find a function, its line and its pointers? | [The program's tables, field by field](ref/program-tables.md) |
| What is in this field of `g`, `m`, `p` or `sched`, and who changes it? | [Tasks and threads](ref/task-records.md), [processors and the scheduler](ref/scheduler-records.md) |
| And of a span, an arena or the heap? | [Memory, field by field](ref/heap-records.md) |
| How large is the block that an object of this size gets? | [Size classes](ref/size-classes.md) |
| What does `GLOSS_DEBUG` take, what is this wait reason, and which lock may be taken after which? | [Runtime settings, wait reasons, lock ranks](ref/settings.md) |
| What does the runtime do when this signal comes? | [Signals](ref/signals.md) |
| Which calls of the kernel are used, with which numbers and structures? | [System calls](ref/system-calls.md), and [their errors, constants and structures](ref/system-structures.md) |
| Which value has this constant of the package `syscall`? | On [Linux](ref/linux-constants.md) and on [macOS](ref/macos-constants.md) |
| Where does a table of the runtime come from that is too long to copy? | From a program that is given whole: [numbers and printable characters](ref/made-numbers.md), [Unicode](ref/made-unicode.md), [the allocators for one size](ref/made-allocators.md), [saving all registers](ref/made-registers.md) |

## All tables

Every table that is made from the source, in the order of the pages, with the number of its rows as it is today. The rewrite rules are no rows of a table: [the general rules](ref/rules-generic.md) begin with their files and how many each has.

{{table all-tables}}
