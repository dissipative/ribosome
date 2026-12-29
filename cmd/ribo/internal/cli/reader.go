package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
)

var errMixedBases = errors.New("the sequence contains both T and U")

// Reader reads the records of a DNA or RNA file. Its memory depends on the
// longest record.
type Reader struct {
	fasta          *bioio.FASTAReader
	previousHeader []byte // a copy, because the next call changes the record
	previousLine   int
}

// NewReader returns a reader that accepts the IUPAC nucleotide symbols.
func NewReader(r io.Reader) *Reader {
	fasta := bioio.NewFASTAReader(r)
	fasta.SetAlphabet(bioio.DNAAlphabet + "U")
	return &Reader{fasta: fasta}
}

// Read returns the next record, and io.EOF after the last record. The record is
// valid until the next call. An error of the source gives the position of the
// previous record, and an error for malformed input has its own position.
func (r *Reader) Read() (bioio.FASTARecord, error) {
	record, err := r.fasta.Read()
	if err != nil {
		return record, r.addPosition(err)
	}
	r.previousHeader, r.previousLine = append(r.previousHeader[:0], record.Header...), record.Line
	return record, nil
}

func (r *Reader) addPosition(err error) error {
	var malformed *bioio.FASTAError
	if err == io.EOF || r.previousLine == 0 || errors.As(err, &malformed) {
		return err
	}
	previous := bioio.FASTARecord{Header: r.previousHeader}
	return fmt.Errorf("read after line %d, record %q: %w", r.previousLine, previous.ID(), err)
}

// Molecule returns RNA for a record with U, and DNA for each other record. A
// record without T and U gives the same results as DNA and as RNA. A record with
// both bases is an error.
func Molecule(record bioio.FASTARecord) (sequence.Molecule, error) {
	if !contains(record.Sequence, 'U', 'u') {
		return sequence.DNA, nil
	}
	if contains(record.Sequence, 'T', 't') {
		return 0, &bioio.FASTAError{Line: record.Line, ID: string(record.ID()), Err: errMixedBases}
	}
	return sequence.RNA, nil
}

func contains(symbols []byte, upper, lower byte) bool {
	return bytes.IndexByte(symbols, upper) >= 0 || bytes.IndexByte(symbols, lower) >= 0
}
