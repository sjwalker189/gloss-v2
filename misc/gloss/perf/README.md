# Gloss performance

`glbench` holds idiomatic Gloss workloads (error handling, sum types,
expression trees, collection pipelines, optional lookups, dynamic values,
context, string formatting and multiple results in `work.gl`; chained List
methods, pipelines, generators, Option-linked lists, `clone` and `cmp`,
tasks, channels and object literals in `tour.gl`), with benchmarks and
checksum tests:

```sh
cd misc/gloss/perf
gloss test -run Checksums -v ./glbench
gloss test -c -o /tmp/gl.test ./glbench
for i in $(seq 10); do
  /tmp/gl.test -test.run '^$' -test.bench . -test.benchmem | grep ^Bench >> /tmp/gl.txt
done
```

`stdbench` times the standard library where a network program leans on
it (JSON, hashing and encryption, compression, regular expressions,
sorting, maps, formatting, an HTTP request over loopback).
`baseline.md` has what both take in Go.

`cmd/glmain` runs the workloads once, for profiling.
`compiletime.py` times the compiler alone on a package:

```sh
python3 compiletime.py $GOROOT $GOROOT/bin/gloss glbench glbench 20
```

Compare runs from before and after a change, interleaved: running all of
one and then all of the other lets thermal drift show up as a difference.

## The gates

`anchor` pins a release and sets the limits CI holds the tree to
(`../perfgate.sh`): compile time (`../compiletime.sh`) and the speed of
these benchmarks (`../runtime.sh`), both against the pinned release and
both counting what earlier pins used up.

```sh
misc/gloss/perfgate.sh           # both
misc/gloss/perfgate.sh runtime   # one
```
