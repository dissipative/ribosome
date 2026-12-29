package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
)

const genbankData = "../../pkg/bioio/testdata/genbank/"

// commands holds one call of each command that reads sequences.
var commands = [][]string{
	{"translate", "-f", "6", "-F"},
	{"translate", "-f", "1,-2", "-T", "5", "-w", "0", "-j", "max"},
	{"orf", "-m", "3"},
	{"orf", "-m", "3", "-a", "--tsv", "-T", "5"},
	{"gc"},
}

func runText(args []string, input string) (code int, stdout, stderr string) {
	var out, diagnostics bytes.Buffer
	code = run(args, strings.NewReader(input), &out, &diagnostics)
	return code, out.String(), diagnostics.String()
}

// sequenceFile holds equal records in two formats.
type sequenceFile struct{ fasta, genbank strings.Builder }

func (f *sequenceFile) add(number int, symbols string) {
	fmt.Fprintf(&f.fasta, ">AB%d.3 record with %d bases\n%s\n", number, len(symbols), symbols)
	fmt.Fprintf(&f.genbank, "LOCUS       NAME%d  %d bp    mRNA    linear   INV 22-SEP-2009\nDEFINITION  record with\n            %d bases\nACCESSION   AB%d\nVERSION     AB%d.3\n",
		number, len(symbols), len(symbols), number, number)
	// The commands must ignore the features and the genetic code of the CDS.
	f.genbank.WriteString("FEATURES             Location/Qualifiers\n     CDS             complement(1..2)\n                     /transl_table=2\n                     /codon_start=2\nORIGIN\n")
	for i := 0; i < len(symbols); i += 60 {
		fmt.Fprintf(&f.genbank, "%9d", i+1)
		for j := i; j < min(i+60, len(symbols)); j += 10 {
			f.genbank.WriteString(" " + strings.ToLower(symbols[j:min(j+10, len(symbols))]))
		}
		f.genbank.WriteString("\n")
	}
	f.genbank.WriteString("//\n")
}

// TestFormatsGiveEqualResults gives equal records as FASTA and as GenBank to each
// command. The input has more than 1 MiB, so --threads has an effect.
func TestFormatsGiveEqualResults(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var file sequenceFile
	for i := range 600 {
		alphabet := []string{"ACGT", "ACGU", "ACGTACGTACGTRYSWKMBDHVN-"}[i%3]
		symbols := make([]byte, 1+rng.Intn(4_000))
		for j := range symbols {
			symbols[j] = alphabet[rng.Intn(len(alphabet))]
		}
		file.add(i, string(symbols))
	}
	name := filepath.Join(t.TempDir(), "input.gb")
	if err := os.WriteFile(name, []byte(file.genbank.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range commands {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, want, stderr := runText(args, file.fasta.String())
			if code != cli.ExitOK || stderr != "" || strings.Count(want, "AB") < 600 {
				t.Fatalf("FASTA: exit code %d, stderr %q, %d bytes", code, stderr, len(want))
			}
			for title, call := range map[string]struct {
				args  []string
				input string
			}{
				"stdin":            {args, file.genbank.String()},
				"explicit format":  {append([]string{args[0], "-i", "genbank"}, args[1:]...), file.genbank.String()},
				"file":             {append(append([]string{}, args...), name), ""},
				"explicit FASTA":   {append([]string{args[0], "--in-format=fasta"}, args[1:]...), file.fasta.String()},
				"blank first line": {args, "\n" + file.genbank.String()},
			} {
				code, stdout, stderr := runText(call.args, call.input)
				if code != cli.ExitOK || stderr != "" || stdout != want {
					t.Errorf("%s: exit code %d, stderr %q, and %d bytes, want %d equal bytes", title, code, stderr, len(stdout), len(want))
				}
			}
		})
	}
}

// TestPublicGenBankRecords compares real records with FASTA text that the test
// makes from the lines after ORIGIN.
func TestPublicGenBankRecords(t *testing.T) {
	for name, header := range map[string]string{
		"U49845.1.gb":    "U49845.1 Saccharomyces cerevisiae TCP1-beta gene, partial cds; and Axl2p (AXL2) and Rev7p (REV7) genes, complete cds.",
		"NC_012920.1.gb": "NC_012920.1 Homo sapiens mitochondrion, complete genome.",
	} {
		data, err := os.ReadFile(genbankData + name)
		if err != nil {
			t.Fatal(err)
		}
		_, symbols, _ := strings.Cut(string(data), "\nORIGIN")
		symbols, _, _ = strings.Cut(symbols, "//")
		for _, args := range commands {
			_, want, _ := runText(args, ">"+header+"\n"+symbols)
			code, stdout, stderr := runText(append(append([]string{}, args...), genbankData+name), "")
			if code != cli.ExitOK || stderr != "" || stdout != want || !strings.Contains(stdout, strings.Fields(header)[0]) {
				t.Errorf("%s, %s: exit code %d, stderr %q, and %d bytes, want %d equal bytes", name, args, code, stderr, len(stdout), len(want))
			}
		}
	}
}

