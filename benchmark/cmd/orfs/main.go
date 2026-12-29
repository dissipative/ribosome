// Command orfs finds the ORFs of a DNA FASTA file with Set.FindORFs and writes
// their proteins in the format of "orfipy --pep". It gives the cost of the library
// for many records in a complete process. The command "ribo orf" has another
// output format, and it searches one record at a time.
//
// Usage: orfs <minimum> <input> <output>
//
// <minimum> is the minimum length in bases without the stop codon, as in orfipy.
// It must be a multiple of three.
//
// FindORFs returns one ORF for each start codon. orfipy reports only the
// longest ORF for each stop codon, so this program writes only that ORF. The
// search for the other ORFs is part of the time.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/dissipative/ribosome/pkg/sets"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: orfs <minimum> <input> <output>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, "orfs:", err)
		os.Exit(1)
	}
}

func run(minimum, input, output string) error {
	bases, err := strconv.Atoi(minimum)
	if err != nil || bases < 3 || bases%3 != 0 {
		return fmt.Errorf("the minimum %q is not a positive multiple of three", minimum)
	}
	records, err := bioio.ReadFile(input, bioio.Fasta)
	if err != nil {
		return err
	}
	out, err := os.Create(output)
	if err != nil {
		return err
	}
	return errors.Join(writeORFs(records, bases, out), out.Close())
}

func writeORFs(records []record.Record, minimum int, out io.Writer) error {
	table, err := sequence.GetCodonTable(sequence.Standard)
	if err != nil {
		return err
	}
	for i := range records {
		dna, err := sequence.NewDNASequence(records[i].Sequence.String())
		if err != nil {
			return err
		}
		records[i].Sequence = record.NewSequence(string(dna.Transcribe()))
	}
	// ORF.Codons includes the stop codon.
	results, err := sets.NewRNASet(records).FindORFs(minimum/3+1, &table)
	if err != nil {
		return err
	}

	w := bufio.NewWriterSize(out, 1<<16)
	letters := strings.NewReplacer("U", "T")
	for i, result := range results {
		name, _, _ := strings.Cut(result.ID, " ")
		rna := records[i].Sequence.String()
		number, previous := 0, sequence.ORF{}
		for _, orf := range result.ORFs {
			// The ORFs of a frame are in the order of their start codons, so
			// the first ORF with a stop codon is the longest one.
			if orf.Frame == previous.Frame && orf.End == previous.End {
				continue
			}
			previous = orf
			number++
			stop := orf.End - 3
			fmt.Fprintf(w, ">%s_ORF.%d [%d-%d](+) type:complete length:%d frame:%d start:%s stop:%s\n", name, number,
				orf.Start, stop, stop-orf.Start, orf.Frame, letters.Replace(rna[orf.Start:orf.Start+3]), letters.Replace(rna[stop:orf.End]))
			protein := string(orf.ProteinSeq[:orf.Codons-1])
			for len(protein) > 62 {
				w.WriteString(protein[:62])
				w.WriteByte('\n')
				protein = protein[62:]
			}
			w.WriteString(protein)
			w.WriteByte('\n')
		}
	}
	// The writer keeps its first error.
	return w.Flush()
}
