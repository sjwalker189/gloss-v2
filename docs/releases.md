# Versions and releases

## The version

The toolchain's version is the constant `version` in
`compiler/lib/internal/buildcfg/zbootstrap.gl`. The linker writes it into every
program, `os.build().gloss` returns it, and `gloss version` prints it:

```
$ gloss version
gloss version gloss1.0-devel darwin/arm64 (bootstrap-20261223-9330706190)
```

- Between releases the tree says `gloss<major>.<minor>-devel`, naming
  the release it is heading for.
- A release says `gloss<major>.<minor>.<patch>`: `gloss1.0.0`.
- Versions follow semantic versioning from 1.0 on: a patch release only
  fixes bugs, a minor release adds and doesn't break, and nothing breaks
  within a major version (docs/compatibility.md says
  what "break" covers).

A distribution carries a `RELEASE` file (the release's tag and commit),
and `gloss version` adds the tag in parentheses, so a bootstrap build
of a `-devel` tree still says which build it is.

## Releases

`.github/workflows/release.yml` checks and packages the toolchain on
each platform (macOS arm64, Linux amd64 and arm64) and publishes them as
one GitHub release. The checks are the ones every push gets (below), run
on the commit being released. The archives each platform made are then
used on a machine that did not build them and has nothing installed for
Gloss (an older Ubuntu, a plain macOS runner: `scripts/smoke.sh`).
Nothing is published unless every platform passed all of it, and a run
with `publish` off does everything but publish. There are two kinds:

- **Bootstrap releases**, tagged `bootstrap-<yyyymmdd>-<commit>`, made
  from any commit (`scripts/release-bootstrap.sh`, or the workflow's
  Run button). `install.sh` builds the tree with the one the tree pins
  (below), so a new one is needed, and the pin moved to it, whenever the
  tree starts using something the pinned release's compiler doesn't
  know. (A commit the pinned release cannot build cannot pass the
  workflow's checks either: `scripts/release-bootstrap.sh -local`
  publishes toolchains cross-built on your machine, unchecked, for that.)
- **Versioned releases**, made by pushing a tag `v<major>.<minor>.<patch>`,
  or `v<major>.<minor>.<patch>-rc.<n>` for a release candidate.
  The checks include that the tree's version is `gloss` and the tag
  without its `v` (tag `v1.0.0`, version `gloss1.0.0`; tag `v1.0.0-rc.2`,
  version `gloss1.0.0-rc.2`), and that `gloss.toml`'s
  `[workspace.package]` version is the tag without its `v`.

To make a versioned release, `x.y.z` being all of its version
(`1.0.0`, or `1.0.0-rc.4` for a candidate):

1. Write its notes, `docs/release-notes/v<x.y.z>.md`, from what
   docs/migrating.md says of it. Links in them are whole addresses
   (`https://...`, with the tag in place of a branch): they are read on
   the release's page. `scripts/release-notes.sh v<x.y.z>` prints what
   that page will say. Put the tag in the addresses that `README.md` and
   `docs/first-hour.md` download from: GitHub's `releases/latest` is never a
   candidate.
2. Set `version` to `gloss<x.y.z>` and `gloss.toml`'s
   `[workspace.package]` version to `<x.y.z>`, and commit.
3. Run `scripts/ci.sh -tag v<x.y.z>`, which checks on your machine what
   the workflow will check, the notes and those addresses among it. Do it
   before you push anything: some checks fail only in a tree whose version
   is a release's.
4. Push the commit to `v1`, wait until its checks have passed, and push
   the tag `v<x.y.z>` for that commit. The workflow does the rest:
   nothing is published unless every platform passed.
5. Set `version` back to `gloss<x.y>-devel` after a candidate, or to the
   next `gloss<x.y+1>-devel` after a release (and `gloss.toml`'s to
   `<x.y.0>-devel`), and commit.

If a check fails after the tag was pushed, nothing has been published.
When it failed by chance, run the failed jobs again on the run's page.
When the commit has to change, delete the tag here and on GitHub, and
begin again at 3.

The notes of a release that is out are changed with
`scripts/release-notes.sh v<x.y.z> <its commit> >notes.md` and
`gh release edit v<x.y.z> --notes-file notes.md`.

Both kinds publish `gloss-<version>-<os>-<arch>.tar.gz` (the version is
the tag without `bootstrap-`), `gloss-bootstrap-<os>-<arch>.tar.gz` and
`SHA256SUMS`; the workflow downloads what it published and checks it
against the sums.

A tag with a pre-release suffix (`v1.0.0-rc.2`: anything after a `-`) is
published as a GitHub **pre-release**. Every other release is marked the
latest. This matters to more than the release page:
the newest release, to `scripts/fetch-bootstrap.sh -newest` and `-pin`,
is the newest that is neither a draft nor a pre-release, so a release
candidate never becomes what the pin is moved to by being the newest
(`GLOSS_BOOTSTRAP_TAG=v1.0.0-rc.2` asks for one by name).
`scripts/check-fetch-bootstrap.sh` checks that choice against a saved
answer of GitHub's API.

## The pinned bootstrap

The tree is built from binaries, so it says exactly which:
`scripts/bootstrap.sums` holds the tag of one bootstrap release (`pin=`)
and the SHA-256 of that release's `gloss-bootstrap-<os>-<arch>.tar.gz`
for each platform. `scripts/fetch-bootstrap.sh` (which `install.sh`,
`ci.sh` and the workflows run) downloads the pinned release, not the
newest, and refuses a tarball whose SHA-256 is not the tree's. A
release's own `SHA256SUMS` is not what it trusts: whoever can replace a
release's tarball can replace that file too. A cached toolchain is used
only when it was unpacked from the pinned tarball (the digest is kept
beside it in the cache); one an older script cached is fetched once
more.

`GLOSS_BOOTSTRAP=<dir>` still builds with any toolchain directory, and
`GLOSS_BOOTSTRAP_TAG=<tag>` (or `fetch-bootstrap.sh -newest`) still
fetches another release. A release with no digests in `bootstrap.sums`
is checked against its own `SHA256SUMS` only, and the script warns that
the tree does not vouch for it.

To move the pin, when the tree needs a newer bootstrap:

1. Publish the release from a commit the pinned release can still
   build: `scripts/release-bootstrap.sh` (it prints the tag).
2. `scripts/fetch-bootstrap.sh -pin <tag>` downloads the three
   bootstrap tarballs, checks each against the release's `SHA256SUMS`
   and rewrites `scripts/bootstrap.sums`. Compare the digests with what
   the release workflow's Publish step printed (or, for
   `release-bootstrap.sh -local`, with what that run printed): this is
   the one moment the release's own word is taken.