// TestGenBankErrors checks the exit code and the output before an error.
func TestGenBankErrors(t *testing.T) {
	const valid = "LOCUS       A 24 bp\nACCESSION   AB1\nORIGIN\n        1 atgaaaaaaa aaaaaaaaaa ataa\n//\n" // five lines
	const release = "GBINV1.SEQ          Genetic Sequence Data Bank\n\n"
	for _, tc := range []struct{ name, args, input, wantStderr string }{
		{"protein", "", valid + "LOCUS       B 9 aa\nORIGIN\n        1 mac\n//\n" + valid, `genbank: line 6: record "B": the unit aa in LOCUS`},
		{"CONTIG", "", valid + "LOCUS       B\nCONTIG      join(X1.1:1..9)\n//\n" + valid, `genbank: line 6: record "B": no sequence, only CONTIG`},
		{"T and U", "", valid + "LOCUS       B\nORIGIN\n        1 tu\n//\n" + valid, `genbank: line 6: record "B": the sequence contains both T and U`},
		{"no end line", "", valid + "LOCUS       B\nORIGIN\n        1 t\n", `genbank: line 8: record "B": no end line "//"`},
		{"explicit format", "-i genbank", release + valid + "LOCUS\n", "genbank: line 8: LOCUS without a name"},
		{"text before the first LOCUS line", "", release + valid, "fasta: line 1: text before the first header"},
		{"GenBank as FASTA", "-i fasta", valid, "fasta: line 1: text before the first header"},
		{"FASTA as GenBank", "-i genbank", ">a\nATG\n", "genbank: line 2: no LOCUS line in the input"},
		{"only LOCUS", "", "LOCUS", "genbank: line 1: LOCUS without a name"},
	} {
		for _, args := range commands {
			args := append(append([]string{}, args...), strings.Fields(tc.args)...)
			want := "" // without a valid record before the error
			if strings.HasPrefix(tc.wantStderr, "genbank") && strings.Contains(tc.input, valid) {
				_, want, _ = runText(args, valid)
			} else {
				_, want, _ = runText(args[:len(args)-len(strings.Fields(tc.args))], "")
			}
			code, stdout, stderr := runText(args, tc.input)
			if code != cli.ExitFailure || stdout != want || !strings.HasPrefix(stderr, "ribo "+args[0]+": "+tc.wantStderr) {
				t.Errorf("%s, %s: exit code %d, stdout %q, stderr %q, want stdout %q", tc.name, args, code, stdout, stderr, want)
			}
		}
	}
}

func TestInFormatOption(t *testing.T) {
	for _, args := range commands {
		code, stdout, stderr := runText([]string{args[0], "-i", "embl"}, ">a\nATG\n")
		if code != cli.ExitUsage || stdout != "" || !strings.Contains(stderr, `"embl" is not a format: use auto, fasta, or genbank`) {
			t.Errorf("%s: exit code %d, stdout %q, stderr %q", args[0], code, stdout, stderr)
		}
		if _, _, help := runText([]string{args[0], "--help"}, ""); !strings.Contains(help, "--in-format=FORMAT") || args[0] != "gc" && !strings.Contains(help, "/transl_table has no effect") {
			t.Errorf("%s: the help text is not complete: %s", args[0], help)
		}
	}
}

// TestGenBankSameFile checks that the input stays complete.
func TestGenBankSameFile(t *testing.T) {
	const text = "LOCUS       A 6 bp\nORIGIN\n        1 atgtaa\n//\n"
	name := filepath.Join(t.TempDir(), "a.gb")
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range commands {
		stdin, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		var stderr bytes.Buffer
		if code := run(append(append([]string{}, args...), "-o", name), stdin, io.Discard, &stderr); code != cli.ExitFailure || !strings.Contains(stderr.String(), "is the input and the output") {
			t.Errorf("%s: exit code %d, stderr %q", args, code, stderr.String())
		}
		stdin.Close()
		if got, err := os.ReadFile(name); err != nil || string(got) != text {
			t.Fatalf("%s: the input is now %q, error %v", args, got, err)
		}
	}
}
