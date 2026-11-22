# Go vs Gloss performance

The same nine workloads written idiomatically in Go (`gobench`) and in
Gloss (`glbench`): error handling, sum types, expression trees, collection
pipelines, optional lookups, dynamic values, context, string formatting and
multiple results. `tour.go`/`tour.gl` add the features of the tour syntax:
chained List methods and pipelines, Map methods, generators, Option-linked
lists walked with `for Some(e) := cur`, `clone` and `cmp` (against
hand-written deep copies and comparisons), goroutine handles, channels, and
object literals with labeled arguments. Both versions compute identical
checksums (`go test -run 'Checksums' -v ./...`).

With the fork's toolchain on `PATH` and `GOROOT` set to the fork:

```sh
cd misc/gloss/perf
go test -c -o /tmp/go.test ./gobench && gloss test -c -o /tmp/gl.test ./glbench
for i in $(seq 10); do
  /tmp/go.test -test.run '^$' -test.bench . -test.benchmem | grep ^Bench >> /tmp/go.txt
  /tmp/gl.test -test.run '^$' -test.bench . -test.benchmem | grep ^Bench >> /tmp/gl.txt
done
benchstat /tmp/go.txt /tmp/gl.txt          # golang.org/x/perf/cmd/benchstat

go build ./... && python3 compiletime.py $GOROOT $GOROOT/bin/go glbench glbench 20
```

Run the two binaries alternately, as above: running all Go rounds and then
all Gloss rounds lets thermal drift show up as a difference.
