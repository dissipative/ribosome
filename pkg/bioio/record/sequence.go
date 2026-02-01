package record

import "strings"

type Sequence struct {
	mm         []byte
	len        int
	molType    MolType
	monomerPos map[byte][]int
	monomerNum int
}

func NewSequence(seq string) *Sequence {
	seqLen := len(seq)
	s := &Sequence{
		mm:         make([]byte, seqLen, seqLen),
		len:        seqLen,
		monomerPos: map[byte][]int{},
	}
	// copy sequence to bytes slice with predefined capacity
	copy(s.mm, strings.ToUpper(seq))

	// gather info for monomers
	for i, m := range s.mm {
		if _, ok := s.monomerPos[m]; !ok {
			s.monomerNum++
		}
		s.monomerPos[m] = append(s.monomerPos[m], i)
	}

	// detecting molecule type
	for _, a := range alphabets {
		if s.isUsingAlphabet(a) {
			s.molType = a.molType
			break
		}
	}

	return s
}

func (s *Sequence) isUsingAlphabet(alpha Alphabet) bool {
	if s.monomerNum > len(alpha.letters) {
		return false
	}

	for m := range s.monomerPos {
		if _, ok := alpha.letters[m]; !ok {
			return false
		}
	}

	return true
}

func (s *Sequence) String() string {
	return string(s.mm)
}
