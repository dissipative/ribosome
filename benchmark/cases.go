package benchmark

import (
	"fmt"

	"github.com/dissipative/ribosome/pkg/bioio/record"
	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/shenwei356/bio/seq"
)

// Result variables keep the measured results observable.
var (
	sinkDNA      sequence.DNASequence
	sinkRNA      sequence.RNASequence
	sinkProtein  sequence.ProteinSequence
	sinkFloat    float64
	sinkBio      *seq.Seq
	sinkRecords  []record.Record
	sinkRetained []retainedRecord
	sinkCount    int
	sinkFrames   [6][]byte
	sinkBioSix   [6]*seq.Seq
)

// Ownership modes in case names.
const (
	// modeConstruct validates the input and returns a sequence value.
	modeConstruct = "construct"
	// modeNew returns a new output and keeps the operand unchanged.
	modeNew = "new"
	// modeInPlace changes the operand and returns it.
	modeInPlace = "inplace"
	// modeReadOnly returns a scalar and keeps the operand unchanged.
	modeReadOnly = "readonly"
	// modeRetain returns every record with its full ID and sequence.
	modeRetain = "retain"
	// modeDiscard keeps only record and base counts.
	modeDiscard = "discard"
)

// measuredOp holds the phases of one measured case.
type measuredOp struct {
	// bytes is the input byte count for b.SetBytes.
	bytes int64
	// check runs the operation once and compares the complete output. It runs before timing.
	check func() error
	// run runs the operation n times. Only run is timed.
	run func(n int) error
	// after checks the operand state after run. It is nil if run keeps the operand unchanged.
	after func(n int) error
}

// opCase is one benchmark case. The case name states the operation,
// the library, the input, and the ownership mode.
type opCase struct {
	Op      string
	Impl    string
	Input   string
	Mode    string
	prepare func() (measuredOp, error)
}

func (c opCase) Sub() string {
	return "impl=" + c.Impl + "/input=" + c.Input + "/mode=" + c.Mode
}

func (c opCase) Name() string {
	return c.Op + "/" + c.Sub()
}

func sequenceCases(build func(seqInput) []opCase) []opCase {
	var cases []opCase
	for _, in := range seqInputs {
		cases = append(cases, build(in)...)
	}
	return cases
}

func fixtureCases(build func(fastaFixture) []opCase) []opCase {
	var cases []opCase
	for _, f := range fastaFixtures {
		cases = append(cases, build(f)...)
	}
	return cases
}

// allCases returns every benchmark case in benchmark order.
func allCases() []opCase {
	var cases []opCase
	for _, build := range []func(seqInput) []opCase{
		newDNACases, newRNACases,
		complementCases, complementInPlaceCases,
		reverseComplementCases, reverseComplementInPlaceCases,
		gcCases, translateCases, sixFrameCases,
	} {
		cases = append(cases, sequenceCases(build)...)
	}
	for _, build := range []func(fastaFixture) []opCase{
		fastaReadFileCases, fastaParseBytesCases, fastaDiscardOnlyCases,
	} {
		cases = append(cases, fixtureCases(build)...)
	}
	return cases
}

// prepareInput validates the input and computes the reference output for src.
func prepareInput(in seqInput, reference func(string) (string, error), src string) (string, error) {
	if err := in.validate(); err != nil {
		return "", err
	}
	want, err := reference(src)
	if err != nil {
		return "", fmt.Errorf("input %s: %w", in.Name, err)
	}
	return want, nil
}

// Constructors. The measured loop validates the source and returns a sequence value.
// Ribosome returns a string that shares the source bytes for uppercase input.
// bio stores the caller slice without a copy.

