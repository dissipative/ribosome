package bioio

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

// benchmarkInput returns about 1 MB of FASTA text with records of one size.
func benchmarkInput(bases, width int) []byte {
	var output bytes.Buffer
	writer := NewFASTAWriter(&output)
	writer.SetLineWidth(width)
	sequence := []byte(strings.Repeat(randomBases(1000), bases/1000+1)[:bases])
	for size := 0; size < 1_000_000; size += bases {
		writer.Write(FASTARecord{Header: []byte("record with a description"), Sequence: sequence})
	}
	writer.Flush()
	return output.Bytes()
}

// addGaps replaces one base of each ACG with a gap.
func addGaps(data []byte) []byte {
	return bytes.ReplaceAll(data, []byte("ACG"), []byte("A-G"))
}

// numberLines gives each sequence line a number and blocks of ten bases, as in
// a GenBank ORIGIN section.
func numberLines(data []byte) []byte {
	var output bytes.Buffer
	position := 1
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		if line[0] == '>' {
			output.Write(line)
			position = 1
		} else {
			fmt.Fprintf(&output, "%9d", position)
			for rest := line; len(rest) > 0; {
				n := 10
				if n > len(rest) {
					n = len(rest)
				}
				fmt.Fprintf(&output, " %s", rest[:n])
				rest = rest[n:]
			}
			position += len(line)
		}
		output.WriteByte('\n')
	}
	return output.Bytes()
}

// BenchmarkFASTAReader reads about 1 MB from memory and keeps no record.
func BenchmarkFASTAReader(b *testing.B) {
	for _, bc := range []struct {
		name         string
		bases, width int
		alphabet     string
		change       func([]byte) []byte
	}{
		{"bases=150/width=60", 150, 60, "", nil},
		{"bases=10000/width=60", 10_000, 60, "", nil},
		{"bases=10000/width=60/validate", 10_000, 60, DNAAlphabet, nil},
		{"bases=1000000/width=0", 1_000_000, 0, "", nil},
		{"bases=10000/width=60/gaps", 10_000, 60, "", addGaps},
		{"bases=10000/width=60/numbered", 10_000, 60, "", numberLines},
	} {
		data := benchmarkInput(bc.bases, bc.width)
		if bc.change != nil {
			data = bc.change(data)
		}
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for i := 0; i < b.N; i++ {
				reader := NewFASTAReader(bytes.NewReader(data))
				reader.SetAlphabet(bc.alphabet)
				var err error
				for err == nil {
					_, err = reader.Read()
				}
				if err != io.EOF {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkFASTAWriter writes about 1 MB to a writer without work.
func BenchmarkFASTAWriter(b *testing.B) {
	for _, bc := range []struct {
		name         string
		bases, width int
	}{
		{"bases=150/width=60", 150, 60},
		{"bases=10000/width=60", 10_000, 60},
		{"bases=10000/width=0", 10_000, 0},
	} {
		data := benchmarkInput(bc.bases, bc.width)
		records, err := readAll(NewFASTAReader(bytes.NewReader(data)))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for i := 0; i < b.N; i++ {
				writer := NewFASTAWriter(io.Discard)
				writer.SetLineWidth(bc.width)
				for _, r := range records {
					if err := writer.Write(r); err != nil {
						b.Fatal(err)
					}
				}
				if err := writer.Flush(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
