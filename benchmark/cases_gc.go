package benchmark

import (
	"fmt"

	"github.com/dissipative/ribosome/pkg/sequence"
)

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
