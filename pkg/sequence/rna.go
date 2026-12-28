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