func newDNACases(in seqInput) []opCase {
	return []opCase{
		{Op: "NewDNA", Impl: "ribosome", Input: in.Name, Mode: modeConstruct, prepare: func() (measuredOp, error) {
			if err := in.validate(); err != nil {
				return measuredOp{}, err
			}
			src := in.DNA
			return measuredOp{
				bytes: int64(len(src)),
				check: func() error {
					d, err := sequence.NewDNASequence(src)
					if err != nil {
						return fmt.Errorf("ribosome NewDNASequence on %s: %w", in.Name, err)
					}
					return compareOutput("ribosome", "NewDNASequence", in.Name, string(d), src)
				},
				run: func(n int) error {
					var d sequence.DNASequence
					var err error
					for i := 0; i < n; i++ {
						if d, err = sequence.NewDNASequence(src); err != nil {
							return err
						}
					}
					sinkDNA = d
					return nil
				},
			}, nil
		}},
		{Op: "NewDNA", Impl: "bio", Input: in.Name, Mode: modeConstruct, prepare: func() (measuredOp, error) {
			if err := in.validate(); err != nil {
				return measuredOp{}, err
			}
			src := []byte(in.DNA)
			alphabet := bioDNAAlphabet(in.DNA)
			return measuredOp{
				bytes: int64(len(src)),
				check: func() error {
					s, err := seq.NewSeq(alphabet, src)
					if err != nil {
						return fmt.Errorf("bio NewSeq on %s: %w", in.Name, err)
					}
					return compareOutput("bio", "NewSeq", in.Name, string(s.Seq), in.DNA)
				},
				run: func(n int) error {
					var s *seq.Seq
					var err error
					for i := 0; i < n; i++ {
						if s, err = seq.NewSeq(alphabet, src); err != nil {
							return err
						}
					}
					sinkBio = s
					return nil
				},
			}, nil
		}},
	}
}

func newRNACases(in seqInput) []opCase {
	return []opCase{
		{Op: "NewRNA", Impl: "ribosome", Input: in.Name, Mode: modeConstruct, prepare: func() (measuredOp, error) {
			if err := in.validate(); err != nil {
				return measuredOp{}, err
			}
			src := in.RNA
			return measuredOp{
				bytes: int64(len(src)),
				check: func() error {
					r, err := sequence.NewRNASequence(src)
					if err != nil {
						return fmt.Errorf("ribosome NewRNASequence on %s: %w", in.Name, err)
					}
					return compareOutput("ribosome", "NewRNASequence", in.Name, string(r), src)
				},
				run: func(n int) error {
					var r sequence.RNASequence
					var err error
					for i := 0; i < n; i++ {
						if r, err = sequence.NewRNASequence(src); err != nil {
							return err
						}
					}
					sinkRNA = r
					return nil
				},
			}, nil
		}},
		{Op: "NewRNA", Impl: "bio", Input: in.Name, Mode: modeConstruct, prepare: func() (measuredOp, error) {
			if err := in.validate(); err != nil {
				return measuredOp{}, err
			}
			src := []byte(in.RNA)
			alphabet := bioRNAAlphabet(in.RNA)
			return measuredOp{
				bytes: int64(len(src)),
				check: func() error {
					s, err := seq.NewSeq(alphabet, src)
					if err != nil {
						return fmt.Errorf("bio NewSeq on %s: %w", in.Name, err)
					}
					return compareOutput("bio", "NewSeq", in.Name, string(s.Seq), in.RNA)
				},
				run: func(n int) error {
					var s *seq.Seq
					var err error
					for i := 0; i < n; i++ {
						if s, err = seq.NewSeq(alphabet, src); err != nil {
							return err
						}
					}
					sinkBio = s
					return nil
				},
			}, nil
		}},
	}
}

// New-output operations on preconstructed operands. Construction, validation,
// and table retrieval happen in prepare, outside the timer.

func complementCases(in seqInput) []opCase {
	return []opCase{
		{Op: "Complement", Impl: "ribosome", Input: in.Name, Mode: modeNew, prepare: func() (measuredOp, error) {
			want, err := prepareInput(in, referenceComplement, in.DNA)
			if err != nil {
				return measuredOp{}, err
			}
			d, err := sequence.NewDNASequence(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("ribosome NewDNASequence on %s: %w", in.Name, err)
			}
			return measuredOp{
				bytes: int64(len(d)),
				check: func() error {
					return compareOutput("ribosome", "Complement", in.Name, string(d.Complement()), want)
				},
				run: func(n int) error {
					var out sequence.DNASequence
					for i := 0; i < n; i++ {
						out = d.Complement()
					}
					sinkDNA = out
					return nil
				},
			}, nil
		}},
		{Op: "Complement", Impl: "bio", Input: in.Name, Mode: modeNew, prepare: func() (measuredOp, error) {
			want, err := prepareInput(in, referenceComplement, in.DNA)
			if err != nil {
				return measuredOp{}, err
			}
			s, err := newBioDNAOperand(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("bio operand on %s: %w", in.Name, err)
			}
			return measuredOp{
				bytes: int64(len(s.Seq)),
				check: func() error {
					if err := compareOutput("bio", "Complement", in.Name, string(s.Complement().Seq), want); err != nil {
						return err
					}
					return compareOutput("bio", "Complement operand", in.Name, string(s.Seq), in.DNA)
				},
				run: func(n int) error {
					var out *seq.Seq
					for i := 0; i < n; i++ {
						out = s.Complement()
					}
					sinkBio = out
					return nil
				},
			}, nil
		}},
	}
}

