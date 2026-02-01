package bioio

import (
	"errors"
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"os"
)

type Format int

const (
	Fasta Format = iota
	Genbank
)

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

func WriteFile(filename string, format Format, sequences []record.Record) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	switch format {
	case Fasta:
		return writeFASTA(file, sequences)
	case Genbank:
		return writeGenbank(file, sequences)
	default:
		return errors.New("unknown file format")
	}
}
