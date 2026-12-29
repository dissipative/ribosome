package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/bioio/record"
)

var errOnlyContig = errors.New("no sequence, only CONTIG with the names of other records")

// genbankReader gives a GenBank record the form of a FASTA record.
type genbankReader struct {
	records          *bioio.GenbankReader
	header, sequence []byte // buffers for all records
	previousID       string // the name in LOCUS, as in the errors of a GenbankReader
}

func (r *genbankReader) Read() (bioio.FASTARecord, error) {
	previousLine := r.records.Line()
	next, err := r.records.Read()
	if err != nil {
		return bioio.FASTARecord{}, addPosition(err, previousLine, r.previousID)
	}
	line := r.records.Line()
	r.previousID = next.ID
	r.sequence = append(r.sequence[:0], next.Sequence.String()...)
	if err := checkNucleotides(next, r.sequence); err != nil {
		return bioio.FASTARecord{}, &bioio.GenbankError{Line: line, ID: next.ID, Err: err}
	}
	r.header = appendHeader(r.header[:0], next)
	return bioio.FASTARecord{Header: r.header, Sequence: r.sequence, Line: line}, nil
}

// appendHeader appends the header that NCBI gives the record in a FASTA file: the
// accession number with the version, and the definition.
func appendHeader(dst []byte, r record.Record) []byte {
	switch {
	case r.Accession == "":
		dst = append(dst, r.ID...)
	case r.Version == 0:
		dst = append(dst, r.Accession...)
	default:
		dst = fmt.Appendf(dst, "%s.%d", r.Accession, r.Version)
	}
	if r.Description != "" {
		dst = append(append(dst, ' '), r.Description...)
	}
	return dst
}

// checkNucleotides returns an error for a record that is not complete DNA or RNA.
func checkNucleotides(r record.Record, symbols []byte) error {
	switch {
	case r.Locus.Unit == record.AminoAcids:
		return fmt.Errorf("the unit %s in LOCUS is for a protein, not for DNA or RNA", r.Locus.Unit)
	case len(symbols) == 0:
		return errOnlyContig // A GenbankReader accepts no other record without a sequence.
	}
	for i, symbol := range symbols {
		if !isNucleotide[symbol] {
			return fmt.Errorf("%w at byte %d of the sequence: %q", bioio.ErrInvalidSymbol, i, symbol)
		}
	}
	if contains(symbols, 'T', 't') && contains(symbols, 'U', 'u') {
		return errMixedBases
	}
	return nil
}

// isNucleotide holds the uppercase symbols of alphabet, because a GenBank record
// has an uppercase sequence.
var isNucleotide = func() (table [256]bool) {
	for i := range table {
		table[i] = strings.IndexByte(alphabet, byte(i)) >= 0
	}
	return table
}()