3. Move the performance gates' pin to the same tag
   (`tools/perf/anchor` says how its numbers move).
4. Commit `scripts/bootstrap.sums` and `tools/perf/anchor` together, in
   one commit, before any commit that needs the new release.
   `scripts/check-fetch-bootstrap.sh` fails if the gates' pin has no
   digests.

What this does not cover: the pin says the binaries are the ones that
were published when it was set, not that they were built from the
commit their tag names. `scripts/repro.sh` (below) is the check
of that, for the platform it runs on.

## Building a release again

A release's files are meant to be the same bytes whoever builds them
from its commit with its bootstrap:

- `scripts/install.sh -release` builds the toolchain with `-trimpath`,
  so the programs name their sources by package and not by where the
  checkout was, and builds it a third time, so that nothing of the
  bootstrap's own build IDs is left in what is installed. (Without
  `-release` the programs hold the checkout's paths, for a debugger.)
  `scripts/ci.sh -tag <tag>`, which is how the release workflow checks
  and packages, builds that way before it packages: the checks before
  it ran with the toolchain as a checkout has it.
- `scripts/dist.sh` writes its tarballs with the members sorted, owned
  by 0, with the modes of a umask of 022 and the commit's time, and no
  time in the gzip header (`scripts/pack.sh`, which fails, and writes
  no tarball, when `tar` cannot hold a file). It warns when the
  toolchain it packages was not built with `-release`.
- `scripts/release-bootstrap.sh -local` packs its cross-built
  toolchains the same way, with `LICENSE`, `PATENTS` and `NOTICE`
  beside the programs, and runs `scripts/check-licence.sh` on them
  before it publishes. `-pack dir` makes the same tarballs in `dir` and
  publishes nothing.
- `scripts/repro.sh` builds HEAD twice that way, in two
  directories of different lengths, with different `GLOSS_CACHE`,
  `HOME`, `TMPDIR`, time zone, locale and umask, one after the other,
  and compares the five programs and both tarballs byte for byte. It
  takes several minutes, so it runs for a release and not on every push
  (where `scripts/selfhost.bash` checks the fixed point): the `repro`
  job of `release.yml` runs it on each platform, and a release is not
  published unless every one of them says the bytes are the same.

What it shows is that the build does not depend on those things on one
machine. What it does not show:

- that two machines agree. The programs should (the compiler reads
  nothing of the machine but its sources and flags), but nothing here
  has compared two. The tarballs are compressed by the system's `gzip`
  and laid out by its `tar` (GNU tar on Linux, bsdtar on macOS):
  another version of either may write other bytes for the same files.
  Compare the unpacked files, not the tarballs, across machines;
