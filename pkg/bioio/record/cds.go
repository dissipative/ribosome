package record

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/dissipative/ribosome/pkg/sequence"
)

// ErrInvalidCDS is the cause of each error of Record.TranslateCDS.
var ErrInvalidCDS = errors.New("invalid coding sequence")

// TranslateCDS returns the protein of a CDS feature in the form of its qualifier
// /translation. It uses /codon_start, /transl_table, and /transl_except.
//
//   - The first amino acid is M if the first codon is a start codon of the table, the
//     start of the location is exact, and /codon_start is 1.
//   - An amino acid of /transl_except replaces the amino acid of its codon.
//   - The protein has no stop codon at its end. All other stop codons stay as '*'.
//   - Incomplete codons at the end give no amino acid.
//
// The method does not read /translation, /exception, /pseudo, and the key of the
// feature. For a CDS with /exception, such as RNA editing, the protein can differ
// from /translation.
//
// TranslateCDS returns ErrInvalidCDS for a protein record, for a location that
// Extract does not accept, for a qualifier with an invalid value, and for a
// /transl_except that does not name a codon of the feature.
func (r Record) TranslateCDS(f Feature) (sequence.ProteinSequence, error) {
	protein, err := r.translateCDS(f)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidCDS, err)
	}
	return sequence.ProteinSequence(protein), nil
}

func (r Record) translateCDS(f Feature) ([]byte, error) {
	if r.locus().Unit == AminoAcids {
		return nil, errors.New("the record is a protein")
	}
	segments, err := r.appendSegments(nil, f.Location)
	if err != nil {
		return nil, err
	}
	frame, table, err := f.readingFrame()
	if err != nil {
		return nil, err
	}
	translator, err := sequence.NewTranslator(&table)
	if err != nil {
		return nil, err
	}

	bases := []byte(r.join(segments))
	// The letters are DNA letters, also for an mRNA record.
	protein, err := translator.AppendTranslateFrame(nil, bases, sequence.DNA, frame)
	if err != nil {
		return nil, err
	}
	if len(protein) > 0 && frame == 1 && segments[0].firstMark() == Exact {
		codon := sequence.DNASequence(bases[:3]).Transcribe()
		if _, isStart := table.StartCodons[string(codon)]; isStart {
			protein[0] = 'M'
		}
	}
	if protein, err = r.replaceExceptions(protein, f, segments, frame); err != nil {
		return nil, err
	}
	if last := len(protein) - 1; last >= 0 && protein[last] == byte(sequence.Stop) {
		protein = protein[:last]
	}
	return protein, nil
}

// readingFrame returns the values of /codon_start and /transl_table.
func (f Feature) readingFrame() (frame int, table sequence.CodonTable, err error) {
	if frame, err = f.number("codon_start", 1); err != nil {
		return 0, table, err
	}
	if frame < 1 || frame > 3 {
		return 0, table, fmt.Errorf("/codon_start=%d is not 1, 2, or 3", frame)
	}
	id, err := f.number("transl_table", int(sequence.Standard))
	if err != nil {
		return 0, table, err
	}
	if table, err = sequence.GetCodonTable(sequence.TableID(id)); err != nil {
		return 0, table, fmt.Errorf("/transl_table: %w", err)
	}
	return frame, table, nil
}

// number returns the value of a qualifier, or missing if the feature does not have it.
func (f Feature) number(name string, missing int) (int, error) {
	value, ok := f.Value(name)
	if !ok {
		return missing, nil
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("/%s=%s is not a number", name, value)
	}
	return number, nil
}

// codonBases holds the positions of the bases of a codon in increasing order. An
// incomplete codon has noBase in place of the other positions.
type codonBases [3]int

const noBase = -1

func newCodonBases(positions []int) codonBases {
	codon := codonBases{noBase, noBase, noBase}
	copy(codon[:], positions)
	slices.Sort(codon[:])
	return codon
}

