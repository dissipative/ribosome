// Command revcomp writes the reverse complement of each record of a DNA FASTA
// file, with 60 bases in each line. The ribo command has no such operation, so
// this program gives the cost of the library in a complete process.
//
// Usage: revcomp <input> <output>
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: revcomp <input> <output>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "revcomp:", err)
		os.Exit(1)
	}
}

func run(input, output string) error {
	in, err := os.Open(input)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(output)
	if err != nil {
		return err
	}
	return errors.Join(reverseComplement(in, out), out.Close())
}

func reverseComplement(r io.Reader, w io.Writer) error {
	reader := bioio.NewFASTAReader(r)
	reader.SetAlphabet(bioio.DNAAlphabet)
	writer := bioio.NewFASTAWriter(w)
	writer.SetLineWidth(60)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return writer.Flush()
		}
		if err != nil {
			return err
		}
		// The reader validated the symbols, so the constructor is not necessary.
		record.Sequence = []byte(sequence.DNASequence(record.Sequence).ReverseComplement())
		if err := writer.Write(record); err != nil {
			return err
		}
	}
}
