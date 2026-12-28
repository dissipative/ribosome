package record

type molType uint

const (
	unknown molType = iota
	dna
	dnaRebundant
	rna
	rnaRebundant
	aa
	aaRebundant
)
