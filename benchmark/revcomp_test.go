package benchmark

import "testing"

// Ribosome reverse complement benchmarks

func BenchmarkRevCompRibosome_Small(b *testing.B) {
	dna := newRibosomeDNA(dnaSmall)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dna.ReverseComplement()
	}
}

func BenchmarkRevCompRibosome_Medium(b *testing.B) {
	dna := newRibosomeDNA(dnaMedium)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dna.ReverseComplement()
	}
}

func BenchmarkRevCompRibosome_Large(b *testing.B) {
	dna := newRibosomeDNA(dnaLarge)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dna.ReverseComplement()
	}
}

// shenwei356/bio reverse complement benchmarks (new allocation)

func BenchmarkRevCompBio_Small(b *testing.B) {
	bioSeq := newBioDNA(dnaSmall)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.RevCom()
	}
}

func BenchmarkRevCompBio_Medium(b *testing.B) {
	bioSeq := newBioDNA(dnaMedium)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.RevCom()
	}
}

func BenchmarkRevCompBio_Large(b *testing.B) {
	bioSeq := newBioDNA(dnaLarge)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bioSeq.RevCom()
	}
}

// shenwei356/bio reverse complement in-place benchmarks

func BenchmarkRevCompBioInplace_Small(b *testing.B) {
	original := dnaSmall
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		bioSeq := newBioDNA(original)
		b.StartTimer()
		_ = bioSeq.RevComInplace()
	}
}

func BenchmarkRevCompBioInplace_Medium(b *testing.B) {
	original := dnaMedium
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		bioSeq := newBioDNA(original)
		b.StartTimer()
		_ = bioSeq.RevComInplace()
	}
}

func BenchmarkRevCompBioInplace_Large(b *testing.B) {
	original := dnaLarge
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		bioSeq := newBioDNA(original)
		b.StartTimer()
		_ = bioSeq.RevComInplace()
	}
}
