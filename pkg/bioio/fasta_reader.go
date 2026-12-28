package bioio

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

// Alphabets for FASTAReader.SetAlphabet. They hold the symbols that the
// constructors NewDNASequence and NewRNASequence accept.
const (
	DNAAlphabet = "ACGTRYSWKMBDHVN-"
	RNAAlphabet = "ACGURYSWKMBDHVN-"
)

// Errors for malformed FASTA input. A FASTAReader returns them in a *FASTAError.
var (
	ErrMissingHeader = errors.New("text before the first header")
	ErrEmptyHeader   = errors.New("empty header")
	ErrInvalidSymbol = errors.New("invalid symbol")
)

// FASTAError gives the position of malformed FASTA input.
type FASTAError struct {
	Line int    // Line number in the input. The first line is line 1.
	ID   string // ID of the record that holds the line, or "" for an error outside a record.
	Err  error  // The cause. It wraps one of the errors for malformed input.
}

func (e *FASTAError) Error() string {
	if e.ID == "" {
		return fmt.Sprintf("fasta: line %d: %v", e.Line, e.Err)
	}
	return fmt.Sprintf("fasta: line %d: record %q: %v", e.Line, e.ID, e.Err)
}

func (e *FASTAError) Unwrap() error {
	return e.Err
}

// FASTARecord is one FASTA record with the symbols and the case of its source.
type FASTARecord struct {
	Header   []byte // Complete header text after '>'.
	Sequence []byte // All sequence lines without line breaks. It can be empty.
	Line     int    // Line number of the header in the input. A writer ignores it.
}

// ID returns the first word of the header. A space or a tab ends the word.
// The result is a part of Header.
func (r FASTARecord) ID() []byte {
	id := bytes.TrimLeft(r.Header, " \t")
	if end := bytes.IndexAny(id, " \t"); end >= 0 {
		id = id[:end]
	}
	return id
}

// Copy returns a record with its own memory.
func (r FASTARecord) Copy() FASTARecord {
	r.Header = append([]byte(nil), r.Header...)
	r.Sequence = append([]byte(nil), r.Sequence...)
	return r
}

// FASTAReader reads FASTA input one record at a time.
// Its memory depends on the longest record, not on the size of the input.
// One goroutine at a time can use a FASTAReader.
type FASTAReader struct {
	input    *bufio.Reader
	alphabet *[256]bool // nil accepts every byte
	line     int        // number of the last line that the reader read
	started  bool       // the reader read the first header or the first error
	err      error      // the result of the next Read call if it is not nil

	header, sequence []byte // the current record
	next             []byte // the header after the current record
	nextLine         int
}

// NewFASTAReader returns a reader for the records of r. It does not close r.
// It can read more bytes from r than the records that it returned.
func NewFASTAReader(r io.Reader) *FASTAReader {
	return newFASTAReaderSize(r, 64*1024)
}

func newFASTAReaderSize(r io.Reader, size int) *FASTAReader {
	return &FASTAReader{input: bufio.NewReaderSize(r, size)}
}

// SetAlphabet starts the validation of sequence symbols. Read then returns
// ErrInvalidSymbol for each byte that symbols does not contain. The validation
// ignores the case of ASCII letters. An empty string stops the validation.
// The default is no validation. Call SetAlphabet before the first Read call.
func (r *FASTAReader) SetAlphabet(symbols string) {
	if symbols == "" {
		r.alphabet = nil
		return
	}
	r.alphabet = new([256]bool)
	for i := 0; i < len(symbols); i++ {
		r.alphabet[symbols[i]] = true
		if lower := symbols[i] | 0x20; 'a' <= lower && lower <= 'z' {
			r.alphabet[lower] = true
			r.alphabet[lower-('a'-'A')] = true
		}
	}
}

// Read returns the next record. It returns io.EOF after the last record.
//
// The slices of the record are valid until the next Read call, because the
// reader uses their memory again. Use FASTARecord.Copy to keep a record.
//
// Read returns a *FASTAError for malformed input, and an error of the source
// without a change. An error is final: each later call returns the same error.
func (r *FASTAReader) Read() (FASTARecord, error) {
	if !r.started {
		r.scan()
		r.started = true
	}
	if r.err != nil {
		return FASTARecord{}, r.err
	}

	r.header, r.next = r.next, r.header
	r.sequence = r.sequence[:0]
	line := r.nextLine
	if !r.scan() {
		return FASTARecord{}, r.err
	}
	return FASTARecord{Header: r.header, Sequence: r.sequence, Line: line}, nil
}

// scan reads the sequence lines of the current record and the header after it.
// It reports whether the current record is complete, and sets r.err if no
// record can follow. Before the first record, scan reads only the first header.
func (r *FASTAReader) scan() (complete bool) {
	for {
		line, err := r.readLine()
		if err != nil && err != io.EOF {
			r.err = err
			return false
		}

		switch {
		case len(line) == 0:
		case line[0] == '>':
			if len(line) == 1 {
				r.err = &FASTAError{Line: r.line, Err: ErrEmptyHeader}
				return true
			}
			r.next = append(r.next[:0], line[1:]...)
			r.nextLine = r.line
			return true
		case !r.started:
			r.err = &FASTAError{Line: r.line, Err: ErrMissingHeader}
			return false
		default:
			if i := r.invalidSymbol(line); i >= 0 {
				r.err = r.symbolError(line, i)
				return false
			}
			r.sequence = appendText(r.sequence, line)
		}

		if err == io.EOF {
			r.err = io.EOF
			return true
		}
	}
}

// readLine returns the next line without its line break and without the
// whitespace around it. A line can come with io.EOF. The line is valid until
// the next change of r.sequence or r.input.
func (r *FASTAReader) readLine() ([]byte, error) {
	line, err := r.input.ReadSlice('\n')
	if err == bufio.ErrBufferFull && !r.started {
		// Do not collect a long line that is not a header. It can be the
		// complete input, for example a file in another format.
		if start := bytes.TrimSpace(line); len(start) > 0 && start[0] != '>' {
			r.line++
			return start, nil
		}
	}
	if err == bufio.ErrBufferFull {
		// Collect a long line after the current sequence. The text of a
		// sequence line is then in its final position.
		long := r.sequence
		for err == bufio.ErrBufferFull {
			long = appendText(long, line)
			line, err = r.input.ReadSlice('\n')
		}
		long = appendText(long, line)
		line = long[len(r.sequence):]
		r.sequence = long[:len(r.sequence)]
	}
	r.line++
	return bytes.TrimSpace(line), err
}

// appendText is append with a double capacity for each growth. The append
// function adds 25 percent to a large slice, and it then copies a long
// sequence more often.
func appendText(dst, text []byte) []byte {
	if n := len(dst) + len(text); n > cap(dst) {
		grown := make([]byte, len(dst), 2*n)
		copy(grown, dst)
		dst = grown
	}
	return append(dst, text...)
}

// invalidSymbol returns the index of the first byte of line outside the
// alphabet, or -1.
func (r *FASTAReader) invalidSymbol(line []byte) int {
	if r.alphabet == nil {
		return -1
	}
	for i, b := range line {
		if !r.alphabet[b] {
			return i
		}
	}
	return -1
}

func (r *FASTAReader) symbolError(line []byte, i int) error {
	symbol, _ := utf8.DecodeRune(line[i:])
	return &FASTAError{
		Line: r.line,
		ID:   string(FASTARecord{Header: r.header}.ID()),
		Err:  fmt.Errorf("%w at byte %d of the sequence: %+q", ErrInvalidSymbol, len(r.sequence)+i, symbol),
	}
}
