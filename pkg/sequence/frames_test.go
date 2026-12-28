package sequence

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

var allFrames = []int{1, 2, 3, -1, -2, -3}

var molecules = []struct {
	name    string
	value   Molecule
	symbols string
}{{"DNA", DNA, "ACGTRYSWKMBDHVN-"}, {"RNA", RNA, "ACGURYSWKMBDHVN-"}}

// translateFrame returns the protein of one frame and fails for an error.
func translateFrame(t testing.TB, translator *Translator, src string, molecule Molecule, frame int) string {
	t.Helper()
	protein, err := translator.AppendTranslateFrame(nil, []byte(src), molecule, frame)
	if err != nil {
		t.Fatal(err)
	}
	return string(protein)
}

// checkFrames compares all six frames of both molecules with the reference.
func checkFrames(t *testing.T, src string, table *CodonTable) {
	t.Helper()
	translator := mustTranslator(t, table)
	for _, molecule := range molecules {
		for _, frame := range allFrames {
			got := translateFrame(t, translator, src, molecule.value, frame)
			want := referenceFrame(src, molecule.value, frame, table)
			if got == want {
				continue
			}
			i := 0
			for i < len(got) && i < len(want) && got[i] == want[i] {
				i++
			}
			t.Fatalf("%s frame %d of %d bytes: lengths %d and %d, first difference at position %d",
				molecule.name, frame, len(src), len(got), len(want), i)
		}
	}
}

func TestFrameFixtures(t *testing.T) {
	standard, _ := GetCodonTable(1)
	mitochondrial, _ := GetCodonTable(2)
	for _, tc := range []struct {
		name     string
		src      string
		molecule Molecule
		table    *CodonTable
		want     [6]string // in the order of allFrames
	}{
		{"DNA", "ATGTTTTAA", DNA, &standard, [6]string{"MF*", "CF", "VL", "LKH", "*N", "KT"}},
		{"RNA", "AUGUUUUAA", RNA, &standard, [6]string{"MF*", "CF", "VL", "LKH", "*N", "KT"}},
		{"lowercase", "atgttttaa", DNA, &standard, [6]string{"MF*", "CF", "VL", "LKH", "*N", "KT"}},
		{"other table", "TGATCA", DNA, &mitochondrial, [6]string{"WS", "D", "I", "WS", "D", "I"}},
		{"ambiguity", "CTYRAG", DNA, &standard, [6]string{"LX", "X", "X", "LX", "X", "X"}},
		{"ambiguous reverse stop", "TYACAT", DNA, &standard, [6]string{"XH", "X", "T", "M*", "C", "V"}},
		{"gap", "ATG-CAT", DNA, &standard, [6]string{"MX", "XH", "X", "MX", "XH", "X"}},
		{"U in DNA", "AUGCAU", DNA, &standard, [6]string{"XX", "X", "A", "XX", "C", "X"}},
		{"T in RNA", "ATGCAT", RNA, &standard, [6]string{"XX", "X", "A", "XX", "C", "X"}},
		{"empty", "", DNA, &standard, [6]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			translator := mustTranslator(t, tc.table)
			for i, frame := range allFrames {
				if got := translateFrame(t, translator, tc.src, tc.molecule, frame); got != tc.want[i] {
					t.Errorf("frame %d: got %q, want %q", frame, got, tc.want[i])
				}
				if want := referenceFrame(tc.src, tc.molecule, frame, tc.table); want != tc.want[i] {
					t.Errorf("frame %d: reference %q, want %q", frame, want, tc.want[i])
				}
			}
		})
	}
}

// TestFramesAllCodons compares each codon of both alphabets under each table.
// Each codon and its reverse complement occur in frames 1 and -1.
// The test waits for its parallel subtests, so no other test can edit
// ambiguousNucleotidesMap at the same time.
func TestFramesAllCodons(t *testing.T) {
	for _, molecule := range molecules {
		src := allCodons(molecule.symbols)
		for _, table := range CodonTables() {
			table := table
			t.Run(fmt.Sprintf("%s table %d", molecule.name, table.ID), func(t *testing.T) {
				t.Parallel()
				checkFrames(t, src, &table)
				if table.ID == 1 {
					checkFrames(t, strings.ToLower(src), &table)
				}
			})
		}
	}
}

// TestFramesAllBytes sets each byte value in each codon position.
func TestFramesAllBytes(t *testing.T) {
	const context = "ACGTUaguN-X\x00\xff"
	table, _ := GetCodonTable(1)
	var src []byte
	for b := 0; b < 256; b++ {
		for i := 0; i < len(context); i++ {
			x, y := context[i], context[(i+b)%len(context)]
			src = append(src, byte(b), x, y, x, byte(b), y, x, y, byte(b))
		}
	}
	checkFrames(t, string(src), &table)
}

func TestFrameLengths(t *testing.T) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(t, &table)
	for _, source := range []string{"ATGCTYGA", "AUGCUYGA", "TTANNN-A", "UUANNN-A"} {
		for n := 0; n <= 8; n++ {
			checkFrames(t, source[:n], &table)
			for _, molecule := range molecules {
				for i, frame := range allFrames {
					codons := 0
					if bases := n - i%3; bases >= 3 {
						codons = bases / 3
					}
					if got := translateFrame(t, translator, source[:n], molecule.value, frame); len(got) != codons {
						t.Errorf("%d bytes, frame %d: %d codons, want %d", n, frame, len(got), codons)
					}
				}
			}
		}
	}
	long := strings.Repeat("ATGNCTYAAMTRA-GAt", 100)
	for n := len(long) - 6; n <= len(long); n++ {
		checkFrames(t, long[:n], &table)
	}
}

