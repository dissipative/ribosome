package benchmark

import (
	"fmt"

	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/shenwei356/bio/seq"
)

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
