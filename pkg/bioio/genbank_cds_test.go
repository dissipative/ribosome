package bioio

import (
	"errors"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// TestTranslateCDSPublicRecords compares each CDS of the public records with the
// protein that NCBI publishes in /translation.
func TestTranslateCDSPublicRecords(t *testing.T) {
	for _, tc := range []struct {
		file  string
		count int
	}{
		{"U49845.1.gb", 3}, {"NC_012920.1.gb", 13}, {"NC_000932.1.gb", 85}, {"KI270302.1.gb", 0},
	} {
		r := readOneGenbank(t, tc.file)
		count, joins, complements := 0, 0, 0
		for _, f := range r.Metadata.Features {
			if f.Key != "CDS" {
				continue
			}
			count++
			if f.Location.Kind == record.Join {
				joins++
			}
			if strings.Contains(f.Location.String(), "complement") {
				complements++
			}
			got, err := r.TranslateCDS(f)
			want, _ := f.Value("translation")
			if exception, ok := f.Value("exception"); ok {
				// RNA editing changes the start codon ACG of ndhD to AUG. The record
				// holds the sequence before this change.
				if gene, _ := f.Value("gene"); gene != "ndhD" || exception != "RNA editing" || want[:1] != "M" {
					t.Errorf("%s: unexpected exception %q of %s", tc.file, exception, gene)
				}
				want = "T" + want[1:]
			}
			if err != nil || string(got) != want || want == "" {
				t.Errorf("%s: %s: got %s and error %v, want %s", tc.file, f.Location, got, err, want)
			}
		}
		if count != tc.count {
			t.Errorf("%s: %d CDS, want %d", tc.file, count, tc.count)
		}
		if tc.file == "NC_000932.1.gb" && (joins < 10 || complements < 30) {
			t.Errorf("%s: only %d joins and %d complements", tc.file, joins, complements)
		}
	}

	protein := readOneGenbank(t, "NP_000509.1.gp")
	for _, f := range protein.Metadata.Features {
		if _, err := protein.TranslateCDS(f); !errors.Is(err, record.ErrInvalidCDS) {
			t.Errorf("%s of a protein: got error %v", f.Key, err)
		}
	}
}

// TestExtractPublicRecords compares the bases of a feature across the origin with
// text that a Python script made from the lines after ORIGIN.
func TestExtractPublicRecords(t *testing.T) {
	human := readOneGenbank(t, "NC_012920.1.gb")
	loop := human.Metadata.Features[1]
	bases, err := human.Extract(loop.Location)
	if loop.Key != "D-loop" || err != nil || len(bases) != 1122 || !strings.HasPrefix(bases, "TGTGGGGGGTGTCTTTGGGG") || !strings.HasSuffix(bases, "TCTGCTTCCCCATGAAAGAA") {
		t.Errorf("%s %s: got %d bases %s and error %v", loop.Key, loop.Location, len(bases), bases, err)
	}
}
