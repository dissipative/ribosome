package main

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio/record"
	"github.com/dissipative/ribosome/pkg/sequence"
)

func TestCodingStrandExample(t *testing.T) {
	table, _ := sequence.GetCodonTable(1)
	for _, tc := range []struct{ name, dna, output string }{
		{"coding", "ATG" + strings.Repeat("GCT", 298) + "TAA", "Record 1: coding\n  Found 1 ORFs\n  GC content: 0.66\n  Longest protein length: 900 bases / 300 amino acids\n  Longest protein frame: 1\n  Longest protein sequence: M" + strings.Repeat("A", 298) + "*\n"},
		{"short", "ATGTTTTAA", "Record 1: short\n  Found 0 ORFs\n  GC content: 0.11\n"},
		{"empty", "", "Record 1: empty\n  Found 0 ORFs\n  GC content: 0.00\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			original := os.Stdout
			os.Stdout = writer
			defer func() { os.Stdout = original }()
			err = printSequenceInfo(0, record.Record{ID: tc.name, Sequence: record.NewSequence(tc.dna)}, table)
			writer.Close()
			os.Stdout = original
			output, readErr := io.ReadAll(reader)
			if err != nil || readErr != nil || string(output) != tc.output {
				t.Fatalf("output %q, errors %v %v", output, err, readErr)
			}
		})
	}
}
