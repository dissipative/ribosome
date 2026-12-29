package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRead(t *testing.T) {
	name := filepath.Join(t.TempDir(), "x.fas")
	for _, tc := range []struct{ text, mode, want string }{
		{">a d\nAC\nGn\n>b\n\n", "validate", "2 4"},
		{">a d\nAC\nG!\n", "sequence", "1 4"},
		{">a d\nAC\nG!\n", "validate", ""},
		{">a\nC\n", "hash", "795d8981f195e2cb"},
		{">a\nC\n", "count", ""},
	} {
		if err := os.WriteFile(name, []byte(tc.text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := read(tc.mode, name); got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("%s of %q: got %q and error %v, want %q", tc.mode, tc.text, got, err, tc.want)
		}
	}
}
