package bioio

import (
	"bytes"
	"errors"
	"io"
	"math/rand"
	"os"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
)

// sources returns readers that divide the same input in different ways.
func sources(input string) map[string]*FASTAReader {
	return map[string]*FASTAReader{
		"complete":       NewFASTAReader(strings.NewReader(input)),
		"one byte":       NewFASTAReader(iotest.OneByteReader(strings.NewReader(input))),
		"data with EOF":  NewFASTAReader(iotest.DataErrReader(strings.NewReader(input))),
		"small buffer":   newFASTAReaderSize(strings.NewReader(input), 16),
		"small one byte": newFASTAReaderSize(iotest.OneByteReader(strings.NewReader(input)), 16),
	}
}

func fastaRecord(line int, header, sequence string) FASTARecord {
	return FASTARecord{Header: []byte(header), Sequence: []byte(sequence), Line: line}
}

func TestFASTAReader(t *testing.T) {
	long := strings.Repeat("ACGTN", 40)
	for _, tc := range []struct {
		name  string
		input string
		want  []FASTARecord
	}{
		{"empty input", "", nil},
		{"blank lines only", "\n \r\n\t\n", nil},
		{"one record", ">a\nACGT\n", []FASTARecord{fastaRecord(1, "a", "ACGT")}},
		{"no final line break", ">a\nAC\nGT", []FASTARecord{fastaRecord(1, "a", "ACGT")}},
		{"CRLF", ">a x\r\nAC\r\nGT\r\n>b\r\nTT\r\n", []FASTARecord{fastaRecord(1, "a x", "ACGT"), fastaRecord(4, "b", "TT")}},
		{"blank lines", "\n\n>a\n\nAC\n \nGT\n\n>b\nTT\n\n", []FASTARecord{fastaRecord(3, "a", "ACGT"), fastaRecord(9, "b", "TT")}},
		{"whitespace around lines", "  >a x \t\n\tAC \n  GT\n", []FASTARecord{fastaRecord(1, "a x", "ACGT")}},
		{"source case", ">a\nacGTn\n", []FASTARecord{fastaRecord(1, "a", "acGTn")}},
		{"record without sequence", ">a\n>b\nAC\n>c\n\n", []FASTARecord{fastaRecord(1, "a", ""), fastaRecord(2, "b", "AC"), fastaRecord(4, "c", "")}},
		{"header without line break", ">a\nAC\n>b", []FASTARecord{fastaRecord(1, "a", "AC"), fastaRecord(3, "b", "")}},
		{"space after the header symbol", "> a x\nAC\n", []FASTARecord{fastaRecord(1, " a x", "AC")}},
		{"header symbol in a line", ">a > b\nAC>GT\n", []FASTARecord{fastaRecord(1, "a > b", "AC>GT")}},
		{"symbols without validation", ">a\nAC*?\n", []FASTARecord{fastaRecord(1, "a", "AC*?")}},
		{"long lines", ">" + long + "\n" + long + "\n  " + long + "\nAC\n>b\nTT\n", []FASTARecord{fastaRecord(1, long, long+long+"AC"), fastaRecord(5, "b", "TT")}},
		{"non-ASCII bytes", ">é\nA\xffſ\n", []FASTARecord{fastaRecord(1, "é", "A\xffſ")}},
	} {
		for source, reader := range sources(tc.input) {
			t.Run(tc.name+"/"+source, func(t *testing.T) {
				got, err := readAll(reader)
				if err != nil {
					t.Fatal(err)
				}
				checkRecords(t, got, tc.want)
				if _, err := reader.Read(); err != io.EOF {
					t.Fatalf("a call after the end returns %v", err)
				}
			})
		}
	}
}

