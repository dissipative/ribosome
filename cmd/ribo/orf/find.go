package orf

import (
	"slices"
	"strings"

	"github.com/dissipative/ribosome/pkg/sequence"
)

// result is an ORF with its position in the source record.
type result struct {
	start, end int // Base positions from zero. The end is exclusive, and the start is less than the end.
	frame      int // 1, 2, 3, -1, -2, or -3
	codons     int // with the start codon and the stop codon
	startCodon string
	stopCodon  string
	protein    sequence.ProteinSequence // in the letters of the table
}

// find calls yield for each ORF of a record, in the order of the frame option and
// then of the start codon. The library reads only forward frames, so a frame -k is
// the frame k of the reverse complement.
func find(opts options, symbols []byte, yield func(result) error) error {
	// Both types of records give the same DNA text, which has a reverse complement.
	dna := sequence.DNASequence(strings.ReplaceAll(strings.ToUpper(string(symbols)), "U", "T"))
	var forward, reverse strand
	var err error
	if slices.Max(opts.Frames) > 0 {
		if forward, err = search(opts, dna); err != nil {
			return err
		}
	}
	if slices.Min(opts.Frames) < 0 {
		if reverse, err = search(opts, dna.ReverseComplement()); err != nil {
			return err
		}
	}
	for _, frame := range opts.Frames {
		if frame > 0 {
			err = forward.eachORF(frame, opts.AllStarts, yield)
		} else {
			err = reverse.eachORF(-frame, opts.AllStarts, func(r result) error {
				r.start, r.end, r.frame = len(dna)-r.end, len(dna)-r.start, frame
				return yield(r)
			})
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// strand holds the ORFs of one strand in its three frames.
type strand struct {
	rna  sequence.RNASequence
	orfs []sequence.ORF
}

func search(opts options, dna sequence.DNASequence) (strand, error) {
	rna := dna.Transcribe()
	orfs, err := rna.FindORFs(opts.MinCodons, &opts.codons)
	return strand{rna, orfs}, err
}

// eachORF calls yield for the ORFs of a frame with their positions in the strand.
// The ORFs are in the order of their start codons, so the first ORF of a stop codon
// is the longest.
func (s strand) eachORF(frame int, allStarts bool, yield func(result) error) error {
	previousEnd := 0
	for _, orf := range s.orfs {
		if orf.Frame != frame || orf.End == previousEnd && !allStarts {
			continue
		}
		previousEnd = orf.End
		err := yield(result{
			start: orf.Start, end: orf.End, frame: frame, codons: orf.Codons, protein: orf.ProteinSeq,
			startCodon: string(s.rna[orf.Start : orf.Start+3]), stopCodon: string(s.rna[orf.End-3 : orf.End]),
		})
		if err != nil {
			return err
		}
	}
	return nil
}
