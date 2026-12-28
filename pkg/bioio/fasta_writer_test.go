package bioio

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestFASTAWriter(t *testing.T) {
	for _, tc := range []struct {
		name     string
		width    int
		sequence string
		want     string
	}{
		{"one line", 0, "ACGTACGT", ">a x\nACGTACGT\n"},
		{"negative width", -1, "ACGTACGT", ">a x\nACGTACGT\n"},
		{"partial last line", 3, "ACGTACGT", ">a x\nACG\nTAC\nGT\n"},
		{"complete last line", 4, "ACGTACGT", ">a x\nACGT\nACGT\n"},
		{"width of the sequence", 8, "ACGTACGT", ">a x\nACGTACGT\n"},
		{"width above the sequence", 60, "ACGTACGT", ">a x\nACGTACGT\n"},
		{"width of one", 1, "AcN", ">a x\nA\nc\nN\n"},
		{"empty sequence", 0, "", ">a x\n\n"},
		{"empty sequence with a width", 60, "", ">a x\n\n"},
		{"symbols without validation", 0, "M*?-", ">a x\nM*?-\n"},
		{"non-ASCII whitespace inside a line", 0, "A\u00a0C", ">a x\nA\u00a0C\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			writer := NewFASTAWriter(&output)
			writer.SetLineWidth(tc.width)
			for i := 0; i < 2; i++ {
				if err := writer.Write(fastaRecord(0, "a x", tc.sequence)); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Flush(); err != nil || output.String() != tc.want+tc.want {
				t.Fatalf("%q, %v, want %q twice", output.String(), err, tc.want)
			}
		})
	}
}

func TestFASTAWriterRejectsRecords(t *testing.T) {
	for _, tc := range []struct {
		name             string
		width            int
		header, sequence string
	}{
		{"empty header", 0, "", "AC"},
		{"header of whitespace", 0, " \t", "AC"},
		{"line feed in the header", 0, "a\nb", "AC"},
		{"line feed in the sequence", 0, "a", "AC\nGT"},
		{"header symbol at the start", 0, "a", ">AC"},
		{"whitespace at the start", 0, "a", " AC"},
		{"whitespace at the end", 0, "a", "AC\r"},
		{"whitespace in the sequence", 0, "a", "ACGTACGTAC GT"},
		{"digit in the sequence", 0, "a", "ACGTACGTAC1GT"},
		{"digit with a line width", 60, "a", "AC9"},
		{"header symbol at a line start", 2, "a", "AC>GT"},
		{"non-ASCII whitespace at the end", 0, "a", "AC\u00a0"},
		{"non-ASCII whitespace at a line start", 2, "a", "AC\u00a0GT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			writer := NewFASTAWriter(&output)
			writer.SetLineWidth(tc.width)
			if err := writer.Write(fastaRecord(0, tc.header, tc.sequence)); !errors.Is(err, ErrUnwritableRecord) {
				t.Fatalf("error %v", err)
			}
			// The rejected record leaves no output, and the writer stays usable.
			if err := writer.Write(fastaRecord(0, "b", "TT")); err != nil {
				t.Fatal(err)
			}
			if err := writer.Flush(); err != nil || output.String() != ">b\nTT\n" {
				t.Fatalf("%q, %v", output.String(), err)
			}
		})
	}
}

// limitedWriter fails after a number of bytes.
type limitedWriter struct {
	left int
	err  error
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if len(p) > w.left {
		n := w.left
		w.left = 0
		return n, w.err
	}
	w.left -= len(p)
	return len(p), nil
}

func TestFASTAWriterOutputError(t *testing.T) {
	failure := errors.New("injected failure")
	writer := NewFASTAWriter(&limitedWriter{left: 100_000, err: failure})
	sequence := []byte(strings.Repeat("ACGT", 10_000))
	var err error
	for i := 0; i < 5 && err == nil; i++ {
		err = writer.Write(FASTARecord{Header: []byte("a"), Sequence: sequence})
	}
	if err != failure {
		t.Fatalf("Write returns %v", err)
	}
	if err := writer.Flush(); err != failure {
		t.Fatalf("Flush returns %v", err)
	}

	writer = NewFASTAWriter(&limitedWriter{err: failure})
	if err := writer.Write(fastaRecord(0, "a", "AC")); err != nil {
		t.Fatalf("Write returns %v before the buffer is full", err)
	}
	if err := writer.Flush(); err != failure {
		t.Fatalf("Flush returns %v", err)
	}
}

// FuzzFASTAWriter checks that records are equal after a write and read cycle
// for each line width. The writer can reject only text that a line would lose.
func FuzzFASTAWriter(f *testing.F) {
	addFASTASeeds(f, func(s string) {
		f.Add([]byte(s), 0)
		f.Add([]byte(s), 7)
	})
	f.Fuzz(func(t *testing.T, data []byte, width int) {
		records, err := readAll(NewFASTAReader(bytes.NewReader(data)))
		if err != nil {
			return
		}
		var output bytes.Buffer
		writer := NewFASTAWriter(&output)
		writer.SetLineWidth(width)
		var written []FASTARecord
		for _, r := range records {
			err := writer.Write(r)
			if err == nil {
				written = append(written, r)
				continue
			}
			if !errors.Is(err, ErrUnwritableRecord) {
				t.Fatal(err)
			}
			text := string(r.Sequence)
			if width <= 0 && text[0] != '>' && strings.TrimSpace(text) == text {
				t.Fatalf("the writer rejects %q in one line: %v", text, err)
			}
			if !strings.Contains(text, ">") && isASCII(r.Sequence) {
				t.Fatalf("the writer rejects %q with width %d: %v", text, width, err)
			}
		}
		if err := writer.Flush(); err != nil {
			t.Fatal(err)
		}

		got, err := readAll(NewFASTAReader(bytes.NewReader(output.Bytes())))
		if err != nil {
			t.Fatalf("the output is malformed: %v", err)
		}
		for i := range got {
			got[i].Line = 0
		}
		for i := range written {
			written[i].Line = 0
		}
		checkRecords(t, got, written)
	})
}

func isASCII(text []byte) bool {
	for _, b := range text {
		if b >= 0x80 {
			return false
		}
	}
	return true
}
