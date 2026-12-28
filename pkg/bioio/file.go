package bioio

import (
	"errors"
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"io"
	"os"
)

type Format int

const (
	Fasta Format = iota
	Genbank
)

// ReadFile reads all records of a file and keeps them in memory.
// An error returns no records.
//
// Genbank support is partial. ReadFile reads the ID, the version, the organism,
// the taxonomy, the description, and the sequence. It ignores all other fields,
// such as features and references.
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

// WriteFile creates or truncates a file and writes all records to it.
// For Genbank, it writes only the ID, the description, and the sequence.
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
