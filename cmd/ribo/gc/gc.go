// Package gc implements the command "ribo gc".
package gc

import (
	"bufio"
	"io"
	"strconv"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/sequence"
)

const description = `Write a table with the GC content of each DNA or RNA record of a FASTA or GenBank file.
Without a file argument, or with "-", the command reads stdin.

Tabs separate the columns:
id: the first word of the header, or the accession number with the version for GenBank input.
length: the number of symbols, with gaps and ambiguity symbols.
gc: the number of G and C, divided by the length. An empty record gives 0.
other: the number of symbols other than A, C, G, T, and U.

A record with both T and U, or with a symbol outside the IUPAC nucleotide alphabet, is an error.
After an error, the output holds the rows of the records before the invalid record.

Exit codes: 0 success, 1 input or output error, 2 usage error.`

const header = "id\tlength\tgc\tother\n"

var command = cli.Command{Name: "ribo gc", Usage: "[options] [file]", Description: description}

type options struct {
	InFormat cli.Format `short:"i" long:"in-format" value-name:"FORMAT" default:"auto" description:"input format: auto, fasta, or genbank. With auto, LOCUS as the first word of the input selects genbank"`
	OutFile  string     `short:"o" long:"out-file" value-name:"FILE" default:"-" description:"output file, or - for stdout"`
}

// Run executes the command with the arguments after its name and returns the
// exit code. It writes only the table to stdout. The help text and all
// diagnostics go to stderr.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var opts options
	var file string
	files, err := command.Parse(args, &opts)
	if err == nil {
		file, err = cli.InputFile(files)
	}
	return command.Run(err, stderr, func() error {
		return cli.Transform(file, opts.OutFile, stdin, stdout, func(r io.Reader, w io.Writer) error {
			return writeTable(cli.NewReader(r, opts.InFormat), w)
		})
	})
}

// writeTable writes one row for each record to w. After an error, it still
// writes the rows before the error.
func writeTable(reader cli.Reader, w io.Writer) error {
	output := bufio.NewWriterSize(w, 64<<10)
	err := writeRows(reader, output)
	if flushErr := output.Flush(); err == nil {
		err = flushErr
	}
	return err
}

func writeRows(reader cli.Reader, w *bufio.Writer) error {
	if _, err := w.WriteString(header); err != nil {
		return err
	}
	var row []byte // the buffer for all rows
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
		row = append(append(row[:0], record.ID()...), '\t')
		row = append(strconv.AppendInt(row, int64(len(record.Sequence)), 10), '\t')
		// GCContent counts only G and C, so the type also applies to RNA.
		row = append(strconv.AppendFloat(row, sequence.GCContent(sequence.DNASequence(record.Sequence)), 'f', 6, 64), '\t')
		row = append(strconv.AppendInt(row, int64(countOther(record.Sequence)), 10), '\n')
		if _, err := w.Write(row); err != nil {
			return err
		}
	}
}

// bases holds the symbols that are one base.
var bases = [256]bool{'A': true, 'C': true, 'G': true, 'T': true, 'U': true, 'a': true, 'c': true, 'g': true, 't': true, 'u': true}

// countOther returns the number of gaps and ambiguity symbols.
func countOther(symbols []byte) int {
	count := 0
	for _, symbol := range symbols {
		if !bases[symbol] {
			count++
		}
	}
	return count
}
