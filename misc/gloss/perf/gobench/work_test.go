package gobench

import (
	"strconv"
	"strings"
	"testing"
)

var (
	lines   = makeLines(1000, false)
	badLns  = makeLines(1000, true)
	shapes  = MakeShapes(10000)
	expr    = BuildExpr(200)
	env     = map[string]int{"x": 5}
	users   = MakeUsers(10000)
	dict    = makeDict()
	keys    = makeKeys()
	doc     = MakeDoc(2000)
	sinkI   int
	sinkF   float64
	sinkS   string
	sinkSS  []string
)

func makeLines(n int, bad bool) []string {
	out := make([]string, n)
	for i := range n {
		out[i] = "user" + strconv.Itoa(i) + ":" + strconv.Itoa(20+i%50) + ":" + strconv.Itoa(i%100) + ".5"
		if bad && i%4 == 0 {
			out[i] = "user:x:1"
		}
	}
	return out
}

func makeDict() map[string]int {
	m := map[string]int{}
	for i := range 1000 {
		m["k"+strconv.Itoa(i)] = i
	}
	return m
}

func makeKeys() []string {
	out := make([]string, 2000)
	for i := range out {
		out[i] = "k" + strconv.Itoa(i)
	}
	return out
}

func BenchmarkErrorsHappy(b *testing.B) {
	for b.Loop() {
		sinkF, _ = ParseAll(lines)
	}
}

func BenchmarkErrorsFailing(b *testing.B) {
	for b.Loop() {
		sinkI, _ = CountValid(badLns)
	}
}

func BenchmarkShapes(b *testing.B) {
	for b.Loop() {
		sinkF = TotalArea(shapes)
	}
}

func BenchmarkExprEval(b *testing.B) {
	for b.Loop() {
		sinkI = expr.Eval(env)
	}
}

func BenchmarkExprBuild(b *testing.B) {
	for b.Loop() {
		expr := BuildExpr(200)
		sinkI = expr.Eval(env)
	}
}

func BenchmarkPipelineSum(b *testing.B) {
	for b.Loop() {
		sinkI = AdultNameLen(users)
	}
}

func BenchmarkPipelineCollect(b *testing.B) {
	for b.Loop() {
		sinkSS = AdultNames(users)
	}
}

func BenchmarkLookup(b *testing.B) {
	for b.Loop() {
		sinkI = LookupSum(dict, keys)
	}
}

func BenchmarkEncode(b *testing.B) {
	var sb strings.Builder
	for b.Loop() {
		sb.Reset()
		Encode(&sb, doc)
		sinkI = sb.Len()
	}
}

func BenchmarkContext(b *testing.B) {
	for b.Loop() {
		sinkI = ContextWork(1000)
	}
}

func BenchmarkFormat(b *testing.B) {
	for b.Loop() {
		sinkS = Greeting("ada", 42, 9.5)
	}
}

func BenchmarkTuples(b *testing.B) {
	for b.Loop() {
		sinkI = DivmodSum(1000)
	}
}

func TestChecksums(t *testing.T) {
	f, err := ParseAll(lines)
	ok, bad := CountValid(badLns)
	var sb strings.Builder
	Encode(&sb, doc)
	t.Logf("CHECK errors=%v,%v valid=%d,%d area=%.3f eval=%d sum=%d names=%d lookup=%d enc=%d ctx=%d fmt=%q tup=%d",
		f, err, ok, bad, TotalArea(shapes), expr.Eval(env), AdultNameLen(users), len(AdultNames(users)),
		LookupSum(dict, keys), sb.Len(), ContextWork(1000), Greeting("ada", 42, 9.5), DivmodSum(1000))
}
