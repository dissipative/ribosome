package record

import "strings"

// Sequence is the sequence of one record. It is immutable, so copies of a
// record and separate goroutines can use one Sequence.
type Sequence struct {
	text    string
	molType MolType
}

// NewSequence returns a sequence with the ASCII letters of seq in uppercase.
// It does not validate or change any other byte, and the length of seq does
// not change. Input without lowercase ASCII letters returns without a copy.
func NewSequence(seq string) *Sequence {
	var found uint8
	rest := seq
	for len(rest) >= 4 {
		found |= symbolTable[rest[0]] | symbolTable[rest[1]] | symbolTable[rest[2]] | symbolTable[rest[3]]
		rest = rest[4:]
	}
	for i := 0; i < len(rest); i++ {
		found |= symbolTable[rest[i]]
	}

	if found&lowercaseLetter != 0 {
		seq = uppercase(seq)
	}
	return &Sequence{text: seq, molType: firstAlphabet(found)}
}

// String returns the complete sequence without a copy.
func (s *Sequence) String() string {
	return s.text
}

// lowercaseLetter is the bit of symbolTable for a lowercase ASCII letter.
const lowercaseLetter = 1 << 7

// symbolTable describes each source byte. Bit i is set if alphabets[i] does
// not hold the uppercase form of the byte.
var symbolTable = newSymbolTable()

func newSymbolTable() [256]uint8 {
	var table [256]uint8
	for b := range table {
		symbol := byte(b)
		if 'a' <= symbol && symbol <= 'z' {
			symbol -= 'a' - 'A'
			table[b] = lowercaseLetter
		}
		for i, a := range alphabets {
			if _, ok := a.letters[symbol]; !ok {
				table[b] |= 1 << i
			}
		}
	}
	return table
}

// firstAlphabet returns the type of the first alphabet that holds all symbols
// of a sequence. The argument combines their symbolTable entries.
func firstAlphabet(found uint8) MolType {
	for i, a := range alphabets {
		if found&(1<<i) == 0 {
			return a.molType
		}
	}
	return unknown
}

// uppercase changes only ASCII letters. strings.ToUpper also changes other
// characters and the length of the text. The fixed buffer limits the work to
// one allocation, the result.
func uppercase(s string) string {
	var result strings.Builder
	result.Grow(len(s))

	var buffer [512]byte
	for len(s) > 0 {
		n := copy(buffer[:], s)
		for i, b := range buffer[:n] {
			if 'a' <= b && b <= 'z' {
				buffer[i] = b - ('a' - 'A')
			}
		}
		result.Write(buffer[:n])
		s = s[n:]
	}
	return result.String()
}
