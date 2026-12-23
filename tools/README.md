# tools: the tree's own programs

Programs that check and measure Gloss, written in Gloss, for the people
who work on it. Nothing here ships to someone who only uses Gloss.

- `bin/testgloss` runs the language tests of `compiler/tests`.
- `bin/refcheck` runs every program of the language reference
  (`docs/reference.md`) against the compiler.
- `bin/doccheck` holds the documents to the tree: the paths, commands
  and flags they name, and the syntax of their examples
  (`scripts/check-docs.sh` runs it).
- `bin/glbench` and `bin/stdbench` are the benchmarks the performance
  gate times (the language's own workloads; the standard library where a
  network program leans on it), and `bin/cmd/glmain` runs the workloads
  once, for profiling.
- `bin/zerocost` has the pairs that hold abstractions to costing
  nothing: each written with the abstraction and by hand. `known` beside
  them lists the pairs that are not there yet.
- `perf/` has what the gates measure against: `anchor` (the release
  they compare with, and the limits), `baseline.md` (where Gloss stands
  against Go) and `compiletime.py`.
- There is no `lib/`: nothing imports these.

```sh
gloss run ./tools/bin/testgloss      # from the root: the language tests
gloss run ./tools/bin/refcheck       # the reference's programs
scripts/check-docs.sh                # the documents, by doccheck
cd tools
gloss test ./bin/glbench             # the benchmarks' checksums
gloss build                          # every program, into this directory
scripts/perfgate.sh                  # (from the root) both gates, as CI runs them
scripts/zerocost.sh                  # the pairs
```

They may import the standard library and what is below it. The
benchmarks must stay as they are for the gates to mean anything: a
change to `bin/glbench`, `bin/stdbench`, `bin/zerocost/known` or
`perf/anchor` is a decision about the gate, not a fix.
