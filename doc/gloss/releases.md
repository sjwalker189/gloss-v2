# Versions and releases

## The version

The toolchain's version is the constant `version` in
`src/cmd/glossc/internal/buildcfg/zbootstrap.gl`. The linker writes it into every
program, `os.build().gloss` returns it, and `gloss version` prints it:

```
$ gloss version
gloss version gloss0.2-devel darwin/arm64 (bootstrap-20261203-0bab2730a8)
```

- Between releases the tree says `gloss<major>.<minor>-devel`, naming
  the release it is heading for.
- A release says `gloss<major>.<minor>.<patch>`: `gloss1.0.0`.
- Versions follow semantic versioning from 1.0 on: a patch release only
  fixes bugs, a minor release adds and doesn't break, and nothing breaks
  within a major version (doc/gloss/compatibility.md says
  what "break" covers).

A distribution carries a `RELEASE` file (the release's tag and commit),
and `gloss version` adds the tag in parentheses, so a bootstrap build
of a `-devel` tree still says which build it is.

## Releases

`.github/workflows/release.yml` builds, tests and packages the toolchain
on each platform and publishes them as one GitHub release. There are two
kinds:

- **Bootstrap releases**, tagged `bootstrap-<yyyymmdd>-<commit>`, made
  from any commit (`misc/gloss/release-bootstrap.sh`, or the workflow's
  Run button). `install.sh` builds the tree with the newest one, so one
  is needed whenever the tree starts using something the last release's
  compiler doesn't know.
- **Versioned releases**, made by pushing a tag `v<major>.<minor>.<patch>`.
  The workflow checks that the tree's version is `gloss` and the tag
  without its `v` (tag `v1.0.0`, version `gloss1.0.0`), and fails if not.

To make a versioned release:

1. Set `version` to `gloss<x.y.z>` and commit.
2. Push the tag `v<x.y.z>` for that commit.
3. Set `version` to the next `gloss<x.y+1>-devel` and commit.

Both kinds publish `gloss-<version>-<os>-<arch>.tar.gz` (the version is
the tag without `bootstrap-`), `gloss-bootstrap-<os>-<arch>.tar.gz` and
`SHA256SUMS`.

## Checks on every push

`.github/workflows/ci.yml` runs on pushes and pull requests:

- it builds the toolchain with the newest bootstrap release;
- `misc/gloss/selfhost.bash`: the installed toolchain builds the
  toolchain, that one builds it again, and the two must be the same
  bytes (the compiler has reached its fixed point);
- `misc/gloss/perfgate.sh`, the performance gates. Both measure the
  tree against the release `misc/gloss/perf/anchor` pins, and count
  what earlier pins had already used, so the limits are on the total
  change since the first pin: building the compiler may take 10% more
  CPU time (`compiletime.sh`), and the benchmarks of `misc/gloss/perf`
  may run 5% slower overall, none of them 30% slower (`runtime.sh`); each benchmark's time is the
  median of three orders of the program's functions, since where code
  lands moves some of them by a tenth or more.
  The anchor file says how to move the pin, and holds, with its
  reason, any benchmark's own limit on a platform (the same machine
  code can run slower at another address);
- `misc/gloss/zerocost.sh`: an abstraction takes no more than a quarter
  longer than the same thing written out by hand, for each pair of
  `misc/gloss/perf/zerocost` not in its list of known costs;
- `gloss run ./misc/gloss/refcheck`: each program in the language reference
  (`doc/gloss/reference.md`) runs and prints what the reference says,
  and each one it calls an error is refused with that error;
- the tests (`misc/gloss/testgloss`, `gloss test ./gloss/... ./cmd/glossc/...`).

Some golden files are per architecture (`gloss/std/math`'s
`testdata/*-amd64.golden`): run the workflow by hand with
`record-golden` (`gh workflow run ci.yml -f record-golden=true`) to
record them on CI's machines, then take them from the run's
`golden-<platform>` artifact.