// TestFASTAReaderRemovesNumbering checks the rule for ASCII whitespace and
// digits inside a sequence line, with and without an alphabet.
func TestFASTAReaderRemovesNumbering(t *testing.T) {
	const block = `        1 cacacttgac tccactgtgc gagcgcgtgt gtgtgtgtgt tattttttga gaaaagcaaa
       61 gagagcaagt gagaaccaac accgatgcaa atcattttgt tggctttacg gttagttttt
`
	for _, tc := range []struct {
		name  string
		lines string
		want  string
	}{
		{"numbers at both ends", "1 ACGT ACGT 60", "ACGTACGT"},
		{"GenBank block", block, "cacacttgactccactgtgcgagcgcgtgtgtgtgtgtgttattttttgagaaaagcaaa" +
			"gagagcaagtgagaaccaacaccgatgcaaatcattttgttggctttacggttagttttt"},
		{"tabs", "1\tACGT\t\tacgt\t8", "ACGTacgt"},
		{"other whitespace", "AC\vGT\fAC\rGT\r\r\n", "ACGTACGT"},
		{"only digits", "AC\n1234567890\n12 34\nGT", "ACGT"},
		{"no symbol", "1 60\n", ""},
		{"digits between symbols", "A0C1G2T3A4C5G6T7A8C9G", "ACGTACGTACG"},
		{"gaps", "1 AC-- --GT N 60", "AC----GTN"},
		{"long line", strings.Repeat("1 ACGTACGTAC ", 10_000), strings.Repeat("ACGTACGTAC", 10_000)},
		{"long number", "AC" + strings.Repeat("7", 100_000) + "GT", "ACGT"},
		{"long whitespace", "AC" + strings.Repeat(" ", 100_000) + "GT", "ACGT"},
	} {
		for _, alphabet := range []string{"", DNAAlphabet, DNAAlphabet + " 1"} {
			for source, reader := range sources(">a 1 60\n" + tc.lines + "\n>b\nTT\n") {
				t.Run(tc.name+"/"+source, func(t *testing.T) {
					reader.SetAlphabet(alphabet)
					got, err := readAll(reader)
					if err != nil || len(got) != 2 {
						t.Fatalf("%d records, %v", len(got), err)
					}
					if string(got[0].Header) != "a 1 60" || string(got[0].Sequence) != tc.want || string(got[1].Sequence) != "TT" {
						t.Fatalf("header %q, sequences %q and %q, want %q", got[0].Header, got[0].Sequence, got[1].Sequence, tc.want)
					}
				})
			}
		}
	}
}

// TestFASTAReaderRemovesOnlyNumbering puts each byte value at each position of
// a line. The reader keeps all bytes except ASCII whitespace and digits.
func TestFASTAReaderRemovesOnlyNumbering(t *testing.T) {
	const letters = "ACGTNacgtnRYKMSWryk"
	for b := 0; b < 256; b++ {
		if b == '\n' {
			continue // the end of the line
		}
		text := string([]byte{byte(b)})
		want := text
		if strings.Contains("\t\v\f\r 0123456789", text) {
			want = ""
		}
		for i := 1; i < len(letters); i++ {
			got, err := NewFASTAReader(strings.NewReader(">a\n" + letters[:i] + text + letters[i:])).Read()
			if err != nil || string(got.Sequence) != letters[:i]+want+letters[i:] {
				t.Fatalf("byte %#x at position %d: %q, %v", b, i, got.Sequence, err)
			}
		}
	}
}

// TestIndexNumberingEqualsByteLoop compares the search in words of eight bytes
// with a search byte by byte.
func TestIndexNumberingEqualsByteLoop(t *testing.T) {
	check := func(text []byte) {
		want := -1
		for i, b := range text {
			if '0' <= b && b <= '9' || bytes.IndexByte([]byte(" \t\n\v\f\r"), b) >= 0 {
				want = i
				break
			}
		}
		if got := indexNumbering(text); got != want {
			t.Fatalf("indexNumbering(%q) = %d, want %d", text, got, want)
		}
	}

	// Each byte value at each position of a text.
	for _, unit := range []string{"ACGTNacgtn", "ACGTn-----"} {
		for b := 0; b < 256; b++ {
			for length := 1; length < 75; length++ {
				text := []byte(strings.Repeat(unit, 8)[:length])
				for i, symbol := range text {
					text[i] = byte(b)
					check(text)
					text[i] = symbol
				}
			}
		}
	}

	random := rand.New(rand.NewSource(1))
	const symbols = "ACGTNacgtn-*.-*.-*.\xff\x80\xb0"
	for i := 0; i < 100_000; i++ {
		source := symbols
		if i%2 == 0 {
			source += " \t\r\n0123456789"
		}
		text := make([]byte, random.Intn(150))
		for j := range text {
			text[j] = source[random.Intn(len(source))]
		}
		check(text)
	}
}

