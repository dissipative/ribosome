package tables

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/sequence"
)

func runText(args ...string) (code int, stdout, stderr string) {
	var out, diagnostics bytes.Buffer
	code = Run(args, &out, &diagnostics)
	return code, out.String(), diagnostics.String()
}

// The expected texts are literal values, so they do not depend on the maps of the library.
func TestShow(t *testing.T) {
	for id, want := range map[string]string{
		"1": "id\t1\nname\tStandard\nstart\tAUG CUG UUG\nstop\tUAA UAG UGA\n",
		"2": "id\t2\nname\tVertebrate Mitochondrial\nstart\tAUA AUC AUG AUU GUG\nstop\tAGA AGG UAA UAG\n",
		"5": "id\t5\nname\tInvertebrate Mitochondrial\nstart\tAUA AUC AUG AUU GUG UUG\nstop\tUAA UAG\n",
	} {
		for range 5 { // a map has another order in each run
			if code, stdout, stderr := runText(id); code != cli.ExitOK || stdout != want || stderr != "" {
				t.Fatalf("table %s: exit code %d, stdout %q, stderr %q, want %q", id, code, stdout, stderr, want)
			}
		}
	}
}

func TestList(t *testing.T) {
	code, stdout, stderr := runText()
	if code != cli.ExitOK || stderr != "" {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if len(lines) != 1+27 || lines[0] != "id\tname" || lines[1] != "1\tStandard" || lines[27] != "33\tCephalodiscidae Mitochondrial" {
		t.Errorf("got %d lines: %q", len(lines), lines)
	}
	previous := 0
	for _, line := range lines[1:] {
		var id int
		if _, err := fmt.Sscanf(line, "%d\t", &id); err != nil || id <= previous || strings.Count(line, "\t") != 1 {
			t.Errorf("line %q after table %d, error %v", line, previous, err)
		}
		if table, err := sequence.GetCodonTable(sequence.TableID(id)); err != nil || line != fmt.Sprintf("%d\t%s", id, table.Name) {
			t.Errorf("line %q, table %q, error %v", line, table.Name, err)
		}
		previous = id
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"7"}, `codon table no. 7 not found, and "ribo tables" lists all tables`},
		{[]string{"0"}, "codon table no. 0 not found"},
		{[]string{"x"}, `"x" is not the number of a table`},
		{[]string{""}, `"" is not the number of a table`},
		{[]string{"1", "2"}, "got 2 arguments, want one ID or none"},
		{[]string{"-T"}, "unknown flag `T'"},
	} {
		code, stdout, stderr := runText(tc.args...)
		if code != cli.ExitUsage || stdout != "" || !strings.HasPrefix(stderr, "ribo tables: ") || !strings.Contains(stderr, tc.want) {
			t.Errorf("%q: exit code %d, stdout %q, stderr %q, want %q", tc.args, code, stdout, stderr, tc.want)
		}
	}
	if code, stdout, stderr := runText("--help"); code != cli.ExitOK || stdout != "" || !strings.Contains(stderr, "ribo tables [options] [id]") {
		t.Errorf("help: exit code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// fullDisk returns an error for each write.
type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("no space") }

func TestWriteError(t *testing.T) {
	var stderr bytes.Buffer
	if code := Run(nil, fullDisk{}, &stderr); code != cli.ExitFailure || stderr.String() != "ribo tables: no space\n" {
		t.Errorf("exit code %d, stderr %q", code, stderr.String())
	}
}
