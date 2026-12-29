package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
)

// TestReaderAlphabet reads a record with each byte that is not whitespace, a
// digit, or a header mark.
func TestReaderAlphabet(t *testing.T) {
	const valid = "ACGTURYSWKMBDHVN-acgturyswkmbdhvn"
	for symbol := range 256 {
		text := string([]byte{'A', byte(symbol), 'A'})
		if strings.ContainsAny(text, " \t\n\v\f\r0123456789>") {
			continue
		}
		record, err := NewReader(strings.NewReader(">a\n"+text+"\n"), Auto).Read()
		if want := strings.IndexByte(valid, byte(symbol)) >= 0; want != (err == nil) || want != (string(record.Sequence) == text) {
			t.Errorf("symbol %q: got %q and error %v", byte(symbol), record.Sequence, err)
		}
		if err != nil && !errors.Is(err, bioio.ErrInvalidSymbol) {
			t.Errorf("symbol %q: got error %v", byte(symbol), err)
		}
	}
}

func TestMolecule(t *testing.T) {
	for _, tc := range []struct {
		text  string
		want  sequence.Molecule
		mixed bool
	}{
		{"", sequence.DNA, false}, {"ACGN-", sequence.DNA, false}, {"ACGT", sequence.DNA, false}, {"acgt", sequence.DNA, false},
		{"ACGU", sequence.RNA, false}, {"acgu", sequence.RNA, false},
		{"TU", 0, true}, {"tu", 0, true}, {"Tu", 0, true}, {"tU", 0, true},
	} {
		got, err := Molecule(bioio.FASTARecord{Header: []byte("a b"), Sequence: []byte(tc.text), Line: 3})
		if got != tc.want || (err != nil) != tc.mixed {
			t.Errorf("%q: got %v and error %v", tc.text, got, err)
		}
		if tc.mixed && err.Error() != `fasta: line 3: record "a": the sequence contains both T and U` {
			t.Errorf("%q: got error %v", tc.text, err)
		}
	}
}
