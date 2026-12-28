package bioio

import (
	"bytes"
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

// BenchmarkFASTAReader reads about 1 MB from memory and keeps no record.
func BenchmarkFASTAReader(b *testing.B) {
	for _, bc := range []struct {
		name         string
		bases, width int
		alphabet     string
	}{
		{"bases=150/width=60", 150, 60, ""},
		{"bases=10000/width=60", 10_000, 60, ""},
		{"bases=10000/width=60/validate", 10_000, 60, DNAAlphabet},
		{"bases=1000000/width=0", 1_000_000, 0, ""},
	} {
		data := benchmarkInput(bc.bases, bc.width)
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
