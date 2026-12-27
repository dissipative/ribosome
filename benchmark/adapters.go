package benchmark

import (
	"fmt"

	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/shenwei356/bio/seq"
)

// Translation settings for both libraries.
// Ribosome translates frame 1 of the given RNA under the given table.
// It keeps every stop as '*', does not trim, does not change the first codon,
// and returns 'X' for an unresolved codon.
// These bio arguments select the same behavior for the benchmark alphabets.
const (
	translTable             = 1
	translFrame             = 1
	translTrim              = false
	translClean             = false
	translAllowUnknownCodon = false
	translMarkInitCodonAsM  = false
)

func onlyBytes(s, set string) bool {
	for i := 0; i < len(s); i++ {
		found := false
		for j := 0; j < len(set); j++ {
			if s[i] == set[j] {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// bioDNAAlphabet returns seq.DNA for ACGT-only input and seq.DNAredundant otherwise.
func bioDNAAlphabet(dna string) *seq.Alphabet {
	if onlyBytes(dna, "ACGT") {
		return seq.DNA
	}
	return seq.DNAredundant
}

// bioRNAAlphabet returns seq.RNA for ACGU-only input and seq.RNAredundant otherwise.
func bioRNAAlphabet(rna string) *seq.Alphabet {
	if onlyBytes(rna, "ACGU") {
		return seq.RNA
	}
	return seq.RNAredundant
}

// newBioDNAOperand constructs a bio DNA sequence for operation measurements.
// It copies src, so that an in-place operation cannot change a shared input.
// It skips bio validation. The callers check src against the input alphabet first.
func newBioDNAOperand(src string) (*seq.Seq, error) {
	return seq.NewSeqWithoutValidation(bioDNAAlphabet(src), []byte(src))
}

// newBioRNAOperand is the RNA form of newBioDNAOperand.
func newBioRNAOperand(src string) (*seq.Seq, error) {
	return seq.NewSeqWithoutValidation(bioRNAAlphabet(src), []byte(src))
}

func bioTranslate(s *seq.Seq) (*seq.Seq, error) {
	return s.Translate(translTable, translFrame, translTrim, translClean, translAllowUnknownCodon, translMarkInitCodonAsM)
}

// sixFrames lists the frames in the output order of both six-frame adapters.
var sixFrames = [6]int{1, 2, 3, -1, -2, -3}

// ribosomeSixFrames returns a new protein for each frame of a DNA sequence.
func ribosomeSixFrames(t *sequence.Translator, dna []byte) (proteins [6][]byte, err error) {
	for i, frame := range sixFrames {
		if proteins[i], err = t.AppendTranslateFrame(nil, dna, sequence.DNA, frame); err != nil {
			return proteins, err
		}
	}
	return proteins, nil
}

// bioSixFrames returns a new protein for each frame of a DNA sequence.
// The bio reverse frames do not complement ambiguity symbols. For ambiguous
// input, the adapter translates the forward frames of one reverse complement.
func bioSixFrames(s *seq.Seq) (proteins [6]*seq.Seq, err error) {
	reverse, reverseSign := s, 1
	if s.Alphabet != seq.DNA {
		reverse, reverseSign = s.RevCom(), -1
	}
	for i, frame := range sixFrames {
		strand := s
		if frame < 0 {
			strand, frame = reverse, reverseSign*frame
		}
		proteins[i], err = strand.Translate(translTable, frame, translTrim, translClean, translAllowUnknownCodon, translMarkInitCodonAsM)
		if err != nil {
			return proteins, err
		}
	}
	return proteins, nil
}

func ribosomeTable() (*sequence.CodonTable, error) {
	table, err := sequence.GetCodonTable(translTable)
	if err != nil {
		return nil, err
	}
	return &table, nil
}

// compareOutput returns an error that names the first byte that differs.
func compareOutput(impl, op, input, got, want string) error {
	if got == want {
		return nil
	}
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	return fmt.Errorf("%s %s on %s: output differs at byte %d (got length %d, want length %d)",
		impl, op, input, i, len(got), len(want))
}

// checkGC checks the fraction unit and the expected value.
func checkGC(impl, input string, got, want float64) error {
	if got < 0 || got > 1 {
		return fmt.Errorf("%s GC on %s: %v is outside the fraction range from 0 to 1", impl, input, got)
	}
	if got != want {
		return fmt.Errorf("%s GC on %s: got %v, want %v", impl, input, got, want)
	}
	return nil
}
