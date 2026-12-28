package sequence

// ORF is one open reading frame, from a start codon to the first stop codon.
type ORF struct {
	Start      int             // Position of the first base. The first base of the RNA has position 0.
	End        int             // Position after the last base of the stop codon.
	Codons     int             // Number of codons, with the start codon and the stop codon.
	Frame      int             // 1, 2, or 3.
	ProteinSeq ProteinSequence // Translation of all codons. The stop codon gives the last symbol.
}

// FindORFs returns the complete ORFs of the three forward frames, in the order
// of the frame and then of the start position. Each start codon gives its own
// ORF, also inside another ORF. minCodons is the minimum of ORF.Codons.
//
// The lookup of start and stop codons is exact. It does not change the case and
// does not expand ambiguity symbols.
//
// ORFs with the same stop codon share the memory of one protein, so the time is
// linear in the length of r, also for many nested ORFs.
func (r RNASequence) FindORFs(minCodons int, codonTable *CodonTable) ([]ORF, error) {
	if codonTable == nil {
		return nil, ErrNilCodonTable
	}

	var roles codonRoles
	roles.add(codonTable.StartCodons, startCodon)
	roles.add(codonTable.StopCodons, stopCodon)

	var orfs []ORF
	var translator *Translator // compiled for the first ORF
	var starts []int           // start codons after the last stop codon of the frame
	for frame := 1; frame <= 3; frame++ {
		starts = starts[:0]
		for i := frame - 1; i+3 <= len(r); i += 3 {
			role := roles.find(string(r[i : i+3]))
			if role&stopCodon != 0 && len(starts) > 0 {
				if end := i + 3; (end-starts[0])/3 >= minCodons {
					if translator == nil {
						translator = new(Translator)
						translator.compile(codonTable)
					}
					protein := translator.translate(r[starts[0]:end])
					orfs = appendORFs(orfs, starts, end, frame, minCodons, protein)
				}
				starts = starts[:0]
			}
			// A codon can stop the ORFs before it and also start an ORF.
			if role&startCodon != 0 {
				starts = append(starts, i)
			}
		}
	}
	return orfs, nil
}

// appendORFs appends one ORF for each start that has at least minCodons codons.
// All starts have the same stop codon. protein is the translation from the
// first start, so the protein of each other start is the last part of it.
func appendORFs(orfs []ORF, starts []int, end, frame, minCodons int, protein ProteinSequence) []ORF {
	for _, start := range starts {
		codons := (end - start) / 3
		if codons < minCodons {
			break
		}
		orfs = append(orfs, ORF{
			Start:      start,
			End:        end,
			Codons:     codons,
			Frame:      frame,
			ProteinSeq: protein[len(protein)-codons:],
		})
	}
	return orfs
}

// Roles of a codon in the ORF search. A codon can have both roles.
const (
	startCodon = 1 << iota
	stopCodon
)

// codonRoles holds the start and stop codons of a table. An array entry for
// each ACGU codon replaces two map lookups, so a search takes a third of the time.
type codonRoles struct {
	bases  [64]uint8        // The index is the index of Translator.codons.
	others map[string]uint8 // Codons with other symbols. Only an edit of a table adds them.
}

func (c *codonRoles) add(codons map[string]AminoAcid, role uint8) {
	for codon := range codons {
		if len(codon) != 3 {
			continue
		}
		if i, ok := baseCodonIndex(codon); ok {
			c.bases[i] |= role
			continue
		}
		if c.others == nil {
			c.others = make(map[string]uint8)
		}
		c.others[codon] |= role
	}
}

// find returns the roles of a codon of three bytes.
func (c *codonRoles) find(codon string) uint8 {
	if i, ok := baseCodonIndex(codon); ok {
		return c.bases[i]
	}
	return c.others[codon]
}

// baseCodonIndex returns the index of a codon of three bytes. The second result
// is false if the codon holds a symbol other than A, C, G, and U.
func baseCodonIndex(codon string) (uint8, bool) {
	x, y, z := baseClasses[codon[0]], baseClasses[codon[1]], baseClasses[codon[2]]
	return codonIndex(x, y, z), x&y&z&oneBase != 0
}
