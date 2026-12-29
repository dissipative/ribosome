package translate

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
)

const (
	mitochondria  = "../../../test/mitochondrions.raw.fas"
	coiGenes      = "../../../pkg/sequence/testdata/arthropod_coi.fasta"
	coiProteins   = "../../../pkg/sequence/testdata/arthropod_coi_proteins.fasta"
	sixFramesText = ">a_frame=1 x y\nMF*\n>a_frame=2 x y\nCF\n>a_frame=3 x y\nVL\n" +
		">a_frame=-1 x y\nLKH\n>a_frame=-2 x y\n*N\n>a_frame=-3 x y\nKT\n"
)

// runText executes the command on text and returns the exit code and both outputs.
func runText(args []string, input string) (code int, stdout, stderr string) {
	var out, diagnostics bytes.Buffer
	code = Run(args, strings.NewReader(input), &out, &diagnostics)
	return code, out.String(), diagnostics.String()
}

func TestOutput(t *testing.T) {
	tests := []struct {
		name  string
		args  string
		input string
		want  string
	}{
		{"default options", "", ">a x y\nATGTTTTAA\n", ">a x y\nMF*\n"},
		{"explicit stdin", "-", ">a\nATG\n", ">a\nM\n"},
		{"explicit stdout", "-o -", ">a\nATG\n", ">a\nM\n"},
		{"empty input", "", "", ""},
		{"several records and lines", "", ">a\nAT\nGTT\nT\n>b\r\nTGG\r\n", ">a\nMF\n>b\nW\n"},
		{"lowercase", "", ">a\natgtttTAA\n", ">a\nMF*\n"},
		{"numbered lines", "", ">a\n1 ATGTT TTAA 9\n", ">a\nMF*\n"},

		{"one frame", "-f 2", ">a x\nATGTTTTAA\n", ">a x\nCF\n"},
		{"one reverse frame", "-f -2", ">a x\nATGTTTTAA\n", ">a x\n*N\n"},
		{"frame list keeps its order", "-f -1,3 --frame=1", ">a\nATGTTTTAA\n", ">a\nLKH\n>a\nVL\n>a\nMF*\n"},
		{"six frames without the suffix", "-f 6", ">a\nATGTTTTAA\n", ">a\nMF*\n>a\nCF\n>a\nVL\n>a\nLKH\n>a\n*N\n>a\nKT\n"},
		{"six frames with the suffix", "-f 6 -F", ">a x y\nATGTTTTAA\n", sixFramesText},
		{"six frames of RNA", "--frame 6 --append-frame", ">a x y\nAUGUUUUAA\n", sixFramesText},
		{"suffix without a description", "-F", ">a\nATG\n", ">a_frame=1\nM\n"},
		{"suffix before a tab", "-F", ">a\tb  c\nATG\n", ">a_frame=1\tb  c\nM\n"},
		{"suffix after a leading space", "-F", "> a a\nATG\n", "> a_frame=1 a\nM\n"},

		{"table 1", "-T 1", ">a\nATATGAAGA\n", ">a\nI*R\n"},
		{"table 2", "-T 2", ">a\nATATGAAGA\n", ">a\nMW*\n"},
		{"table 5", "--transl-table=5", ">a\nATATGAAGA\n", ">a\nMWS\n"},

		{"internal and final stops", "", ">a\nTAAATGTAGTGA\n", ">a\n*M**\n"},
		{"partial final codon", "", ">a\nATGTT\n", ">a\nM\n"},
		{"ambiguity with one amino acid", "", ">a\nCTYTAR\n", ">a\nL*\n"},
		{"ambiguity with more amino acids", "", ">a\nAAMNNN\n", ">a\nXX\n"},
		{"ambiguity in a reverse frame", "-f -1", ">a\nRAA\n", ">a\nF\n"},
		{"gaps", "", ">a\nATG---A-G\n", ">a\nMXX\n"},

		{"record without a complete codon", "", ">a\nAT\n>b\n>c\nATG\n", ">a\n\n>b\n\n>c\nM\n"},
		{"frames without a complete codon", "-f 6 -F", ">a\nATG\n", ">a_frame=1\nM\n>a_frame=2\n\n>a_frame=3\n\n>a_frame=-1\nH\n>a_frame=-2\n\n>a_frame=-3\n\n"},
		{"DNA and RNA records in one file", "-f 1,-1", ">a\nTTT\n>b\nUUU\n>c\nCCC\n", ">a\nF\n>a\nK\n>b\nF\n>b\nK\n>c\nP\n>c\nG\n"},

		{"default line width", "", ">a\n" + strings.Repeat("ATG", 121) + "\n", ">a\n" + strings.Repeat("M", 60) + "\n" + strings.Repeat("M", 60) + "\nM\n"},
		{"line width", "-w 2", ">a\nATGTTTTAA\n", ">a\nMF\n*\n"},
		{"one line", "--line-width=0", ">a\n" + strings.Repeat("ATG", 121) + "\n", ">a\n" + strings.Repeat("M", 121) + "\n"},
	}
	for _, tc := range tests {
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

// TestOutputMatchesLibrary compares the command with the string API of the
// library, which uses no frame method and no record reader.
func TestOutputMatchesLibrary(t *testing.T) {
	records, err := bioio.ReadFile(mitochondria, bioio.Fasta)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 6 {
		t.Fatalf("got %d records, want 6", len(records))
	}
	for _, id := range []sequence.TableID{1, 2, 5} {
		t.Run(fmt.Sprintf("table %d", id), func(t *testing.T) {
			table, err := sequence.GetCodonTable(id)
			if err != nil {
				t.Fatal(err)
			}
			var want strings.Builder
			for _, record := range records {
				dna, err := sequence.NewDNASequence(record.Sequence.String())
				if err != nil {
					t.Fatal(err)
				}
				recordID, description, _ := strings.Cut(record.ID, " ")
				for i, strand := range []sequence.DNASequence{dna, dna.ReverseComplement()} {
					for skip := 0; skip < 3; skip++ {
						protein, err := strand[skip:].Transcribe().Translate(&table)
						if err != nil {
							t.Fatal(err)
						}
						frame := (skip + 1) * (1 - 2*i)
						fmt.Fprintf(&want, ">%s_frame=%d %s\n%s\n", recordID, frame, description, protein)
					}
				}
			}

			code, stdout, stderr := runText([]string{"-f", "6", "-F", "-w", "0", "-T", fmt.Sprint(id), mitochondria}, "")
			if code != cli.ExitOK || stderr != "" {
				t.Fatalf("exit code %d, stderr %q", code, stderr)
			}
			if stdout != want.String() {
				t.Error("the command output is different from the library output")
			}
		})
	}
}

// TestPublishedProteins compares the command with the proteins that NCBI
// publishes for the genes. NCBI writes 70 amino acids in each line.
func TestPublishedProteins(t *testing.T) {
	published, err := os.ReadFile(coiProteins)
	if err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runText([]string{"-T", "5", "-f", "2", "-w", "70", coiGenes}, "")
	if code != cli.ExitOK || stderr != "" {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	got, want := withoutHeaders(stdout), withoutHeaders(string(published))
	if got != want || strings.Count(got, ">\n") != 4 {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// withoutHeaders replaces each header of FASTA text by an empty header.
func withoutHeaders(text string) string {
	var result strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if strings.HasPrefix(line, ">") {
			line = ">"
		}
		result.WriteString(line + "\n")
	}
	return result.String()
}

func TestErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing", "file")
	tests := []struct {
		name       string
		args       []string
		input      string
		wantCode   int
		wantStderr string
	}{
		{"unknown option", []string{"--clean"}, "", cli.ExitUsage, "unknown flag `clean'"},
		{"two files", []string{"a.fas", "b.fas"}, "", cli.ExitUsage, "got 2 file arguments"},
		{"missing option value", []string{"-T"}, "", cli.ExitUsage, "expected argument for flag `-T"},
		{"table is not a number", []string{"-T", "x"}, "", cli.ExitUsage, "invalid argument for flag `-T, --transl-table' (expected int)"},
		{"unknown table", []string{"-T", "7"}, "", cli.ExitUsage, `codon table no. 7 not found, and "ribo tables" lists all tables`},
		{"frame zero", []string{"-f", "0"}, "", cli.ExitUsage, `"0" is not a frame`},
		{"frame above the range", []string{"-f", "1,4"}, "", cli.ExitUsage, `"4" is not a frame`},
		{"empty frame", []string{"-f", "1,"}, "", cli.ExitUsage, `"" is not a frame`},
		{"repeated frame", []string{"-f", "6,-1"}, "", cli.ExitUsage, "frame -1 is selected more than one time"},
		{"negative line width", []string{"-w", "-1"}, "", cli.ExitUsage, "the line width -1 is negative"},
		{"negative thread count", []string{"-j", "-1"}, "", cli.ExitUsage, `"-1" is not a positive number or max`},
		{"zero threads", []string{"--threads=0"}, "", cli.ExitUsage, `"0" is not a positive number or max`},
		{"unknown thread count", []string{"--threads=all"}, "", cli.ExitUsage, `"all" is not a positive number or max`},

		{"missing input file", []string{missing}, "", cli.ExitFailure, "no such file or directory"},
		{"input directory", []string{t.TempDir()}, "", cli.ExitFailure, "is a directory"},
		{"text before the first header", nil, "\nATG\n", cli.ExitFailure, "line 2: text before the first header"},
		{"empty header", nil, ">\nATG\n", cli.ExitFailure, "line 1: empty header"},
		{"invalid symbol", nil, ">a x\nATG\nAT*\n", cli.ExitFailure, `line 3: record "a": invalid symbol at byte 5 of the sequence: '*'`},
		{"protein input", nil, ">a\nMKLV\n", cli.ExitFailure, `line 2: record "a": invalid symbol at byte 2 of the sequence: 'L'`},

		{"T and U", nil, "\n>a x\nATG\nAUG\n", cli.ExitFailure, `line 2: record "a": the sequence contains both T and U`},
		{"t and u", nil, ">a\natgu\n", cli.ExitFailure, `line 1: record "a": the sequence contains both T and U`},

		{"missing output directory", []string{"-o", missing}, ">a\nATG\n", cli.ExitFailure, "no such file or directory"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runText(tc.args, tc.input)
			if code != tc.wantCode {
				t.Errorf("exit code %d, want %d", code, tc.wantCode)
			}
			if stdout != "" {
				t.Errorf("stdout is not empty: %q", stdout)
			}
			if !strings.HasPrefix(stderr, "ribo translate: ") || !strings.Contains(stderr, tc.wantStderr) {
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
	for _, option := range []string{"--transl-table", "--frame", "--append-frame", "--out-file", "--line-width", "--threads"} {
		if !strings.Contains(stderr, option) {
			t.Errorf("the help text does not contain %s", option)
		}
	}
}

// manyRecords returns FASTA text with more protein than the output buffer holds.
func manyRecords(count int) (input, output string) {
	var in, out strings.Builder
	for i := 0; i < count; i++ {
		fmt.Fprintf(&in, ">r%d\n%s\n", i, strings.Repeat("ATGTTT", 50))
		fmt.Fprintf(&out, ">r%d\n%s\n", i, strings.Repeat("MF", 50))
	}
	return in.String(), out.String()
}

// TestOutputBeforeError checks that the output holds the complete records
// before an error, and no part of the invalid record.
func TestOutputBeforeError(t *testing.T) {
	input, output := manyRecords(2000)
	for name, invalid := range map[string]string{
		"invalid symbol": ">bad\nATGTTT\nAT?\n",
		"T and U":        ">bad\nATGTTT\nAUG\n",
		"empty header":   ">\nATG\n",
	} {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := runText([]string{"-w", "0"}, input+invalid+">next\nATG\n")
			if code != cli.ExitFailure || stderr == "" {
				t.Errorf("exit code %d, stderr %q", code, stderr)
			}
			if stdout != output {
				t.Errorf("got %d bytes, want the %d bytes of the valid records", len(stdout), len(output))
			}
		})
	}
}

func TestSourceError(t *testing.T) {
	cause := errors.New("lost connection")
	for _, tc := range []struct{ name, input, wantStdout, wantStderr string }{
		{"first record", ">a\nATG\nAT", "", "ribo translate: lost connection\n"},
		{"later record", "\n>a x\nATG\n>b\nATG\n", ">a x\nM\n", "ribo translate: read after line 2, record \"a\": lost connection\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			input := io.MultiReader(strings.NewReader(tc.input), iotest.ErrReader(cause))
			if code := Run(nil, input, &stdout, &stderr); code != cli.ExitFailure {
				t.Errorf("exit code %d, want %d", code, cli.ExitFailure)
			}
			if stdout.String() != tc.wantStdout || stderr.String() != tc.wantStderr {
				t.Errorf("stdout %q, stderr %q", stdout.String(), stderr.String())
			}
		})
	}
}

// limitedWriter returns an error after a number of bytes.
type limitedWriter struct {
	left int
	err  error
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if len(p) > w.left {
		return w.left, w.err
	}
	w.left -= len(p)
	return len(p), nil
}

func TestWriteError(t *testing.T) {
	input, _ := manyRecords(2000)
	for name, output := range map[string]*limitedWriter{
		"first write": {0, syscall.ENOSPC},
		"later write": {100_000, syscall.ENOSPC},
		"closed pipe": {0, syscall.EPIPE},
	} {
		for size, text := range map[string]string{"short output": ">a\nATG\n", "long output": input} {
			if output.left >= len(text) {
				continue
			}
			t.Run(name+", "+size, func(t *testing.T) {
				var stderr bytes.Buffer
				code := Run(nil, strings.NewReader(text), &limitedWriter{output.left, output.err}, &stderr)
				want := fmt.Sprintf("ribo translate: %v\n", output.err)
				if code != cli.ExitFailure || stderr.String() != want {
					t.Errorf("exit code %d, stderr %q, want %d and %q", code, stderr.String(), cli.ExitFailure, want)
				}
			})
		}
	}
}

// TestWriteErrorStopsInput checks that the command does not read the complete
// input after an output error.
func TestWriteErrorStopsInput(t *testing.T) {
	input := &repeatedRecord{record: ">a\n" + strings.Repeat("ATG", 1000) + "\n", count: 10_000}
	if code := Run(nil, input, &limitedWriter{0, syscall.ENOSPC}, io.Discard); code != cli.ExitFailure {
		t.Errorf("exit code %d, want %d", code, cli.ExitFailure)
	}
	if input.count < 9_000 {
		t.Errorf("the command read %d of 10,000 records after the error", 10_000-input.count)
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	input, output := filepath.Join(dir, "in.fas"), filepath.Join(dir, "out.fas")
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name, want string) {
		t.Helper()
		got, err := os.ReadFile(name)
		if err != nil || string(got) != want {
			t.Errorf("%s: got %q and error %v, want %q", name, got, err, want)
		}
	}
	write(input, ">a\nATG\n")
	write(output, strings.Repeat("old text\n", 100))

	// The file argument has priority over stdin, and -o leaves stdout empty.
	code, stdout, stderr := runText([]string{"-o", output, input}, ">stdin\nTTT\n")
	if code != cli.ExitOK || stdout != "" || stderr != "" {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	check(output, ">a\nM\n")

	code, stdout, _ = runText([]string{input}, "")
	if code != cli.ExitOK || stdout != ">a\nM\n" {
		t.Errorf("exit code %d, stdout %q", code, stdout)
	}

	// An output that is also the input keeps its content.
	link := filepath.Join(dir, "link.fas")
	if err := os.Symlink(input, link); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = runText([]string{"--out-file", link, input}, "")
	if code != cli.ExitFailure || !strings.Contains(stderr, "is the input and the output") {
		t.Errorf("exit code %d, stderr %q", code, stderr)
	}
	check(input, ">a\nATG\n")

	// The same rule applies to a file that the shell opens as stdin.
	stdin, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	if code := Run([]string{"-o", input}, stdin, io.Discard, io.Discard); code != cli.ExitFailure {
		t.Errorf("exit code %d, want %d", code, cli.ExitFailure)
	}
	check(input, ">a\nATG\n")
}

// repeatedRecord is an input of count equal records without a complete copy.
type repeatedRecord struct {
	record string
	count  int
	rest   string
}

func (r *repeatedRecord) Read(p []byte) (int, error) {
	if r.rest == "" {
		if r.count == 0 {
			return 0, io.EOF
		}
		r.count--
		r.rest = r.record
	}
	n := copy(p, r.rest)
	r.rest = r.rest[n:]
	return n, nil
}

// TestMemory checks that the allocated bytes do not depend on the record count.
func TestMemory(t *testing.T) {
	record := ">a description\n" + strings.Repeat("ACGTTGCA", 1000) + "\n"
	allocated := func(count int) uint64 {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		if code := Run([]string{"-f", "6", "-F"}, &repeatedRecord{record: record, count: count}, io.Discard, io.Discard); code != cli.ExitOK {
			t.Fatalf("exit code %d", code)
		}
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	allocated(1) // The first call can include one-time costs.
	few, many := allocated(10), allocated(2_000)
	t.Logf("allocated bytes: %d for 10 records, %d for 2,000 records", few, many)
	if many > few+16*1024 {
		t.Errorf("2,000 records allocate %d bytes, and 10 records allocate %d", many, few)
	}
}
