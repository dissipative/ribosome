package bioio_test

import (
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
)

// TestAlphabetsMatchConstructors compares the validation of a FASTAReader with
// the constructors of the sequence package for each byte.
func TestAlphabetsMatchConstructors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		alphabet string
		accepts  func(string) bool
	}{
		{"DNA", bioio.DNAAlphabet, func(s string) bool { _, err := sequence.NewDNASequence(s); return err == nil }},
		{"RNA", bioio.RNAAlphabet, func(s string) bool { _, err := sequence.NewRNASequence(s); return err == nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for b := 0; b < 256; b++ {
				if b == '\n' {
					continue // a line break of the input, not a symbol
				}
				text := "A" + string([]byte{byte(b)}) + "A"
				reader := bioio.NewFASTAReader(strings.NewReader(">a\n" + text))
				reader.SetAlphabet(tc.alphabet)
				if _, err := reader.Read(); (err == nil) != tc.accepts(text) {
					t.Errorf("byte %#x: the reader returns %v", b, err)
				}
			}
		})
	}
}
