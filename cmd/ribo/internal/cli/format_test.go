package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

// onceReader fails the test if a caller reads it again after an error.
type onceReader struct {
	t      *testing.T
	source io.Reader
	failed bool
}

func (r *onceReader) Read(p []byte) (int, error) {
	if r.failed {
		r.t.Error("a read after the end of the source")
	}
	n, err := r.source.Read(p)
	r.failed = err != nil
	return n, err
}

// TestDetect checks the format, and that the returned reader gives all bytes and
// the error of the source.
func TestDetect(t *testing.T) {
	blank := strings.Repeat(" \n", detectionSize/2)
	for _, tc := range []struct {
		name, input string
		want        Format
	}{
		{"empty input", "", FASTA},
		{"blank input", " \n\t\r\n", FASTA},
		{"FASTA", ">a\nACGT\n", FASTA},
		{"FASTA with LOCUS in the header", ">LOCUS A\nACGT\n", FASTA},
		{"FASTA after blank lines", "\n\n>a\nLOCUS\n", FASTA},
		{"GenBank", "LOCUS       A\nORIGIN\n", GenBank},
		{"GenBank after blank lines", "\r\n \t\n\nLOCUS A\n", GenBank},
		{"tab after LOCUS", "LOCUS\tA\n", GenBank},
		{"line break after LOCUS", "LOCUS\nLOCUS A\n", GenBank},
		{"only LOCUS", "LOCUS", GenBank},
		{"start of LOCUS", "LOCU", FASTA},
		{"start of LOCUS in a line", "LOC US\n", FASTA},
		{"longer first word", "LOCUST A\n", FASTA},
		{"lowercase", "locus A\n", FASTA},
		{"LOCUS as the second word", "a LOCUS A\n", FASTA},
		{"LOCUS on the second line", "text\nLOCUS A\n", FASTA},
		{"whitespace outside ASCII", "\u00a0LOCUS A\n", FASTA},
		{"LOCUS at the end of the first 64 KiB", blank[len("LOCUS "):] + "LOCUS A\n", GenBank},
		{"LOCUS across the end of the first 64 KiB", blank[len("LOCUS"):] + "LOCUS A\n", FASTA},
		{"64 KiB of blank lines", blank + "LOCUS A\n", FASTA},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cause := errors.New("lost connection")
			for name, source := range map[string]io.Reader{
				"complete input":   strings.NewReader(tc.input),
				"one byte":         iotest.OneByteReader(strings.NewReader(tc.input)),
				"data with io.EOF": iotest.DataErrReader(strings.NewReader(tc.input)),
				"source error":     io.MultiReader(strings.NewReader(tc.input), iotest.ErrReader(cause)),
			} {
				r, format := detect(&onceReader{t: t, source: source})
				if format != tc.want {
					t.Errorf("%s: got %s, want %s", name, format, tc.want)
				}
				text, err := io.ReadAll(r)
				if string(text) != tc.input || name != "source error" && err != nil || name == "source error" && err != cause {
					t.Errorf("%s: %d bytes and error %v, want %d bytes", name, len(text), err, len(tc.input))
				}
			}
		})
	}
}

// TestDetectWaits checks that detect stops at the first byte that gives the format.
func TestDetectWaits(t *testing.T) {
	for _, text := range []string{">", "\n>", "LA", "LOCUS ", "\nLOCUS\n"} {
		source := io.MultiReader(strings.NewReader(text), readerFunc(func([]byte) (int, error) {
			t.Errorf("%q: a read after the result is certain", text)
			return 0, io.EOF
		}))
		detect(iotest.OneByteReader(source))
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

// FuzzDetect compares the format with the first word of the complete input, and
// checks that the returned reader gives all bytes.
func FuzzDetect(f *testing.F) {
	for _, text := range []string{"", ">a\nACGT\n", "\n LOCUS A\n", "LOCUS", "LOCUST", "\v\fLOCUS\r\n", "\u0085LOCUS A"} {
		f.Add([]byte(text), false)
	}
	f.Fuzz(func(t *testing.T, input []byte, oneByte bool) {
		source := io.Reader(bytes.NewReader(input))
		if oneByte {
			source = iotest.OneByteReader(source)
		}
		want := FASTA
		words := bytes.FieldsFunc(input[:min(len(input), detectionSize)], func(r rune) bool { return strings.ContainsRune(" \t\n\v\f\r", r) })
		if len(words) > 0 && string(words[0]) == "LOCUS" {
			want = GenBank
		}
		r, format := detect(source)
		if text, err := io.ReadAll(r); format != want || err != nil || !bytes.Equal(text, input) {
			t.Fatalf("got %s, error %v, and %d bytes, want %s and %d bytes", format, err, len(text), want, len(input))
		}
	})
}
