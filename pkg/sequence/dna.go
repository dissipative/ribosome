package sequence

import (
	"fmt"
	"strings"
)

type DNASequence string

var complementMapForDNA = map[Nucleotide]Nucleotide{
	'A': 'T', 'a': 'T',
	'T': 'A', 't': 'A',
	'C': 'G', 'c': 'G',
	'G': 'C', 'g': 'C',
	'R': 'Y', 'r': 'Y',
	'Y': 'R', 'y': 'R',
	'S': 'S', 's': 'S',
	'W': 'W', 'w': 'W',
	'K': 'M', 'k': 'M',
	'M': 'K', 'm': 'K',
	'B': 'V', 'b': 'V',
	'D': 'H', 'd': 'H',
	'H': 'D', 'h': 'D',
	'V': 'B', 'v': 'B',
	'N': 'N', 'n': 'N',
	'-': '-',
}

func NewDNASequence(input string) (DNASequence, error) {
	upper := strings.ToUpper(input)
	for i := 0; i < len(upper); i++ {
		if !strings.ContainsRune("ACGTRYSWKMBDHVN-", rune(upper[i])) {
			return "", fmt.Errorf("invalid DNA symbol at byte %d: %q", i, upper[i])
		}
	}

	return DNASequence(upper), nil
}

func (d DNASequence) String() string {
	return string(d)
}

func (d DNASequence) Length() int {
	return len(d)
}

func (d DNASequence) Reverse() DNASequence {
	seqLen := len(d)
	reversed := make([]Nucleotide, seqLen)

	for i, base := range []Nucleotide(d) {
		reversed[seqLen-i-1] = base
	}

	return DNASequence(reversed)
}

func (d DNASequence) Complement() DNASequence {
	complement := make([]Nucleotide, len(d))

	for i, base := range []Nucleotide(d) {
		complementaryBase, ok := complementMapForDNA[base]
		if !ok {
			complement[i] = '-'
		} else {
			complement[i] = complementaryBase
		}
	}

	return DNASequence(complement)
}

func (d DNASequence) ReverseComplement() DNASequence {
	return d.Reverse().Complement()
}

func (d DNASequence) Transcribe() RNASequence {
	rna := []byte(strings.ToUpper(string(d)))
	for i, base := range rna {
		if base == 'T' {
			rna[i] = 'U'
		} else if !strings.ContainsRune("ACGRYSWKMBDHVN-", rune(base)) {
			rna[i] = '-'
		}
	}
	return RNASequence(rna)
}