func reverseComplementCases(in seqInput) []opCase {
	return []opCase{
		{Op: "ReverseComplement", Impl: "ribosome", Input: in.Name, Mode: modeNew, prepare: func() (measuredOp, error) {
			want, err := prepareInput(in, referenceReverseComplement, in.DNA)
			if err != nil {
				return measuredOp{}, err
			}
			d, err := sequence.NewDNASequence(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("ribosome NewDNASequence on %s: %w", in.Name, err)
			}
			return measuredOp{
				bytes: int64(len(d)),
				check: func() error {
					return compareOutput("ribosome", "ReverseComplement", in.Name, string(d.ReverseComplement()), want)
				},
				run: func(n int) error {
					var out sequence.DNASequence
					for i := 0; i < n; i++ {
						out = d.ReverseComplement()
					}
					sinkDNA = out
					return nil
				},
			}, nil
		}},
		{Op: "ReverseComplement", Impl: "bio", Input: in.Name, Mode: modeNew, prepare: func() (measuredOp, error) {
			want, err := prepareInput(in, referenceReverseComplement, in.DNA)
			if err != nil {
				return measuredOp{}, err
			}
			s, err := newBioDNAOperand(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("bio operand on %s: %w", in.Name, err)
			}
			return measuredOp{
				bytes: int64(len(s.Seq)),
				check: func() error {
					if err := compareOutput("bio", "RevCom", in.Name, string(s.RevCom().Seq), want); err != nil {
						return err
					}
					return compareOutput("bio", "RevCom operand", in.Name, string(s.Seq), in.DNA)
				},
				run: func(n int) error {
					var out *seq.Seq
					for i := 0; i < n; i++ {
						out = s.RevCom()
					}
					sinkBio = out
					return nil
				},
			}, nil
		}},
	}
}

// In-place operations. Ribosome has no in-place sequence API, so these cases
// measure bio only and have no Ribosome counterpart.

func complementInPlaceCases(in seqInput) []opCase {
	return []opCase{{Op: "ComplementInPlace", Impl: "bio", Input: in.Name, Mode: modeInPlace,
		prepare: bioInvolution(in, "ComplementInplace", referenceComplement, complementInplaceLoop)}}
}

func reverseComplementInPlaceCases(in seqInput) []opCase {
	return []opCase{{Op: "ReverseComplementInPlace", Impl: "bio", Input: in.Name, Mode: modeInPlace,
		prepare: bioInvolution(in, "RevComInplace", referenceReverseComplement, revComInplaceLoop)}}
}

func complementInplaceLoop(s *seq.Seq, n int) (out *seq.Seq) {
	for i := 0; i < n; i++ {
		out = s.ComplementInplace()
	}
	return out
}

func revComInplaceLoop(s *seq.Seq, n int) (out *seq.Seq) {
	for i := 0; i < n; i++ {
		out = s.RevComInplace()
	}
	return out
}

// bioInvolution prepares an in-place bio operation that restores its operand
// when it runs twice. The timed loop applies the operation to one private
// operand without reset work or timer controls. Iteration i starts from the
// original input when i is even and from the reference output when i is odd.
// Both states have the same length and alphabet, so the per-byte work is the same.
func bioInvolution(in seqInput, op string, reference func(string) (string, error), loop func(*seq.Seq, int) *seq.Seq) func() (measuredOp, error) {
	return func() (measuredOp, error) {
		want, err := prepareInput(in, reference, in.DNA)
		if err != nil {
			return measuredOp{}, err
		}
		s, err := newBioDNAOperand(in.DNA)
		if err != nil {
			return measuredOp{}, fmt.Errorf("bio operand on %s: %w", in.Name, err)
		}
		expected := func(n int) string {
			if n%2 == 0 {
				return in.DNA
			}
			return want
		}
		return measuredOp{
			bytes: int64(len(s.Seq)),
			check: func() error {
				if out := loop(s, 1); out != s {
					return fmt.Errorf("bio %s on %s: the result is not the operand", op, in.Name)
				}
				if err := compareOutput("bio", op, in.Name, string(s.Seq), want); err != nil {
					return err
				}
				loop(s, 1)
				return compareOutput("bio", op+" twice", in.Name, string(s.Seq), in.DNA)
			},
			run: func(n int) error {
				sinkBio = loop(s, n)
				return nil
			},
			after: func(n int) error {
				return compareOutput("bio", op+" final state", in.Name, string(s.Seq), expected(n))
			},
		}, nil
	}
}

