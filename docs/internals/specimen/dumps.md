title: Stages of the program
tab: Specimen: dumps
search: One of each stage that a page of the site may show, for the people who write them.

Each of these is made by the tree's own toolchain when the page is.

## The front end

{{dump tree area :: MatchExpr :: Ident "h" | "3.14" | The tree of the match in `area`, to the first names of its second arm.}}

{{dump types :: 3.14 :: +4 | Constant | What the checker says of the expressions of the first arm.}}

{{dump unit header :: version :: flags | | The start of the unit.}}

{{dump unit sections | | The sections of the unit.}}

{{dump unit Obj 0 | | One element: its references, and its bytes.}}

{{dump unit strings :: "main" :: +3 | | Some of its strings.}}

## The back end's tree

{{dump ir area before walk :: SWITCH-Tag :: LITERAL-0 | DOT | The switch that the match has become.}}

{{dump ir area after walk :: IF-Cond :: IF-Body | EQ | And what walk makes of it.}}

{{dump inline can inline area | | The decision to inline.}}

{{dump live live at call | | The live pointers at each call.}}

## SSA

{{dump ssa area start :: b6: :: Plain | Mul64F | The first arm as SSA is built.}}

{{dump ssa area regalloc on linux/amd64 :: MULSD :: MULSD | X1 | The same with registers, on the other machine.}}

{{dump ssa main start plain :: area :: +0 | | A call that is there only without inlining.}}

{{flow area start | b6 | The blocks of `area` when SSA is built.}}

{{flow area trim | | And after the last pass.}}

## Machine code

{{dump asm area | FMULD | All of `area`, with its bytes and its relocation.}}

{{dump asm area on linux/amd64 :: MOVSD :: JMP | | The first arm on the other machine.}}

{{dump listing area :: PCDATA | | A line of the compiler's own listing.}}

{{dump pctab main pctospadj | 128 | The depth of the stack.}}

{{dump asm runtime.divRoundUp of runtime | | A function of a package.}}

{{dump ssa divRoundUp lower of runtime on linux/amd64 | | A function of a package after a pass.}}

{{dump asm Point.move in specimen/point.gl | | A method, by its type and its name.}}

{{dump tree Point.move in specimen/point.gl :: FnDecl :: SelfParam | | The start of its syntax tree.}}

## Files

{{dump archive | | The archive.}}

{{dump archive member _go_.o | | The header of a member.}}

{{dump object header :: magic :: offset of PkgIndex | | The start of the object.}}

{{dump object blocks | Relocs | Its blocks.}}

{{dump object symbol main.area | STEXT | A symbol, with its data, its relocations and what belongs to it.}}

{{dump export sections | | The export data.}}

{{dump symbols main. on linux/arm64 | | The program's own symbols in the executable.}}

{{dump symbols main.area on darwin/arm64 plain | | One of them on macOS.}}

{{dump elf header | entry | The header of the executable.}}

{{dump elf segments | | Its segments.}}

{{dump elf section .text on linux/amd64 | | A section of it, on the other machine.}}

{{dump elf sections :: .text :: .gopclntab | | Some of its sections.}}

{{dump macho header | | The header of a Mach-O file.}}

{{dump macho commands | LC_MAIN | Its load commands.}}

{{dump macho segment __TEXT | | One of them.}}

{{dump macho section __text | | A section.}}

{{dump macho command LC_BUILD_VERSION | | A command by its words.}}

## A run

{{dump trace init :: init :: +5 | | The packages that initialize something, in their order.}}
