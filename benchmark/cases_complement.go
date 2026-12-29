package benchmark

import (
	"fmt"

	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/shenwei356/bio/seq"
)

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
