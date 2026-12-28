package bioio_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio"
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
