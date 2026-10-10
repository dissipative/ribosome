package benchmark

import (
	"testing"

	"github.com/dissipative/ribosome/pkg/sequence"
)

// Ribosome GC content benchmarks

func BenchmarkGCRibosome_Small(b *testing.B) {
	dna := newRibosomeDNA(dnaSmall)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sequence.GCContent(dna)
	}
}

func BenchmarkGCRibosome_Medium(b *testing.B) {
	dna := newRibosomeDNA(dnaMedium)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sequence.GCContent(dna)
	}
}

func BenchmarkGCRibosome_Large(b *testing.B) {
	dna := newRibosomeDNA(dnaLarge)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sequence.GCContent(dna)
	}
}

// shenwei356/bio GC content benchmarks

func BenchmarkGCBio_Small(b *testing.B) {
	bioSeq := newBioDNA(dnaSmall)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.GC()
	}
}

func BenchmarkGCBio_Medium(b *testing.B) {
	bioSeq := newBioDNA(dnaMedium)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.GC()
	}
}

func BenchmarkGCBio_Large(b *testing.B) {
	bioSeq := newBioDNA(dnaLarge)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.GC()
	}
}
