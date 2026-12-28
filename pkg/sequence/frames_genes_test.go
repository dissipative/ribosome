package sequence

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type geneRecord struct{ header, text string }

func readGenes(t *testing.T, name string) []geneRecord {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var records []geneRecord
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		// Only the first byte marks a header. An NCBI header can contain '>' later.
		if strings.HasPrefix(line, ">") {
			records = append(records, geneRecord{header: line[1:]})
		} else {
			records[len(records)-1].text += line
		}
	}
	return records
}

// openFrames returns the frames of DNA src without a stop before the last codon.
func openFrames(t *testing.T, translator *Translator, src string) []int {
	t.Helper()
	var open []int
	for _, frame := range allFrames {
		protein := translateFrame(t, translator, src, DNA, frame)
		if stop := strings.IndexByte(protein, '*'); stop < 0 || stop == len(protein)-1 {
			open = append(open, frame)
		}
	}
	return open
}

// TestFramesOfPublishedGenes compares frames with the proteins that NCBI
// publishes for the same genes. A wrong frame, strand, or genetic code changes
// the protein and the set of open frames. See testdata/README.md.
func TestFramesOfPublishedGenes(t *testing.T) {
	standard, _ := GetCodonTable(1)
	invertebrate, _ := GetCodonTable(5)
	standardTranslator := mustTranslator(t, &standard)
	invertebrateTranslator := mustTranslator(t, &invertebrate)

	genes := readGenes(t, "arthropod_coi.fasta")
	proteins := readGenes(t, "arthropod_coi_proteins.fasta")
	if len(genes) != 4 || len(proteins) != len(genes) {
		t.Fatalf("got %d genes and %d proteins, want 4 of each", len(genes), len(proteins))
	}

	for i, gene := range genes {
		accession := strings.Fields(gene.header)[0]
		t.Run(accession, func(t *testing.T) {
			if !strings.HasPrefix(proteins[i].header, "lcl|"+accession+"_prot_") || !strings.Contains(proteins[i].header, "[frame=2]") {
				t.Fatalf("protein header does not describe frame 2 of the gene: %s", proteins[i].header)
			}
			opposite := string(DNASequence(gene.text).ReverseComplement())
			for _, tc := range []struct {
				strand string
				src    string
				frame  int
			}{{"published", gene.text, 2}, {"opposite", opposite, -2}} {
				if got := translateFrame(t, invertebrateTranslator, tc.src, DNA, tc.frame); got != proteins[i].text {
					t.Errorf("%s strand, frame %d: got %s, want %s", tc.strand, tc.frame, got, proteins[i].text)
				}
				if got := openFrames(t, invertebrateTranslator, tc.src); !reflect.DeepEqual(got, []int{tc.frame}) {
					t.Errorf("%s strand, table 5: open frames %v, want only %d", tc.strand, got, tc.frame)
				}
				if got := openFrames(t, standardTranslator, tc.src); got != nil {
					t.Errorf("%s strand, table 1: open frames %v, want none", tc.strand, got)
				}
			}
		})
	}
}
