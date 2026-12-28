package sequence

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"unsafe"
)

// allBytes holds each byte value once.
func allBytes() string {
	b := make([]byte, 256)
	for i := range b {
		b[i] = byte(i)
	}
	return string(b)
}

func checkStrands(t *testing.T, input string) {
	t.Helper()
	if got, want := string(DNASequence(input).Complement()), referenceComplement(input); got != want {
		t.Fatalf("Complement of %q: got %q, want %q", input, got, want)
	}
	if got, want := string(DNASequence(input).ReverseComplement()), referenceReverseComplement(input); got != want {
		t.Fatalf("ReverseComplement of %q: got %q, want %q", input, got, want)
	}
	if got, want := string(DNASequence(input).Transcribe()), referenceTranscribe(input); got != want {
		t.Fatalf("Transcribe of %q: got %q, want %q", input, got, want)
	}
}

// TestStrandsMatchReference covers all bytes and the internal buffer of 512 bytes.
func TestStrandsMatchReference(t *testing.T) {
	checkStrands(t, allBytes())
	long := strings.Repeat(allBytes()+"ACGTRYSWKMBDHVN-", 8)
	for _, n := range []int{0, 1, 2, 511, 512, 513, 1023, 1024, 1025, len(long)} {
		checkStrands(t, long[:n])
	}
}

func FuzzStrands(f *testing.F) {
	for _, s := range []string{"", "ATGTTTTAA", "ryswkmbdhvn-", "AU", "\u017f\xff", strings.Repeat("ATGC", 129)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			t.Skip()
		}
		checkStrands(t, input)
		checkGC(t, input)
	})
}

// customSequence reports a length that can differ from the string.
type customSequence struct {
	content string
	length  int
}

func (c customSequence) String() string { return c.content }
func (c customSequence) Length() int    { return c.length }

func checkGC(t *testing.T, input string) {
	t.Helper()
	want := 0.0
	if len(input) > 0 {
		want = float64(referenceGC(input)) / float64(len(input))
	}
	for _, seq := range []NucleotideSequence{DNASequence(input), RNASequence(input), customSequence{input, len(input)}} {
		if got := GCContent(seq); got != want {
			t.Fatalf("GCContent of %T %q: got %v, want %v", seq, input, got, want)
		}
	}
}

func TestGCContentMatchesReference(t *testing.T) {
	for b := 0; b < 256; b++ {
		checkGC(t, string([]byte{byte(b)}))
		checkGC(t, string([]byte{'G', byte(b), 'c'}))
	}
	long := strings.Repeat(allBytes()+"GCgcATNS-", 4)
	for n := 0; n <= 40; n++ {
		checkGC(t, long[60:60+n])
		checkGC(t, long[60:60+108+n]) // the algorithm changes at 128 bytes
		checkGC(t, long[:len(long)-n])
	}
}

