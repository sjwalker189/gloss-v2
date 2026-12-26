title: All chapters, and what each builds on
tab: All chapters
search: Every chapter of the site in the order of reading and of building, with the chapters that it builds on, whether a rebuild needs it, and the test that ends it. The table is made from the plan of the site.
chapter: L.1
place: 3
need: Required, as reference: look a chapter up here before you begin it.

This is the list that [the steps for a milestone](order.md#which-chapters-a-milestone-needs) work on. Its order is the order of reading, and of building.

- **Builds on** names the chapters whose text this one takes as known, one step back. Those build on others again.
- **Its test** is what tells you that your version of the chapter's subject is right. Where it names a command, that is the real toolchain's, and its output is what yours is compared with. A test may use a part that comes later: it is then the real one.
- **Needed** is said for a reader of arm64, on either system. [Your machine](order.md#your-machine) has the changes for the others.

The tests are written short, and the chapter says how each is done. This is how to read them:

| In a test | Meaning |
| --- | --- |
| "As 4.16" | the test of chapter 4.16, for the subject of this one |
| `-W=2`, `-S`, `-m`, `-live` and `-d=` with a word | flags of `glossc`, which prints what is compared. `gloss build -gcflags=` hands them on |
| `-ldflags=` | flags of `glosslink`, handed on by `gloss build` |
| `GLOSS_DEBUG=`, and words such as `gctrace` and `schedtrace` | settings that a running program reads from its environment. The runtime then says what it does |
| a dump | a stage printed as text: that of yours and the real one are compared |
| random graphs, random operations | made input, on which your version must agree with a second one, so plain that it is seen to be right |
| a name that ends in `_test` | a file of tests beside the source of the subject |
| `runtimetest` | the package with the tests of the runtime, `std/lib/internal/runtimetest` |

The letters stand for chapters that support the eight parts and come where they are first needed: L the language and the plan, T testing, P the prelude and the core of the library, A the assembler's language, S system calls, B building, Z bootstrapping, X tools.

A title without a link is a chapter that is planned. What the test of such a chapter says is the plan's word. The page may do more when it is written.

{{table plan-chapters}}
