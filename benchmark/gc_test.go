package benchmark

import "testing"

// GC fraction of a preconstructed operand.
func BenchmarkGCContent(b *testing.B) {
	runCases(b, sequenceCases(gcCases))
}