// TestFASTAReaderKeepsOtherText fixes two results at the limits of the rule.
func TestFASTAReaderKeepsOtherText(t *testing.T) {
	for _, tc := range []struct{ name, line, want string }{
		{"non-ASCII whitespace", "1 AC\u00a0GT\u2003AC", "AC\u00a0GT\u2003AC"},
		{"header symbol after a number", "1 >AC", ">AC"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readAll(NewFASTAReader(strings.NewReader(">a\n" + tc.line + "\n")))
			if err != nil {
				t.Fatal(err)
			}
			checkRecords(t, got, []FASTARecord{fastaRecord(1, "a", tc.want)})
		})
	}
}

func TestFASTAReaderMalformed(t *testing.T) {
	long := strings.Repeat("ACGTN", 40)
	for _, tc := range []struct {
		name     string
		input    string
		alphabet string
		records  []FASTARecord // the records before the error
		cause    error
		line     int
		message  string
	}{
		{"text before the first header", "ACGT\n>a\nTT\n", "", nil, ErrMissingHeader, 1,
			"fasta: line 1: text before the first header"},
		{"no header", "\n\nACGT\n", "", nil, ErrMissingHeader, 3,
			"fasta: line 3: text before the first header"},
		{"long text without a header", "\n" + long, "", nil, ErrMissingHeader, 2,
			"fasta: line 2: text before the first header"},
		{"byte order mark", "\ufeff>a\nAC\n", "", nil, ErrMissingHeader, 1,
			"fasta: line 1: text before the first header"},
		{"empty header", ">a\nAC\n>\nGG\n>b\nTT\n", "", []FASTARecord{fastaRecord(1, "a", "AC")}, ErrEmptyHeader, 3,
			"fasta: line 3: empty header"},
		{"first header is empty", "> \t\r\nGG\n", "", nil, ErrEmptyHeader, 1,
			"fasta: line 1: empty header"},
		{"empty header at the end", ">a\nAC\n>", "", []FASTARecord{fastaRecord(1, "a", "AC")}, ErrEmptyHeader, 3,
			"fasta: line 3: empty header"},
		{"invalid symbol", ">a\nAC\n>b x\nACGT\nAC1*?\n>c\nTT\n", DNAAlphabet, []FASTARecord{fastaRecord(1, "a", "AC")}, ErrInvalidSymbol, 5,
			`fasta: line 5: record "b": invalid symbol at byte 6 of the sequence: '*'`},
		{"invalid symbol in a numbered line", ">a\n1 ACGT\n5 AC!T 8\n", DNAAlphabet, nil, ErrInvalidSymbol, 3,
			`fasta: line 3: record "a": invalid symbol at byte 6 of the sequence: '!'`},
		{"number before the first header", "1 60\n>a\nAC\n", "", nil, ErrMissingHeader, 1,
			"fasta: line 1: text before the first header"},
		{"invalid symbol in a long line", ">a\n" + long + "!\n", DNAAlphabet, nil, ErrInvalidSymbol, 2,
			`fasta: line 2: record "a": invalid symbol at byte 200 of the sequence: '!'`},
		{"invalid non-ASCII symbol", ">a\naſg\n", DNAAlphabet, nil, ErrInvalidSymbol, 2,
			`fasta: line 2: record "a": invalid symbol at byte 1 of the sequence: '\u017f'`},
		{"RNA symbol in DNA", ">a\nACGU\n", DNAAlphabet, nil, ErrInvalidSymbol, 2,
			`fasta: line 2: record "a": invalid symbol at byte 3 of the sequence: 'U'`},
	} {
		for source, reader := range sources(tc.input) {
			t.Run(tc.name+"/"+source, func(t *testing.T) {
				reader.SetAlphabet(tc.alphabet)
				got, err := readAll(reader)
				checkRecords(t, got, tc.records)

				var malformed *FASTAError
				if !errors.As(err, &malformed) || !errors.Is(err, tc.cause) {
					t.Fatalf("error %v, want %v", err, tc.cause)
				}
				if malformed.Line != tc.line || err.Error() != tc.message {
					t.Fatalf("line %d, %q, want line %d, %q", malformed.Line, err, tc.line, tc.message)
				}
				if record, again := reader.Read(); again != err || record.Header != nil || record.Sequence != nil {
					t.Fatalf("the next call returns %v, %v", record, again)
				}
			})
		}
	}
}