// GC content returns a fraction and keeps the operand unchanged.

func gcCases(in seqInput) []opCase {
	return []opCase{
		{Op: "GCContent", Impl: "ribosome", Input: in.Name, Mode: modeReadOnly, prepare: func() (measuredOp, error) {
			if err := in.validate(); err != nil {
				return measuredOp{}, err
			}
			want := referenceGC(in.DNA)
			d, err := sequence.NewDNASequence(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("ribosome NewDNASequence on %s: %w", in.Name, err)
			}
			// The interface conversion happens once, outside the timer.
			var operand sequence.NucleotideSequence = d
			return measuredOp{
				bytes: int64(len(d)),
				check: func() error {
					return checkGC("ribosome", in.Name, sequence.GCContent(operand), want)
				},
				run: func(n int) error {
					var out float64
					for i := 0; i < n; i++ {
						out = sequence.GCContent(operand)
					}
					sinkFloat = out
					return nil
				},
			}, nil
		}},
		{Op: "GCContent", Impl: "bio", Input: in.Name, Mode: modeReadOnly, prepare: func() (measuredOp, error) {
			if err := in.validate(); err != nil {
				return measuredOp{}, err
			}
			want := referenceGC(in.DNA)
			s, err := newBioDNAOperand(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("bio operand on %s: %w", in.Name, err)
			}
			return measuredOp{
				bytes: int64(len(s.Seq)),
				check: func() error {
					if err := checkGC("bio", in.Name, s.GC(), want); err != nil {
						return err
					}
					return compareOutput("bio", "GC operand", in.Name, string(s.Seq), in.DNA)
				},
				run: func(n int) error {
					var out float64
					for i := 0; i < n; i++ {
						out = s.GC()
					}
					sinkFloat = out
					return nil
				},
			}, nil
		}},
	}
}

// Translation uses the derived RNA for both libraries, table 1, and frame 1.

func translateCases(in seqInput) []opCase {
	return []opCase{
		{Op: "Translate", Impl: "ribosome", Input: in.Name, Mode: modeNew, prepare: func() (measuredOp, error) {
			want, err := prepareInput(in, referenceTranslate, in.RNA)
			if err != nil {
				return measuredOp{}, err
			}
			r, err := sequence.NewRNASequence(in.RNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("ribosome NewRNASequence on %s: %w", in.Name, err)
			}
			table, err := ribosomeTable()
			if err != nil {
				return measuredOp{}, err
			}
			return measuredOp{
				bytes: int64(len(r)),
				check: func() error {
					p, err := r.Translate(table)
					if err != nil {
						return fmt.Errorf("ribosome Translate on %s: %w", in.Name, err)
					}
					return compareOutput("ribosome", "Translate", in.Name, string(p), want)
				},
				run: func(n int) error {
					var p sequence.ProteinSequence
					var err error
					for i := 0; i < n; i++ {
						if p, err = r.Translate(table); err != nil {
							return err
						}
					}
					sinkProtein = p
					return nil
				},
			}, nil
		}},
		{Op: "Translate", Impl: "bio", Input: in.Name, Mode: modeNew, prepare: func() (measuredOp, error) {
			want, err := prepareInput(in, referenceTranslate, in.RNA)
			if err != nil {
				return measuredOp{}, err
			}
			s, err := newBioRNAOperand(in.RNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("bio operand on %s: %w", in.Name, err)
			}
			return measuredOp{
				bytes: int64(len(s.Seq)),
				check: func() error {
					p, err := bioTranslate(s)
					if err != nil {
						return fmt.Errorf("bio Translate on %s: %w", in.Name, err)
					}
					return compareOutput("bio", "Translate", in.Name, string(p.Seq), want)
				},
				run: func(n int) error {
					var p *seq.Seq
					var err error
					for i := 0; i < n; i++ {
						if p, err = bioTranslate(s); err != nil {
							return err
						}
					}
					sinkBio = p
					return nil
				},
			}, nil
		}},
	}
}

