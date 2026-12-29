package bioio_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/bioio/record"
)

func ExampleFASTAReader() {
	input := strings.NewReader(">seq1 first record\nATGC\natgn\n>seq2\nGGCC\n")

	reader := bioio.NewFASTAReader(input)
	reader.SetAlphabet(bioio.DNAAlphabet) // optional

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println(err)
			return
		}
		// The record is valid until the next Read call. Use record.Copy to keep it.
		fmt.Printf("%s: %s (%s)\n", record.ID(), record.Sequence, record.Header)
	}
	// Output:
	// seq1: ATGCatgn (seq1 first record)
	// seq2: GGCC (seq2)
}

func ExampleFASTAError() {
	reader := bioio.NewFASTAReader(strings.NewReader("ATGC\n>seq1\nGGCC\n"))
	_, err := reader.Read()

	var malformed *bioio.FASTAError
	if errors.As(err, &malformed) {
		fmt.Println(malformed.Line, errors.Is(err, bioio.ErrMissingHeader))
	}
	fmt.Println(err)
	// Output:
	// 1 true
	// fasta: line 1: text before the first header
}

func ExampleFASTAWriter() {
	writer := bioio.NewFASTAWriter(os.Stdout)
	writer.SetLineWidth(4)
	err := writer.Write(bioio.FASTARecord{Header: []byte("seq1 protein"), Sequence: []byte("MFLK*")})
	if err == nil {
		err = writer.Flush()
	}
	if err != nil {
		fmt.Println(err)
	}
	// Output:
	// >seq1 protein
	// MFLK
	// *
}

// This example prints the bases of each gene. It reads one record at a time.
func ExampleGenbankReader() {
	const input = `LOCUS       AB1                       12 bp    DNA     circular INV 22-SEP-2009
FEATURES             Location/Qualifiers
     gene            2..>7
                     /gene="COI"
                     /db_xref="GeneID:1"
                     /db_xref="taxon:2"
ORIGIN
        1 aatggcctga aa
//
`
	reader := bioio.NewGenbankReader(strings.NewReader(input))
	for {
		r, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Println(r.ID, r.Metadata.Locus.Topology)
		for _, feature := range r.Metadata.Features {
			name, _ := feature.Value("gene")
			at := feature.Location
			fmt.Println(name, at, r.Sequence.String()[at.Start:at.End], feature.Values("db_xref"))
		}
	}
	// Output:
	// AB1 circular
	// COI 2..>7 ATGGCC [GeneID:1 taxon:2]
}

// This example writes a gene that is on the reverse strand.
func ExampleGenbankWriter() {
	location, err := record.ParseLocation("complement(2..>7)")
	if err != nil {
		panic(err)
	}
	r := record.Record{
		ID: "AB1",
		Metadata: &record.Metadata{
			Locus:    record.Locus{Unit: record.BasePairs, Molecule: "DNA", Topology: record.Linear, Division: "INV", Date: "22-SEP-2009"},
			Origin:   "1 bp upstream of EcoRI site.",
			Features: []record.Feature{{Key: "gene", Location: location, Qualifiers: []record.Qualifier{{Name: "gene", Value: "COI"}}}},
		},
		Sequence: record.NewSequence("aatggcctgaaa"),
	}
	writer := bioio.NewGenbankWriter(os.Stdout)
	if err := writer.Write(r); err != nil {
		panic(err)
	}
	if err := writer.Flush(); err != nil {
		panic(err)
	}
	// Output:
	// LOCUS       AB1                       12 bp    DNA     linear   INV 22-SEP-2009
	// ACCESSION   .
	// KEYWORDS    .
	// FEATURES             Location/Qualifiers
	//      gene            complement(2..>7)
	//                      /gene="COI"
	// ORIGIN      1 bp upstream of EcoRI site.
	//         1 aatggcctga aa
	// //
}
