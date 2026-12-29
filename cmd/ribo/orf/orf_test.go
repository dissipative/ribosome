package orf

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/sequence"
)

const tableHeader = "id\torf\tstart\tend\tframe\tcodons\tstart_codon\tstop_codon\n"

func runText(args []string, input string) (code int, stdout, stderr string) {
	var out, diagnostics bytes.Buffer
	code = Run(args, strings.NewReader(input), &out, &diagnostics)
	return code, out.String(), diagnostics.String()
}

func TestOutput(t *testing.T) {
	// The reverse complement of CCTTAAAACAT is ATGTTTTAAGG.
	const twoRecords = ">gene1 first gene\nATGTTTTAA\n>gene2\nCCTTAAAACAT\n"
	const nested = ">a\nAUGGUGAUGGUGUGA\n"
	for _, tc := range []struct{ name, args, input, want string }{
		{"empty input", "", "", ""},
		{"record without an ORF", "-m 1", ">a\nATGAAA\n>b\n>c\nAAATAA\n", ""},
		{"both strands", "-m 1", twoRecords, ">gene1_orf=1 start=0 end=9 frame=1 codons=3 first gene\nMF*\n>gene2_orf=1 start=2 end=11 frame=-1 codons=3\nMF*\n"},
		{"forward strand", "-m 1 -f 1,2,3", twoRecords, ">gene1_orf=1 start=0 end=9 frame=1 codons=3 first gene\nMF*\n"},
		{"table", "-m 1 --tsv", twoRecords, tableHeader + "gene1\t1\t0\t9\t1\t3\tAUG\tUAA\ngene2\t1\t2\t11\t-1\t3\tAUG\tUAA\n"},
		{"table without an ORF", "--tsv", ">a\nATG\n", tableHeader},
		{"table of empty input", "--tsv", "", tableHeader},

		{"RNA in lowercase", "-m 1", ">a\nauguuuuaa\n", ">a_orf=1 start=0 end=9 frame=1 codons=3\nMF*\n"},
		{"reverse frame of RNA", "-m 1", ">a\nccuuaaaacau\n", ">a_orf=1 start=2 end=11 frame=-1 codons=3\nMF*\n"},
		{"frame 2 and frame -3", "-m 1", ">a\nCATGTAA\n>b\nTTACATGG\n", ">a_orf=1 start=1 end=7 frame=2 codons=2\nM*\n>b_orf=1 start=0 end=6 frame=-3 codons=2\nM*\n"},
		{"order of the frame option", "-m 1 -f -1,3,1 --tsv", ">a\nATGTAATTACAT\n>b\nTTATGTAAC\n", tableHeader +
			"a\t1\t6\t12\t-1\t2\tAUG\tUAA\na\t2\t0\t6\t1\t2\tAUG\tUAA\nb\t1\t2\t8\t3\t2\tAUG\tUAA\n"},

		{"longest ORF of a stop codon", "-m 1 -f 1", nested, ">a_orf=1 start=0 end=15 frame=1 codons=5\nMVMV*\n"},
		{"all start codons", "-m 1 -f 1 -a", nested, ">a_orf=1 start=0 end=15 frame=1 codons=5\nMVMV*\n>a_orf=2 start=6 end=15 frame=1 codons=3\nMV*\n"},
		{"two stop codons in a frame", "-m 1 -f 1 --tsv", ">a\nATGTAGATGTAA\n", tableHeader + "a\t1\t0\t6\t1\t2\tAUG\tUAG\na\t2\t6\t12\t1\t2\tAUG\tUAA\n"},

		{"minimum with both end codons", "-m 3 -f 1", ">a\nATGTTTTAA\n", ">a_orf=1 start=0 end=9 frame=1 codons=3\nMF*\n"},
		{"below the minimum", "-m 4 -f 1", ">a\nATGTTTTAA\n", ""},
		{"minimum for each start codon", "-m 4 -f 1 -a", nested, ">a_orf=1 start=0 end=15 frame=1 codons=5\nMVMV*\n"},
		{"default minimum of 10 codons", "", ">a\nATG" + strings.Repeat("GCC", 8) + "TAA\n>b\nATG" + strings.Repeat("GCC", 7) + "TAA\n",
			">a_orf=1 start=0 end=30 frame=1 codons=10\nMAAAAAAAA*\n"},

		{"other start codon", "-m 1", ">a\nTTGAAATAA\n", ">a_orf=1 start=0 end=9 frame=1 codons=3\nMK*\n"},
		{"selected start codon", "-m 1 -f 1 -s aug", ">a\nTTGATGTAA\n", ">a_orf=1 start=3 end=9 frame=1 codons=2\nM*\n"},
		{"start codons outside the table", "-m 1 -f 1 --start GCC,gtt --tsv", ">a\nATGTAAGCCTAAGTTTAA\n", tableHeader + "a\t1\t6\t12\t1\t2\tGCC\tUAA\na\t2\t12\t18\t1\t2\tGUU\tUAA\n"},
		{"table 5", "-m 1 -T 5 -f 1", ">a\nATATGATAG\n", ">a_orf=1 start=0 end=9 frame=1 codons=3\nMW*\n"},

		{"ambiguity symbols and gaps in an ORF", "-m 1 -f 1", ">a\nATGNNNCTN---TARTAA\n", ">a_orf=1 start=0 end=18 frame=1 codons=6\nMXLX**\n"},
		{"ambiguous start codon", "-m 1 -f 1", ">a\nRTGTTTTAA\n", ""},

		{"number before a tab, and a leading space", "-m 1 -f 1", ">a\tb\nATGTAA\n> c d\nATGTAA\n", ">a_orf=1 start=0 end=6 frame=1 codons=2\tb\nM*\n> c_orf=1 start=0 end=6 frame=1 codons=2 d\nM*\n"},
		{"line width", "-m 1 -f 1 -w 2", ">a\nATGTTTTAA\n", ">a_orf=1 start=0 end=9 frame=1 codons=3\nMF\n*\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runText(strings.Fields(tc.args), tc.input)
			if code != cli.ExitOK || stderr != "" {
				t.Fatalf("exit code %d, stderr %q", code, stderr)
			}
			if stdout != tc.want {
				t.Errorf("got %q, want %q", stdout, tc.want)
			}
		})
	}
}

