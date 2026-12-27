package sequence

import (
	"math/bits"
	"strings"
	"unicode/utf8"
)

// unresolved is the result for a codon without exactly one amino acid.
const unresolved AminoAcid = 'X'

// Translator is a compiled CodonTable. It reads one array entry for each
// unambiguous codon.
//
// NewTranslator copies all data that translation needs from the codon table and
// from AmbiguousNucleotidesMap. Later edits of these maps do not change the
// Translator. No method changes a Translator, so concurrent use is safe.
//
// The zero value holds no codons and returns 'X' for each codon.
type Translator struct {
	// classes holds the symbol class of each source byte.
	classes [256]uint8
	// codons holds the amino acid of each ACGU codon.
	// The index is 16*first + 4*second + third, with A=0, C=1, G=2, and U=3.
	codons [64]AminoAcid
	// literal resolves the codons that the arrays cannot describe.
	// It is nil, unless a caller edited the source maps directly.
	literal *codonExpander
}

// A symbol class holds the set of bases that a symbol represents in the high
// four bits. If the set has one base, the class also holds oneBase and the code
// of that base in the low two bits. The class of any other symbol is zero.
const (
	baseCode = 3
	oneBase  = 4
	setShift = 4
)

var baseClasses = [256]uint8{
	'A': 0b0001<<setShift | oneBase | 0,
	'C': 0b0010<<setShift | oneBase | 1,
	'G': 0b0100<<setShift | oneBase | 2,
	'U': 0b1000<<setShift | oneBase | 3,
}

// NewTranslator compiles a codon table.
// It returns ErrNilCodonTable for a nil table.
func NewTranslator(codonTable *CodonTable) (*Translator, error) {
	if codonTable == nil {
		return nil, ErrNilCodonTable
	}
	t := new(Translator)
	t.compile(codonTable)
	return t, nil
}

// AppendTranslate translates the complete codons of rna, appends one amino acid
// for each codon to dst, and returns the extended slice.
//
// It applies the codon rules of RNASequence.Translate, but it returns no error:
// if rna has fewer than three bytes, it returns dst without a change. It ignores
// a partial final codon of one or two bytes.
//
// If the capacity of dst is sufficient, the method does not allocate. It does
// not change rna, and it retains neither slice. The spare capacity of dst must
// not overlap rna.
func (t *Translator) AppendTranslate(dst, rna []byte) []byte {
	return appendCodons(t, dst, rna)
}

// compile fills a zero Translator. codonTable must not be nil.
func (t *Translator) compile(codonTable *CodonTable) {
	needsLiteral := false

	t.classes = baseClasses
	for symbol, bases := range AmbiguousNucleotidesMap {
		set, onlyBases := baseSet(bases)
		if !onlyBases || symbol >= utf8.RuneSelf {
			needsLiteral = true
			set = 0
		}
		t.classes[symbol] = symbolClass(set)
	}
	for b := 'A'; b <= 'Z'; b++ {
		t.classes[b+'a'-'A'] = t.classes[b]
	}

	for i := range t.codons {
		t.codons[i] = unresolved
	}
	for codon, aa := range codonTable.Codons {
		if len(codon) != 3 {
			continue
		}
		x, y, z := baseClasses[codon[0]], baseClasses[codon[1]], baseClasses[codon[2]]
		if x&y&z&oneBase != 0 {
			t.codons[codonIndex(x, y, z)] = aa
		} else if !hasAmbiguousSymbol(codon) {
			needsLiteral = true
		}
	}

	if needsLiteral {
		t.literal = &codonExpander{
			codons:    copyCodonMap(codonTable.Codons),
			ambiguity: copyAmbiguityMap(AmbiguousNucleotidesMap),
		}
	}
}

// baseSet returns the set of the given bases, with one bit for each base code.
// The second result is false if an entry is not A, C, G, or U.
func baseSet(bases []Nucleotide) (uint8, bool) {
	var set uint8
	for _, b := range bases {
		class := baseClasses[b]
		if class == 0 {
			return 0, false
		}
		set |= class >> setShift
	}
	return set, true
}

func symbolClass(set uint8) uint8 {
	if bits.OnesCount8(set) == 1 {
		return set<<setShift | oneBase | uint8(bits.TrailingZeros8(set))
	}
	return set << setShift
}

func codonIndex(x, y, z uint8) uint8 {
	return (x&baseCode)<<4 | (y&baseCode)<<2 | z&baseCode
}

// hasAmbiguousSymbol reports whether translation expands a symbol of the codon.
// Such a key in CodonTable.Codons is never the target of a lookup.
func hasAmbiguousSymbol(codon string) bool {
	for i := 0; i < len(codon); i++ {
		if _, ok := AmbiguousNucleotidesMap[Nucleotide(codon[i])]; ok {
			return true
		}
	}
	return false
}

func copyAmbiguityMap(source map[Nucleotide][]Nucleotide) map[Nucleotide][]Nucleotide {
	result := make(map[Nucleotide][]Nucleotide, len(source))
	for symbol, bases := range source {
		result[symbol] = append([]Nucleotide(nil), bases...)
	}
	return result
}

// translate returns the protein of the complete codons in a new string.
// The fixed buffer limits the work to one allocation, the result.
func (t *Translator) translate(rna RNASequence) ProteinSequence {
	var protein strings.Builder
	protein.Grow(len(rna) / 3)

	var buffer [512]byte
	const maxBases = 3 * len(buffer)
	for len(rna) > maxBases {
		protein.Write(appendCodons(t, buffer[:0], rna[:maxBases]))
		rna = rna[maxBases:]
	}
	protein.Write(appendCodons(t, buffer[:0], rna))

	return ProteinSequence(protein.String())
}

func appendCodons[S ~string | ~[]byte](t *Translator, dst []byte, rna S) []byte {
	dst, protein := extend(dst, len(rna)/3)
	for i := range protein {
		codon := rna[3*i : 3*i+3]
		x, y, z := t.classes[codon[0]], t.classes[codon[1]], t.classes[codon[2]]
		switch {
		case x&y&z&oneBase != 0:
			protein[i] = byte(t.codons[codonIndex(x, y, z)])
		case t.literal != nil && (x == 0 || y == 0 || z == 0):
			protein[i] = byte(t.literal.translate(string(codon)))
		default:
			protein[i] = byte(t.resolve(x>>setShift, y>>setShift, z>>setShift))
		}
	}
	return dst
}

// extend adds n bytes to dst. It returns the extended slice and the new part.
// It does not allocate if the capacity of dst is sufficient.
func extend(dst []byte, n int) (extended, added []byte) {
	start, end := len(dst), len(dst)+n
	if end <= cap(dst) {
		dst = dst[:end]
	} else {
		dst = append(dst, make([]byte, n)...)
	}
	return dst, dst[start:end]
}

// resolve returns the amino acid that all codons from three base sets share.
// It returns 'X' for an empty set, a missing codon, or multiple amino acids.
func (t *Translator) resolve(first, second, third uint8) AminoAcid {
	if first == 0 || second == 0 || third == 0 {
		return unresolved
	}
	aa := t.codons[bits.TrailingZeros8(first)<<4|bits.TrailingZeros8(second)<<2|bits.TrailingZeros8(third)]
	for x := first; x != 0; x &= x - 1 {
		for y := second; y != 0; y &= y - 1 {
			for z := third; z != 0; z &= z - 1 {
				if t.codons[bits.TrailingZeros8(x)<<4|bits.TrailingZeros8(y)<<2|bits.TrailingZeros8(z)] != aa {
					return unresolved
				}
			}
		}
	}
	return aa
}