func TestFASTAReaderAlphabet(t *testing.T) {
	for _, tc := range []struct {
		name     string
		alphabet string
		sequence string
		valid    bool
	}{
		{"no validation", "", "AC*?~", true},
		{"DNA", DNAAlphabet, "ACGTRYSWKMBDHVN-acgtryswkmbdhvn", true},
		{"RNA", RNAAlphabet, "ACGURYSWKMBDHVN-acguryswkmbdhvn", true},
		{"T in RNA", RNAAlphabet, "ACGT", false},
		{"DNA and RNA", DNAAlphabet + "U", "ACGTUu", true},
		{"lowercase alphabet", "acgt", "ACGTacgt", true},
		{"no case for other symbols", "[@", "{", false},
		{"stop symbol", "MF*", "mf*", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := NewFASTAReader(strings.NewReader(">a\n" + tc.sequence + "\n"))
			reader.SetAlphabet(tc.alphabet)
			got, err := reader.Read()
			if (err == nil) != tc.valid || tc.valid && string(got.Sequence) != tc.sequence {
				t.Fatalf("%q, %v", got.Sequence, err)
			}
		})
	}
}

// TestFASTAReaderSourceError checks an error of the source at each position.
// The reader returns the complete records before it, and never a part of one.
func TestFASTAReaderSourceError(t *testing.T) {
	const input = ">a x\nACGT\nAC\n>b\nTT\n"
	failure := errors.New("injected failure")
	for end := 0; end <= len(input); end++ {
		var want []FASTARecord
		if end >= strings.Index(input, ">b\n")+3 {
			want = []FASTARecord{fastaRecord(1, "a x", "ACGTAC")}
		}
		for _, size := range []int{16, 1024} {
			source := io.MultiReader(strings.NewReader(input[:end]), iotest.ErrReader(failure))
			reader := newFASTAReaderSize(source, size)
			got, err := readAll(reader)
			if err != failure {
				t.Fatalf("source error after %d bytes: %v", end, err)
			}
			checkRecords(t, got, want)
			if _, err := reader.Read(); err != failure {
				t.Fatalf("the next call returns %v", err)
			}
			if records, err := ReadFASTAStream(io.MultiReader(strings.NewReader(input[:end]), iotest.ErrReader(failure))); err != failure || records != nil {
				t.Fatalf("ReadFASTAStream returns %v, %v", records, err)
			}
		}
	}
}

func TestFASTARecordID(t *testing.T) {
	for _, tc := range []struct{ header, want string }{
		{"seq1", "seq1"},
		{"seq1 first record", "seq1"},
		{"seq1\tfirst record", "seq1"},
		{" seq1 first", "seq1"},
		{"gi|1|gb|X.1| text", "gi|1|gb|X.1|"},
		{"", ""},
	} {
		if got := string(FASTARecord{Header: []byte(tc.header)}.ID()); got != tc.want {
			t.Errorf("the ID of %q is %q, want %q", tc.header, got, tc.want)
		}
	}
}

func TestFASTARecordOwnership(t *testing.T) {
	const input = ">first\nAAAA\n>other\nCCCC\n>third\nGGGG\n"
	reader := NewFASTAReader(strings.NewReader(input))
	first, err := reader.Read()
	if err != nil {
		t.Fatal(err)
	}
	kept := first.Copy()

	// Changes of the caller do not reach a later record.
	_ = append(first.Header, "xxxxxxxx"...)
	_ = append(first.Sequence, "xxxxxxxx"...)
	copy(first.Header, "xxxxx")
	copy(first.Sequence, "xxxx")

	rest, err := readAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	checkRecords(t, append([]FASTARecord{kept}, rest...),
		[]FASTARecord{fastaRecord(1, "first", "AAAA"), fastaRecord(3, "other", "CCCC"), fastaRecord(5, "third", "GGGG")})
}

// repeatedReader returns total bytes that repeat one pattern.
type repeatedReader struct {
	pattern string
	total   int64
	read    int64
}

func (r *repeatedReader) Read(p []byte) (int, error) {
	if r.read == r.total {
		return 0, io.EOF
	}
	if left := r.total - r.read; int64(len(p)) > left {
		p = p[:left]
	}
	n := copy(p, r.pattern[r.read%int64(len(r.pattern)):])
	r.read += int64(n)
	return n, nil
}

func randomBases(n int) string {
	random := rand.New(rand.NewSource(6))
	bases := make([]byte, n)
	for i := range bases {
		bases[i] = "ACGT"[random.Intn(4)]
	}
	return string(bases)
}

