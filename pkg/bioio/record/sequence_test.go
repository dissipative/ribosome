package record

import (
	"strings"
	"testing"
)

func TestNewSequence(t *testing.T) {
	for _, tc := range []struct {
		name    string
		seq     string
		want    string
		molType MolType
	}{
		{"Empty", "", "", dna},
		{"LowerCase", "atgca", "ATGCA", dna},
		{"SingleType", "aaaaa", "AAAAA", dna},
		{"MixedCase", "aTGca", "ATGCA", dna},
		{"DNA_Redundant", "atwgcn", "ATWGCN", dnaRebundant},
		{"RNA", "augc", "AUGC", rna},
		{"RNA_Redundant", "akugcn", "AKUGCN", rnaRebundant},
		{"AminoAcids", "ACDEFG", "ACDEFG", aa},
		{"AminoAcids_Redundant", "ACDX", "ACDX", aaRebundant},
		{"DNA_And_RNA", "ATUG", "ATUG", unknown},
		{"StopSymbol", "mf*", "MF*", unknown},
		{"WhitespaceAndDigits", "1 acgt", "1 ACGT", unknown},
		{"LongLowerCase", strings.Repeat("acgtn", 1000), strings.Repeat("ACGTN", 1000), dnaRebundant},
		// strings.ToUpper changes the length of each of these characters.
		{"ShorterUppercase", "aſg", "AſG", unknown},
		{"LongerUppercase", "acɐgt", "ACɐGT", unknown},
		{"InvalidUTF8", "ac\xffgt", "AC\xffGT", unknown},
		{"NonASCIILetter", "acég", "ACéG", unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := NewSequence(tc.seq)
			if got.String() != tc.want || got.molType != tc.molType {
				t.Errorf("NewSequence(%q) = %q, type %d, want %q, type %d", tc.seq, got, got.molType, tc.want, tc.molType)
			}
		})
	}
}

// indexedSequence is the implementation of NewSequence before the removal of
// the position index. It returns the text and the molecule type.
func indexedSequence(seq string) (string, MolType) {
	mm := make([]byte, len(seq))
	copy(mm, strings.ToUpper(seq))
	positions := map[byte][]int{}
	for i, m := range mm {
		positions[m] = append(positions[m], i)
	}
	for _, a := range alphabets {
		all := true
		for m := range positions {
			if _, ok := a.letters[m]; !ok {
				all = false
			}
		}
		if all {
			return string(mm), a.molType
		}
	}
	return string(mm), unknown
}

// compareWithIndexed checks that the molecule type did not change, and that the
// text changed only for non-ASCII input.
func compareWithIndexed(t *testing.T, seq string) {
	t.Helper()
	got := NewSequence(seq)
	text, molType := indexedSequence(seq)
	if got.molType != molType {
		t.Fatalf("NewSequence(%q) has type %d, want %d", seq, got.molType, molType)
	}
	ascii := true
	for i := 0; i < len(seq); i++ {
		ascii = ascii && seq[i] < 0x80
	}
	if ascii && got.String() != text {
		t.Fatalf("NewSequence(%q) = %q, want %q", seq, got, text)
	}
	if !ascii && !strings.EqualFold(got.String(), seq) {
		t.Fatalf("NewSequence(%q) = %q", seq, got)
	}
	if len(got.String()) != len(seq) {
		t.Fatalf("NewSequence(%q) has length %d, want %d", seq, len(got.String()), len(seq))
	}
}

// TestNewSequenceMatchesIndexed compares both implementations for all pairs of
// bytes after a prefix from each alphabet.
func TestNewSequenceMatchesIndexed(t *testing.T) {
	for _, prefix := range []string{"", "ACGT", "ACGTRYN", "ACGU", "ACGURYN", "MFLE", "MFLX", "acgt"} {
		for first := 0; first < 256; first++ {
			compareWithIndexed(t, prefix+string([]byte{byte(first)}))
			for second := 0; second < 256; second++ {
				compareWithIndexed(t, prefix+string([]byte{byte(first), byte(second)}))
			}
		}
	}
}

func FuzzNewSequence(f *testing.F) {
	for _, seed := range []string{"", "atgc", "AUGCN", "MFLXZ*", "aſg", "ɐſ", "\xff\xfe", strings.Repeat("acgtu", 200)} {
		f.Add(seed)
	}
	f.Fuzz(compareWithIndexed)
}

func TestNewSequenceAllocations(t *testing.T) {
	for _, tc := range []struct {
		name string
		seq  string
		want float64
	}{
		{"uppercase", strings.Repeat("ACGT", 25000), 1},
		{"lowercase", strings.Repeat("acgt", 25000), 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s *Sequence
			got := testing.AllocsPerRun(10, func() { s = NewSequence(tc.seq) })
			if got > tc.want || len(s.String()) != len(tc.seq) {
				t.Errorf("%v allocations, want at most %v", got, tc.want)
			}
		})
	}
}
