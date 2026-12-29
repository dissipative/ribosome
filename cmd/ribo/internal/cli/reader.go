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

// alphabet holds the IUPAC nucleotide symbols of DNA and RNA.
const alphabet = bioio.DNAAlphabet + "U"

// Reader reads the records of a DNA or RNA file. Its memory depends on the
// longest record. For each format, a record has the form of a FASTA record: the
// header, the ID, the sequence, and the line in the input.
type Reader interface {
	// Read returns the next record, and io.EOF after the last record. The record is
	// valid until the next call. An error of the source gives the position of the
	// previous record, and an error for malformed input has its own position. The
	// caller must not call Read after an error.
	Read() (bioio.FASTARecord, error)
}

// NewReader returns a reader that accepts the IUPAC nucleotide symbols. For Auto,
// it reads the start of r to find the format.
func NewReader(r io.Reader, format Format) Reader {
	if format == Auto {
		r, format = detect(r)
	}
	if format == GenBank {
		return &genbankReader{records: bioio.NewGenbankReader(r)}
	}
	fasta := bioio.NewFASTAReader(r)
	fasta.SetAlphabet(alphabet)
	return &fastaReader{records: fasta}
}

type fastaReader struct {
	records        *bioio.FASTAReader
	previousHeader []byte // a copy, because the next call changes the record
	previousLine   int
}

func (r *fastaReader) Read() (bioio.FASTARecord, error) {
	record, err := r.records.Read()
	if err != nil {
		previous := bioio.FASTARecord{Header: r.previousHeader}
		return record, addPosition(err, r.previousLine, string(previous.ID()))
	}
	r.previousHeader, r.previousLine = append(r.previousHeader[:0], record.Header...), record.Line
	return record, nil
}

// addPosition adds the line and the ID of the previous record to an error of the
// source. The line is 0 if there is no previous record.
func addPosition(err error, line int, id string) error {
	var fasta *bioio.FASTAError
	var genbank *bioio.GenbankError
	if err == io.EOF || line == 0 || errors.As(err, &fasta) || errors.As(err, &genbank) {
		return err
	}
	return fmt.Errorf("read after line %d, record %q: %w", line, id, err)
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
