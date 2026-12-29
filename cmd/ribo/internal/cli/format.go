package cli

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

// Format is the value of the option for the input format.
type Format string

const (
	Auto    Format = "auto" // The first line that is not blank gives the format.
	FASTA   Format = "fasta"
	GenBank Format = "genbank"
)

// UnmarshalFlag reads the name of a format.
func (f *Format) UnmarshalFlag(value string) error {
	switch format := Format(value); format {
	case Auto, FASTA, GenBank:
		*f = format
		return nil
	default:
		return fmt.Errorf("%q is not a format: use auto, fasta, or genbank", value)
	}
}

const (
	locus = "LOCUS" // the first word of a GenBank record

	// detectionSize is the maximum input that detect examines, and the buffer size
	// of a FASTAReader. The reader then uses the buffer of detect.
	detectionSize = 64 << 10
)

// detect returns GenBank if the first word of r is LOCUS, and FASTA for each other
// input. The returned reader gives all bytes of r.
//
// It reads r only until the result is certain, because a source can be slow.
func detect(r io.Reader) (io.Reader, Format) {
	input := bufio.NewReaderSize(r, detectionSize)
	start := 0 // the position of the first word
	for size := 1; size <= detectionSize; size++ {
		text, err := input.Peek(size)
		if err != nil {
			if string(text[start:]) == locus {
				return EndWith(text, err), GenBank
			}
			return EndWith(text, err), FASTA
		}
		symbol, i := text[size-1], size-1-start
		switch {
		case i == 0 && isSpace(symbol):
			start = size
		case i == len(locus) && isSpace(symbol):
			return input, GenBank
		case i == len(locus) || symbol != locus[i]:
			return input, FASTA
		}
	}
	return input, FASTA
}

// isSpace reports whether b is ASCII whitespace.
func isSpace(b byte) bool {
	return b == ' ' || '\t' <= b && b <= '\r'
}

// EndWith returns a reader that gives text and then err. After a source returned
// err, a second read of it can wait for more input, for example at a terminal.
func EndWith(text []byte, err error) io.Reader {
	return io.MultiReader(bytes.NewReader(text), failedReader{err})
}

// failedReader is the end of a source that returned err.
type failedReader struct{ err error }

func (r failedReader) Read([]byte) (int, error) { return 0, r.err }
