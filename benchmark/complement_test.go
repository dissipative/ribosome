package benchmark

import "testing"

// Ribosome complement benchmarks

func BenchmarkComplementRibosome_Small(b *testing.B) {
	dna := newRibosomeDNA(dnaSmall)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dna.Complement()
	}
}

func BenchmarkComplementRibosome_Medium(b *testing.B) {
	dna := newRibosomeDNA(dnaMedium)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dna.Complement()
	}
}

func BenchmarkComplementRibosome_Large(b *testing.B) {
	dna := newRibosomeDNA(dnaLarge)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dna.Complement()
	}
}

// shenwei356/bio complement benchmarks (new allocation)

func BenchmarkComplementBio_Small(b *testing.B) {
	bioSeq := newBioDNA(dnaSmall)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.Complement()
	}
}

func BenchmarkComplementBio_Medium(b *testing.B) {
	bioSeq := newBioDNA(dnaMedium)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.Complement()
	}
}

func BenchmarkComplementBio_Large(b *testing.B) {
	bioSeq := newBioDNA(dnaLarge)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.Complement()
	}
}

// shenwei356/bio complement in-place benchmarks

func BenchmarkComplementBioInplace_Small(b *testing.B) {
	original := dnaSmall
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		bioSeq := newBioDNA(original)
		b.StartTimer()
		_ = bioSeq.ComplementInplace()
	}
}

func BenchmarkComplementBioInplace_Medium(b *testing.B) {
	original := dnaMedium
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		bioSeq := newBioDNA(original)
		b.StartTimer()
		_ = bioSeq.ComplementInplace()
	}
}

func BenchmarkComplementBioInplace_Large(b *testing.B) {
	original := dnaLarge
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		bioSeq := newBioDNA(original)
		b.StartTimer()
		_ = bioSeq.ComplementInplace()
	}
}
