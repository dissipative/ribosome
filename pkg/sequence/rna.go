package sequence

import (
	"errors"
	"strings"
)

// RNASequence is actually sequence of mRNA
type RNASequence string

var (
	ErrNilCodonTable    = errors.New("codon table is nil")
	ErrTooShortSequence = errors.New("sequence length must be at least 3")
	ErrRNAContainsT     = errors.New("string contains T base and is not valid RNA sequence")
)

// NewRNASequence validates input and returns it in uppercase.
// It returns ErrRNAContainsT if input contains T. It rejects each other byte
// outside the RNA alphabet, with the position of the byte.
func NewRNASequence(input string) (RNASequence, error) {
	upper, invalid := normalize(input, &rnaDefects)
	if invalid >= 0 {
		if strings.ContainsAny(input, "Tt") {
			return "", ErrRNAContainsT
		}
		return "", invalidSymbolError("RNA", input, invalid)
	}
	return RNASequence(upper), nil
}

func (r RNASequence) String() string {
	return string(r)
}

func (r RNASequence) Length() int {
	return len(r)
}

func (r RNASequence) Translate(codonTable *CodonTable) (ProteinSequence, error) {
	if codonTable == nil {
		return "", ErrNilCodonTable
	}
	if len(r) < 3 {
		return "", ErrTooShortSequence
	}

	var t Translator
	t.compile(codonTable)
	return t.translate(r), nil
}

type ORF struct {
	Start      int
	End        int
	Codons     int
	Frame      int
	ProteinSeq ProteinSequence
}

func (r RNASequence) FindORFs(minCodons int, codonTable *CodonTable) ([]ORF, error) {
	if codonTable == nil {
		return nil, ErrNilCodonTable
	}
	var orfs []ORF
	var translator *Translator // compiled for the first ORF
	if minCodons < 1 {
		minCodons = 1
	}

	seq := string(r)
	for frame := 0; frame < 3; frame++ {
		for i := frame; i <= len(seq)-3; i += 3 {
			_, isStartCodon := codonTable.StartCodons[seq[i:i+3]]
			if isStartCodon {
				for j := i + 3; j <= len(seq)-3; j += 3 {
					codon := seq[j : j+3]
					_, isStopCodon := codonTable.StopCodons[codon]
					if isStopCodon {
						length := (j + 3 - i) / 3
						if length >= minCodons {
							if translator == nil {
								translator = new(Translator)
								translator.compile(codonTable)
							}

							orf := ORF{
								Start:      i,
								End:        j + 3,
								Codons:     length,
								Frame:      frame + 1,
								ProteinSeq: translator.translate(r[i : j+3]),
							}
							orfs = append(orfs, orf)
						}
						break
					}
				}
			}
		}
	}
	return orfs, nil
}
