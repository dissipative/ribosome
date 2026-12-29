package bioio

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// TestWriteFileOutput compares the file with the output of the old writer,
// which used one Fprintf call for each record.
func TestWriteFileOutput(t *testing.T) {
	records := []record.Record{
		{ID: "a first record", Sequence: record.NewSequence(strings.Repeat("acgtn", 40_000))},
		{ID: "empty", Sequence: record.NewSequence("")},
		{ID: " b", Sequence: record.NewSequence("MF*-X")},
	}
	var want bytes.Buffer
	for _, r := range records {
		fmt.Fprintf(&want, ">%s\n%s\n", r.ID, r.Sequence)
	}

	path := filepath.Join(t.TempDir(), "output.fas")
	if err := WriteFile(path, Fasta, records); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want.Bytes()) {
		t.Fatalf("%d bytes, %v, want %d bytes of the old writer", len(got), err, want.Len())
	}

	again, err := ReadFile(path, Fasta)
	if err != nil || len(again) != len(records) {
		t.Fatalf("%d records, %v", len(again), err)
	}
	for i := range records {
		if again[i].ID != records[i].ID || again[i].Sequence.String() != records[i].Sequence.String() {
			t.Errorf("record %d is different after a write and read cycle", i)
		}
	}
}

func TestWriteFileGenbank(t *testing.T) {
	complete := completeRecord()
	complete.Locus.Length = len(complete.Sequence.String())
	records := []record.Record{complete, {ID: "b", Sequence: record.NewSequence("MF")}, complete}
	path := filepath.Join(t.TempDir(), "output.gb")
	if err := WriteFile(path, Genbank, records); err != nil {
		t.Fatal(err)
	}
	if again, err := ReadFile(path, Genbank); err != nil || !reflect.DeepEqual(again, records) {
		t.Errorf("got %+v and error %v, want %+v", again, err, records)
	}
}

func TestWriteFileErrors(t *testing.T) {
	sequence := record.NewSequence("ACGT")
	for _, tc := range []struct {
		name   string
		path   string
		format Format
		record record.Record
		cause  error
	}{
		{"missing directory", "missing/output.fas", Fasta, record.Record{ID: "a", Sequence: sequence}, os.ErrNotExist},
		{"unknown format", "output.txt", Format(9), record.Record{ID: "a", Sequence: sequence}, nil},
		{"nil sequence", "output.fas", Fasta, record.Record{ID: "a"}, nil},
		{"digit in the sequence", "output.fas", Fasta, record.Record{ID: "a", Sequence: record.NewSequence("1 ACGT")}, ErrUnwritableRecord},
		{"empty ID", "output.fas", Fasta, record.Record{Sequence: sequence}, ErrUnwritableRecord},
		{"space in the ID of a GenBank record", "output.gb", Genbank, record.Record{ID: "a b", Sequence: sequence}, ErrUnwritableRecord},
		{"GenBank record without a sequence", "output.gb", Genbank, record.Record{ID: "a"}, ErrUnwritableRecord},
		{"line feed in the ID", "output.fas", Fasta, record.Record{ID: "a\n>b", Sequence: sequence}, ErrUnwritableRecord},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := WriteFile(filepath.Join(t.TempDir(), tc.path), tc.format, []record.Record{tc.record})
			if err == nil || tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("error %v, want %v", err, tc.cause)
			}
		})
	}
}

// failingFile fails in Write, in Close, or in both.
type failingFile struct {
	writeErr, closeErr error
	closed             bool
}

func (f *failingFile) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return len(p), nil
}

func (f *failingFile) Close() error {
	f.closed = true
	return f.closeErr
}

func TestWriteFileCloseError(t *testing.T) {
	writeErr, closeErr := errors.New("write failure"), errors.New("close failure")
	records := []record.Record{{ID: "a", Sequence: record.NewSequence("ACGT")}}
	for _, tc := range []struct {
		name string
		file failingFile
		want error
	}{
		{"no error", failingFile{}, nil},
		{"close error", failingFile{closeErr: closeErr}, closeErr},
		{"write error", failingFile{writeErr: writeErr}, writeErr},
		{"both errors", failingFile{writeErr: writeErr, closeErr: closeErr}, writeErr},
	} {
		for name, format := range map[string]Format{"FASTA": Fasta, "GenBank": Genbank} {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				file := tc.file
				if err := writeAndClose(&file, format, records); err != tc.want {
					t.Fatalf("error %v, want %v", err, tc.want)
				}
				if !file.closed {
					t.Fatal("the file is open")
				}
			})
		}
	}
}

func TestReadFileErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.fas")
	if err := os.WriteFile(path, []byte("ACGT\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if records, err := ReadFile(path, Fasta); records != nil || !errors.Is(err, ErrMissingHeader) {
		t.Errorf("malformed input: %v, %v", records, err)
	}
	if _, err := ReadFile(path, Format(9)); err == nil {
		t.Error("no error for an unknown format")
	}
	if _, err := ReadFile(path+".missing", Fasta); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing file: %v", err)
	}
}
