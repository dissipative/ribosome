package benchmark

import "testing"

// Constructor cost. Each iteration validates the source and returns a sequence value.

func BenchmarkNewDNA(b *testing.B) {
	runCases(b, sequenceCases(newDNACases))
}

func BenchmarkNewRNA(b *testing.B) {
	runCases(b, sequenceCases(newRNACases))
}
