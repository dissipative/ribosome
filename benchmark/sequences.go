package benchmark

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// inputSeed is the fixed base seed for all generated sequence inputs.
// Each input adds its own stream number to this seed.
const inputSeed uint64 = 20261010

// inputGenerator describes the generation rule for the manifest.
const inputGenerator = "splitmix64(seed+stream); byte=alphabet[next%len(alphabet)]; rna=dna with T replaced by U"

const (
	// unambiguousAlphabet contains the four DNA bases.
	unambiguousAlphabet = "ACGT"
	// ambiguousAlphabet contains the IUPAC symbols that both libraries process
	// with equal results in every compared operation.
	// S is absent because bio GC() counts S as G or C, and Ribosome does not.
	// The gap is absent because bio translates "---" as "-", and Ribosome returns "X".
	ambiguousAlphabet = "ACGTRYWKMBDHVN"
)

// inputSpec defines one generated input.
type inputSpec struct {
	Name     string
	Alphabet string
	Length   int
	Stream   uint64
}

// inputSpecs defines every generated sequence input in one place.
// Every length leaves one byte after the last complete codon.
var inputSpecs = []inputSpec{
	{Name: "unamb-small", Alphabet: unambiguousAlphabet, Length: 100, Stream: 1},
	{Name: "unamb-medium", Alphabet: unambiguousAlphabet, Length: 10_000, Stream: 2},
	{Name: "unamb-large", Alphabet: unambiguousAlphabet, Length: 1_000_000, Stream: 3},
	{Name: "amb-small", Alphabet: ambiguousAlphabet, Length: 100, Stream: 4},
	{Name: "amb-medium", Alphabet: ambiguousAlphabet, Length: 10_000, Stream: 5},
}

// seqInput is one generated coding DNA input and its RNA counterpart.
type seqInput struct {
	inputSpec
	DNA string
	RNA string
}

// seqInputs holds the generated inputs. Generation happens once at package
// initialization and does not depend on test or benchmark selection.
var seqInputs = generateInputs(inputSpecs)

func generateInputs(specs []inputSpec) []seqInput {
	inputs := make([]seqInput, len(specs))
	for i, spec := range specs {
		dna := generateSequence(spec.Alphabet, spec.Length, inputSeed+spec.Stream)
		inputs[i] = seqInput{inputSpec: spec, DNA: dna, RNA: strings.ReplaceAll(dna, "T", "U")}
	}
	return inputs
}

// Seed returns the generator seed of the input.
func (in seqInput) Seed() uint64 {
	return inputSeed + in.Stream
}

// validate checks the input against its generation rules.
func (in seqInput) validate() error {
	if len(in.DNA) != in.Length {
		return fmt.Errorf("input %s: DNA length %d, want %d", in.Name, len(in.DNA), in.Length)
	}
	for i := 0; i < len(in.DNA); i++ {
		if strings.IndexByte(in.Alphabet, in.DNA[i]) < 0 {
			return fmt.Errorf("input %s: byte %d (%q) is outside alphabet %s", in.Name, i, in.DNA[i], in.Alphabet)
		}
	}
	if in.RNA != strings.ReplaceAll(in.DNA, "T", "U") {
		return fmt.Errorf("input %s: RNA is not the T-to-U form of DNA", in.Name)
	}
	return nil
}

// splitMix64 is a local generator with a fixed, documented output sequence.
// Its sequence does not depend on the Go version or on math/rand.
type splitMix64 struct {
	state uint64
}

func (s *splitMix64) next() uint64 {
	s.state += 0x9E3779B97F4A7C15
	z := s.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// generateSequence picks each byte as alphabet[next%len(alphabet)].
func generateSequence(alphabet string, length int, seed uint64) string {
	rng := splitMix64{state: seed}
	b := make([]byte, length)
	for i := range b {
		b[i] = alphabet[rng.next()%uint64(len(alphabet))]
	}
	return string(b)
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
