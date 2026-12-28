package sequence

type DNASequence string

// NewDNASequence validates input and returns it in uppercase.
// It rejects each byte outside the DNA alphabet, with the position of the byte.
func NewDNASequence(input string) (DNASequence, error) {
	upper, invalid := normalize(input, &dnaDefects)
	if invalid >= 0 {
		return "", invalidSymbolError("DNA", input, invalid)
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

// Complement returns the paired symbol of each base in the same order.
// It returns uppercase symbols and replaces each unknown byte with a gap.
func (d DNASequence) Complement() DNASequence {
	return DNASequence(mapBytes(string(d), &complementTable))
}

// ReverseComplement returns the opposite strand in the 5-prime to 3-prime
// direction. It applies the symbol rules of Complement.
func (d DNASequence) ReverseComplement() DNASequence {
	return DNASequence(mapBytesReversed(string(d), &complementTable))
}

// Transcribe returns the RNA of the coding strand d: it replaces T with U.
// It returns uppercase symbols and replaces each unknown byte with a gap, so
// the length does not change.
func (d DNASequence) Transcribe() RNASequence {
	return RNASequence(mapBytes(string(d), &dnaForward))
}