// TestStartCodons checks that each start codon of two tables gives M.
func TestStartCodons(t *testing.T) {
	for id, starts := range map[string]string{"1": "ATG CTG TTG", "5": "ATA ATC ATG ATT GTG TTG"} {
		found := 0
		for _, codon := range allCodons() {
			_, stdout, _ := runText([]string{"-m", "1", "-f", "1", "-T", id}, ">a\n"+codon+"TAA\n")
			want := ""
			if strings.Contains(starts, codon) {
				want = ">a_orf=1 start=0 end=6 frame=1 codons=2\nM*\n"
				found++
			}
			if stdout != want {
				t.Errorf("table %s, codon %s: got %q, want %q", id, codon, stdout, want)
			}
		}
		if found != len(strings.Fields(starts)) {
			t.Errorf("table %s: %d start codons", id, found)
		}
	}
}

func allCodons() []string {
	var codons []string
	for _, a := range "ACGT" {
		for _, b := range "ACGT" {
			for _, c := range "ACGT" {
				codons = append(codons, string([]rune{a, b, c}))
			}
		}
	}
	return codons
}

// TestTableCopy checks that the start codon option does not change the library.
func TestTableCopy(t *testing.T) {
	runText([]string{"-s", "GCC"}, ">a\nATG\n")
	table, err := sequence.GetCodonTable(sequence.Standard)
	if _, ok := table.StartCodons["AUG"]; err != nil || !ok || len(table.StartCodons) != 3 {
		t.Errorf("the start codons are now %v, error %v", table.StartCodons, err)
	}
}

func TestErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing", "file")
	const orf, orfRow = ">a\nATGTAA\n", "a\t1\t0\t6\t1\t2\tAUG\tUAA\n"
	for _, tc := range []struct {
		args       string
		input      string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"--find", "", cli.ExitUsage, "", "unknown flag `find'"},
		{"a b", "", cli.ExitUsage, "", "got 2 file arguments"},
		{"-m 0", "", cli.ExitUsage, "", "the minimum of 0 codons is less than one"},
		{"-m -5", "", cli.ExitUsage, "", "the minimum of -5 codons is less than one"},
		{"-f 4", "", cli.ExitUsage, "", `"4" is not a frame`},
		{"-f 6,1", "", cli.ExitUsage, "", "frame 1 is selected more than one time"},
		{"-w -1", "", cli.ExitUsage, "", "the line width -1 is negative"},
		{"-T 7", "", cli.ExitUsage, "", `codon table no. 7 not found, and "ribo tables" lists all tables`},
		{"-s AU", "", cli.ExitUsage, "", `"AU" is not a codon of A, C, G, T, and U`},
		{"-s AUGG", "", cli.ExitUsage, "", `"AUGG" is not a codon`},
		{"-s AUG,", "", cli.ExitUsage, "", `"" is not a codon`},
		{"-s NTG", "", cli.ExitUsage, "", `"NTG" is not a codon`},
		{missing, "", cli.ExitFailure, "", "no such file or directory"},
		{"-m 1 -f 1 --tsv", orf + ">b\nAT*\n" + orf, cli.ExitFailure, tableHeader + orfRow, `record "b": invalid symbol`},
		{"-m 1 -f 1 --tsv", orf + ">b\nATGTAAU\n" + orf, cli.ExitFailure, tableHeader + orfRow, `line 3: record "b": the sequence contains both T and U`},
		{"-m 1 -f 1", orf + "\n>\nATG\n", cli.ExitFailure, ">a_orf=1 start=0 end=6 frame=1 codons=2\nM*\n", "line 4: empty header"},
		{"", ">b\nTU\n", cli.ExitFailure, "", "the sequence contains both T and U"},
	} {
		t.Run(tc.args+" "+tc.wantStderr, func(t *testing.T) {
			code, stdout, stderr := runText(strings.Fields(tc.args), tc.input)
			if code != tc.wantCode || stdout != tc.wantStdout {
				t.Errorf("exit code %d and stdout %q, want %d and %q", code, stdout, tc.wantCode, tc.wantStdout)
			}
			if !strings.HasPrefix(stderr, "ribo orf: ") || !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr %q does not contain %q", stderr, tc.wantStderr)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	code, stdout, stderr := runText([]string{"--help"}, "")
	if code != cli.ExitOK || stdout != "" {
		t.Errorf("exit code %d, stdout %q", code, stdout)
	}
	for _, option := range []string{"--transl-table", "--frame", "--min-codons", "--start", "--all-starts", "--tsv", "--out-file", "--line-width"} {
		if !strings.Contains(stderr, option) {
			t.Errorf("the help text does not contain %s", option)
		}
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	input, output := filepath.Join(dir, "in.fas"), filepath.Join(dir, "out.fas")
	const text = ">a\nATGTAA\n"
	if err := os.WriteFile(input, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, stdout, stderr := runText([]string{"-m", "1", "-o", output, input}, ""); code != cli.ExitOK || stdout != "" || stderr != "" {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if got, err := os.ReadFile(output); err != nil || string(got) != ">a_orf=1 start=0 end=6 frame=1 codons=2\nM*\n" {
		t.Errorf("got %q and error %v", got, err)
	}
	if code, _, stderr := runText([]string{"-o", input, input}, ""); code != cli.ExitFailure || !strings.Contains(stderr, "is the input and the output") {
		t.Errorf("equal files: exit code %d, stderr %q", code, stderr)
	}
	if got, err := os.ReadFile(input); err != nil || string(got) != text {
		t.Errorf("the input is now %q, error %v", got, err)
	}
}

// fullDisk returns an error for each write.
type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("no space") }

func TestWriteAndSourceErrors(t *testing.T) {
	for _, format := range []string{"--tsv", "--line-width=60"} {
		for name, count := range map[string]int{"short output": 1, "long output": 50_000} {
			var stderr bytes.Buffer
			input := strings.NewReader(strings.Repeat(">a\nATGTAA\n", count))
			if code := Run([]string{"-m", "1", format}, input, fullDisk{}, &stderr); code != cli.ExitFailure || stderr.String() != "ribo orf: no space\n" {
				t.Errorf("%s, %s: exit code %d, stderr %q", format, name, code, stderr.String())
			}
			if count > 1 && input.Len() < int(input.Size()/2) {
				t.Errorf("%s: the command read %d of %d bytes after the error", format, input.Size()-int64(input.Len()), input.Size())
			}
		}
	}
	var stderr bytes.Buffer
	source := io.MultiReader(strings.NewReader(">a\nATG\n>b\nA"), iotest.ErrReader(errors.New("lost connection")))
	if code := Run(nil, source, io.Discard, &stderr); code != cli.ExitFailure || stderr.String() != "ribo orf: read after line 1, record \"a\": lost connection\n" {
		t.Errorf("exit code %d, stderr %q", code, stderr.String())
	}
}