- that the programs for one platform are the same built on another
  (`scripts/release-bootstrap.sh -local` cross-builds all three on a
  Mac; the release workflow builds each natively). Nothing has compared
  the two;
- anything of releases made before this: their programs hold the paths
  of the machines that built them.

## Checks of what is fetched and shipped

Each is a script that exits with a failure. The `check-` ones run on
every push ("Adding a check", below); `scripts/ci.sh` also runs
`check-licence.sh` on the archives it packages, and prints
`report-size.sh`'s table:

- `scripts/check-fetch-bootstrap.sh` (seconds, no network): how
  `fetch-bootstrap.sh` holds a tarball and a cached toolchain to
  `scripts/bootstrap.sums`, with releases made up for the test, and
  that `bootstrap.sums` is whole.
- `scripts/check-generated.sh` (seconds): generated files are what
  their generators write, and no file says `DO NOT EDIT` without a
  generator in the tree (docs/generated.md).
- `scripts/check-licence.sh [tarball...]` (seconds): every source file
  has a copyright notice or is of a kind that goes without, `NOTICE`
  names every other copyright holder the sources name, and the
  tarballs given hold `LICENSE`, `PATENTS` and `NOTICE`. It fails when
  git cannot list the tree's files: it needs a checkout, not an
  unpacked tarball.
- `scripts/check-pack.sh` (seconds, no toolchain): `pack.sh` writes the
  same bytes for the same files and fails when `tar` does, and
  `check-licence.sh` fails on each thing it looks for, on trees and
  tarballs made up for the test.
- `scripts/repro.sh` (minutes; for a release: `release.yml` runs it on
  each platform before it publishes): above.
- `scripts/report-size.sh [-pin]` (half a minute; a report, with no
  limits): the bytes of hello world and of the toolchain's programs,
  and the CPU time and peak memory of building the compiler and hello
  world, for the tree and, with `-pin`, the pinned release.

## Checks on every push

`scripts/ci.sh` is the list of checks, and the only one.
`.github/workflows/checks.yml` runs it on each of the three platforms,
for `.github/workflows/ci.yml` (pushes to `v1` and `gloss`, pull
requests) and for `release.yml` before it publishes. Run it yourself to
know what they will say: `scripts/ci.sh`, or `scripts/ci.sh -quick`
without the performance gates; `scripts/ci.sh -list` prints the steps,
and `-only <regexp>` runs the ones whose names match, for working on one.
In order:

- the pinned bootstrap release (`scripts/bootstrap.sums`) builds the
  toolchain's five programs for the two platforms that are not the
  machine's (it must read their files too), and then builds the
  toolchain (`scripts/install.sh`);
- the version, against the tag when the tag is a `v` one;
- `scripts/selfhost.bash`: the installed toolchain builds the
  toolchain, that one builds it again, and the two must be the same
  bytes (the compiler has reached its fixed point);
- `scripts/perfgate.sh`, the performance gates. Both measure the
  tree against the release `tools/perf/anchor` pins, and count
  what earlier pins had already used, so the limits are on the total
  change since the first pin: building the compiler may take 10% more
  CPU time (`compiletime.sh`), and the benchmarks of `tools/perf`
  may run 5% slower overall, none of them 30% slower (`runtime.sh`); each benchmark's time is the
  median of three orders of the program's functions, since where code
  lands moves some of them by a tenth or more.
  The anchor file says how to move the pin, and holds, with its
  reason, any benchmark's own limit on a platform (the same machine
  code can run slower at another address);
- `scripts/zerocost.sh`: an abstraction takes no more than a quarter
  longer than the same thing written out by hand, for each pair of
  `tools/bin/zerocost` not in its list of known costs;
- `gloss run ./tools/bin/refcheck`: each program in the language reference
  (`docs/reference.md`) runs and prints what the reference says,
  and each one it calls an error is refused with that error;
- the language tests (`scripts/test.sh language`: `tools/bin/testgloss`
  over `compiler/tests`). A test's program that has not ended in two
  minutes is killed and fails, and a file there that is not marked as a
  test fails;
- the packages' tests (`scripts/test.sh packages`:
  `gloss test gloss/... cmd/glossc/...`);
- every executable `scripts/check-*.sh`, in the order of their names
  (below);
- the release's archives are made (`scripts/dist.sh`) and used where
  they are unpacked (`scripts/smoke.sh`): the distribution says its
  version and tag, builds and runs a program and runs two packages'
  tests; and the bootstrap toolchain builds the tree from nothing, the
  way every later build starts.

