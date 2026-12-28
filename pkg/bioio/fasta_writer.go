package bioio

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
)

// ErrUnwritableRecord is the error for a record that a FASTAReader cannot
// read back from the output.
var ErrUnwritableRecord = errors.New("record has no equal FASTA form")

// FASTAWriter writes FASTA records to a buffer. Call Flush after the last record.
// One goroutine at a time can use a FASTAWriter.
type FASTAWriter struct {
	output *bufio.Writer
	width  int
}

// NewFASTAWriter returns a writer that writes each sequence in one line.
// It does not close w.
func NewFASTAWriter(w io.Writer) *FASTAWriter {
	return &FASTAWriter{output: bufio.NewWriterSize(w, 64*1024)}
}

// SetLineWidth sets the maximum number of bytes in a sequence line.
// Zero, the default, and a negative width write each sequence in one line.
func (w *FASTAWriter) SetLineWidth(width int) {
	w.width = width
}

// Write writes one record. The caller can change the record after the call.
// An empty sequence gives one empty line.
//
// Write returns ErrUnwritableRecord and writes nothing if the header is empty,
// if the header contains a line feed, if the sequence contains ASCII whitespace
// or a digit, or if a sequence line starts with '>' or has other whitespace at
// one end. A FASTAReader does not read such text back without a change.
// Write does not validate other symbols.
func (w *FASTAWriter) Write(record FASTARecord) error {
	if err := w.check(record); err != nil {
		return fmt.Errorf("fasta: record %q: %w", record.ID(), err)
	}

	// A bufio.Writer keeps its first error and returns it from each later call.
	w.output.WriteByte('>')
	w.output.Write(record.Header)
	w.output.WriteByte('\n')
	for rest := record.Sequence; ; {
		var line []byte
		line, rest = w.cut(rest)
		w.output.Write(line)
		err := w.output.WriteByte('\n')
		if len(rest) == 0 {
			return err
		}
	}
}

// Flush writes the buffer to the output and returns the first output error.
func (w *FASTAWriter) Flush() error {
	return w.output.Flush()
}

// cut returns the first output line of a sequence and the remaining text.
func (w *FASTAWriter) cut(sequence []byte) (line, rest []byte) {
	if w.width <= 0 || len(sequence) <= w.width {
		return sequence, nil
	}
	return sequence[:w.width], sequence[w.width:]
}

func (w *FASTAWriter) check(record FASTARecord) error {
	switch {
	case len(bytes.TrimSpace(record.Header)) == 0:
		return fmt.Errorf("%w: %v", ErrUnwritableRecord, ErrEmptyHeader)
	case bytes.IndexByte(record.Header, '\n') >= 0:
		return fmt.Errorf("%w: line feed in the header", ErrUnwritableRecord)
	}
	if i := indexNumbering(record.Sequence); i >= 0 {
		return fmt.Errorf("%w: %q at byte %d of the sequence", ErrUnwritableRecord, record.Sequence[i], i)
	}
	for line, rest := w.cut(record.Sequence); len(line) > 0; line, rest = w.cut(rest) {
		if line[0] == '>' || len(bytes.TrimSpace(line)) != len(line) {
			return fmt.Errorf("%w: a sequence line starts with '>' or has whitespace at one end", ErrUnwritableRecord)
		}
	}
	return nil
}