// Six-frame translation uses the DNA input for both libraries, table 1, and one
// new protein for each frame. The codon tables of both libraries are ready
// before the timer starts.

func compareSixFrames(impl, input string, protein func(i int) string, want [6]string) error {
	for i, frame := range sixFrames {
		if err := compareOutput(impl, fmt.Sprintf("frame %d", frame), input, protein(i), want[i]); err != nil {
			return err
		}
	}
	return nil
}

func sixFrameCases(in seqInput) []opCase {
	return []opCase{
		{Op: "TranslateSixFrames", Impl: "ribosome", Input: in.Name, Mode: modeNew, prepare: func() (measuredOp, error) {
			if err := in.validate(); err != nil {
				return measuredOp{}, err
			}
			want, err := referenceSixFrames(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("input %s: %w", in.Name, err)
			}
			table, err := ribosomeTable()
			if err != nil {
				return measuredOp{}, err
			}
			translator, err := sequence.NewTranslator(table)
			if err != nil {
				return measuredOp{}, err
			}
			dna := []byte(in.DNA)
			return measuredOp{
				bytes: int64(len(dna)),
				check: func() error {
					proteins, err := ribosomeSixFrames(translator, dna)
					if err != nil {
						return fmt.Errorf("ribosome six frames on %s: %w", in.Name, err)
					}
					if err := compareSixFrames("ribosome", in.Name, func(i int) string { return string(proteins[i]) }, want); err != nil {
						return err
					}
					return compareOutput("ribosome", "six frames operand", in.Name, string(dna), in.DNA)
				},
				run: func(n int) error {
					var proteins [6][]byte
					var err error
					for i := 0; i < n; i++ {
						if proteins, err = ribosomeSixFrames(translator, dna); err != nil {
							return err
						}
					}
					sinkFrames = proteins
					return nil
				},
			}, nil
		}},
		{Op: "TranslateSixFrames", Impl: "bio", Input: in.Name, Mode: modeNew, prepare: func() (measuredOp, error) {
			if err := in.validate(); err != nil {
				return measuredOp{}, err
			}
			want, err := referenceSixFrames(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("input %s: %w", in.Name, err)
			}
			s, err := newBioDNAOperand(in.DNA)
			if err != nil {
				return measuredOp{}, fmt.Errorf("bio operand on %s: %w", in.Name, err)
			}
			return measuredOp{
				bytes: int64(len(s.Seq)),
				check: func() error {
					proteins, err := bioSixFrames(s)
					if err != nil {
						return fmt.Errorf("bio six frames on %s: %w", in.Name, err)
					}
					if err := compareSixFrames("bio", in.Name, func(i int) string { return string(proteins[i].Seq) }, want); err != nil {
						return err
					}
					return compareOutput("bio", "six frames operand", in.Name, string(s.Seq), in.DNA)
				},
				run: func(n int) error {
					var proteins [6]*seq.Seq
					var err error
					for i := 0; i < n; i++ {
						if proteins, err = bioSixFrames(s); err != nil {
							return err
						}
					}
					sinkBioSix = proteins
					return nil
				},
			}, nil
		}},
	}
}

// FASTA cases. The file cases open, read, and close the file in every iteration.
// The bytes cases parse preloaded file bytes. All retain cases keep every
// record's full ID and uppercase sequence.

func checkRibosomeRead(fixture loadedFixture, records []record.Record, err error) error {
	if err != nil {
		return fmt.Errorf("ribosome on %s: %w", fixture.Name, err)
	}
	got, err := ribosomeRecords(records)
	if err != nil {
		return fmt.Errorf("ribosome on %s: %w", fixture.Name, err)
	}
	return compareRecords("ribosome", fixture.Name, got, fixture.Records)
}

func checkFastxRead(fixture loadedFixture, records []retainedRecord, err error) error {
	if err != nil {
		return fmt.Errorf("fastx on %s: %w", fixture.Name, err)
	}
	return compareRecords("fastx", fixture.Name, fastxRecords(records), fixture.Records)
}

