package benchmark

import "testing"

// Complement of a preconstructed operand into a new output.
func BenchmarkComplement(b *testing.B) {
	runCases(b, sequenceCases(complementCases))
}

// In-place complement. Only bio has this API. The results are not comparable
// with BenchmarkComplement, because no output allocation occurs.
func BenchmarkComplementInPlace(b *testing.B) {
	runCases(b, sequenceCases(complementInPlaceCases))
}
