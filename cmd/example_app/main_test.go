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
	// An ORF of n+2 codons and the lines for it. No other frame has an ORF.
	orf := func(codon string, n int) string { return "ATG" + strings.Repeat(codon, n) + "TAA" }
	longest := func(bases, aminoAcids, protein string) string {
		return "  Longest protein length: " + bases + " bases / " + aminoAcids + " amino acids\n  Longest protein frame: 1\n  Longest protein sequence: " + protein + "\n"
	}
	for _, tc := range []struct{ name, dna, output string }{
		{"coding", "ATG" + strings.Repeat("GCT", 298) + "TAA", "Record 1: coding\n  Found 1 ORFs\n  GC content: 0.66\n  Longest protein length: 900 bases / 300 amino acids\n  Longest protein frame: 1\n  Longest protein sequence: M" + strings.Repeat("A", 298) + "*\n"},
		{"short", "ATGTTTTAA", "Record 1: short\n  Found 0 ORFs\n  GC content: 0.11\n"},
		{"longest ORF last", orf("GCT", 401) + orf("GCT", 700), "Record 1: longest ORF last\n  Found 2 ORFs\n  GC content: 0.66\n" + longest("2106", "702", "M"+strings.Repeat("A", 700)+"*")},
		{"longest ORF first", orf("GCT", 700) + orf("GCT", 401), "Record 1: longest ORF first\n  Found 2 ORFs\n  GC content: 0.66\n" + longest("2106", "702", "M"+strings.Repeat("A", 700)+"*")},
		{"equal lengths", orf("GCT", 300) + orf("CCC", 300), "Record 1: equal lengths\n  Found 2 ORFs\n  GC content: 0.83\n" + longest("906", "302", "M"+strings.Repeat("A", 300)+"*")},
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
