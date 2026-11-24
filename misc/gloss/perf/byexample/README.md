# Gloss by Example against Go

`go/<slug>/main.go` is an idiomatic Go translation of each runnable
example in `doc/byexample/examples`. Each one prints exactly what the Gloss
program prints. `bench.py` builds both and compares compile time (`go tool
compile` of the main package only), binary size, run time and lines of
code, and checks the outputs match:

```sh
export GOROOT=$PWD   # the repository root
python3 misc/gloss/perf/byexample/bench.py [-compile N] [-run N] [slug ...] > results.json
```

`results.json` is the last full run (M5 Pro, 15 compiles, 30 runs each).
