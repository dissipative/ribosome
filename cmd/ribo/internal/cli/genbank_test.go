package cli

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/dissipative/ribosome/pkg/bioio"
)

const origin = "ORIGIN\n        1 acgtn acgt-\n//\n"

// TestGenBankRecord checks the header, the ID, the sequence, and the line.
func TestGenBankRecord(t *testing.T) {
	for _, tc := range []struct{ name, fields, header, id string }{
		{"accession, version, and definition", "DEFINITION  Homo sapiens gene,\n            complete cds.\nACCESSION   AB1 AB2\nVERSION     AB1.7\n", "AB1.7 Homo sapiens gene, complete cds.", "AB1.7"},
		{"no definition", "ACCESSION   AB1\nVERSION     AB1.7\n", "AB1.7", "AB1.7"},
		{"no version", "DEFINITION  text\nACCESSION   AB1\n", "AB1 text", "AB1"},
		{"no accession", "DEFINITION  text\n", "NAME text", "NAME"},
		{"version without an accession", "DEFINITION  text\nVERSION     AB1.7\n", "NAME text", "NAME"},
		{"placeholder for the accession", "DEFINITION  text\nACCESSION   .\nVERSION     .\n", "NAME text", "NAME"},
		{"region", "DEFINITION  text\nACCESSION   AB1 REGION: 5..8\nVERSION     AB1.7\n", "AB1.7 text", "AB1.7"},
	} {
		input := "\nLOCUS       NAME 10 bp mRNA\n" + tc.fields + origin
		reader := NewReader(strings.NewReader(input+input), Auto)
		for i := range 2 {
			record, err := reader.Read()
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			line := 2 + i*strings.Count(input, "\n")
			if string(record.Header) != tc.header || string(record.ID()) != tc.id || string(record.Sequence) != "ACGTNACGT-" || record.Line != line {
				t.Errorf("%s: got %q with the ID %q, %q, and line %d, want line %d", tc.name, record.Header, record.ID(), record.Sequence, record.Line, line)
			}
		}
		if _, err := reader.Read(); err != io.EOF {
			t.Errorf("%s: got error %v after the last record", tc.name, err)
		}
	}
}

// TestGenBankAlphabet reads a record with each letter and each other symbol that a
// GenbankReader accepts.
func TestGenBankAlphabet(t *testing.T) {
	const valid = "ACGTURYSWKMBDHVN-acgturyswkmbdhvn"
	for symbol := range 128 {
		text := string([]byte{'a', byte(symbol), 'a'})
		letter := 'a' <= symbol|0x20 && symbol|0x20 <= 'z'
		if !letter && symbol != '-' && symbol != '*' {
			continue
		}
		record, err := NewReader(strings.NewReader("LOCUS A\nORIGIN\n1 "+text+"\n//\n"), GenBank).Read()
		if strings.Contains(valid, string(rune(symbol))) {
			if err != nil || string(record.Sequence) != strings.ToUpper(text) {
				t.Errorf("symbol %q: got %q and error %v", byte(symbol), record.Sequence, err)
			}
		} else if !errors.Is(err, bioio.ErrInvalidSymbol) {
			t.Errorf("symbol %q: got error %v", byte(symbol), err)
		}
	}
}

func TestGenBankErrors(t *testing.T) {
	const valid = "LOCUS       A 9 bp\nACCESSION   AB1\nORIGIN\n        1 acgt\n//\n" // five lines
	cause := errors.New("lost connection")
	for _, tc := range []struct {
		name, input string
		source      error
		want        string
	}{
		{"protein", valid + "\nLOCUS       B 9 aa\nORIGIN\n        1 mac\n//\n", nil, `genbank: line 7: record "B": the unit aa in LOCUS is for a protein, not for DNA or RNA`},
		{"protein with nucleotide letters", valid + "LOCUS       B 9 aa\nORIGIN\n        1 acgt\n//\n", nil, `genbank: line 6: record "B": the unit aa in LOCUS is for a protein, not for DNA or RNA`},
		{"CONTIG without a sequence", valid + "LOCUS       B 9 bp\nCONTIG      join(X1.1:1..9)\n//\n", nil, `genbank: line 6: record "B": no sequence, only CONTIG with the names of other records`},
		{"symbol", valid + "LOCUS       B 9 bp\nACCESSION   AB2\nORIGIN\n        1 acgt\n        5 acel\n//\n", nil, `genbank: line 6: record "B": invalid symbol at byte 6 of the sequence: 'E'`},
		{"T and U", valid + "LOCUS       B 9 bp\nORIGIN\n        1 acgtu\n//\n", nil, `genbank: line 6: record "B": the sequence contains both T and U`},
		{"no sequence", valid + "LOCUS       B 9 bp\n//\n", nil, `genbank: line 7: record "B": no sequence`},
		{"damaged feature table", valid + "LOCUS       B 9 bp\nFEATURES\n     CDS             x\n" + origin, nil, `genbank: line 8: record "B": invalid feature table: CDS: invalid location "x": "x" is not the number of a base`},
		{"source error in the first record", "LOCUS       A 9 bp\n", cause, "lost connection"},
		{"source error in a later record", "\n" + valid + "LOCUS       B 9 bp\n", cause, `read after line 2, record "A": lost connection`},
	} {
		source := io.Reader(strings.NewReader(tc.input))
		if tc.source != nil {
			source = io.MultiReader(source, iotest.ErrReader(tc.source))
		}
		reader := NewReader(source, Auto)
		for count := 0; ; count++ {
			record, err := reader.Read()
			if err == nil && string(record.Header) == "AB1" {
				continue
			}
			if err == nil || err.Error() != tc.want || tc.source != nil && !errors.Is(err, tc.source) {
				t.Errorf("%s: got %q and error %v, want %s", tc.name, record.Header, err, tc.want)
			}
			if want := strings.Count(tc.input, valid); count != want {
				t.Errorf("%s: %d records before the error, want %d", tc.name, count, want)
			}
			break
		}
	}
}

// TestGenBankCONTIGWithSequence reads a record that has both. It is complete.
func TestGenBankCONTIGWithSequence(t *testing.T) {
	record, err := NewReader(strings.NewReader("LOCUS A 9 bp\nCONTIG join(X1.1:1..9)\n"+origin), Auto).Read()
	if err != nil || string(record.Sequence) != "ACGTNACGT-" {
		t.Errorf("got %q and error %v", record.Sequence, err)
	}
}
