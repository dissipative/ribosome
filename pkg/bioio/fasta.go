package bioio

import (
	"fmt"
	"io"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// ReadFASTAStream reads all records of reader and keeps them in memory.
// The ID of a record is its complete header, and the letters of the sequence
// are uppercase. An error returns no records.
// Use a FASTAReader to read one record at a time.
func ReadFASTAStream(reader io.Reader) ([]record.Record, error) {
	fasta := NewFASTAReader(reader)
	return readRecords(func() (record.Record, error) {
		rec, err := fasta.Read()
		if err != nil {
			return record.Record{}, err
		}
		return record.Record{
			ID:       string(rec.Header),
			Sequence: record.NewSequence(string(rec.Sequence)),
		}, nil
	})
}

func writeFASTA(writer io.Writer, sequences []record.Record) error {
	fasta := NewFASTAWriter(writer)
	for i, seq := range sequences {
		if seq.Sequence == nil {
			return fmt.Errorf("fasta: record %d (%q) has no sequence", i+1, seq.ID)
		}
		err := fasta.Write(FASTARecord{Header: []byte(seq.ID), Sequence: []byte(seq.Sequence.String())})
		if err != nil {
			return err
		}
	}
	return fasta.Flush()
}
