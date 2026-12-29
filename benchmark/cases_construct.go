package benchmark

import (
	"fmt"

	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/shenwei356/bio/seq"
)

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