func fastaReadFileCases(f fastaFixture) []opCase {
	return []opCase{
		{Op: "FASTAReadFile", Impl: "ribosome", Input: f.Name, Mode: modeRetain, prepare: func() (measuredOp, error) {
			fixture, err := loadFixture(f)
			if err != nil {
				return measuredOp{}, err
			}
			path := f.Path
			return measuredOp{
				bytes: int64(len(fixture.Data)),
				check: func() error {
					records, err := readRibosomeFile(path)
					return checkRibosomeRead(fixture, records, err)
				},
				run: func(n int) error {
					var records []record.Record
					var err error
					for i := 0; i < n; i++ {
						if records, err = readRibosomeFile(path); err != nil {
							return err
						}
					}
					sinkRecords = records
					return nil
				},
			}, nil
		}},
		{Op: "FASTAReadFile", Impl: "fastx", Input: f.Name, Mode: modeRetain, prepare: func() (measuredOp, error) {
			fixture, err := loadFixture(f)
			if err != nil {
				return measuredOp{}, err
			}
			path := f.Path
			return measuredOp{
				bytes: int64(len(fixture.Data)),
				check: func() error {
					records, err := readFastxFile(path)
					return checkFastxRead(fixture, records, err)
				},
				run: func(n int) error {
					var records []retainedRecord
					var err error
					for i := 0; i < n; i++ {
						if records, err = readFastxFile(path); err != nil {
							return err
						}
					}
					sinkRetained = records
					return nil
				},
			}, nil
		}},
	}
}

func fastaParseBytesCases(f fastaFixture) []opCase {
	return []opCase{
		{Op: "FASTAParseBytes", Impl: "ribosome", Input: f.Name, Mode: modeRetain, prepare: func() (measuredOp, error) {
			fixture, err := loadFixture(f)
			if err != nil {
				return measuredOp{}, err
			}
			data := fixture.Data
			return measuredOp{
				bytes: int64(len(data)),
				check: func() error {
					records, err := parseRibosomeBytes(data)
					return checkRibosomeRead(fixture, records, err)
				},
				run: func(n int) error {
					var records []record.Record
					var err error
					for i := 0; i < n; i++ {
						if records, err = parseRibosomeBytes(data); err != nil {
							return err
						}
					}
					sinkRecords = records
					return nil
				},
			}, nil
		}},
		{Op: "FASTAParseBytes", Impl: "fastx", Input: f.Name, Mode: modeRetain, prepare: func() (measuredOp, error) {
			fixture, err := loadFixture(f)
			if err != nil {
				return measuredOp{}, err
			}
			data := fixture.Data
			return measuredOp{
				bytes: int64(len(data)),
				check: func() error {
					records, err := parseFastxBytes(data)
					return checkFastxRead(fixture, records, err)
				},
				run: func(n int) error {
					var records []retainedRecord
					var err error
					for i := 0; i < n; i++ {
						if records, err = parseFastxBytes(data); err != nil {
							return err
						}
					}
					sinkRetained = records
					return nil
				},
			}, nil
		}},
	}
}

// fastaDiscardOnlyCases reads one record at a time and keeps only counts.
// Both readers validate each base.
func fastaDiscardOnlyCases(f fastaFixture) []opCase {
	return []opCase{
		fastaDiscardOnlyCase(f, "ribosome", countRibosomeFile),
		fastaDiscardOnlyCase(f, "fastx", countFastxFile),
	}
}

func fastaDiscardOnlyCase(f fastaFixture, impl string, count func(path string) (records, bases int, err error)) opCase {
	return opCase{Op: "FASTADiscardOnly", Impl: impl, Input: f.Name, Mode: modeDiscard, prepare: func() (measuredOp, error) {
		fixture, err := loadFixture(f)
		if err != nil {
			return measuredOp{}, err
		}
		path := f.Path
		return measuredOp{
			bytes: int64(len(fixture.Data)),
			check: func() error {
				records, bases, err := count(path)
				if err != nil {
					return fmt.Errorf("%s on %s: %w", impl, f.Name, err)
				}
				if records != len(fixture.Records) || bases != fixture.Bases {
					return fmt.Errorf("%s on %s: %d records and %d bases, want %d and %d",
						impl, f.Name, records, bases, len(fixture.Records), fixture.Bases)
				}
				return nil
			},
			run: func(n int) error {
				var records, bases int
				var err error
				for i := 0; i < n; i++ {
					if records, bases, err = count(path); err != nil {
						return err
					}
				}
				sinkCount = records + bases
				return nil
			},
		}, nil
	}}
}
