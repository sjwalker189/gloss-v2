# Go vs Gloss performance

The same nine workloads written idiomatically in Go (`gobench`) and in
Gloss (`glbench`): error handling, sum types, expression trees, collection
pipelines, optional lookups, dynamic values, context, string formatting and
multiple results. Both versions compute identical checksums
(`go test -run TestChecksums -v ./...`).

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
