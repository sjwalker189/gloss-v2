title: Glossary
tab: The glossary
search: The terms that the site uses for the parts of the Gloss compiler, assembler, linker, build command and runtime, each with a definition of a sentence or two and the chapter that teaches it.

A term is explained in full where it first appears. This page has a short definition of each, for a reader who meets it again later or starts in the middle. Where a word has several meanings elsewhere, this is the one it has here.

{{check glossary}}
| Term | Other words | Chapter | Meaning |
|---|---|---|---|
| token | | 1.2 | A run of bytes that the grammar treats as one thing: a name, a number, an operator. |
| token kind | | R.1 | Which sort of thing a token is: `Ident`, `PlusAssign`, `Comment`. |
| lexer | | 1.2 | The first stage of the compiler. It cuts the bytes of a file into tokens. |
| trivia | | 1.2 | The tokens that the grammar ignores: white space and comments. |
| longest match | maximal munch | 1.2 | The rule that a token is the longest one the coming bytes spell. |
| operand | | 1.2 | A piece of code that stands for a value and that an operator can be applied to. |
| literal | | 1.2 | A value written out: `42`, `"a"`, `true`. |
| escape | escape sequence | 1.2 | A `\` in a string or a character with what follows it, which together stand for one character. |
| contextual word | contextual keyword | 1.2 | A word that is a keyword in some places only, and a name everywhere else, such as `val`. |
| template | template string | 1.3 | A string between backquotes with expressions inserted by `${`. |
| element | | 1.3 | A piece of a user interface written like HTML inside Gloss code. |
| lexer mode | | 1.3 | What the lexer is inside of: code, a tag, or the text between tags. The same byte can start another token in each. |
| parser | | 1.5 | The stage that gives the tokens their shape: which belong to which declaration, statement and expression. |
| grammar | | R.3 | The rules that say which rows of tokens are a program. |
| syntax tree | lossless tree | 1.4 | The parser's result. It has every token of the file in it, trivia included, so the file can be made again from it. |
| node | | 1.4 | One thing in a tree with the things that belong to it: a statement, an expression. |
| leaf | | 1.4 | A token in the syntax tree. |
| checkpoint | mark | 1.4 | A place the parser notes while it reads, so that a node can later begin there. |
| tree builder | | 1.4 | The part of the parser that makes the syntax tree from the leaves up, one move after another. |
| typed view | | 1.10 | A struct around a node that reads its parts when asked. It takes the place of a second tree. |
| precedence | | 1.7 | Which of two operators takes the operand between them: `*` before `+`. |
| precedence climbing | | 1.7 | A way to parse expressions with one function that is told the lowest precedence it may take. |
| recursive descent | | 1.5 | A way to write a parser: a procedure for each rule of the grammar, which calls those of the rules inside it. |
| modifier | | 1.5 | A word before a declaration or a field that says more about it: `pub`, `extern`, `opaque`. |
| primary type | | 1.6 | A type that is no union: a name, a pointer, a function type and so on. A union is several of them with a `\|` between. |
| piece | | 1.7 | A token or a finished node that has been read and belongs to no node yet. |
| atom | | 1.7 | The first part of an operand, to which calls, indexes and fields are attached: a name, a literal, something in brackets. |
| postfix | | 1.7 | What is attached behind an operand and applies to all of it: `(x)`, `[i]`, `.name`, `?`. |
| parser switch | switch | 1.7 | A flag that the parser keeps while it reads one thing, because some tokens mean something else inside it. |
| arm | match arm | 1.8 | A line of a `match`: a pattern, perhaps a guard, a `=>`, and what is done or given. |
| guard | | 1.8 | The condition after an arm's pattern, `if x > 1`. |
| value of a block | block's value | 1.8 | The last expression of a block, if no `;` follows it. |
| look-ahead | | 1.7 | Reading tokens that come later to decide what the present one starts, without using them up. |
| look-ahead rule | | R.3 | One of the 21 questions, by number, that the grammar asks about the next tokens where one token does not decide. |
| node kind | | R.2 | Which sort of thing a node of the tree is, such as `FnDecl`. There are 105. |
| recovery | resynchronising | 1.9 | What the parser does after an error so that the rest of the file is still understood. |
| diagnostic | error message | 2.6 | What the compiler says of a program: a place and a message, as an error or a warning. |
| front end | | 1.1 | The part of the compiler that reads source: lexer, parser, checker and the writing of the unit. |
| response file | | 1.1 | A file with arguments for a tool, named on its command line as `@FILE`. |
| internal compiler error | | 1.1 | A mistake of the compiler itself, reported in one line and with a status of its own, 3. |
| back end | | 3.10 | The part of the compiler that makes machine code from the unit. |
| pass | | 4.3 | One walk over a whole program or function that changes or examines one thing. |
| checker | type checker | 2.6 | The stage that finds what each name means and what type each expression has, and refuses programs that do not fit. |
| type | | 2.1 | What a value can be and what can be done with it. |
| type model | | 2.1 | The records that the checker keeps for the types of a program. |
| basic type | | 2.1 | A type that is made of no others: a number, a string, a bool. |
| invalid type | | 2.1 | The type of an expression or a declaration that is wrong. It keeps one mistake from being reported many times. |
| constant parameter | | 2.1 | A type parameter whose argument is a number or a bool: the `N` of `Vec<N const int>`. |
| underlying type | | 2.1 | The type that a named type is made from: the struct behind the name `Point`. |
| named type | | 2.1 | A type that a declaration gave a name. Two of them are different even if made alike. |
| alias | | 2.1 | A second name for a type, which is the same type. |
| object | | 2.2 | In the checker, what a name stands for: a variable, a constant, a function, a type, a package. In the runtime, a piece of memory from the heap. |
| scope | | 2.2 | A stretch of the program in which a set of names is known. Scopes stand inside one another. |
| universe | | 2.2 | The outermost scope, with the names that the language itself provides. |
| predeclared name | | R.4 | A name that every program knows without an import, such as `int` or `len`. |
| builtin | | 2.11 | A function that the compiler handles itself, such as `len`. |
| identical | | 2.3 | Said of two types that are the same type, however they were written. |
| assignable | | 2.3 | Said of a value that may stand where another type is expected, by the rules of the language. |
| default type | | 2.3 | The type that an untyped constant gets where nothing asks for one: `int` for `1`. |
| zero value | | 2.3 | What a variable holds that was declared without a value: 0, an empty list, `None`. A pointer has none. |
| generic | | 2.4 | Said of a function or a type with parameters that are types. |
| type parameter | | 2.4 | A name that stands for a type in a generic declaration. |
| type argument | | 2.4 | The type given for a type parameter: the `int` of `List<int>`. |
| instance | instantiation | 2.4 | A generic function or type with its type arguments filled in. |
| substitution | | 2.4 | Putting types in the places of type parameters throughout a type. |
| constraint | | 2.5 | What a type argument has to be able to do. |
| type set | | 2.5 | The types that an interface lists or admits as type arguments. |
| type inference | inference | 2.12 | Finding type arguments that a call leaves out, from its arguments and the result it is used as. |
| unification | | 2.12 | Comparing two types part by part, and noting what each type parameter has to be for them to fit. |
| selector | | 2.5 | What stands after a dot: a field, a method, a name of a package. |
| lookup | | 2.5 | Finding the field or the method that a name after a dot means for a value of a type. |
| method set | | 2.5 | The methods that can be called on a value of a type. |
| receiver | | 2.5 | The value that a method is called on, `self` in its body. |
| embedding | embedded field | 2.5 | A field without a name of its own, whose fields and methods can be used as if they were those of the struct around it. |
| extension method | | 2.17 | A method declared for a type outside the type's own package. |
| hidden name | | 2.17 | The name of a function that the compiler makes of a static function, an extension method or a default method, such as `glossStatic_Point_origin`. |
| default method | | 2.17 | A method that an interface gives to the types that implement it and do not have their own. |
| static function | | 2.17 | A function in an `impl` that is called on the type and not on a value. |
| prelude | | P.1 | The package whose names every file has without importing it: `Option`, `Result`, the methods of lists. |
| base layer | | 7.1 | The packages of the runtime and below it. They may use constructs that other Gloss code may not. |
| untyped constant | | 2.9 | A constant that has a value and no type yet, and takes the type its use needs. |
| constant folding | | 2.9 | Computing an expression of constants while the program is compiled. |
| operand mode | mode | 2.10 | What the checker knows of an expression beside its type: a constant, a variable, a value, a type. |
| implicit conversion | | 2.10 | A conversion that the program does not write, such as from `Shape` to `any`, or from `*T` to `?*T`. |
| expected type | hint | 2.10 | The type that the place of an expression asks for. The checker hands it down to the expression, which may take it or not. |
| opaque type | | 2.10 | A type whose values only its own package can make. Others can use and pass them. |
| pattern | | 2.15 | What stands before the `=>` of a match arm. It says which values fit, and names their parts. |
| exhaustive | | 2.15 | Said of a match whose arms leave no value out. |
| narrowing | | 2.16 | Treating a variable as a smaller type after a test has shown that it is one. |
| definite assignment | | 2.16 | The rule that a variable has been given a value on every path before it is read. |
| initialization order | | 2.16 | The order in which the variables of a package get their values, each after those it uses. |
| initialization cycle | | 2.16 | Variables whose values need one another, so that no order exists. |
| tail | tail expression | 2.14 | The last expression of a block, without a `;`, which is the value of the block. |
| generator | | 3.8 | A function that gives a series of values, one at each `yield`. |
| iterator | | 3.8 | A function that calls another for each value of a series. A `for` loop over one is compiled into that call. |
| Info | | 2.18 | The tables that the checker leaves behind: the type of each expression, what each name stands for, and more. |
| lowering | | 3.2 | Replacing a construct by simpler ones that mean the same. |
| slot | | 3.2 | In an enum, a place in memory that its variants share. On the stack, the place of one value. In a map, room for one key and its element. |
| tag | | 3.2 | The byte that says which variant an enum holds. In an element, what stands between `<` and `>`. |
| boxed variant | boxed | 3.2 | A variant stored behind a pointer, because it holds a value of its own enum. |
| container | pkgbits | 3.1 | The format of units and export data: ten sections of elements that refer to one another by number. |
| unit | | 3.1 | The file in which the front end hands a checked package to the back end. |
| export data | | 3.3 | What a compiled package tells the packages that import it: its types, its declarations and the bodies that may be inlined. |
| derived type | | 3.3 | In export data and the unit, a type with a type parameter in it. It belongs to one object, and is named by its place in the dictionary of that object. |
| reference table | | 3.1 | The list at the start of an element of the container, with the other elements it refers to. |
| varint | variable-length number | 3.1 | A number written in as few bytes as it needs, seven bits in each, the last byte below 0x80. |
| interning | to intern | 3.1 | Keeping each text once, and naming it by its number or its address, so that equal texts are found without comparing them. |
| zigzag | | 3.1 | A way to write a signed number as an unsigned one, so that small negative numbers stay small. |
| fingerprint | | 3.1 | A hash of a package's export data. The linker uses it to see that all packages were compiled against the same version of it. |
| sync marker | | 3.1 | A number written between the values of a unit, only for finding mistakes, that says what comes next. |
| importcfg | import configuration | 3.4 | A file that says for each import path which file holds the compiled package. |
| hoisting | | 3.6 | Moving an expression into statements before the one it stands in, with a temporary for its value. |
| temporary | | 3.6 | A variable that the compiler adds. |
| init list | | 3.15 | The statements that a node of the back end's tree has in front of it. They run each time before the node itself. |
| storage class | | 3.15 | What kind of variable a name of the back end stands for, and with this where it is: global, on the stack, a parameter, a result. |
| captured variable | closure variable | 3.15 | A variable that a function without a name uses and the function around it declares. The inner one has a name of its own for it. |
| intermediate representation | IR | 3.15 | A form of the program between source and machine code. In part 3 it is the back end's tree. |
| tree operation | | R.9 | What a node of the back end's tree does: `OADD`, `OCALLFUNC`. |
| position base | | 3.12 | The record that the positions of a file refer to, with its name and, for an inlined body, the call it was copied to. |
| place | | 3.12 | The half of a position that is not its base: line, column and marks in 32 bits. |
| inlining tree | | 3.12 | The list of all calls that were replaced by the body of the function, each with the call that it was copied through. |
| alignment | | 3.14 | The number that every address of a value of a type is a multiple of. |
| padding | | 3.14 | Bytes between two fields, or after the last one, that belong to none. |
| text for symbols | link string | 3.13 | The way to write a type in which two types have one text exactly if they are identical. Symbols and hashes are made from it. |
| inlining index | inline tree | 5.16 | The record that lets one instruction say which functions it was copied through. |
| public root | | 3.19 | The first element of a unit or of export data: which objects it has, and where they are. |
| private root | | 3.19 | The second element of a unit: what the compiler has to compile. |
| shape | | 3.21 | A stand-in for all types that look the same to compiled code, so that one body can serve several instances. |
| dictionary | | 3.21 | A table given to a shared body of a generic function, with what differs between its instances. |
| method wrapper | wrapper | 3.22 | A small function the compiler makes to call a method with another form of receiver. |
| strongly connected component | SCC | 3.23 | A set of functions that can all reach one another by calls. |
| call graph | | 3.23 | Which function calls which. |
| strongly connected group | | 3.23 | Functions of which each can reach every other by calls. They are analysed together. |
| devirtualization | | 3.24 | Turning a call through an interface into a direct one, where the type behind it is known. |
| inlining | | 3.25 | Copying the body of a function to the place of a call. |
| budget | inlining cost | 3.25 | The most that a function may cost and still be inlined, counted in nodes of its tree. |
| profile | PGO | 3.27 | Counts from a run of the program that tell the compiler which calls are frequent. |
| escape analysis | | 3.31 | Finding which variables may be used after their function has returned, and so cannot stay on its stack. |
| to escape | escapes | 3.31 | Said of a value that has to live on the heap because something may refer to it after its function is gone. |
| location | | 3.31 | In escape analysis: a variable, an allocation or a value on the way, as a place that values flow into. |
| parameter's summary | escape note | 3.31 | What a function does with a parameter, in a few bytes: whether it reaches the heap or a result, and after how many dereferences. Callers read it in place of the body. |
| order | | 3.33 | The step that gives temporaries to everything with an effect, so that later steps cannot change what happens first. |
| walk | | 3.34 | The step that replaces the constructs of the language by plain operations and calls of the runtime. |
| write barrier | | 8.18 | Code around the store of a pointer that tells the collector about it while marking is going on. |
| jump table | | 3.37 | A list of addresses, by a number, that a switch jumps through. |
| type descriptor | | 3.39 | The data that describes a type to the running program: its size, its kind, where its pointers are. |
| pointer mask | | 3.39 | A bit for each word of a type or a frame that says whether the word is a pointer. |
| interface table | itab | 3.39 | For an interface and a type, the type's functions for the interface's methods, in order. |
| static data | | 3.40 | Bytes that the compiler puts in the executable, so that no code has to make them. |
| initialization record | inittask | 3.41 | The list of functions that set up a package, run once before `main`. |
| comparison class | algorithm kind | 3.14 | How two values of a type are compared: as bytes, as a string, as a number, or by a function that is made for the type. |
| core of a type | sole component | 3.17 | The type that is left when structs with one field and arrays with one element are taken off. |
| wrapper for a convention | ABI wrapper | 3.17 | A function that the compiler makes so that a function can be called with the other calling convention. It moves the arguments and calls it. |
| experiment | | 7.1 | A setting of the compiler and the runtime that is fixed when they are compiled, `GLOSS_EXPERIMENT`. |
| scan bit | `_Gscan` | 7.2 | A bit beside a task's state. Who has set it owns the stack, and nobody else can change the state. |
| linkname | | 3.17 | An attribute that gives a function another name for the linker, by which another package can reach it. |
| pragma | | 3.5 | A bit of a function that an attribute such as `@nosplit` sets for the back end. |
| attribute | | R.6 | A word with an `@` before a declaration that tells the compiler something about it: `@noinline`. |
| calling convention | ABI | 4.1 | The agreement on where arguments and results are when a function is called, and which registers it keeps. |
| ABIInternal | register convention | 4.1 | The convention of compiled code: arguments and results in registers as far as they fit. |
| ABI0 | stack convention | 4.1 | The older convention, which assembly uses: arguments and results on the stack. |
| spill area | | 4.1 | Room that a caller leaves on the stack for arguments that came in registers, in case the stack must grow. |
| SSA | static single assignment | 4.2 | A form of a function in which every value is defined once, so that a use names its definition. |
| value | | 4.2 | In SSA, one result: an operation, its arguments and its type. |
| block | basic block | 4.2 | A run of values that is entered at its start and left at its end. |
| control flow graph | CFG | 4.2 | The blocks of a function, and the ways from each to the next. |
| edge | | 4.2 | A way from one block to another. |
| predecessor | | 4.2 | A block with an edge to this one. |
| successor | | 4.2 | A block that this one has an edge to. |
| phi | phi function | 4.2 | A value at the start of a block that is one of its arguments: the one that belongs to the edge taken. |
| memory value | memory state | 4.2 | A value that stands for all of memory. Each store takes one and gives a new one, which keeps stores in order. |
| operation | op | 4.5 | What a value of SSA does with its arguments: `Add64`, `Load`. The general ones are the same for every machine, the others stand for its instructions. |
| auxiliary value | aux | 4.5 | A constant or a symbol that belongs to an operation itself and is not one of its arguments. |
| dominator | dominates | 4.4 | A block that every way from the entry to another block goes through. |
| dominator tree | | 4.4 | The blocks, each below the nearest one that dominates it. |
| postorder | | 4.4 | An order of the blocks in which each comes after those it leads to, loops apart. |
| lowest common ancestor | | 4.4 | The deepest node of a tree that two others both stand below. |
| reverse postorder | | 4.4 | The postorder read from its end, in which a block comes before those it leads to, loops apart. |
| immediate dominator | parent of a block | 4.4 | The nearest other block that dominates a block: its parent in the dominator tree. |
| loop nest | | 4.4 | The loops of a function and which stand inside which. |
| loop header | | 4.4 | The block through which a loop is entered. |
| sparse set | | 4.4 | A set of small numbers in two arrays that is emptied in one step. |
| innermost loop | | 4.4 | Of the loops that a block is in, the one with no other of them inside it. |
| sparse map | | 4.4 | A sparse set with a value beside each member. |
| rewrite rule | rule | 4.6 | A pattern of values and what replaces it, with a condition: `(Add64 x (Const64 [0])) => x`. |
| root operation | | 4.6 | The outermost operation of a rule's left side: the rule is tried only for values with it. |
| rename | | 4.6 | A rewrite rule that changes the operation of a value and nothing else: `(AddPtr ...) => (ADDQ ...)`. |
| fixed point | | 4.6 | The state in which another round changes nothing. |
| magic number | | 4.7 | The factor with which a product and a shift give the quotient of a division by a constant. |
| modular inverse | | 4.7 | For an odd number the one whose product with it is 1, in arithmetic of a fixed number of bits. |
| recipe | | 4.7 | One or two instructions that make a product by a constant from sums and shifts. |
| intrinsic | | 4.11 | A function whose call the compiler replaces by an operation. |
| dominance frontier | | 4.10 | The blocks at which the part of a function that a block dominates ends: an edge leads to them from that part, and the block does not dominate them. |
| copy | | 4.12 | A value that is another value. Passes leave copies behind, and a later one removes them. |
| dead code | | 4.12 | Values that nothing uses, and blocks that nothing reaches. |
| critical edge | | 4.12 | An edge from a block with several ways out to one with several ways in. Nothing can be put on it without a block of its own. |
| aggregate | | 4.13 | A value of several words, such as a string or a struct. |
| decomposition | to decompose | 4.13 | Taking an aggregate apart into single words. |
| make operation | | 4.13 | The operation that puts an aggregate together from its pieces, such as `StringMake`. |
| late expansion | | 4.13 | Keeping a call in the form of the source, with whole arguments, until a pass gives each word its register. |
| general rule | | 4.14 | A rewrite rule that holds for every machine. |
| row of stores | | 4.15 | Stores that follow each other and share one test of whether the collector marks. |
| lowered | machine-dependent | 4.16 | Said of SSA whose operations are instructions of the machine. |
| two-address form | | 4.17 | An instruction whose result takes the place of its first operand, as most have on amd64. |
| addressing mode | | 4.17 | The ways in which an instruction can compute an address: a register, plus a constant, plus a scaled register. |
| flags | condition flags | 4.19 | The bits in which a comparison leaves its result for a branch. |
| rematerialization | made again | 4.20 | Computing a value again where it is needed, in place of keeping it. |
| loop-invariant code | | 4.18 | What a loop computes in the same way on every turn. |
| scheduling | instruction scheduling | 4.19 | Choosing the order of the values in a block. |
| layout | | 4.19 | In the compiler, the order of a function's blocks. In the linker, giving everything its address. |
| register allocation | | 4.20 | Deciding which value is in which register at each point. |
| linear scan | | 4.20 | Register allocation in one walk over the function, with a note of what each register holds. |
| wish | desired register | 4.20 | A register that would suit a value, because of what is done with it later. It binds nobody. |
| spill | | 4.20 | To store a value on the stack because the registers are needed for others. |
| restore | reload | 4.20 | A load of a value that was spilled. |
| next use | use distance | 4.20 | How far ahead a value is needed again. The value whose next use is farthest gives up its register. |
| parallel move | shuffle | 4.20 | A set of moves between registers that have to happen as if all at once. |
| stack slot | | 4.21 | The place of one spilled value or variable in a function's frame. |
| interference | | 4.21 | Two values that are alive at once and so cannot share a place. |
| common subexpression | CSE | 4.22 | A computation that appears more than once with the same arguments, and is done once. |
| conditional constant propagation | SCCP | 4.22 | Following constants through a function, along only those edges that can be taken. |
| known bits | | 4.22 | For a value, which of its bits are always 0 or always 1. |
| partial order | poset | 4.23 | A set of facts of the form "a is less than b", from which others follow. |
| bounds check | | 4.24 | The test that an index is inside a list. |
| fact table | | 4.24 | What is known of the values at a point of a function from the branches that led there. |
| induction variable | | 4.24 | A variable that a loop changes by the same amount on every turn. |
| fuse | | 4.25 | To join two blocks into one. |
| nil check | | 4.26 | The test that a pointer is not nil before it is used, often left to the fault that a bad load makes. |
| conditional select | conditional move | 4.26 | An instruction that takes one of two values by a condition, without a branch. |
| dead store | | 4.26 | A store that another covers before anything reads it. |
| abstract instruction | Prog | 5.1 | An instruction as the compiler and the assembler hold it, before it has bytes. |
| LSym | link symbol | 5.1 | The record of a symbol in the compiler and the assembler. |
| symbol | | 5.1 | A named piece of code or data that the linker gives an address. |
| link context | | 5.1 | The record that holds all symbols of an object while it is made: the tables by name, the list of functions, the list of data. |
| attribute of a symbol | symbol attribute | 5.1 | One of the bits that say how a symbol is to be treated, such as `DUPOK` or `NOSPLIT`. |
| symbol prefix | | 3.10 | What stands before the dot in a symbol's name: the path of the package, with some characters escaped. |
| compile queue | | 3.10 | The list of functions that are prepared and wait for a worker, the longest first. |
| closure | | 3.10 | A function inside another that uses variables of it. |
| setting | | 3.11 | A name with a value in the list of `-d`: `-d=nil,wb=1`. |
| hash pattern | | 3.11 | The value of a setting such as `fmahash`: digits that say at which places, by the end of their hash, an optimization is applied. |
| pseudo-register | | 5.1 | A name for a place that is no register of the machine: `SB` for globals, `FP` for arguments, `SP` for locals, `PC` for code. |
| pseudo-instruction | | 5.1 | A line of assembly that makes no instruction, such as `TEXT`, or stands for several. |
| relocation | | 5.2 | A note that the linker has to put an address into certain bytes, with the formula for it. |
| weak relocation | | 5.2 | A relocation that does not keep its symbol in the program. |
| addend | | 5.2 | A number that a relocation adds to the symbol's address. |
| liveness | live | 5.3 | Whether a value may still be used after a point. |
| stack map | | 5.3 | For a point of a function, which words of its frame hold live pointers. |
| safe point | | 5.3 | A place where a task can be stopped, because the runtime knows where all of its pointers are. |
| stack object | | 5.3 | A variable on the stack whose address was taken, with its pointer mask. |
| prologue | | 5.8 | The instructions at the start of a function that check the stack and set up the frame. |
| epilogue | | 5.8 | The instructions that take the frame down before a return. |
| frame | stack frame | 5.8 | The part of the stack that one call of a function uses. |
| frame pointer | | 5.8 | A register that holds the address of the frame, by which a profiler can walk the stack. |
| link register | | 5.8 | The register that a call on arm64 leaves the return address in. |
| leaf function | | 5.8 | A function that calls no other. |
| nosplit | | 5.8 | Said of a function without a stack check, for code that must not grow the stack. |
| encoding | | 5.10 | The bits that stand for an instruction. |
| operand class | | 5.10 | A kind of operand to the encoder, such as a constant that fits 12 bits. |
| opcode table | optab | 5.10 | The assembler's rows of which operand classes an instruction takes and how each is encoded. |
| immediate | | 5.11 | A constant inside an instruction. |
| bit-pattern immediate | logical immediate | 5.11 | arm64's way to write a repeating pattern of ones as 13 bits. |
| literal pool | constant pool | 5.11 | Constants placed near the code that loads them. |
| base word | | 5.11 | The word of an arm64 instruction with zeros in all the fields that its operands fill. |
| zero register | ZR | 5.11 | Number 31 where it is not the stack pointer: it reads as 0 and forgets what is written. |
| arrangement | | 5.11 | How a vector register is cut into elements: `V1.S4` is four of 32 bits. |
| veneer | trampoline, stub | 6.7 | A few instructions placed within reach of a call, that jump on to where the call cannot reach. |
| ModRM | | 5.14 | The byte of an amd64 instruction that names a register and a second operand, in a register or in memory. |
| SIB | | 5.14 | The byte after ModRM for an address of a base and a scaled index. |
| REX prefix | REX | 5.14 | The byte before an amd64 opcode that chooses 64 bits and the registers from R8 up. |
| displacement | | 5.14 | A constant in an instruction that is added to an address. |
| list of forms | ytab | R.23 | The lines of the amd64 assembler that say, for all instructions with the same kinds of operands, which operands go together and how each choice is written. |
| encoding case | zcase | R.23 | The name of a formula by which the amd64 assembler writes the bytes of a line of forms. |
| compressed displacement | disp8*N | R.24 | A displacement of one byte that counts in units of the operand's size, in instructions with EVEX. |
| VEX | | 5.15 | The prefix of amd64's instructions on vectors of 128 and 256 bits. |
| EVEX | | 5.15 | The longer prefix for vectors of 512 bits, masks and broadcasts. |
| table by program counter | pctab, pcvalue table | 5.16 | Pairs of a change of a value and a distance in code, from which the value at any instruction follows. |
| PCDATA | | 5.16 | A table by program counter that the compiler fills for the runtime, such as which stack map holds. |
| FUNCDATA | | 5.16 | A pointer from a function's record to data for the runtime, such as its stack maps. |
| middle dot | | A.1 | The character `·`, which stands for a dot in the names of assembly symbols. |
| listing | | A.2 | The assembler's text for a function, with offsets and bytes. |
| assembly header | go_asm.h | A.3 | A file the compiler writes for the assembler, with the offsets of fields and the values of constants. |
| object file | | 6.2 | The machine code and data of one package, with its symbols and relocations. |
| archive | | 6.3 | One file with several in it. A compiled package is an archive with export data and object. |
| content-addressable symbol | hashed symbol | 6.1 | A symbol that is known by a hash of what it holds, so that equal ones become one. |
| duplicate symbol | dupok | 6.1 | A symbol that several packages may define alike, of which the linker keeps one. |
| auxiliary symbol | | 6.2 | A symbol that belongs to another, such as a function's table of lines. |
| linker | | 6.4 | The program that makes an executable from the objects of all packages. |
| loader | | 6.4 | The part of the linker that reads objects and gives every symbol one number. Of a system, the part that puts a program into memory. |
| reachable | dead-code elimination in the linker | 6.5 | Said of a symbol that the program can get to from its start. The others are left out. |
| topological order | | 6.6 | An order in which each thing comes after all that it depends on. |
| function table | pclntab | 6.8 | The linker's table from code addresses to functions, files, lines and stack depths. |
| find-function index | findfunctab | 6.8 | A table of buckets that leads from an address to a row near its function. |
| segment | | 6.9 | A part of an executable that is put into memory in one piece, with its permissions. |
| section | | 6.9 | A named part of an executable or of the container. |
| moduledata | | 6.10 | The record in which the linker tells the runtime where all tables and parts of the program are. |
| dynamic linking | | 6.11 | Leaving symbols to be found in shared libraries when the program starts. |
| shared library | dynamic library | 6.11 | Code outside the executable that several programs use. |
| address table | GOT, global offset table | 6.11 | Pointers that are filled in at load time, through which code reaches symbols of libraries. |
| Mach-O | | 6.12 | The format of executables on macOS. |
| load command | | 6.12 | A record at the start of a Mach-O file that tells the system one thing: a segment, a library, the entry. |
| code signature | ad-hoc signature | 6.13 | Hashes of an executable's pages at its end. macOS starts nothing without them. |
| build ID | | 6.13 | A text in every compiled file that names what it was made from. |
| ELF | | 6.14 | The format of executables on Linux. |
| program header | | 6.14 | A record of an ELF file that describes a segment. |
| section header | | 6.14 | A record of an ELF file that describes a section. |
| stack split check | nosplit check | 6.15 | The linker's proof that functions without a stack check fit in the room left for them. |
| DWARF | debug information | 6.17 | The format that tells a debugger the functions, lines, variables and types of a program. |
| abbreviation | | 6.17 | In debug information, the shape that many entries share: a tag, and the attributes with their forms. |
| location list | | 6.16 | Where a variable is, for each stretch of code. |
| runtime | | 7.1 | The code in every program that hands out memory, runs tasks, and collects what is no longer used. |
| task | goroutine | 8.11 | A function that runs beside others, on a small stack of its own. The runtime puts tasks on threads. |
| thread | M | 7.2 | A thread of the operating system. The runtime's record of one is an `m`. |
| processor | P | 7.2 | In the runtime, the right to run Gloss code, with its caches. There are as many as cores by default. |
| g | | 7.2 | The runtime's record of a task: its stack, its state and its saved registers. |
| system stack | g0 | 7.5 | The large stack of a thread, on which the runtime does work that must not grow a stack. |
| signal stack | gsignal | 8.14 | The stack on which a thread handles signals. |
| thread-local storage | TLS | 7.5 | Memory that every thread has for itself under one name. |
| atomic operation | atomic | 7.3 | An operation on memory that no other thread can see half done. |
| memory order | | 7.3 | What one thread may assume about the order of another's reads and writes. |
| compare-and-swap | CAS | 7.3 | An atomic operation that stores a new value only if the old one is still there. |
| system call | | S.1 | A request to the operating system. |
| errno | error number | S.1 | The number with which a system call says what went wrong. |
| futex | | S.2 | A system call of Linux to sleep until a word in memory changes. |
| vDSO | | S.2 | A piece of code that Linux puts into each program, to read the clock without a system call. |
| lock rank | | 7.7 | A number of a lock. Locks are taken only in the order of their ranks, so that no two threads wait for each other. |
| spinning | to spin | 7.7 | Trying again in a loop for a short time before going to sleep. |
| lock-free stack | lfstack | 7.7 | A stack that threads push to and pop from with atomic operations only. |
| entry point | | 7.8 | The address where the system starts a program. |
| bootstrap | | Z.1 | To build a compiler for the first time, when nothing can compile it yet. Of the runtime, the steps of its start. |
| address space | | 8.2 | All addresses that a program could use. |
| arena | | 8.2 | A large, aligned stretch of address space that the heap takes at a time. |
| page | | 8.2 | 8192 bytes to the heap. The system's own pages may have another size. |
| span | | 8.2 | A run of pages that holds objects of one size, or one large object. |
| size class | | 8.3 | One of 67 sizes that small objects are rounded up to. |
| tiny allocator | | 8.3 | The part of the allocator that puts several objects without pointers, below 16 bytes each, into one block. |
| processor's cache | mcache | 8.3 | The spans from which a processor hands out objects without taking a lock. |
| central list | mcentral | 8.3 | For one size class, the spans that processors take from and give back to. |
| heap | mheap | 8.2 | The memory for objects that outlive a call, and the runtime's record of it. |
| page allocator | | 8.2 | The part of the heap that finds runs of free pages. |
| zeroing | | 8.3 | Filling memory with zeros before it is handed out. |
| hash seed | | 8.4 | A random number mixed into every hash, so that nobody outside can choose keys that collide. |
| Swiss table | | 8.5 | The design of the map: groups of eight slots, each with a byte that says whether it is used and has seven bits of the hash. |
| control byte | control word | 8.5 | The byte for a slot of a map's group. Eight of them are compared at once. |
| group | | 8.5 | Eight slots of a map with their control bytes. |
| probing | probe sequence | 8.5 | Looking at one group after another until the key or an empty slot is found. |
| tombstone | | 8.5 | The mark of a slot whose key was removed, which a search has to pass over. |
| load factor | | 8.5 | How full a table may get before it grows. |
| extendible hashing | | 8.5 | Splitting a full table in two by one more bit of the hash, and finding the table by an array that doubles. |
| directory of tables | | 8.5 | The array by which the first bits of a hash choose one of a map's tables. |
| capacity | | 8.6 | How many elements a list has room for before it must move. |
| type assertion | | 8.7 | Taking a value of a certain type out of an interface, and what happens if it is another. |
| unwinding | stack walk, traceback | 8.8 | Going from a frame to that of its caller, and so on. |
| defer | deferred call | 8.9 | A call that is put off until the function returns. |
| open-coded defer | open defer | 4.9 | A deferred call that the compiler writes out at each return, with a bit that says whether it is due. |
| panic | | 8.9 | The end of a task's normal run by an error, which runs the deferred calls of each frame. |
| recover | | 8.9 | To end a panic from a deferred call. |
| parking | to park | 8.11 | Taking a task off its thread until something wakes it. |
| run queue | | 8.11 | The tasks that are ready to run: one queue for each processor, and one for all. |
| scheduler | | 8.12 | The part of the runtime that decides which task runs next on which thread. |
| work stealing | | 8.12 | Taking half of another processor's queue when one's own is empty. |
| monitor | sysmon | 8.13 | A thread without a processor that takes processors back from long system calls and interrupts long tasks. |
| stopping the world | STW | 8.13 | Bringing every task to a stop, for the moments when the runtime needs nothing to change. |
| signal | | 8.14 | An interruption of a thread by the system, for a fault, a key or a request. |
| preemption | | 8.15 | Interrupting a task so that another can run. |
| asynchronous preemption | | 8.15 | Interrupting a task by a signal, at an instruction that has no stack check. |
| stack guard | | 8.17 | The address that a function's stack check compares the stack pointer with. |
| stack growth | | 8.17 | Copying a task's stack to one of twice the size, and correcting the pointers into it. |
| garbage collector | collector, GC | 8.18 | The part of the runtime that finds objects no longer in use and takes their memory back. |
| root | | 8.18 | A place where marking starts: globals and the stacks of tasks. |
| marking | mark phase | 8.18 | Following pointers from the roots, and noting every object found. |
| shading | to shade | 8.18 | Marking an object and putting it on the list of those still to be scanned. |
| grey object | | 8.18 | An object that has been found and not yet scanned. |
| mark termination | | 8.18 | The short stop at which marking is known to be complete. |
| mark assist | assist | 8.20 | Marking work that a task has to do for the memory it allocates while the collector runs. |
| mark bits | | 8.19 | A bit for each object of a span, set when marking finds it. |
| allocation bits | | 8.19 | A bit for each object of a span that says whether it is in use. After marking, the mark bits take their place. |
| sweeping | sweep | 8.19 | Taking back the objects of a span that were not marked. |
| sweep generation | sweepgen | 8.19 | The counter by which a span says whether it has been swept since the last marking. |
| scavenging | scavenger | 8.19 | Giving memory that the heap does not need back to the system. |
| heap goal | goal | 8.20 | The size at which the next collection should be finished. |
| trigger | GC trigger | 8.20 | The size of the heap at which a collection starts. |
| pacer | | 8.20 | The arithmetic that chooses the trigger and the amount of assist. |
| finalizer | | 8.22 | A function that runs once an object is found to be out of use. |
| weak pointer | | 8.22 | A pointer that does not keep its object alive. |
| timer | | 8.23 | Something to be done at a time, kept in a heap of its processor. |
| network poller | netpoll | 8.24 | The part of the runtime that waits for many sockets at once. |
| channel | | 8.25 | A queue between tasks, with room for a fixed number of values or none. |
| select | | 8.26 | Waiting for the first of several channel operations that can go on. |
| semaphore | sema | 8.27 | A counter that tasks wait on when it is 0. |
| starvation | starvation mode | 8.27 | A task that never gets a lock because others are faster. The mutex notices, and hands the lock over. |
| foreign function | FFI | 8.29 | A function of a C library called from Gloss, or the other way about. |
| callback | | 8.30 | A Gloss function that C calls. |
| reflection | | 8.31 | Examining and changing values through their type descriptors. |
| shortest digits | | P.2 | The fewest decimal digits that read back as the same floating-point number. |
| range table | | P.3 | A sorted list of the stretches of Unicode that have a property. |
| stable sort | | P.5 | A sort that leaves equal elements in the order they had. |
| context | | P.5 | The values that a task carries and hands on to the tasks it starts: logger, deadline and more. |
| import path | | B.1 | The name by which a package is imported. |
| package | | B.1 | A directory of source files that are compiled together. |
| build constraint | | B.1 | A condition at the head of a file, or in its name, that says for which systems it is compiled. |
| action | | B.2 | One thing for the build command to do: compile a package, link a program. |
| action graph | | B.2 | The actions of a build, and which must be done before which. |
| build cache | cache | B.2 | The files that earlier builds made, kept by the hash of all that went into them. |
| action ID | cache key | B.2 | The hash of everything that an action's result depends on. |
| content ID | | B.2 | The hash of what an action made. |
| toolchain | | L.1 | The compiler, the assembler, the linker and the build command together. |
| target | | L.1 | The machine and system that a program is compiled for: `linux/arm64`. |
| host | | L.1 | The machine that the compiler itself runs on. |
| cross-compiling | | L.1 | Compiling for another machine than the one the compiler runs on. |
| seam | | T.1 | A place where one stage hands a file or a table to the next, so that either side can be replaced and tested. |
| oracle | | T.1 | Something that gives the right answer to compare with, here mostly the released toolchain. |
| running program | | L.1 | The small program with `area` and `main` that the site follows through every stage. |
| milestone | | L.1 | A place in the order of building at which something of the rebuild runs, or can be compared with the real toolchain. |
| construct | | L.2 | A form of the language that a program has or has not: an enum, a loop over a list, the operator `%`. |
| subset | | L.2 | The part of the language that a certain program uses, and that a first compiler can do with. |
| stage | | Z.2 | A step of the way from source to a running program. Of a build of the compiler, which generation of it did the compiling. |
| self-hosted | | Z.2 | Said of a compiler written in the language it compiles. |
| bootstrap release | | Z.3 | The earlier toolchain, known by its hashes, that builds the present one. |
| reproducible build | | Z.3 | A build that gives the same bytes on another day, in another place. |
| formatter | | X.1 | The program that sets the white space of source, and changes nothing else. |
| language server | LSP | X.2 | The program that tells an editor what the compiler knows. |
| doc comment | | X.4 | The comment directly above a declaration, which documents it. |
| fuzzing | | T.2 | Testing with random or mutated input, looking for crashes and for broken rules. |
| golden file | | T.1 | An expected output that is kept in the tree and compared with. |
| miscompilation | miscompiled | T.6 | A program that is right and is compiled into one that is not. |
| wait reason | | 8.11 | A number in the record of a [[task]] that says why it stopped. A traceback shows it as a text. |
| foreign block | foreign import | 1.11 | The functions of a C library that a file declares, `foreign libc { ... }`, for a library that a foreign import names. |
| export fn | exported function | 1.11 | A function of a Gloss program that C can call under its name. |
| syntax error | | 1.9 | What the parser says of a file that is not of the grammar: a place and a message. |
| computed constant | | 2.9 | A `const` whose value is worked out when the program starts, such as a list. It is a variable that nothing may change. |
| subnormal number | denormal | 2.9 | A floating-point number near zero with fewer significant bits than the others of its type. |
| project | | 2.7 | A directory with a `gloss.toml`, which gives it a name, `owner/name`, and lists the projects that it uses. |
| dependency | | 2.7 | A project that another one lists in its `gloss.toml`, and whose library it may import. |
| SSA builder | | 4.8 | The part of the back end that goes through the tree of a function once and makes values and blocks of it. |
| forward read | | 4.8 | A value that stands for a variable which its block reads and has not set. Placing the phis replaces it. |
