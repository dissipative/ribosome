package main

import (
	"bufio"
	"bytes"
	"fmt"
	"go/format"
	"os"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/internal/parser"
	"github.com/dissipative/ribosome/pkg/sequence"
)

// prtText writes the tables in the format of the NCBI file gc.prt. The base
// lines of that file are equal for all tables, in the base order TCAG.
func prtText(tables []sequence.CodonTable) string {
	var text strings.Builder
	text.WriteString("--****\nGenetic-code-table ::= {\n")
	for _, table := range tables {
		var aminoAcids, roles, base1, base2, base3 []byte
		for i := 0; i < 64; i++ {
			x, y, z := "TCAG"[i>>4], "TCAG"[i>>2&3], "TCAG"[i&3]
			base1, base2, base3 = append(base1, x), append(base2, y), append(base3, z)
			codon := strings.ReplaceAll(string([]byte{x, y, z}), "T", "U")
			role := byte('-')
			if _, ok := table.StartCodons[codon]; ok {
				role = 'M'
			}
			if _, ok := table.StopCodons[codon]; ok {
				role = '*'
			}
			aminoAcids, roles = append(aminoAcids, byte(table.Codons[codon])), append(roles, role)
		}
		fmt.Fprintf(&text, " {\n  name \"%s\" ,\n", table.Name)
		if table.Description != "" {
			fmt.Fprintf(&text, "  name \"%s\" ,\n", table.Description)
		}
		fmt.Fprintf(&text, "  id %d ,\n  ncbieaa  \"%s\",\n  sncbieaa \"%s\"\n", table.ID, aminoAcids, roles)
		fmt.Fprintf(&text, "  -- Base1  %s\n  -- Base2  %s\n  -- Base3  %s\n },\n", base1, base2, base3)
	}
	text.WriteString("}\n")
	return text.String()
}

// TestGeneratedFile checks that the parser and the template still produce the
// committed file from the data of its tables. It does not read the NCBI file.
func TestGeneratedFile(t *testing.T) {
	if err := os.Chdir("../.."); err != nil { // the generator runs in the root directory
		t.Fatal(err)
	}
	tables, err := parser.ParsePRTCodonTables(bufio.NewScanner(strings.NewReader(prtText(sequence.CodonTables()))))
	if err != nil {
		t.Fatal(err)
	}
	var code bytes.Buffer
	if err := generateCode(&code, tables); err != nil {
		t.Fatal(err)
	}
	got, err := format.Source(code.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	// The comment lines hold the generation time.
	_, got, _ = bytes.Cut(got, []byte("package sequence\n"))
	_, want, _ = bytes.Cut(want, []byte("package sequence\n"))
	if len(want) == 0 || !bytes.Equal(got, want) {
		t.Fatalf("the output has %d bytes and is not equal to %s with %d bytes", len(got), outputFile, len(want))
	}
}
