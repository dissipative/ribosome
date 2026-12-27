package benchmark

import "testing"

// BenchmarkTranslateSixFrames returns one new protein for each frame of a DNA
// sequence under table 1.
func BenchmarkTranslateSixFrames(b *testing.B) { runCases(b, sequenceCases(sixFrameCases)) }
