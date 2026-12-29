package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"translate", []string{"translate", "-f", "-1"}, 0, ">a\nH\n", ""},
		{"gc", []string{"gc"}, 0, "id\tlength\tgc\tother\na\t3\t0.333333\t0\n", ""},
		{"tables", []string{"tables", "1"}, 0, "id\t1\nname\tStandard\nstart\tAUG CUG UUG\nstop\tUAA UAG UGA\n", ""},
		{"help", []string{"--help"}, 0, "", "Usage: ribo "},
		{"version", []string{"--version"}, 0, "ribo " + version() + "\n", ""},
		{"no command", nil, 2, "", "a command is necessary"},
		{"unknown command", []string{"find"}, 2, "", `unknown command "find"`},
		{"usage error of a command", []string{"translate", "a", "b"}, 2, "", "got 2 file arguments"},
		{"input error of a command", []string{"translate", "testdata/missing"}, 1, "", "no such file"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, strings.NewReader(">a\nATG\n"), &stdout, &stderr)
			if code != tc.wantCode || stdout.String() != tc.wantStdout {
				t.Errorf("exit code %d, stdout %q, want %d and %q", code, stdout.String(), tc.wantCode, tc.wantStdout)
			}
			if (tc.wantStderr == "") != (stderr.Len() == 0) || !strings.Contains(stderr.String(), tc.wantStderr) {
				t.Errorf("stderr %q does not match %q", stderr.String(), tc.wantStderr)
			}
		})
	}
}
