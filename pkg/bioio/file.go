package bioio

import (
	"errors"
	"io"
	"os"
	"slices"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// ErrUnwritableRecord is the error of a FASTAWriter or a GenbankWriter for a record
// that a reader cannot read back from the output without a change.
var ErrUnwritableRecord = errors.New("record has no equal form in the file format")

// Format is the format of a sequence file.
type Format int

const (
	Fasta Format = iota
	Genbank
)

// ReadFile reads all records of a file and keeps them in memory.
// An error returns no records.
//
// Use FASTAReader or GenbankReader to read one record at a time.
func ReadFile(filename string, format Format) ([]record.Record, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	switch format {
	case Fasta:
		return ReadFASTAStream(file)
	case Genbank:
		return readGenbank(file)
	default:
		return nil, errors.New("unknown file format")
	}
}

// readRecords returns the records of read, up to io.EOF. An error returns no records.
//
// The number of records is known only at the end. readRecords collects the records in
// blocks, and then it makes the array of the result one time. A single array that
// grows would copy all earlier records each time that it is full.
func readRecords(read func() (record.Record, error)) ([]record.Record, error) {
	const firstBlock, maxBlock = 16, 1024
	var blocks [][]record.Record
	block := make([]record.Record, 0, firstBlock)
	for {
		next, err := read()
		if err == io.EOF {
			return slices.Concat(append(blocks, block)...), nil
		}
		if err != nil {
			return nil, err
		}
		if len(block) == cap(block) {
			blocks = append(blocks, block)
			block = make([]record.Record, 0, min(2*cap(block), maxBlock))
		}
		block = append(block, next)
	}
}

// WriteFile creates or truncates a file and writes all records to it.
// For Genbank, it writes all fields, as a GenbankWriter does. It returns
// ErrUnwritableRecord for a record that ReadFile cannot read back.
// It returns the first write error, or the error of the file close.
// After an error, the content of the file is not complete.
func WriteFile(filename string, format Format, sequences []record.Record) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	return writeAndClose(file, format, sequences)
}

func writeAndClose(file io.WriteCloser, format Format, sequences []record.Record) error {
	err := writeRecords(file, format, sequences)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	return err
}

func writeRecords(writer io.Writer, format Format, sequences []record.Record) error {
	switch format {
	case Fasta:
		return writeFASTA(writer, sequences)
	case Genbank:
		return writeGenbank(writer, sequences)
	default:
		return errors.New("unknown file format")
	}
}
