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
		{"help", []string{"--help"}, 0, "", "Usage: ribo "},
		{"version", []string{"--version"}, 0, "ribo " + version() + "\n", ""},
		{"no command", nil, 2, "", "a command is necessary"},
		{"unknown command", []string{"orf"}, 2, "", `unknown command "orf"`},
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
