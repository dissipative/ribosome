// Package orf implements the command "ribo orf".
package orf

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/sequence"
)

const description = `Find the open reading frames (ORFs) of each DNA or RNA record of a FASTA or GenBank file, and write their proteins as FASTA.
Without a file argument, or with "-", the command reads stdin.

An ORF starts at a start codon and ends after the first stop codon of its frame. A record without a complete ORF gives no output, and many gene fragments have none.
For each stop codon, the command writes only the longest ORF. The first amino acid is always M.

The header gives the positions in the source record: start counts from zero, and end is the position after the last base. For a reverse frame, start is also less than end. The codons include the start codon and the stop codon.

A codon with a gap or an ambiguity symbol does not start or end an ORF.
A record with both T and U, or with a symbol outside the IUPAC nucleotide alphabet, is an error.
After an error, the output holds the ORFs of the records before the invalid record.

For GenBank input, the header of a record is the accession number with the version, and then the definition. The command does not use the features, so /transl_table has no effect, and --transl-table selects the table.

Exit codes: 0 success, 1 input or output error, 2 usage error.`

var command = cli.Command{Name: "ribo orf", Usage: "[options] [file]", Description: description}

type options struct {
	Table     int        `short:"T" long:"transl-table" value-name:"ID" default:"1" description:"NCBI genetic code table"`
	Frames    cli.Frames `short:"f" long:"frame" value-name:"LIST" default:"6" description:"frames, separated by commas: 1, 2, 3, -1, -2, -3, or 6 for all six frames"`
	MinCodons int        `short:"m" long:"min-codons" value-name:"N" default:"10" description:"minimum number of codons"`
	Starts    codonList  `short:"s" long:"start" value-name:"LIST" description:"start codons, separated by commas, in place of the start codons of the table"`
	AllStarts bool       `short:"a" long:"all-starts" description:"write an ORF for each start codon, also inside another ORF"`
	TSV       bool       `long:"tsv" description:"write a table with the positions and codons, and no proteins"`
	InFormat  cli.Format `short:"i" long:"in-format" value-name:"FORMAT" default:"auto" description:"input format: auto, fasta, or genbank. With auto, LOCUS as the first word of the input selects genbank"`
	OutFile   string     `short:"o" long:"out-file" value-name:"FILE" default:"-" description:"output file, or - for stdout"`
	LineWidth int        `short:"w" long:"line-width" value-name:"N" default:"60" description:"maximum length of a sequence line, or 0 for one line"`

	codons sequence.CodonTable // from Table and Starts
}

// codonList is the value of the start codon option, as uppercase RNA.
type codonList []string

// UnmarshalFlag adds the codons of one option value to the list.
func (l *codonList) UnmarshalFlag(value string) error {
	for _, text := range strings.Split(value, ",") {
		codon := strings.ReplaceAll(strings.ToUpper(text), "T", "U")
		if len(codon) != 3 || strings.Trim(codon, "ACGU") != "" {
			return fmt.Errorf("%q is not a codon of A, C, G, T, and U", text)
		}
		*l = append(*l, codon)
	}
	return nil
}

// Run executes the command with the arguments after its name and returns the
// exit code. It writes only the ORFs to stdout. The help text and all
// diagnostics go to stderr.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, file, err := parse(args)
	return command.Run(err, stderr, func() error {
		return cli.Transform(file, opts.OutFile, stdin, stdout, func(r io.Reader, w io.Writer) error {
			return findAll(opts, cli.NewReader(r, opts.InFormat), newWriter(opts, w))
		})
	})
}

// parse returns the valid options and the input file name.
func parse(args []string) (opts options, file string, err error) {
	files, err := command.Parse(args, &opts)
	if err != nil {
		return opts, "", err
	}
	if file, err = cli.InputFile(files); err != nil {
		return opts, "", err
	}
	if opts.MinCodons < 1 {
		return opts, "", fmt.Errorf("the minimum of %d codons is less than one", opts.MinCodons)
	}
	if err := errors.Join(opts.Frames.Check(), cli.CheckLineWidth(opts.LineWidth)); err != nil {
		return opts, "", err
	}
	if opts.codons, err = cli.CodonTable(opts.Table); err != nil {
		return opts, "", err
	}
	if len(opts.Starts) > 0 {
		clear(opts.codons.StartCodons)
		for _, codon := range opts.Starts {
			opts.codons.StartCodons[codon] = opts.codons.Codons[codon]
		}
	}
	return opts, file, nil
}

// findAll writes the ORFs of each record. After an error, it still writes the
// ORFs of the records before the error.
func findAll(opts options, reader cli.Reader, w writer) error {
	err := findRecords(opts, reader, w)
	if flushErr := w.Flush(); err == nil {
		err = flushErr
	}
	return err
}

func findRecords(opts options, reader cli.Reader, w writer) error {
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := cli.Molecule(record); err != nil {
			return err
		}
		number := 0
		err = find(opts, record.Sequence, func(orf result) error {
			number++
			return w.Write(record, number, orf)
		})
		if err != nil {
			return err
		}
	}
}