func TestGCContentCustomSequence(t *testing.T) {
	for _, tc := range []struct {
		name string
		seq  customSequence
		want float64
	}{
		{"both cases", customSequence{"GCgcATNS", 8}, 0.5},
		{"zero length", customSequence{"GC", 0}, 0},
		{"Length is the denominator", customSequence{"GCAT", 8}, 0.25},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := GCContent(tc.seq); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// checkConstructors compares both constructors with the alphabet rule.
func checkConstructors(t *testing.T, input string) {
	t.Helper()
	for _, tc := range []struct {
		name, alphabet string
		construct      func(string) (string, error)
	}{
		{"DNA", "ACGTRYSWKMBDHVN-", func(s string) (string, error) { v, err := NewDNASequence(s); return string(v), err }},
		{"RNA", "ACGURYSWKMBDHVN-", func(s string) (string, error) { v, err := NewRNASequence(s); return string(v), err }},
	} {
		got, err := tc.construct(input)
		want, position := referenceNormalize(input, tc.alphabet)
		if got != want || (err == nil) != (position < 0) {
			t.Fatalf("%s constructor of %q: got %q, %v; want %q", tc.name, input, got, err, want)
		}
		if err == nil {
			continue
		}
		if containsT := strings.ContainsAny(input, "Tt"); tc.name == "RNA" && (containsT || errors.Is(err, ErrRNAContainsT)) {
			if !containsT || !errors.Is(err, ErrRNAContainsT) {
				t.Fatalf("RNA constructor of %q: %v", input, err)
			}
		} else if !strings.Contains(err.Error(), fmt.Sprintf(" at byte %d: ", position)) {
			t.Fatalf("%s constructor of %q: %v; want position %d", tc.name, input, err, position)
		}
	}
}

func TestConstructorsAllBytes(t *testing.T) {
	for b := 0; b < 256; b++ {
		s := string([]byte{byte(b)})
		for _, input := range []string{s, s + "ACG", "acg" + s + "ACG", "ACG" + s} {
			checkConstructors(t, input)
		}
	}
}

// TestConstructorsRejectNonASCII covers characters that strings.ToUpper or a
// reader can take for a valid symbol. U+017F has the uppercase form S.
func TestConstructorsRejectNonASCII(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		position    int
		symbol      string
	}{
		{"U+017F only", "\u017f", 0, `'\u017f'`},
		{"U+017F at the start", "\u017facg", 0, `'\u017f'`},
		{"U+017F in the middle", "a\u017fg", 1, `'\u017f'`},
		{"U+017F at the end", "ACG\u017f", 3, `'\u017f'`},
		{"two characters", "AC\u017fG\u017f", 2, `'\u017f'`},
		{"Cyrillic A", "CG\u0410", 2, `'\u0410'`},
		{"Kelvin sign", "\u212aM", 0, `'\u212a'`},
		{"four bytes", "NN-\U0001d400", 3, `'\U0001d400'`},
		{"invalid UTF-8", "ACG\xff", 3, `'\ufffd'`},
		{"ASCII", "ACx\u017f", 2, `'x'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, dnaErr := NewDNASequence(tc.input)
			r, rnaErr := NewRNASequence(tc.input)
			if d != "" || r != "" {
				t.Errorf("got %q and %q, want empty results", d, r)
			}
			for molecule, err := range map[string]error{"DNA": dnaErr, "RNA": rnaErr} {
				want := fmt.Sprintf("invalid %s symbol at byte %d: %s", molecule, tc.position, tc.symbol)
				if err == nil || err.Error() != want {
					t.Errorf("got error %v, want %s", err, want)
				}
			}
		})
	}
}

func TestStringOperationAllocations(t *testing.T) {
	for _, length := range []int{1, 100, 512, 513, 10_000, 1_000_000} {
		upper := strings.Repeat("ACGN", length/4+1)[:length]
		lower := strings.ToLower(upper)
		var operand NucleotideSequence = DNASequence(upper)
		for _, tc := range []struct {
			name string
			want float64
			run  func()
		}{
			{"Complement", 1, func() { DNASequence(upper).Complement() }},
			{"ReverseComplement", 1, func() { DNASequence(upper).ReverseComplement() }},
			{"Transcribe", 1, func() { DNASequence(upper).Transcribe() }},
			{"GCContent", 0, func() { GCContent(operand) }},
			{"NewDNASequence, uppercase", 0, func() { _, _ = NewDNASequence(upper) }},
			{"NewRNASequence, uppercase", 0, func() { _, _ = NewRNASequence(upper) }},
			{"NewDNASequence, lowercase", 1, func() { _, _ = NewDNASequence(lower) }},
			{"NewRNASequence, lowercase", 1, func() { _, _ = NewRNASequence(lower) }},
		} {
			if got := testing.AllocsPerRun(5, tc.run); got > tc.want {
				t.Errorf("%s, %d bases: %v allocations, want at most %v", tc.name, length, got, tc.want)
			}
		}
	}
}

func TestConstructorsShareUppercaseInput(t *testing.T) {
	const input = "ACGNRY-"
	d, dnaErr := NewDNASequence(input)
	r, rnaErr := NewRNASequence(input)
	if dnaErr != nil || rnaErr != nil {
		t.Fatal(dnaErr, rnaErr)
	}
	if unsafe.StringData(string(d)) != unsafe.StringData(input) || unsafe.StringData(string(r)) != unsafe.StringData(input) {
		t.Error("a constructor copied uppercase input")
	}
}
