package orf

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
)

// referenceStarts and referenceStops are the codons of two tables as DNA.
var (
	referenceStarts = map[string]string{"1": "ATG CTG TTG", "5": "ATA ATC ATG ATT GTG TTG"}
	referenceStops  = map[string]string{"1": "TAA TAG TGA", "5": "TAA TAG"}
)

// referenceORFs finds the ORFs of all six frames in the source text. It does not
// use the library. For each frame, it walks along the codons in the direction of
// the frame and reads each codon from the source positions.
func referenceORFs(id, text, table string, minimum int, all bool) string {
	text = strings.ReplaceAll(strings.ToUpper(text), "U", "T")
	var rows strings.Builder
	number := 0
	for _, frame := range []int{1, 2, 3, -1, -2, -3} {
		codon := func(i int) (string, int) { // codon i of the frame, and its low position
			if frame > 0 {
				low := frame - 1 + 3*i
				if low+3 > len(text) {
					return "", 0
				}
				return text[low : low+3], low
			}
			low := len(text) + frame + 1 - 3*i - 3
			if low < 0 {
				return "", 0
			}
			pairs := map[byte]string{'A': "T", 'C': "G", 'G': "C", 'T': "A"}
			return pairs[text[low+2]] + pairs[text[low+1]] + pairs[text[low]], low
		}
		var open []int // start codons without a stop codon
		for i := 0; ; i++ {
			triplet, low := codon(i)
			if triplet == "" && (frame > 0 || len(text)+frame+1-3*i-3 < 0) {
				break
			}
			if len(triplet) == 3 && strings.Contains(referenceStops[table], triplet) {
				for n, first := range open {
					count := i - first + 1
					if n > 0 && !all || count < minimum {
						break
					}
					startCodon, startLow := codon(first)
					start, end := min(low, startLow), max(low, startLow)+3
					number++
					fmt.Fprintf(&rows, "%s\t%d\t%d\t%d\t%d\t%d\t%s\t%s\n", id, number, start, end, frame, count,
						strings.ReplaceAll(startCodon, "T", "U"), strings.ReplaceAll(triplet, "T", "U"))
				}
				open = open[:0]
			}
			if len(triplet) == 3 && strings.Contains(referenceStarts[table], triplet) {
				open = append(open, i)
			}
		}
	}
	return rows.String()
}

// randomRecords returns records of different lengths, types, and alphabets.
func randomRecords(count int) []string {
	rng := rand.New(rand.NewSource(3))
	records := make([]string, count)
	for i := range records {
		alphabet := []string{"ACGT", "acgu", "ACGTacgtACGTacgtRYN-"}[i%3]
		text := make([]byte, rng.Intn(400))
		for j := range text {
			text[j] = alphabet[rng.Intn(len(alphabet))]
		}
		records[i] = string(text)
	}
	return records
}

func TestTableMatchesReference(t *testing.T) {
	mitochondrial, err := bioio.ReadFile("../../../test/mitochondrions.raw.fas", bioio.Fasta)
	if err != nil {
		t.Fatal(err)
	}
	texts := randomRecords(600)
	for _, record := range mitochondrial {
		texts = append(texts, record.Sequence.String())
	}
	var input strings.Builder
	for i, text := range texts {
		fmt.Fprintf(&input, ">r%d\n%s\n", i, text)
	}
	for _, table := range []string{"1", "5"} {
		for _, minimum := range []int{1, 2, 10} {
			for _, all := range []bool{false, true} {
				args := []string{"--tsv", "-T", table, "-m", fmt.Sprint(minimum)}
				if all {
					args = append(args, "-a")
				}
				var want strings.Builder
				want.WriteString(tableHeader)
				for i, text := range texts {
					want.WriteString(referenceORFs(fmt.Sprintf("r%d", i), text, table, minimum, all))
				}
				code, stdout, stderr := runText(args, input.String())
				if code != cli.ExitOK || stderr != "" || stdout != want.String() {
					t.Errorf("%v: exit code %d, stderr %q, %d rows, want %d", args, code, stderr, strings.Count(stdout, "\n"), strings.Count(want.String(), "\n"))
				}
			}
		}
	}
}

// TestProteinsMatchPositions translates the source bases of each ORF. The protein
// must be equal after the first amino acid, and the table must have equal rows.
func TestProteinsMatchPositions(t *testing.T) {
	table, err := sequence.GetCodonTable(sequence.InvertebrateMitochondrial)
	if err != nil {
		t.Fatal(err)
	}
	translator, err := sequence.NewTranslator(&table)
	if err != nil {
		t.Fatal(err)
	}
	texts := randomRecords(300)
	var input strings.Builder
	for i, text := range texts {
		fmt.Fprintf(&input, ">%d\n%s\n", i, text)
	}
	args := []string{"-T", "5", "-m", "2", "-a", "-w", "0"}
	_, proteins, _ := runText(args, input.String())
	_, rows, _ := runText(append(args, "--tsv"), input.String())
	lines, row := strings.Split(strings.TrimSuffix(proteins, "\n"), "\n"), strings.Split(strings.TrimSuffix(rows, "\n"), "\n")[1:]
	if len(lines) != 2*len(row) || len(row) < 500 {
		t.Fatalf("%d lines of proteins and %d rows", len(lines), len(row))
	}
	for i := range row {
		var record, number, start, end, frame, codons int
		if _, err := fmt.Sscanf(lines[2*i], ">%d_orf=%d start=%d end=%d frame=%d codons=%d", &record, &number, &start, &end, &frame, &codons); err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf("%d\t%d\t%d\t%d\t%d\t%d\t", record, number, start, end, frame, codons); !strings.HasPrefix(row[i], want) {
			t.Fatalf("row %q, want %q", row[i], want)
		}
		molecule := sequence.DNA
		if strings.ContainsAny(texts[record], "Uu") {
			molecule = sequence.RNA
		}
		direction := 1
		if frame < 0 {
			direction = -1
		}
		want, err := translator.AppendTranslateFrame(nil, []byte(texts[record][start:end]), molecule, direction)
		if protein := lines[2*i+1]; err != nil || protein[0] != 'M' || protein[1:] != string(want[1:]) || len(protein) != codons || end-start != 3*codons {
			t.Fatalf("%s: got %q, the source gives %q, error %v", lines[2*i], protein, want, err)
		}
	}
}

// TestMitochondrialGenomes checks the counts of the first probe of the library.
func TestMitochondrialGenomes(t *testing.T) {
	data, err := os.ReadFile("../../../test/mitochondrions.raw.fas")
	if err != nil {
		t.Fatal(err)
	}
	for args, want := range map[string]int{"-f 1,2,3": 41, "-f 6": 82, "-f 1,2,3 -a": 1461} {
		_, stdout, _ := runText(append(strings.Fields(args), "-T", "5", "-m", "100", "--tsv"), string(data))
		if got := strings.Count(stdout, "\n") - 1; got != want {
			t.Errorf("%s: %d ORFs, want %d", args, got, want)
		}
	}
}
