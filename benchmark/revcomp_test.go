package benchmark

import "testing"

// Reverse complement of a preconstructed operand into a new output.
func BenchmarkReverseComplement(b *testing.B) {
	runCases(b, sequenceCases(reverseComplementCases))
}

// In-place reverse complement. Only bio has this API. The results are not
// comparable with BenchmarkReverseComplement, because no output allocation occurs.
func BenchmarkReverseComplementInPlace(b *testing.B) {
	runCases(b, sequenceCases(reverseComplementInPlaceCases))
}
