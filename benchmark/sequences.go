package benchmark

import (
	"math/rand"

	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/shenwei356/bio/seq"
)

// Test sequence sizes
const (
	SizeSmall  = 100
	SizeMedium = 10000
	SizeLarge  = 1000000
)

// Sizes divisible by 3 for translation (complete codons)
const (
	SizeSmallRNA  = 99
	SizeMediumRNA = 9999
	SizeLargeRNA  = 999999
)

var dnaAlphabet = []byte{'A', 'T', 'G', 'C'}
var rnaAlphabet = []byte{'A', 'U', 'G', 'C'}

// generateDNASequence creates a random DNA sequence of the given length
func generateDNASequence(length int) string {
	seq := make([]byte, length)
	for i := 0; i < length; i++ {
		seq[i] = dnaAlphabet[rand.Intn(4)]
	}
	return string(seq)
}

// generateRNASequence creates a random RNA sequence of the given length
func generateRNASequence(length int) string {
	seq := make([]byte, length)
	for i := 0; i < length; i++ {
		seq[i] = rnaAlphabet[rand.Intn(4)]
	}
	return string(seq)
}

// Pre-generated sequences for consistent benchmarks
var (
	dnaSmall  = generateDNASequence(SizeSmall)
	dnaMedium = generateDNASequence(SizeMedium)
	dnaLarge  = generateDNASequence(SizeLarge)

	rnaSmall  = generateRNASequence(SizeSmallRNA)
	rnaMedium = generateRNASequence(SizeMediumRNA)
	rnaLarge  = generateRNASequence(SizeLargeRNA)
)

// Helper functions to create ribosome types
func newRibosomeDNA(s string) sequence.DNASequence {
	dna, _ := sequence.NewDNASequence(s)
	return dna
}

func newRibosomeRNA(s string) sequence.RNASequence {
	rna, _ := sequence.NewRNASequence(s)
	return rna
}

// Helper function to create bio seq.Seq for DNA
func newBioDNA(s string) *seq.Seq {
	bioSeq, _ := seq.NewSeq(seq.DNA, []byte(s))
	return bioSeq
}

// Helper function to create bio seq.Seq for RNA
func newBioRNA(s string) *seq.Seq {
	bioSeq, _ := seq.NewSeq(seq.RNA, []byte(s))
	return bioSeq
}

// Pre-initialized codon table (standard genetic code)
var ribosomeCodonTable *sequence.CodonTable

func init() {
	table, _ := sequence.GetCodonTable(1)
	ribosomeCodonTable = &table
}
