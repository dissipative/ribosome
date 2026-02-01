package record

type MolType uint

const (
	unknown MolType = iota
	dna
	dnaRebundant
	rna
	rnaRebundant
	aa
	aaRebundant
)
