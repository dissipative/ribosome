package benchmark

import "testing"

// File open, read, parse, retention of every record, and close.
func BenchmarkFASTAReadFile(b *testing.B) {
	runCases(b, fixtureCases(fastaReadFileCases))
}

// Parse and retention of every record from preloaded file bytes.
func BenchmarkFASTAParseBytes(b *testing.B) {
	runCases(b, fixtureCases(fastaParseBytesCases))
}

// fastx file read without record retention. Ribosome has no equivalent reader,
// so this case does not support a parser speed comparison.
func BenchmarkFASTADiscardOnly(b *testing.B) {
	runCases(b, fixtureCases(fastaDiscardOnlyCases))
}
