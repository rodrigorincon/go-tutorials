package some_package

import (
	"strconv"
	"testing"
)

// benchmark functions must start with "Benchmark" and receive a single param *testing.B (not *testing.T as the usual)
// "go test" doesn't run the benchmarks, we need to ask for them:
// go test -bench=.                       (run all. The value is a regex with the benchmark name)
// go test -bench=. -benchmem             (show the memory allocations too)
// go test -bench=Builder                 (run only the ones with "Builder" in the name)
// go test -bench=. -run='^$'             (run only the benchmarks, without the normal tests)
// go test -bench=. -count=10             (repeat 10 times, because the results vary)

// how to read the result:
// BenchmarkJoinWithPlus-8    20000    60000 ns/op    250000 B/op    999 allocs/op
// -8: number of CPUs used (GOMAXPROCS)
// 20000: how many times the loop ran (Go chooses it)
// ns/op: time of each run (nano seconds by run)
// B/op: bytes allocated in each run (shown only when running -benchmem)
// allocs/op: allocations in each run (shown only when running -benchmem)

func createWords(quantity int) []string {
	words := make([]string, quantity)
	for i := range words {
		words[i] = "word"
	}
	// Since Go 1.23+ we can create a filled array of string just calling slices.Repeat([]string{"word"}, size) and importing "slices"
	// This way we don't need a for loop filling it
	return words
}

// test functions must start with "Benchmark"
func BenchmarkJoinWithPlus(b *testing.B) {
	words := createWords(1000) // it's not measured beacuse it's outside the loop
	for b.Loop() {             // b.Loop requires Go 1.24+. It repeat the test many times considering a floating between the executions
		JoinWithPlus(words)
	}
}

func BenchmarkJoinWithBuilder(b *testing.B) {
	words := createWords(1000)
	for b.Loop() {
		JoinWithBuilder(words)
	}
}

func BenchmarkJoinWithBuilderGrow(b *testing.B) {
	words := createWords(1000)
	for b.Loop() {
		JoinWithBuilderGrow(words)
	}
}

// the old way, before Go 1.24
func BenchmarkJoinWithBuilderOldWay(b *testing.B) {
	words := createWords(1000)
	b.ResetTimer()             // here we need to discard the preparation time manually
	for i := 0; i < b.N; i++ { // b.N is the quantity of times the test will be repeated
		JoinWithBuilder(words)
	}
}

// the above functions tests only one function seperately. A better way is use b.RUn to execute all of then to compare in many scenarios
// b.Run works like t.Run. Good to compare implementations and see how each one grows with the input size
func BenchmarkJoinSizes(b *testing.B) {
	benchmarks := []struct {
		name          string
		functionToRun func([]string) string
	}{
		{"plus", JoinWithPlus},
		{"builder", JoinWithBuilder},
		{"builder grow", JoinWithBuilderGrow},
	}

	for _, size := range []int{10, 100, 1000} {
		words := createWords(size)
		for _, bench := range benchmarks {
			testName := bench.name + ", size=" + strconv.Itoa(size)
			b.Run(testName, func(b *testing.B) {
				for b.Loop() {
					bench.functionToRun(words)
				}
			})
		}
	}
}

// a fast function that returns the wrong value is useless, so test the result too
func TestJoin(t *testing.T) {
	words := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v"}
	functions := []string{JoinWithPlus(words), JoinWithBuilder(words), JoinWithBuilderGrow(words)}
	for _, got := range functions {
		if got != "abcdefghijklmnopqrstuv" {
			t.Errorf("got %q, want from a to v", got)
		}
	}
}
