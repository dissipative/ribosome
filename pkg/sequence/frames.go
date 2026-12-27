package sequence

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidFrame    = errors.New("frame must be 1, 2, 3, -1, -2, or -3")
	ErrInvalidMolecule = errors.New("molecule must be DNA or RNA")
)

// Molecule states how a frame reads the source bytes. The zero value is invalid,
// so a caller must choose.
type Molecule uint8

const (
	// DNA reads T as the pair of A. U is an unknown byte.
	DNA Molecule = iota + 1
	// RNA reads U as the pair of A. T is an unknown byte.
	RNA
)

// AppendTranslateFrame translates one frame of src, appends one amino acid for
// each complete codon to dst, and returns the extended slice.
//
// Frame 1, 2, or 3 starts at byte 0, 1, or 2 of src. Frame -k is frame k of the
// reverse complement of src. The method reads the reverse codons directly from
// src and makes no reverse complement.
//
// Protein position i of frame k comes from src[k-1+3*i : k+2+3*i]. Protein
// position i of frame -k comes from src[end-3 : end], with end = len(src)-(k-1)-3*i.
//
// If the frame has no complete codon, the method returns dst without a change.
// For another frame value or molecule, it returns dst without a change and
// ErrInvalidFrame or ErrInvalidMolecule.
//
// The allocation and ownership rules are the rules of AppendTranslate.
func (t *Translator) AppendTranslateFrame(dst, src []byte, molecule Molecule, frame int) ([]byte, error) {
	if molecule != DNA && molecule != RNA {
		return dst, fmt.Errorf("%w: got %d", ErrInvalidMolecule, molecule)
	}
	if frame < -3 || frame == 0 || frame > 3 {
		return dst, fmt.Errorf("%w: got %d", ErrInvalidFrame, frame)
	}

	skip := frame - 1
	if frame < 0 {
		skip = -frame - 1
	}
	if len(src) < skip+3 {
		return dst, nil
	}

	switch {
	case frame > 0 && molecule == RNA:
		return appendCodons(t, dst, src[skip:]), nil
	case frame > 0:
		return t.appendMapped(dst, src[skip:], &dnaForward), nil
	case molecule == RNA:
		return t.appendMappedReverse(dst, src[:len(src)-skip], &rnaReverse), nil
	default:
		return t.appendMappedReverse(dst, src[:len(src)-skip], &dnaReverse), nil
	}
}

// appendMapped translates the complete codons of src from the first byte.
// The symbols table gives the RNA symbol that the frame reads for each byte.
func (t *Translator) appendMapped(dst, src []byte, symbols *[256]byte) []byte {
	dst, protein := extend(dst, len(src)/3)
	for i := range protein {
		codon := src[3*i : 3*i+3]
		a, b, c := symbols[codon[0]], symbols[codon[1]], symbols[codon[2]]
		x, y, z := t.classes[a], t.classes[b], t.classes[c]
		switch {
		case x&y&z&oneBase != 0:
			protein[i] = byte(t.codons[codonIndex(x, y, z)])
		case t.literal != nil && (x == 0 || y == 0 || z == 0):
			protein[i] = byte(t.literal.translate(string([]byte{a, b, c})))
		default:
			protein[i] = byte(t.resolve(x>>setShift, y>>setShift, z>>setShift))
		}
	}
	return dst
}

// appendMappedReverse is appendMapped from the last byte of src to the first.
// The loops stay apart, because a shared call for each codon doubles the time.
func (t *Translator) appendMappedReverse(dst, src []byte, symbols *[256]byte) []byte {
	dst, protein := extend(dst, len(src)/3)
	for i := range protein {
		end := len(src) - 3*i
		codon := src[end-3 : end]
		a, b, c := symbols[codon[2]], symbols[codon[1]], symbols[codon[0]]
		x, y, z := t.classes[a], t.classes[b], t.classes[c]
		switch {
		case x&y&z&oneBase != 0:
			protein[i] = byte(t.codons[codonIndex(x, y, z)])
		case t.literal != nil && (x == 0 || y == 0 || z == 0):
			protein[i] = byte(t.literal.translate(string([]byte{a, b, c})))
		default:
			protein[i] = byte(t.resolve(x>>setShift, y>>setShift, z>>setShift))
		}
	}
	return dst
}
