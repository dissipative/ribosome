package orf

import (
	"bufio"
	"fmt"
	"io"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/bioio"
)

// writer writes the ORFs in one output format. number counts the ORFs of the
// record from 1.
type writer interface {
	Write(record bioio.FASTARecord, number int, orf result) error
	Flush() error
}

func newWriter(opts options, w io.Writer) writer {
	if opts.TSV {
		table := bufio.NewWriterSize(w, 64<<10)
		// The buffer is empty, so an error comes from a later write.
		table.WriteString("id\torf\tstart\tend\tframe\tcodons\tstart_codon\tstop_codon\n")
		return tableWriter{table}
	}
	proteins := bioio.NewFASTAWriter(w)
	proteins.SetLineWidth(opts.LineWidth)
	return &proteinWriter{FASTAWriter: proteins}
}

type tableWriter struct{ *bufio.Writer }

func (w tableWriter) Write(record bioio.FASTARecord, number int, orf result) error {
	_, err := fmt.Fprintf(w.Writer, "%s\t%d\t%d\t%d\t%d\t%d\t%s\t%s\n",
		record.ID(), number, orf.start, orf.end, orf.frame, orf.codons, orf.startCodon, orf.stopCodon)
	return err
}

type proteinWriter struct {
	*bioio.FASTAWriter
	header, protein []byte // buffers for all ORFs
}

func (w *proteinWriter) Write(record bioio.FASTARecord, number int, orf result) error {
	end := cli.IDEnd(record)
	w.header = append(w.header[:0], record.Header[:end]...)
	w.header = fmt.Appendf(w.header, "_orf=%d start=%d end=%d frame=%d codons=%d", number, orf.start, orf.end, orf.frame, orf.codons)
	w.header = append(w.header, record.Header[end:]...)
	// The initiator tRNA carries methionine for each start codon.
	w.protein = append(append(w.protein[:0], 'M'), orf.protein[1:]...)
	return w.FASTAWriter.Write(bioio.FASTARecord{Header: w.header, Sequence: w.protein})
}