// TestFASTAReaderLongLine reads one line of 100 MB from a synthetic source.
func TestFASTAReaderLongLine(t *testing.T) {
	const size = 100_000_000
	pattern := randomBases(65_537) // not a multiple of the buffer size
	reader := NewFASTAReader(io.MultiReader(
		strings.NewReader(">long line\n"),
		&repeatedReader{pattern: pattern, total: size},
		strings.NewReader("\n>next\nTT\n"),
	))
	got, err := reader.Read()
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Header) != "long line" || len(got.Sequence) != size {
		t.Fatalf("header %q, %d bases", got.Header, len(got.Sequence))
	}
	for rest := got.Sequence; len(rest) > 0; {
		n := len(pattern)
		if n > len(rest) {
			n = len(rest)
		}
		if string(rest[:n]) != pattern[:n] {
			t.Fatalf("different bases after byte %d", size-len(rest))
		}
		rest = rest[n:]
	}
	next, err := reader.Read()
	if err != nil {
		t.Fatal(err)
	}
	checkRecords(t, []FASTARecord{next}, []FASTARecord{fastaRecord(3, "next", "TT")})
}

// TestFASTAReaderMemory checks that the reader allocates the same number of
// bytes for 100 and for 50,000 records of 1,000 bases. The total count of
// allocated bytes is an upper limit for the growth of the used memory.
func TestFASTAReaderMemory(t *testing.T) {
	entry := ">record with a description\n" + strings.Repeat(randomBases(50)+"\n", 20)
	allocated := func(records int) uint64 {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		reader := NewFASTAReader(&repeatedReader{pattern: entry, total: int64(records) * int64(len(entry))})
		reader.SetAlphabet(DNAAlphabet)
		count := 0
		for {
			record, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil || len(record.Sequence) != 1000 {
				t.Fatalf("record %d has %d bases, %v", count, len(record.Sequence), err)
			}
			count++
		}
		runtime.ReadMemStats(&after)
		if count != records {
			t.Fatalf("%d records, want %d", count, records)
		}
		return after.TotalAlloc - before.TotalAlloc
	}

	few, many := allocated(100), allocated(50_000)
	t.Logf("%d bytes for 100 records, %d bytes for 50,000 records", few, many)
	if many > few+16*1024 {
		t.Errorf("%d bytes for 100 records, but %d bytes for 50,000 records", few, many)
	}
}

// TestFASTAReaderStopsWithoutHeader checks that the reader does not collect a
// large input in one line that is not FASTA.
func TestFASTAReaderStopsWithoutHeader(t *testing.T) {
	source := &repeatedReader{pattern: "ACGT", total: 1 << 40}
	if _, err := NewFASTAReader(source).Read(); !errors.Is(err, ErrMissingHeader) {
		t.Fatalf("error %v", err)
	}
	if source.read > 1<<20 {
		t.Fatalf("the reader read %d bytes", source.read)
	}
}

func TestFASTAReaderFixture(t *testing.T) {
	data, err := os.ReadFile("../../test/mitochondrions.raw.fas")
	if err != nil {
		t.Fatal(err)
	}
	want, _, cause := referenceFASTA(data)
	if cause != nil || len(want) == 0 {
		t.Fatalf("reference: %d records, %v", len(want), cause)
	}
	got, err := readAll(NewFASTAReader(bytes.NewReader(data)))
	if err != nil {
		t.Fatal(err)
	}
	checkRecords(t, got, want)
}

