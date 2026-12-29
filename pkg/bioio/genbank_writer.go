package bioio

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// GenbankWriter writes GenBank records to a buffer. Call Flush after the last
// record. One goroutine at a time can use a GenbankWriter.
type GenbankWriter struct {
	output *bufio.Writer
}

// NewGenbankWriter returns a writer for GenBank flat files. It does not close w.
func NewGenbankWriter(w io.Writer) *GenbankWriter {
	return &GenbankWriter{output: bufio.NewWriterSize(w, 64*1024)}
}

// Write writes one record with all its fields. A GenbankReader reads an equal
// record from the output, with one exception: Locus.Length is then the length of
// the sequence. For a record without a sequence, Write writes the stated length.
//
// Write returns ErrUnwritableRecord and writes nothing if a GenbankReader cannot
// read the same record back. Examples are an ID with a space, a line feed in the
// title of a reference, a qualifier name with an equals sign, and a record without
// a sequence and without Contig. The error text names the field.
func (w *GenbankWriter) Write(r record.Record) error {
	head, err := formatGenbank(r)
	if err != nil {
		return fmt.Errorf("genbank: record %q: %w: %w", r.ID, ErrUnwritableRecord, err)
	}
	// A bufio.Writer keeps its first error and returns it from each later call.
	w.output.WriteString(head)
	w.writeSequence(r.Sequence.String())
	_, err = w.output.WriteString("//\n")
	return err
}

// Flush writes the buffer to the output and returns the first output error.
func (w *GenbankWriter) Flush() error {
	return w.output.Flush()
}

// writeSequence writes 60 lowercase symbols in a line, in groups of ten.
func (w *GenbankWriter) writeSequence(symbols string) {
	const lineLength, groupLength = 60, 10
	for start := 0; start < len(symbols); start += lineLength {
		fmt.Fprintf(w.output, "%9d", start+1)
		line := strings.ToLower(symbols[start:min(start+lineLength, len(symbols))])
		for ; line != ""; line = line[min(groupLength, len(line)):] {
			w.output.WriteByte(' ')
			w.output.WriteString(line[:min(groupLength, len(line))])
		}
		w.output.WriteByte('\n')
	}
}

// formatGenbank returns the text of a record before its sequence. It returns an
// error if a GenbankReader does not read an equal record from the output.
func formatGenbank(r record.Record) (string, error) {
	metadata := record.Metadata{} // a copy, because the record of the caller must not change
	if r.Metadata != nil {
		metadata = *r.Metadata
	}
	r.Metadata = &metadata
	if err := checkGenbankSequence(r); err != nil {
		return "", err
	}
	if length := len(r.Sequence.String()); length > 0 && metadata.Locus.Unit != "" {
		metadata.Locus.Length = length
	}
	head := genbankHead(r)

	// The parser of the reader is the only complete list of its rules.
	parser := genbankParser{}
	number := 0
	for line := range strings.Lines(head) {
		number++
		if strings.HasPrefix(line, "//") {
			return "", errors.New(`a field has a line that starts with "//"`)
		}
		if _, err := parser.parseLine(number, line); err != nil {
			return "", err.Err
		}
	}
	if err := parser.endField(); err != nil {
		return "", err.Err
	}
	r.Sequence = nil // The text does not hold it.
	if path, equal := compareValues(reflect.ValueOf(r), reflect.ValueOf(*parser.current)); !equal {
		return "", fmt.Errorf("a reader returns another value of %s", strings.TrimPrefix(path, "."))
	}
	return head, nil
}

func checkGenbankSequence(r record.Record) error {
	if r.Sequence == nil {
		return errors.New("the sequence is nil")
	}
	symbols := r.Sequence.String()
	if symbols == "" && r.Metadata.Contig == "" {
		return errors.New("no sequence and no Contig")
	}
	for i := 0; i < len(symbols); i++ {
		if b := symbols[i]; (b < 'A' || b > 'Z') && b != '-' && b != '*' {
			return fmt.Errorf("%q at byte %d of the sequence", b, i)
		}
	}
	return nil
}

// compareValues reports whether two parts of a record are equal. If not, path is
// the first different field, for example .Metadata.Features[2].Key. An empty slice is
// equal to nil.
func compareValues(a, b reflect.Value) (path string, equal bool) {
	switch a.Kind() {
	case reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			return "", a.IsNil() == b.IsNil()
		}
		return compareValues(a.Elem(), b.Elem())
	case reflect.Struct:
		for i := range a.NumField() {
			if path, equal := compareValues(a.Field(i), b.Field(i)); !equal {
				return "." + a.Type().Field(i).Name + path, false
			}
		}
		return "", true
	case reflect.Slice:
		for i := range min(a.Len(), b.Len()) {
			if path, equal := compareValues(a.Index(i), b.Index(i)); !equal {
				return fmt.Sprintf("[%d]%s", i, path), false
			}
		}
		return "", a.Len() == b.Len()
	default:
		return "", a.Equal(b)
	}
}

func writeGenbank(writer io.Writer, records []record.Record) error {
	genbank := NewGenbankWriter(writer)
	for _, r := range records {
		if err := genbank.Write(r); err != nil {
			return err
		}
	}
	return genbank.Flush()
}