The three performance gates run on macOS arm64 and Linux amd64, the
platforms their limits were measured on, and not on Linux arm64;
everything else runs on all three. `scripts/ci.sh -quick` leaves them
out, and says so in its last line.

### Skipped tests

A test that skips itself passes, so one that has stopped running looks
like one that ran. `scripts/test.sh` lists the tests that skipped, and
fails when one of them is not allowed on the platform by
`scripts/skips.allow`, which gives the reason for each: add a line
there, or make the test run. (Linux's runners install what the tests
want of the machine, `openssl` and `git` among it, for this reason: the
list is in `checks.yml`.)

### Adding a check

A check that is a script of its own joins the list by being there:
`scripts/ci.sh` runs every executable `scripts/check-<name>.sh` after
the tests, in the order of their names, from the root of the tree, with
the tree's `bin` first on `PATH`, no `GLOSS_ROOT` and no arguments. It
fails by exiting with a status other than 0, and should print what
failed last. It runs on every push on all three platforms, so it should
take seconds, need nothing of the network, and leave the tree as it
found it; a longer variant belongs behind a flag or a variable of its
own. Neither workflow nor `ci.sh` needs editing.

CI's Linux machines are a bare Debian with what
`.github/workflows/checks.yml` installs, and nothing else: no `python3`,
`node`, `lldb`, `tree-sitter`, `docker`, `strings`, `ps` or `kill`
program. A check that needs a program the machine may lack either has
it installed there, deliberately, or leaves that step out and prints
`SKIPPED` and why, loudly, while still doing the rest: a check never
passes having checked nothing. (`check-debug.sh`, `check-editor.sh` and
`check-ui.sh` take `-strict`, which makes a skipped step a failure, for
a machine that should have the tools.) The ones there now:

- `check-api.sh`: the `pub` API is the one recorded in `api/`
  (docs/compatibility.md, "Holding to it");
- `check-byexample.sh` runs every program of Gloss by Example: each
  must build and exit as its `run.sh` says. On macOS, where the pages
  of `docs/byexample/site` are written, it also compares the pages the
  examples give now with the committed ones (`gloss run ./gen -check`),
  so a program whose output changed, or a stale page, fails; on Linux
  it only runs them (`gloss run ./gen -run`), since a page may show the
  system it was written on. `BYEXAMPLE_COMPARE=1` compares anywhere;
- `check-cmd.sh` runs every end-to-end test of the `gloss` command,
  the parts the package tests leave out among them (the programs of
  the other systems, building everything again); about a minute;
- `check-cross.sh` builds every package, the toolchain and a linked
  program for the two other platforms with the tree's own compiler;