// TestReadFASTAStreamMalformed covers each changed result for malformed input.
func TestReadFASTAStreamMalformed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		input  string
		legacy []legacyRecord
		cause  error
	}{
		{"text before the first header", "ACGT\n>a\nTT\n", []legacyRecord{{"a", "ACGTTT"}}, ErrMissingHeader},
		{"empty header", ">a\nAC\n>\nGG\n>b\nTT\n", []legacyRecord{{"a", "AC"}, {"b", "GGTT"}}, ErrEmptyHeader},
		{"no header", "ACGT\n", nil, ErrMissingHeader},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacy, err := legacyReadFASTA(strings.NewReader(tc.input))
			if err != nil || len(legacy) != len(tc.legacy) {
				t.Fatalf("the old reader returns %v, %v", legacy, err)
			}
			for i := range legacy {
				if legacy[i] != tc.legacy[i] {
					t.Fatalf("the old reader returns %v", legacy)
				}
			}
			records, err := ReadFASTAStream(strings.NewReader(tc.input))
			if records != nil || !errors.Is(err, tc.cause) {
				t.Fatalf("%v, %v, want %v", records, err, tc.cause)
			}
		})
	}

	t.Run("whitespace and digits", func(t *testing.T) {
		const input = ">a 1\n1 acgt acgt 60\n"
		legacy, err := legacyReadFASTA(strings.NewReader(input))
		if err != nil || len(legacy) != 1 || legacy[0] != (legacyRecord{"a 1", "1 acgt acgt 60"}) {
			t.Fatalf("the old reader returns %q, %v", legacy, err)
		}
		records, err := ReadFASTAStream(strings.NewReader(input))
		if err != nil || len(records) != 1 || records[0].ID != "a 1" || records[0].Sequence.String() != "ACGTACGT" {
			t.Fatalf("%v, %v", records, err)
		}
	})

	t.Run("long line", func(t *testing.T) {
		input := ">a\n" + strings.Repeat("acgtn", 20_000)
		if _, err := legacyReadFASTA(strings.NewReader(input)); err == nil {
			t.Fatal("the old reader accepts the line")
		}
		records, err := ReadFASTAStream(strings.NewReader(input))
		if err != nil || len(records) != 1 || records[0].Sequence.String() != strings.Repeat("ACGTN", 20_000) {
			t.Fatalf("%d records, %v", len(records), err)
		}
	})
}

func addFASTASeeds(f *testing.F, add func(string)) {
	f.Helper()
	for _, seed := range []string{
		"", inputSimple, inputMultiline, inputComplicated, "ACGT\n>a\nTT\n", ">a\nAC\n>\nGG\n>b\nTT\n",
		">a\r\nAC\r\n\r\nGT", ">a\nAC1*?\n", ">a\n1 ACGT ACGT 60\n", ">a\n 1 acgtacgtac gt\t9\n61 -*\rAC\n7\n", ">a\n1 >AC\n2\u00a0GT\n", " >a \n\tAC>GT \n", ">a\n>b\n>c",
		">a\nA\xc2\n\xa0\n", ">a\nAC\rGT\r\r\n", ">a\n" + strings.Repeat("ACGTN", 20) + "\n" + strings.Repeat("a", 33),
	} {
		add(seed)
	}
}

// FuzzFASTAReader compares the reader with the reference parser for complete,
// divided, and small-buffer input. For input without an error, it also compares
// ReadFASTAStream with the old implementation, and counts the bases.
func FuzzFASTAReader(f *testing.F) {
	addFASTASeeds(f, func(s string) { f.Add([]byte(s)) })
	f.Fuzz(func(t *testing.T, data []byte) {
		want, line, cause := referenceFASTA(data)
		for _, reader := range []*FASTAReader{
			NewFASTAReader(bytes.NewReader(data)),
			newFASTAReaderSize(bytes.NewReader(data), 16),
			newFASTAReaderSize(iotest.HalfReader(bytes.NewReader(data)), 16),
		} {
			got, err := readAll(reader)
			checkRecords(t, got, want)
			var malformed *FASTAError
			if cause == nil && err != nil {
				t.Fatalf("error %v for valid input", err)
			}
			if cause != nil && (!errors.As(err, &malformed) || !errors.Is(err, cause) || malformed.Line != line) {
				t.Fatalf("error %v, want %v in line %d", err, cause, line)
			}
		}

		records, err := ReadFASTAStream(bytes.NewReader(data))
		if (err == nil) != (cause == nil) {
			t.Fatalf("ReadFASTAStream returns %v, want %v", err, cause)
		}
		if err != nil {
			return
		}

		bases := 0
		for _, line := range strings.Split(string(data), "\n") {
			if line = strings.TrimSpace(line); line != "" && line[0] != '>' {
				bases += len(withoutNumbering(line))
			}
		}
		for _, r := range want {
			bases -= len(r.Sequence)
		}
		if bases != 0 {
			t.Fatalf("the reader lost %d bases", bases)
		}

		legacy, err := legacyReadFASTA(bytes.NewReader(data))
		if err != nil {
			return // a line above the limit of the old reader
		}
		if len(records) != len(legacy) {
			t.Fatalf("%d records, the old reader returns %d", len(records), len(legacy))
		}
		for i := range legacy {
			text, old := records[i].Sequence.String(), withoutNumbering(legacy[i].sequence)
			if records[i].ID != legacy[i].id || !strings.EqualFold(text, old) || len(text) != len(old) {
				t.Fatalf("record %d is %q %q, the old reader returns %q", i, records[i].ID, text, legacy[i])
			}
		}
	})
}
