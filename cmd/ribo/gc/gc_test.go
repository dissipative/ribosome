package gc

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
)

func runText(args []string, input string) (code int, stdout, stderr string) {
	var out, diagnostics bytes.Buffer
	code = Run(args, strings.NewReader(input), &out, &diagnostics)
	return code, out.String(), diagnostics.String()
}

func TestOutput(t *testing.T) {
	for _, tc := range []struct{ name, args, input, want string }{
		{"empty input", "", "", ""},
		{"DNA", "", ">a x y\nATGC\n", "a\t4\t0.500000\t0\n"},
		{"RNA", "-", ">a\nAUGG\n", "a\t4\t0.500000\t0\n"},
		{"lowercase", "-o -", ">a\natgcggacgt\n", "a\t10\t0.600000\t0\n"},
		{"ambiguity symbols", "", ">a\nGCGCNNNN\n", "a\t8\t0.500000\t4\n"},
		{"S is G or C but not one base", "", ">a\nSSSG\n", "a\t4\t0.250000\t3\n"},
		{"each symbol that is not one base", "", ">a\nRYSWKMBDHVN-ryswkmbdhvn\n", "a\t23\t0.000000\t23\n"},
		{"rounding", "", ">a\nGAA\n>b\nGCA\n", "a\t3\t0.333333\t0\nb\t3\t0.666667\t0\n"},
		{"record without bases", "", ">a\n>b\nG\n", "a\t0\t0.000000\t0\nb\t1\t1.000000\t0\n"},
		{"several lines, CRLF, and numbers", "", ">a\r\n1 AT GC\r\n5 G\r\n", "a\t5\t0.600000\t0\n"},
		{"tab after the ID, and equal IDs", "", ">a\tb\nA\n> a c\nC\n", "a\t1\t0.000000\t0\na\t1\t1.000000\t0\n"},
		{"DNA and RNA records", "", ">a\nT\n>b\nU\n", "a\t1\t0.000000\t0\nb\t1\t0.000000\t0\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runText(strings.Fields(tc.args), tc.input)
			if code != cli.ExitOK || stderr != "" {
				t.Fatalf("exit code %d, stderr %q", code, stderr)
			}
			if want := "id\tlength\tgc\tother\n" + tc.want; stdout != want {
				t.Errorf("got %q, want %q", stdout, want)
			}
		})
	}
}

// TestOutputMatchesReference compares random records with counts of the text.
func TestOutputMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var input, want strings.Builder
	want.WriteString("id\tlength\tgc\tother\n")
	for i := range 500 {
		alphabet := []string{"ACGT", "acguACGU", "ACGTRYSWKMBDHVN-acgtryswkmbdhvn"}[i%3]
		text := make([]byte, rng.Intn(2_000))
		for j := range text {
			text[j] = alphabet[rng.Intn(len(alphabet))]
		}
		upper := strings.ToUpper(string(text))
		gc := strings.Count(upper, "G") + strings.Count(upper, "C")
		other := len(text) - gc - strings.Count(upper, "A") - strings.Count(upper, "T") - strings.Count(upper, "U")
		fmt.Fprintf(&input, ">r%d\n%s\n", i, text)
		fmt.Fprintf(&want, "r%d\t%d\t%.6f\t%d\n", i, len(text), float64(gc)/max(float64(len(text)), 1), other)
	}
	code, stdout, stderr := runText(nil, input.String())
	if code != cli.ExitOK || stderr != "" || stdout != want.String() {
		t.Errorf("exit code %d, stderr %q, and %d bytes, want equal text of %d bytes", code, stderr, len(stdout), want.Len())
	}
}

func TestErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing", "file")
	for _, tc := range []struct {
		name       string
		args       []string
		input      string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"unknown option", []string{"--frame", "1"}, "", cli.ExitUsage, "", "unknown flag `frame'"},
		{"two files", []string{"a", "b"}, "", cli.ExitUsage, "", "got 2 file arguments"},
		{"missing input file", []string{missing}, "", cli.ExitFailure, "", "no such file or directory"},
		{"missing output directory", []string{"-o", missing}, ">a\nA\n", cli.ExitFailure, "", "no such file or directory"},
		{"text before the first header", nil, "ATG\n", cli.ExitFailure, header, "line 1: text before the first header"},
		{"invalid symbol", nil, ">a\nG\n>b\nA*\n>c\nG\n", cli.ExitFailure, header + "a\t1\t1.000000\t0\n", `line 4: record "b": invalid symbol at byte 1`},
		{"T and U", nil, ">a\nG\n>b\nTU\n>c\nG\n", cli.ExitFailure, header + "a\t1\t1.000000\t0\n", `line 3: record "b": the sequence contains both T and U`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runText(tc.args, tc.input)
			if code != tc.wantCode || stdout != tc.wantStdout {
				t.Errorf("exit code %d and stdout %q, want %d and %q", code, stdout, tc.wantCode, tc.wantStdout)
			}
			if !strings.HasPrefix(stderr, "ribo gc: ") || !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr %q does not contain %q", stderr, tc.wantStderr)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	code, stdout, stderr := runText([]string{"--help"}, "")
	if code != cli.ExitOK || stdout != "" || !strings.Contains(stderr, "ribo gc [options] [file]") || !strings.Contains(stderr, "--out-file") {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	input, output := filepath.Join(dir, "in.fas"), filepath.Join(dir, "out.tsv")
	const text = ">a\nGC\n"
	if err := os.WriteFile(input, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, stdout, stderr := runText([]string{"-o", output, input}, ""); code != cli.ExitOK || stdout != "" || stderr != "" {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if got, err := os.ReadFile(output); err != nil || string(got) != header+"a\t2\t1.000000\t0\n" {
		t.Errorf("got %q and error %v", got, err)
	}
	if code, _, stderr := runText([]string{"-o", input, input}, ""); code != cli.ExitFailure || !strings.Contains(stderr, "is the input and the output") {
		t.Errorf("equal files: exit code %d, stderr %q", code, stderr)
	}
	if got, err := os.ReadFile(input); err != nil || string(got) != text {
		t.Errorf("the input is now %q, error %v", got, err)
	}
}

func TestSourceError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	input := io.MultiReader(strings.NewReader(">a\nG\n>b\nG\n"), iotest.ErrReader(errors.New("lost connection")))
	if code := Run(nil, input, &stdout, &stderr); code != cli.ExitFailure {
		t.Errorf("exit code %d, want %d", code, cli.ExitFailure)
	}
	if want := "ribo gc: read after line 1, record \"a\": lost connection\n"; stdout.String() != header+"a\t1\t1.000000\t0\n" || stderr.String() != want {
		t.Errorf("stdout %q, stderr %q", stdout.String(), stderr.String())
	}
}

// fullDisk returns an error for each write.
type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("no space") }

// TestWriteError checks a short output, which only the last flush writes, and an
// output above the buffer size. The command then does not read all records.
func TestWriteError(t *testing.T) {
	for name, count := range map[string]int{"short output": 1, "long output": 100_000} {
		t.Run(name, func(t *testing.T) {
			var stderr bytes.Buffer
			input := strings.NewReader(strings.Repeat(">a\nG\n", count))
			if code := Run(nil, input, fullDisk{}, &stderr); code != cli.ExitFailure || stderr.String() != "ribo gc: no space\n" {
				t.Errorf("exit code %d, stderr %q", code, stderr.String())
			}
			if count > 1 && input.Len() < int(input.Size()/2) {
				t.Errorf("the command read %d of %d bytes after the error", input.Size()-int64(input.Len()), input.Size())
			}
		})
	}
}

// TestMemory checks that the memory per record does not depend on the record count.
func TestMemory(t *testing.T) {
	allocated := func(count int) uint64 {
		input := strings.NewReader(strings.Repeat(">a\n"+strings.Repeat("ACGT", 25)+"\n", count))
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		if err := writeTable(cli.NewReader(input, cli.Auto), io.Discard); err != nil {
			t.Fatal(err)
		}
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	// One copy of the sequence for each record: 112 bytes and the interface value.
	if few, many := allocated(10), allocated(10_010); many-few > 10_000*200 {
		t.Errorf("10,000 more records allocate %d bytes", many-few)
	}
}
