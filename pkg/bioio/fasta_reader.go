package bioio

import (
	"bufio"
	"bytes"
	"encoding/binary"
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

// FASTARecord is one FASTA record. A reader keeps the case of the source.
type FASTARecord struct {
	Header   []byte // Complete header text after '>'.
	Sequence []byte // Symbols of all sequence lines. It can be empty.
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
// It removes ASCII whitespace and the digits 0 to 9 from sequence lines, so a
// numbered line such as "1 ACGT ACGT 60" gives ACGTACGT.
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
// ignores the case of ASCII letters. Whitespace and digits in symbols have no
// effect, because no sequence holds them. An empty string stops the validation.
// The default is no validation. Call SetAlphabet before the first Read call.
func (r *FASTAReader) SetAlphabet(symbols string) {
	if symbols == "" {
		r.alphabet = nil
		return
	}
	r.alphabet = new([256]bool)
	for i := 0; i < len(symbols); i++ {
		r.alphabet[symbols[i]] = !isNumbering(symbols[i])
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
	if r.alphabet == nil {
		// One search in the complete sequence is faster than one for each line.
		r.sequence = removeNumbering(r.sequence, 0)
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
			if i := r.appendSymbols(line); i >= 0 {
				r.err = r.symbolError(i)
				return false
			}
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

// appendSymbols appends a sequence line to r.sequence. With an alphabet, it
// removes the ASCII whitespace and the digits inside the line, and it returns
// the index of the first byte of r.sequence outside the alphabet, or -1.
// Without an alphabet, it keeps these bytes, and Read removes them. The line can
// be a part of the spare capacity of r.sequence.
func (r *FASTAReader) appendSymbols(line []byte) int {
	// An alphabet holds no whitespace and no digit, so one check is
	// sufficient for a valid line.
	if r.invalidSymbol(line) < 0 {
		r.sequence = appendText(r.sequence, line)
		return -1
	}

	start := len(r.sequence)
	r.sequence = removeNumbering(appendText(r.sequence, line), start)
	if i := r.invalidSymbol(r.sequence[start:]); i >= 0 {
		return start + i
	}
	return -1
}

// removeNumbering removes the ASCII whitespace and the digits of text[start:].
// It moves the other bytes inside the memory of text.
func removeNumbering(text []byte, start int) []byte {
	first := indexNumbering(text[start:])
	if first < 0 {
		return text
	}
	end := start + first
	for _, b := range text[end:] {
		text[end] = b
		end += int(symbolCount[b])
	}
	return text[:end]
}

// symbolCount is 0 for ASCII whitespace and digits, and 1 for each other byte.
var symbolCount = func() (count [256]uint8) {
	for b := range count {
		if !isNumbering(byte(b)) {
			count[b] = 1
		}
	}
	return count
}()

// indexNumbering returns the index of the first ASCII whitespace byte or digit
// of text, or -1. Such bytes are the line numbers and the block separators of
// numbered sequence lines.
func indexNumbering(text []byte) int {
	i := 0
	for ; i+32 <= len(text); i += 32 {
		p := text[i : i+32 : i+32]
		a, b := binary.LittleEndian.Uint64(p), binary.LittleEndian.Uint64(p[8:])
		c, d := binary.LittleEndian.Uint64(p[16:]), binary.LittleEndian.Uint64(p[24:])
		// Each ASCII letter has the bit 0x40, and no whitespace and no digit has
		// it. One check is therefore sufficient for 32 letters.
		if a&b&c&d&letterBits != letterBits &&
			symbolBits(a)&symbolBits(b)&symbolBits(c)&symbolBits(d) != letterBits {
			break
		}
	}
	for i+8 <= len(text) && symbolBits(binary.LittleEndian.Uint64(text[i:])) == letterBits {
		i += 8
	}
	if n := len(text); n >= 8 && i+8 > n && symbolBits(binary.LittleEndian.Uint64(text[n-8:])) == letterBits {
		return -1 // The last eight bytes include the remaining text.
	}
	for ; i < len(text); i++ {
		if isNumbering(text[i]) {
			return i
		}
	}
	return -1
}

// letterBits is the bit 0x40 of each byte of a word.
const letterBits = 0x4040404040404040

// symbolBits returns the bit 0x40 of each byte of word that has this bit or is
// one of the bytes 0x28 to 0x2F. These bytes include '*', '-', and '.', and
// they include no whitespace and no digit.
func symbolBits(word uint64) uint64 {
	return (word | word<<1&(word<<3)&^(word<<2)) & letterBits
}

func isNumbering(b byte) bool {
	return '0' <= b && b <= '9' || '\t' <= b && b <= '\r' || b == ' '
}

// invalidSymbol returns the index of the first byte of symbols outside the
// alphabet, or -1.
func (r *FASTAReader) invalidSymbol(symbols []byte) int {
	if r.alphabet == nil {
		return -1
	}
	for i, b := range symbols {
		if !r.alphabet[b] {
			return i
		}
	}
	return -1
}

// symbolError describes the byte at index i of the current sequence.
func (r *FASTAReader) symbolError(i int) error {
	symbol, _ := utf8.DecodeRune(r.sequence[i:])
	return &FASTAError{
		Line: r.line,
		ID:   string(FASTARecord{Header: r.header}.ID()),
		Err:  fmt.Errorf("%w at byte %d of the sequence: %+q", ErrInvalidSymbol, i, symbol),
	}
}
