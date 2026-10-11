package benchmark

import "testing"

// Translation of the same preconstructed RNA under table 1, frame 1.
func BenchmarkTranslate(b *testing.B) {
	runCases(b, sequenceCases(translateCases))
}