// TestFrameCoordinates checks the documented source range of each position.
func TestFrameCoordinates(t *testing.T) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(t, &table)
	const src = "ATGGCCTTTACGGATCCAYTAGNTTGCAACGTRA"
	for n := len(src) - 2; n <= len(src); n++ {
		src := src[:n]
		for _, frame := range allFrames {
			protein := translateFrame(t, translator, src, DNA, frame)
			if len(protein) < 9 {
				t.Fatalf("frame %d: only %d positions", frame, len(protein))
			}
			for i := range protein {
				var codon string
				if frame > 0 {
					start := frame - 1 + 3*i
					codon = src[start : start+3]
				} else {
					end := len(src) - (-frame - 1) - 3*i
					codon = referenceReverseComplement(src[end-3 : end])
				}
				if want := referenceCodon(&table, strings.ReplaceAll(codon, "T", "U")); protein[i] != byte(want) {
					t.Errorf("%d bytes, frame %d, position %d: got %c, want %c", n, frame, i, protein[i], want)
				}
			}
		}
	}
}

func TestFrameArguments(t *testing.T) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(t, &table)
	for _, tc := range []struct {
		name     string
		molecule Molecule
		frame    int
		err      error
	}{
		{"frame 0", DNA, 0, ErrInvalidFrame}, {"frame 4", DNA, 4, ErrInvalidFrame}, {"frame -4", RNA, -4, ErrInvalidFrame},
		{"largest frame", DNA, math.MaxInt, ErrInvalidFrame}, {"smallest frame", DNA, math.MinInt, ErrInvalidFrame},
		{"no molecule", 0, 1, ErrInvalidMolecule}, {"unknown molecule", 3, -1, ErrInvalidMolecule},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, src := range []string{"", "ATGTTTTAA"} {
				got, err := translator.AppendTranslateFrame([]byte("MK"), []byte(src), tc.molecule, tc.frame)
				if string(got) != "MK" || !errors.Is(err, tc.err) {
					t.Errorf("source %q: got %q, %v; want MK, %v", src, got, err, tc.err)
				}
			}
		})
	}
	if got := translateFrame(t, new(Translator), "ATGNNN---", DNA, -1); got != "XXX" {
		t.Errorf("zero Translator: %q", got)
	}
}

func TestFrameBuffers(t *testing.T) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(t, &table)
	const source = "ATGCTYAAMTAAG"
	for _, molecule := range molecules {
		for _, frame := range allFrames {
			want := ">" + referenceFrame(source, molecule.value, frame, &table)
			for _, spare := range []int{0, 1, 64} {
				dst := append(make([]byte, 0, 1+spare), '>')
				src := []byte(source)
				got, err := translator.AppendTranslateFrame(dst, src, molecule.value, frame)
				if err != nil || string(got) != want {
					t.Fatalf("%s frame %d, spare %d: got %q, %v; want %q", molecule.name, frame, spare, got, err, want)
				}
				if string(dst) != ">" || string(src) != source {
					t.Fatalf("%s frame %d, spare %d: changed an argument", molecule.name, frame, spare)
				}
				if spare == 64 {
					if &got[0] != &dst[0] {
						t.Fatalf("%s frame %d: did not use the spare capacity", molecule.name, frame)
					}
					if after := got[:len(got)+1][len(got)]; after != 0 {
						t.Fatalf("%s frame %d: changed a byte after the result", molecule.name, frame)
					}
				}
			}
			if got, err := translator.AppendTranslateFrame(nil, []byte("AT"), molecule.value, frame); got != nil || err != nil {
				t.Fatalf("%s frame %d, no codon: got %v, %v; want nil, nil", molecule.name, frame, got, err)
			}
		}
	}
}

func TestFrameAllocations(t *testing.T) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(t, &table)
	for _, molecule := range molecules {
		for _, symbols := range []string{molecule.symbols[:4], molecule.symbols} {
			for _, length := range []int{3, 100, 10_000, 100_000} {
				src := []byte(strings.Repeat(symbols, length/len(symbols)+1)[:length])
				dst := make([]byte, 0, length/3)
				for _, frame := range allFrames {
					if got := testing.AllocsPerRun(3, func() {
						_, _ = translator.AppendTranslateFrame(dst, src, molecule.value, frame)
					}); got != 0 {
						t.Errorf("%s frame %d, %q, %d bases: %v allocations, want 0", molecule.name, frame, symbols, length, got)
					}
				}
			}
		}
	}
}

func BenchmarkAppendTranslateFrame(b *testing.B) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(b, &table)
	for _, bc := range []struct{ name, pattern string }{
		{"unambiguous", "ATGGCCTTTACGGATCCA"}, {"ambiguous", "CTYAAMTRAGCNRAYMGR"},
	} {
		src := []byte(strings.Repeat(bc.pattern, 1000))
		for _, frame := range []struct {
			name  string
			value int
		}{{"forward", 1}, {"reverse", -1}} {
			b.Run(bc.name+"/"+frame.name, func(b *testing.B) {
				var protein []byte
				b.ReportAllocs()
				b.SetBytes(int64(len(src)))
				for i := 0; i < b.N; i++ {
					protein, _ = translator.AppendTranslateFrame(protein[:0], src, DNA, frame.value)
				}
			})
		}
	}
}
