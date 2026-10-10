package benchmark

import "testing"

// Ribosome translation benchmarks

func BenchmarkTranslateRibosome_Small(b *testing.B) {
	rna := newRibosomeRNA(rnaSmall)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = rna.Translate(ribosomeCodonTable)
	}
}

func BenchmarkTranslateRibosome_Medium(b *testing.B) {
	rna := newRibosomeRNA(rnaMedium)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = rna.Translate(ribosomeCodonTable)
	}
}

func BenchmarkTranslateRibosome_Large(b *testing.B) {
	rna := newRibosomeRNA(rnaLarge)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = rna.Translate(ribosomeCodonTable)
	}
}

// shenwei356/bio translation benchmarks
// Bio's Translate uses DNA sequences, translates from frame 1

func BenchmarkTranslateBio_Small(b *testing.B) {
	// Bio translates DNA directly, we need DNA version of our RNA
	dna := generateDNASequence(SizeSmallRNA)
	bioSeq := newBioDNA(dna)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// transl_table=1 (standard), frame=1, trim=false, clean=false, allowUnknownCodon=false, markInitCodonAsM=false
		_, _ = bioSeq.Translate(1, 1, false, false, false, false)
	}
}

func BenchmarkTranslateBio_Medium(b *testing.B) {
	dna := generateDNASequence(SizeMediumRNA)
	bioSeq := newBioDNA(dna)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = bioSeq.Translate(1, 1, false, false, false, false)
	}
}

func BenchmarkTranslateBio_Large(b *testing.B) {
	dna := generateDNASequence(SizeLargeRNA)
	bioSeq := newBioDNA(dna)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = bioSeq.Translate(1, 1, false, false, false, false)
	}
}