- `check-debug.sh`: the debug information of a built program (lines,
  variables, the gdb script's path), the debuggers' Python scripts
  (`python3`; `runtime-gdb.py` against a stand-in for gdb), and an lldb
  session printing a program's values (`lldb`); up to half a minute;
- `check-docs.sh`: the documents name paths, commands and flags the
  tree has, and their Gloss is today's syntax;
- `check-editor.sh`: the editors' grammars have the compiler's words;
  with `tree-sitter`, the grammar's tests pass and it parses every file
  of the tree but those of its `test/known-failures.txt`; with `node`,
  the Visual Studio Code extension's files parse;
- `check-fetch-bootstrap.sh`: which release a build starts from, held
  to `scripts/bootstrap.sums`, and which is the newest (above);
- `check-fmt.sh`: the formatter's tests, over every file of the tree
  (formatting twice is formatting once, and no token is lost), and then
  every tracked `.gl` file is as `gloss fmt` writes it. Those it refuses,
  the tests of syntax errors, have no such form; the one other left out
  is the file that Gloss by Example shows being formatted;
- `check-fuzz.sh` fuzzes every fuzz target of the standard library, and
  the compiler's lexer, for four seconds each, from a seed made of the
  commit; about a minute and a half, the longest of these.
  `FUZZTIME=10m` is a night's work, by hand. An input that fails is written to the package's `testdata/fuzz`
  and copied to `$FUZZ_CRASHERS`, which the workflow uploads;
- `check-generated.sh`, `check-licence.sh` and `check-pack.sh`: above
  ("Checks of what is fetched and shipped"). Without `tree-sitter` of
  the version that wrote it, the parser is not held to its grammar;
- `check-notpanic.sh` fuzzes the compiler for a fixed number of
  inputs from a fixed seed: it never crashes, and what the checker
  accepts the rest of the compiler compiles; about a minute;
- `check-runtime.sh` runs the runtime's tests under its settings
  (below); about a minute;
- `check-testgloss.sh`: the language tests' runner kills a program
  that hangs, with what it started, and fails the test; it fails a file
  with no directive;
- `check-shell.sh`: every shell script of the tree parses (most run in
  no check);
- `check-stddocs.sh`: the examples in the doc comments of the standard
  library and the prelude parse and compile (they are not run);
- `check-sys-linux.sh` compiles for Linux, both architectures, the
  layers under the standard library with their tests, the GUI's tests
  and the Linux harnesses' programs. `-run` also runs the layers' tests
  in containers (`docker`), by hand;
- `check-programs.sh` builds the programs no package's tests build
  (`ui/bin`, `tools/bin`, the generators of `docs/`, `ui/tests/linux`)
  and runs the tests of `ui/bin` and `tools/bin`. A program known not to
  build is in `scripts/programs.broken`, with the reason; the check
  fails when one listed there builds after all;
- `check-tmp.sh`: `gloss build`, `run` and `test` leave the temporary
  directory as empty as they found it;
- `check-ui.sh` builds the programs of `ui/bin` and the Linux
  harnesses, runs `todo-tui` on a pseudo terminal (`python3`) and the
  page script of `gloss/ui/html` against `todo-web` (`node`).

## The runtime's tests

The runtime (the scheduler, the collector, stacks, channels, timers,
the network poller, signals) is tested as a program meets it, by the
package `gloss/std/internal/runtimetest`, which `gloss test gloss/...`
runs with the rest. Its tests that need a program to die (a panic
nobody recovers, a deadlock, a stack that outgrows its limit, a signal)
build and run the programs in its `testdata`, and assert the exit
status and the shape of what was written. There is no race detector
(`-race`, `-msan` and `-asan` are errors): what stands in for one is
these tests run many times under the runtime's settings, by two
scripts.

- `scripts/check-runtime.sh`, for every push, about a minute. It runs
  the runtime's tests, the tests of the packages that are tasks,
  sockets, processes and calls into C (`sync`, `net`, `http`, `process`,
  `time`, `os`, `c`, `ffi`, `atomic`), and the language tests that make
  Gloss's own values, each with one processor (`GLOSS_MAXPROCS=1`),
  with two, with a collection at every chance (`GLOSS_GC=1`), and with
  the collector checking its own marking (`GLOSS_DEBUG=gccheckmark=1`);
  the runtime's tests also with the processor's optional instructions
  off (`GLOSS_DEBUG=cpu.all=off`), for the assembly's other paths, and
  compiled with `-d=ssa/intrinsics/off`, for the functions that the
  compiler makes instructions of.
- `scripts/runtime-stress.sh`, before a release and after a change to
  the runtime, to `gloss/std/sync` or to how the compiler lays values
  out; about a quarter of an hour. Every test ten times (`-count`) with
  each number of processors from one to twice the machine's, the
  runtime's tests under each of the collector's settings (`GLOSS_GC=1`
  and `off`, `gccheckmark`, `gcstoptheworld`, `clobberfree`,
  `gcshrinkstackoff`, `asyncpreemptoff`, a small `GLOSS_MEMLIMIT`),
  every language test with the collector at every chance, and the leak
  check: 3000 rounds (`-soak`) of a server's work, after which the
  program must have the tasks it started with and no more memory (heap
  bytes and objects, stacks, resident size) than a quarter of the way
  through. `-k` goes on after a failure and lists them all.

Either may be run in the background or under `nohup`: a program
started that way ignores Interrupt or Hangup, the programs the signal
tests start inherit that, and the tests ask what they were started
with and hold the runtime to it (the signal leaves the program
running).

A failure says how to run that test again with its settings. One that
does not come back when run again is still a failure: a test that
fails once in a hundred runs is a program that fails once in a hundred.

`tools/bin/testgloss` gives each language test's build and program two
minutes (`-timeout`): one that has not ended is sent `SIGQUIT`, so that
it writes what each of its tasks was doing, and fails by name. `-env
"NAME=value ..."` sets variables for the test programs and not for
their builds.

The package also has benchmarks of what the runtime does for a
program (locks, channels, select, timers, allocation beside a live
heap, a collection, defer and recover, a stack that grows): `gloss test
-run '^$' -bench . -benchmem gloss/std/internal/runtimetest`. They
report, and are held to no limit.

Some golden files are per architecture (`gloss/std/math`'s
`testdata/*-amd64.golden`): run the workflow by hand with
`record-golden` (`gh workflow run ci.yml -f record-golden=true`) to
record them on CI's machines, then take them from the run's
`golden-<platform>` artifact.