// exception is the amino acid of one /transl_except.
type exception struct {
	text      string
	aminoAcid sequence.AminoAcid
	found     bool // the feature has its codon
}

// replaceExceptions changes the amino acids that /transl_except names. A stop codon
// can be incomplete at the end of the feature, because the poly(A) tail of the mRNA
// completes it.
func (r Record) replaceExceptions(protein []byte, f Feature, segments []segment, frame int) ([]byte, error) {
	exceptions := map[codonBases]*exception{}
	for _, text := range f.Values("transl_except") {
		codon, aminoAcid, err := r.parseException(text)
		if err != nil {
			return nil, fmt.Errorf("/transl_except=%s: %w", text, err)
		}
		exceptions[codon] = &exception{text: text, aminoAcid: aminoAcid}
	}
	if len(exceptions) == 0 {
		return protein, nil
	}

	skip, index := frame-1, 0
	var codon []int
	for position := range positions(segments) {
		if skip > 0 {
			skip--
			continue
		}
		if codon = append(codon, position); len(codon) < 3 {
			continue
		}
		if e := exceptions[newCodonBases(codon)]; e != nil {
			protein[index], e.found = byte(e.aminoAcid), true
		}
		codon = codon[:0]
		index++
	}
	if e := exceptions[newCodonBases(codon)]; e != nil && e.aminoAcid == sequence.Stop {
		protein, e.found = append(protein, byte(sequence.Stop)), true
	}
	for _, e := range exceptions {
		if !e.found {
			return nil, fmt.Errorf("/transl_except=%s does not name a codon of the feature", e.text)
		}
	}
	return protein, nil
}

// positions gives the position of each base in the reading order.
func positions(segments []segment) iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, s := range segments {
			for i := range s.end - s.start {
				position := s.start + i
				if s.reverse {
					position = s.end - 1 - i
				}
				if !yield(position) {
					return
				}
			}
		}
	}
}

// parseException reads a text such as (pos:join(5,495..496),aa:Leu).
func (r Record) parseException(text string) (codonBases, sequence.AminoAcid, error) {
	compact := strings.Join(strings.Fields(text), "")
	value, hasStart := strings.CutPrefix(compact, "(pos:")
	value, hasEnd := strings.CutSuffix(value, ")")
	position, name, hasName := strings.Cut(value, ",aa:")
	if !hasStart || !hasEnd || !hasName {
		return codonBases{}, 0, errors.New("the form is not (pos:location,aa:amino_acid)")
	}
	location, err := ParseLocation(position)
	if err != nil {
		return codonBases{}, 0, err
	}
	segments, err := r.appendSegments(nil, location)
	if err != nil {
		return codonBases{}, 0, err
	}
	var bases []int
	for position := range positions(segments) {
		if bases = append(bases, position); len(bases) > 3 {
			return codonBases{}, 0, errors.New("a codon has at most three bases")
		}
	}
	aminoAcid, ok := aminoAcidNames[strings.ToUpper(name)]
	if !ok {
		return codonBases{}, 0, fmt.Errorf("unknown amino acid %q", name)
	}
	return newCodonBases(bases), aminoAcid, nil
}

// aminoAcidNames holds the abbreviations of the INSDC feature table in uppercase.
var aminoAcidNames = map[string]sequence.AminoAcid{
	"ALA": 'A', "ARG": 'R', "ASN": 'N', "ASP": 'D', "CYS": 'C', "GLN": 'Q', "GLU": 'E', "GLY": 'G', "HIS": 'H', "ILE": 'I',
	"LEU": 'L', "LYS": 'K', "MET": 'M', "PHE": 'F', "PRO": 'P', "SER": 'S', "THR": 'T', "TRP": 'W', "TYR": 'Y', "VAL": 'V',
	"SEC": 'U', "PYL": 'O', "ASX": 'B', "GLX": 'Z', "XLE": 'J', "XAA": sequence.Unknown,
	"OTHER": sequence.Unknown, "TERM": sequence.Stop,
}
