package bioio

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// Errors for malformed GenBank input. A GenbankReader returns them in a
// *GenbankError. It also uses ErrInvalidSymbol.
var (
	ErrMissingLocus     = errors.New("no LOCUS line in the input")
	ErrMissingLocusName = errors.New("LOCUS without a name")
	ErrUnexpectedLocus  = errors.New(`LOCUS before the end line "//"`)
	ErrMissingEnd       = errors.New(`no end line "//"`)
	ErrOutsideRecord    = errors.New("outside a record")
	ErrInvalidVersion   = errors.New("invalid version number")
	ErrInvalidFeature   = errors.New("invalid feature table")
	ErrMissingSequence  = errors.New("no sequence")
)

// GenbankError gives the position of malformed GenBank input.
type GenbankError struct {
	Line int    // Line number in the input. The first line is line 1.
	ID   string // ID of the record that holds the line, or "" for an error outside a record.
	Err  error  // The cause. It wraps one of the errors for malformed input.
}

func (e *GenbankError) Error() string {
	if e.ID == "" {
		return fmt.Sprintf("genbank: line %d: %v", e.Line, e.Err)
	}
	return fmt.Sprintf("genbank: line %d: record %q: %v", e.Line, e.ID, e.Err)
}

func (e *GenbankError) Unwrap() error {
	return e.Err
}

// GenbankReader reads the records of a GenBank flat file, one record at a time.
// Its memory depends on the longest record, not on the size of the input.
// One goroutine at a time can use a GenbankReader.
type GenbankReader struct {
	input   *bufio.Reader
	line    int   // number of the last line that the reader read
	start   int   // number of the LOCUS line of the last record
	hasText bool  // the input has a line that is not blank
	found   bool  // the input has a LOCUS line
	err     error // the result of each later Read call if it is not nil
}

// NewGenbankReader returns a reader for the records of r. The caller closes r.
func NewGenbankReader(r io.Reader) *GenbankReader {
	return &GenbankReader{input: bufio.NewReader(r)}
}

// Read returns the next record, and io.EOF after the last record. The caller owns
// the record, and later calls do not change it.
//
// Malformed input gives a *GenbankError. An error of the source returns without a
// change. Each error is final.
func (r *GenbankReader) Read() (record.Record, error) {
	if r.err != nil {
		return record.Record{}, r.err
	}
	result, err := r.readRecord()
	if err != nil {
		r.err = err
		return record.Record{}, err
	}
	return *result, nil
}

// Line returns the number of the LOCUS line of the last record that Read returned.
// The first line of the input is line 1. Before the first record, it returns 0.
func (r *GenbankReader) Line() int {
	return r.start
}

func (r *GenbankReader) readRecord() (*record.Record, error) {
	parser := genbankParser{}
	for {
		line, err := r.input.ReadString('\n') // has no limit for the line length
		if err != nil && err != io.EOF {
			return nil, err
		}
		if line != "" {
			r.line++
			done, malformed := parser.parseLine(r.line, line)
			r.hasText = r.hasText || parser.hasText
			r.found = r.found || parser.current != nil
			if malformed != nil {
				return nil, parser.addID(malformed)
			}
			if done {
				r.start = parser.start
				return parser.current, nil
			}
		}
		if err == io.EOF {
			return nil, r.endInput(&parser)
		}
	}
}

// endInput returns io.EOF if the input is complete.
func (r *GenbankReader) endInput(parser *genbankParser) error {
	if parser.current != nil {
		if malformed := parser.endField(); malformed != nil {
			return parser.addID(malformed)
		}
		return parser.addID(&GenbankError{Line: r.line, Err: ErrMissingEnd})
	}
	if r.hasText && !r.found {
		return &GenbankError{Line: r.line, Err: ErrMissingLocus}
	}
	return io.EOF
}

// readGenbank reads all records. An error returns no records.
func readGenbank(input io.Reader) ([]record.Record, error) {
	reader := NewGenbankReader(input)
	var records []record.Record
	for {
		next, err := reader.Read()
		if err == io.EOF {
			return records, nil
		}
		if err != nil {
			return nil, err
		}
		records = append(records, next)
	}
}
