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

// File read of one record at a time with validation and without retention.
func BenchmarkFASTADiscardOnly(b *testing.B) {
	runCases(b, fixtureCases(fastaDiscardOnlyCases))
}
