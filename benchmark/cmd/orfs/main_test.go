package main

import (
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio"
)

func TestWriteORFs(t *testing.T) {
	// The nested ORF at position 6 has the stop codon of the first ORF.
	in := ">a d\nATGGTGATGGTGTGA\n>b\nCATGTAACTG\n>c\n" + "ATG" + strings.Repeat("AAA", 62) + "TAA\n"
	want := ">a_ORF.1 [0-12](+) type:complete length:12 frame:1 start:ATG stop:TGA\nMVMV\n" +
		">b_ORF.1 [1-4](+) type:complete length:3 frame:2 start:ATG stop:TAA\nM\n" +
		">c_ORF.1 [0-189](+) type:complete length:189 frame:1 start:ATG stop:TAA\nM" + strings.Repeat("K", 61) + "\nK\n"
	records, err := bioio.ReadFASTAStream(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := writeORFs(records, 3, &out); err != nil || out.String() != want {
		t.Errorf("got %q and error %v, want %q", out.String(), err, want)
	}
	if err := run("4", "x", "y"); err == nil {
		t.Error("no error for a minimum of 4")
	}
}
