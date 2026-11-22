package gobench

import (
	"reflect"
	"strconv"
	"testing"
)

var (
	ints  = makeInts(10000)
	words = makeWords(5000)
	chain = MakeChain(10000)
	team  = MakeTeam(200)
	team2 = CloneTeam(team)
	sinkT Team
	sinkB bool
)

func makeInts(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func makeWords(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = string(rune('a'+i%26)) + strconv.Itoa(i)
	}
	return out
}

func BenchmarkListChain(b *testing.B) {
	for b.Loop() {
		sinkI = ScoreChain(ints)
	}
}

func BenchmarkListChainPipe(b *testing.B) {
	for b.Loop() {
		sinkI = ScoreChain(ints)
	}
}

func BenchmarkTopNames(b *testing.B) {
	for b.Loop() {
		sinkSS = TopNames(users)
	}
}

func BenchmarkGroupBy(b *testing.B) {
	for b.Loop() {
		sinkI = GroupCounts(words)
	}
}

func BenchmarkGenerator(b *testing.B) {
	for b.Loop() {
		sinkI = FibSum(1000)
	}
}

func BenchmarkChainWalk(b *testing.B) {
	for b.Loop() {
		sinkI = ChainSum(chain)
	}
}

func BenchmarkClone(b *testing.B) {
	for b.Loop() {
		sinkT = CloneTeam(team)
	}
}

func BenchmarkCmp(b *testing.B) {
	for b.Loop() {
		sinkB = EqualTeams(team, team2)
	}
}

// BenchmarkCmpReflect is the reflective deep comparison, for reference.
func BenchmarkCmpReflect(b *testing.B) {
	for b.Loop() {
		sinkB = reflect.DeepEqual(team, team2)
	}
}

func BenchmarkSpawn(b *testing.B) {
	for b.Loop() {
		sinkI = SpawnSum(100)
	}
}

func BenchmarkChanPipe(b *testing.B) {
	for b.Loop() {
		sinkI = ChanPipe(10000)
	}
}

func BenchmarkVecSum(b *testing.B) {
	for b.Loop() {
		sinkF = VecSum(10000)
	}
}

func TestTourChecksums(t *testing.T) {
	c := CloneTeam(team)
	c.Members[0] = "x"
	t.Logf("CHECK chain=%d top=%v group=%d fib=%d walk=%d clone=%v,%v,%v spawn=%d pipe=%d vec=%.1f",
		ScoreChain(ints), TopNames(users), GroupCounts(words), FibSum(1000), ChainSum(chain),
		EqualTeams(team, team2), EqualTeams(team, c), team.Members[0], SpawnSum(100), ChanPipe(10000), VecSum(10000))
}
