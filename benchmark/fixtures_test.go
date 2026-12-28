package benchmark

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/shenwei356/bio/seq"
)

func TestSplitMix64KnownAnswer(t *testing.T) {
	rng := splitMix64{state: 0}
	for i, want := range []uint64{0xE220A8397B1DCDAF, 0x6E789E6AA1B965F4, 0x06C45D188009454F} {
		if got := rng.next(); got != want {
			t.Fatalf("output %d: got %#x, want %#x", i, got, want)
		}
	}
}

func TestInputsFollowGenerationRules(t *testing.T) {
	if strings.ContainsAny(ambiguousAlphabet, "S-") {
		t.Fatalf("ambiguous alphabet %q contains S or a gap", ambiguousAlphabet)
	}
	regenerated := generateInputs(inputSpecs)
	names := map[string]bool{}
	streams := map[uint64]bool{}
	for i, in := range seqInputs {
		t.Run(in.Name, func(t *testing.T) {
			if names[in.Name] || streams[in.Stream] {
				t.Fatal("duplicate name or stream")
			}
			names[in.Name], streams[in.Stream] = true, true
			if err := in.validate(); err != nil {
				t.Fatal(err)
			}
			if regenerated[i].DNA != in.DNA || regenerated[i].RNA != in.RNA {
				t.Fatal("a second generation produced different content")
			}
			if in.Length%3 == 0 {
				t.Fatal("the length leaves no partial final codon")
			}
			if in.Alphabet == ambiguousAlphabet && onlyBytes(in.DNA, "ACGT") {
				t.Fatal("the ambiguity input contains no ambiguity symbol")
			}
		})
	}
	for _, f := range fastaFixtures {
		if names[f.Name] {
			t.Errorf("fixture name %s repeats an input name", f.Name)
		}
	}
}

func TestComplementFixtures(t *testing.T) {
	for _, tc := range []struct {
		name, dna, complement, reverseComplement string
	}{
		{"ordinary", "ATGCATGC", "TACGTACG", "GCATGCAT"},
		{"ambiguity pairs", "RYKMBVDHNW", "YRMKVBHDNW", "WNDHBVKMRY"},
		{"self-complementary symbols", "SWSN", "SWSN", "NSWS"},
		{"single base", "A", "T", "T"},
		{"empty", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := referenceComplement(tc.dna); err != nil || got != tc.complement {
				t.Fatalf("reference complement: %q, %v", got, err)
			}
			if got, err := referenceReverseComplement(tc.dna); err != nil || got != tc.reverseComplement {
				t.Fatalf("reference reverse complement: %q, %v", got, err)
			}
			d, err := sequence.NewDNASequence(tc.dna)
			if err != nil {
				t.Fatal(err)
			}
			if got := string(d.Complement()); got != tc.complement {
				t.Errorf("ribosome complement: %q", got)
			}
			if got := string(d.ReverseComplement()); got != tc.reverseComplement {
				t.Errorf("ribosome reverse complement: %q", got)
			}
			s, err := newBioDNAOperand(tc.dna)
			if err != nil {
				t.Fatal(err)
			}
			if got := string(s.Complement().Seq); got != tc.complement {
				t.Errorf("bio complement: %q", got)
			}
			if got := string(s.RevCom().Seq); got != tc.reverseComplement {
				t.Errorf("bio reverse complement: %q", got)
			}
			if got := string(s.ComplementInplace().Seq); got != tc.complement {
				t.Errorf("bio in-place complement: %q", got)
			}
			s.ComplementInplace()
			if got := string(s.RevComInplace().Seq); got != tc.reverseComplement {
				t.Errorf("bio in-place reverse complement: %q", got)
			}
		})
	}
}

func TestGCFixtures(t *testing.T) {
	for _, tc := range []struct {
		name, dna string
		want      float64
	}{
		{"only G and C", "GCGC", 1},
		{"no G or C", "ATAT", 0},
		{"half as a fraction, not a percentage", "GCAT", 0.5},
		{"one third", "GAT", 1.0 / 3},
		{"ambiguity symbols in the denominator", "GCNN", 0.5},
		{"gaps in the denominator", "GC--", 0.5},
		{"empty", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := referenceGC(tc.dna); got != tc.want {
				t.Fatalf("reference: %v", got)
			}
			d, err := sequence.NewDNASequence(tc.dna)
			if err != nil {
				t.Fatal(err)
			}
			if err := checkGC("ribosome", tc.name, sequence.GCContent(d), tc.want); err != nil {
				t.Error(err)
			}
			s, err := newBioDNAOperand(tc.dna)
			if err != nil {
				t.Fatal(err)
			}
			if err := checkGC("bio", tc.name, s.GC(), tc.want); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestTranslateFixtures(t *testing.T) {
	table, err := ribosomeTable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, rna, want string
		wantErr         bool
	}{
		{name: "terminal stop", rna: "AUGUUUUAA", want: "MF*"},
		{name: "internal stop", rna: "AUGUAAUUU", want: "M*F"},
		{name: "all table 1 stops", rna: "UAAUAGUGA", want: "***"},
		{name: "partial codon of one byte", rna: "AUGUUUU", want: "MF"},
		{name: "partial codon of two bytes", rna: "AUGUU", want: "M"},
		{name: "one codon", rna: "AUG", want: "M"},
		{name: "two-fold ambiguity", rna: "CUY", want: "L"},
		{name: "ambiguous stop", rna: "URA", want: "*"},
		{name: "unresolved ambiguity", rna: "AAM", want: "X"},
		{name: "four-fold ambiguity", rna: "GCN", want: "A"},
		{name: "ambiguity in the first and third positions", rna: "YURMGR", want: "LR"},
		{name: "fully ambiguous", rna: "NNN", want: "X"},
		{name: "shorter than one codon", rna: "AU", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := referenceTranslate(tc.rna)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("reference: %q, %v", got, err)
			}
			r, err := sequence.NewRNASequence(tc.rna)
			if err != nil {
				t.Fatal(err)
			}
			p, err := r.Translate(table)
			if tc.wantErr {
				if !errors.Is(err, sequence.ErrTooShortSequence) {
					t.Errorf("ribosome error: %v", err)
				}
			} else if err != nil || string(p) != tc.want {
				t.Errorf("ribosome: %q, %v", p, err)
			}
			s, err := newBioRNAOperand(tc.rna)
			if err != nil {
				t.Fatal(err)
			}
			bp, err := bioTranslate(s)
			if tc.wantErr {
				if err == nil {
					t.Errorf("bio: no error, protein %q", bp.Seq)
				}
			} else if err != nil || string(bp.Seq) != tc.want {
				t.Errorf("bio: %v", err)
				if bp != nil {
					t.Errorf("bio protein: %q", bp.Seq)
				}
			}
		})
	}
}

func TestSixFrameFixtures(t *testing.T) {
	table, err := ribosomeTable()
	if err != nil {
		t.Fatal(err)
	}
	translator, err := sequence.NewTranslator(table)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, dna string
		want      [6]string // frames 1, 2, 3, -1, -2, -3
	}{
		{"ordinary", "ATGTTTTAA", [6]string{"MF*", "CF", "VL", "LKH", "*N", "KT"}},
		{"one byte after the last codon", "ATGCATG", [6]string{"MH", "CM", "A", "HA", "MH", "C"}},
		{"shortest input with six proteins", "ATGCA", [6]string{"M", "C", "A", "C", "A", "H"}},
		{"ambiguity", "TCNYTA", [6]string{"SL", "X", "X", "*X", "X", "X"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := referenceSixFrames(tc.dna); err != nil || got != tc.want {
				t.Fatalf("reference: %q, %v", got, err)
			}
			proteins, err := ribosomeSixFrames(translator, []byte(tc.dna))
			if err != nil {
				t.Fatal(err)
			}
			if err := compareSixFrames("ribosome", tc.name, func(i int) string { return string(proteins[i]) }, tc.want); err != nil {
				t.Error(err)
			}
			s, err := newBioDNAOperand(tc.dna)
			if err != nil {
				t.Fatal(err)
			}
			bioProteins, err := bioSixFrames(s)
			if err != nil {
				t.Fatal(err)
			}
			if err := compareSixFrames("bio", tc.name, func(i int) string { return string(bioProteins[i].Seq) }, tc.want); err != nil {
				t.Error(err)
			}
		})
	}
	if _, err := referenceSixFrames("ATGC"); err == nil {
		t.Error("reference: no error for a frame without a complete codon")
	}
}

func TestConstructorFixtures(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		rna, ok     bool
	}{
		{name: "ordinary DNA", input: "ATGC", ok: true},
		{name: "ambiguity DNA", input: "RYKMBVDHNW", ok: true},
		{name: "invalid DNA symbol", input: "ATGX"},
		{name: "digit in DNA", input: "AT1G"},
		{name: "ordinary RNA", input: "AUGC", rna: true, ok: true},
		{name: "ambiguity RNA", input: "RYKMBVDHNW", rna: true, ok: true},
		{name: "thymine in RNA", input: "AUGT", rna: true},
		{name: "invalid RNA symbol", input: "AUGX", rna: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ribosomeErr, bioErr error
			if tc.rna {
				_, ribosomeErr = sequence.NewRNASequence(tc.input)
				_, bioErr = seq.NewSeq(bioRNAAlphabet(tc.input), []byte(tc.input))
			} else {
				_, ribosomeErr = sequence.NewDNASequence(tc.input)
				_, bioErr = seq.NewSeq(bioDNAAlphabet(tc.input), []byte(tc.input))
			}
			if (ribosomeErr == nil) != tc.ok {
				t.Errorf("ribosome error: %v", ribosomeErr)
			}
			if (bioErr == nil) != tc.ok {
				t.Errorf("bio error: %v", bioErr)
			}
		})
	}
	if _, err := sequence.NewRNASequence("AUGT"); !errors.Is(err, sequence.ErrRNAContainsT) {
		t.Errorf("ribosome RNA with T: %v", err)
	}
}

// TestDocumentedDifferences establishes the behavior differences that exclude
// some inputs from the comparisons. docs/benchmarks.md lists each difference.
func TestDocumentedDifferences(t *testing.T) {
	t.Run("bio GC counts S", func(t *testing.T) {
		s, err := seq.NewSeq(seq.DNAredundant, []byte("SS"))
		if err != nil {
			t.Fatal(err)
		}
		if got := sequence.GCContent(sequence.DNASequence("SS")); got != 0 || referenceGC("SS") != 0 {
			t.Errorf("ribosome or reference GC of SS: %v", got)
		}
		if got := s.GC(); got != 1 {
			t.Errorf("bio GC of SS: %v", got)
		}
	})
	t.Run("bio translates a gap codon as a gap", func(t *testing.T) {
		table, err := ribosomeTable()
		if err != nil {
			t.Fatal(err)
		}
		if p, err := sequence.RNASequence("---").Translate(table); err != nil || p != "X" {
			t.Errorf("ribosome: %q, %v", p, err)
		}
		s, err := newBioRNAOperand("---")
		if err != nil {
			t.Fatal(err)
		}
		if p, err := bioTranslate(s); err != nil || string(p.Seq) != "-" {
			t.Errorf("bio: %v", err)
		}
	})
	t.Run("bio reverse frames do not complement R or U", func(t *testing.T) {
		table, err := ribosomeTable()
		if err != nil {
			t.Fatal(err)
		}
		translator, err := sequence.NewTranslator(table)
		if err != nil {
			t.Fatal(err)
		}
		// The reverse complements are TTY (F) and AAA (K). bio reads TTR and UUU.
		for _, tc := range []struct {
			src       string
			molecule  sequence.Molecule
			alphabet  *seq.Alphabet
			want, bio string
		}{
			{"RAA", sequence.DNA, seq.DNAredundant, "F", "L"},
			{"UUU", sequence.RNA, seq.RNA, "K", "F"},
		} {
			if p, err := translator.AppendTranslateFrame(nil, []byte(tc.src), tc.molecule, -1); err != nil || string(p) != tc.want {
				t.Errorf("ribosome frame -1 of %s: %q, %v", tc.src, p, err)
			}
			s, err := seq.NewSeq(tc.alphabet, []byte(tc.src))
			if err != nil {
				t.Fatal(err)
			}
			if p, err := s.Translate(translTable, -1, translTrim, translClean, translAllowUnknownCodon, translMarkInitCodonAsM); err != nil || string(p.Seq) != tc.bio {
				t.Errorf("bio frame -1 of %s: %v", tc.src, err)
			}
		}
	})
	t.Run("bio keeps lowercase in a complement", func(t *testing.T) {
		if got := sequence.DNASequence("acgt").Complement(); got != "TGCA" {
			t.Errorf("ribosome: %q", got)
		}
		s, err := seq.NewSeq(seq.DNA, []byte("acgt"))
		if err != nil {
			t.Fatal(err)
		}
		if got := string(s.Complement().Seq); got != "tgca" {
			t.Errorf("bio: %q", got)
		}
	})
	t.Run("fastx validates FASTA sequence letters", func(t *testing.T) {
		data := []byte(">a\nACGT\n>b\nAC!T\n")
		if _, err := parseFastxBytes(data); err == nil {
			t.Error("fastx: no error for an invalid letter")
		}
		records, err := parseRibosomeBytes(data)
		if err != nil || len(records) != 2 || records[1].Sequence.String() != "AC!T" {
			t.Errorf("ribosome: %d records, %v", len(records), err)
		}
		path := filepath.Join(t.TempDir(), "invalid.fas")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := countRibosomeFile(path); !errors.Is(err, bioio.ErrInvalidSymbol) {
			t.Errorf("ribosome with an alphabet: %v", err)
		}
		if _, _, err := countFastxFile(path); err == nil {
			t.Error("fastx count: no error for an invalid letter")
		}
	})
	t.Run("fastx keeps whitespace and digits in sequence lines", func(t *testing.T) {
		data := []byte(">a\n1 ACGT ACGT 60\n")
		bio, err := parseFastxBytes(data)
		if err != nil || len(bio) != 1 || string(bio[0].Seq) != "1 ACGT ACGT 60" {
			t.Errorf("fastx: %q, %v", bio, err)
		}
		records, err := parseRibosomeBytes(data)
		if err != nil || len(records) != 1 || records[0].Sequence.String() != "ACGTACGT" {
			t.Errorf("ribosome: %v, %v", records, err)
		}
	})
}

const inlineFASTA = ">seq1 first record\nATGC\natgn\n>seq2\nGGCC\n"

var inlineRecords = []fastaRecord{{ID: "seq1 first record", Seq: "ATGCATGN"}, {ID: "seq2", Seq: "GGCC"}}

// TestFASTAAdapters checks every FASTA adapter with a small independent fixture.
func TestFASTAAdapters(t *testing.T) {
	data := []byte(inlineFASTA)
	path := filepath.Join(t.TempDir(), "inline.fas")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := referenceParseFASTA(data); err != nil || compareRecords("reference", "inline", got, inlineRecords) != nil {
		t.Fatalf("reference: %v, %v", got, err)
	}
	fixture := loadedFixture{fastaFixture: fastaFixture{Name: "inline"}, Records: inlineRecords}

	ribosomeFile, err := readRibosomeFile(path)
	if err := checkRibosomeRead(fixture, ribosomeFile, err); err != nil {
		t.Error(err)
	}
	ribosomeBytes, err := parseRibosomeBytes(data)
	if err := checkRibosomeRead(fixture, ribosomeBytes, err); err != nil {
		t.Error(err)
	}
	fastxFile, err := readFastxFile(path)
	if err := checkFastxRead(fixture, fastxFile, err); err != nil {
		t.Error(err)
	}
	fastxBytes, err := parseFastxBytes(data)
	if err := checkFastxRead(fixture, fastxBytes, err); err != nil {
		t.Error(err)
	}
	if records, bases, err := countRibosomeFile(path); err != nil || records != 2 || bases != 12 {
		t.Errorf("ribosome count: %d records, %d bases, %v", records, bases, err)
	}
	if records, bases, err := countFastxFile(path); err != nil || records != 2 || bases != 12 {
		t.Errorf("fastx count: %d records, %d bases, %v", records, bases, err)
	}
}

func TestFASTAAdapterErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.fas")
	if _, err := readRibosomeFile(missing); err == nil {
		t.Error("ribosome: no error for a missing file")
	}
	if _, err := readFastxFile(missing); err == nil {
		t.Error("fastx: no error for a missing file")
	}
	if _, _, err := countRibosomeFile(missing); err == nil {
		t.Error("ribosome count: no error for a missing file")
	}
	if _, _, err := countFastxFile(missing); err == nil {
		t.Error("fastx count: no error for a missing file")
	}
	for _, f := range []fastaFixture{{Name: "missing", Path: missing}} {
		for _, c := range append(append(fastaReadFileCases(f), fastaParseBytesCases(f)...), fastaDiscardOnlyCases(f)...) {
			if _, err := c.prepare(); err == nil {
				t.Errorf("%s: prepare passed for a missing fixture", c.Name())
			}
		}
	}
}

// TestFASTAAdaptersOnEmptyInput checks that every adapter returns no records
// and no error for input without bytes.
func TestFASTAAdaptersOnEmptyInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.fas")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		read func() (int, error)
	}{
		{"ribosome file", func() (int, error) { r, err := readRibosomeFile(path); return len(r), err }},
		{"ribosome bytes", func() (int, error) { r, err := parseRibosomeBytes(nil); return len(r), err }},
		{"ribosome count", func() (int, error) { n, _, err := countRibosomeFile(path); return n, err }},
		{"fastx file", func() (int, error) { r, err := readFastxFile(path); return len(r), err }},
		{"fastx bytes", func() (int, error) { r, err := parseFastxBytes(nil); return len(r), err }},
		{"fastx count", func() (int, error) { n, _, err := countFastxFile(path); return n, err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if n, err := tc.read(); err != nil || n != 0 {
				t.Errorf("%d records, %v", n, err)
			}
		})
	}
}

func TestCompareRecordsDetectsDifferences(t *testing.T) {
	want := []fastaRecord{{ID: "a x", Seq: "ACGT"}, {ID: "b", Seq: "GG"}}
	for _, tc := range []struct {
		name string
		got  []fastaRecord
		ok   bool
	}{
		{name: "equal", got: []fastaRecord{{ID: "a x", Seq: "ACGT"}, {ID: "b", Seq: "GG"}}, ok: true},
		{name: "missing record", got: []fastaRecord{{ID: "a x", Seq: "ACGT"}}},
		{name: "extra record", got: []fastaRecord{{ID: "a x", Seq: "ACGT"}, {ID: "b", Seq: "GG"}, {ID: "c", Seq: "A"}}},
		{name: "changed order", got: []fastaRecord{{ID: "b", Seq: "GG"}, {ID: "a x", Seq: "ACGT"}}},
		{name: "first word of the header only", got: []fastaRecord{{ID: "a", Seq: "ACGT"}, {ID: "b", Seq: "GG"}}},
		{name: "different sequence byte", got: []fastaRecord{{ID: "a x", Seq: "ACGA"}, {ID: "b", Seq: "GG"}}},
		{name: "lowercase sequence", got: []fastaRecord{{ID: "a x", Seq: "acgt"}, {ID: "b", Seq: "GG"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := compareRecords("test", "fixture", tc.got, want); (err == nil) != tc.ok {
				t.Fatalf("error: %v", err)
			}
		})
	}
}

func TestOutputChecksDetectDifferences(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		ok   bool
	}{
		{name: "equal output", err: compareOutput("test", "op", "input", "ACGT", "ACGT"), ok: true},
		{name: "different byte", err: compareOutput("test", "op", "input", "ACGT", "ACGA")},
		{name: "shorter output", err: compareOutput("test", "op", "input", "ACG", "ACGT")},
		{name: "equal fraction", err: checkGC("test", "input", 0.5, 0.5), ok: true},
		{name: "percentage unit", err: checkGC("test", "input", 50, 50)},
		{name: "negative fraction", err: checkGC("test", "input", -0.5, -0.5)},
		{name: "different fraction", err: checkGC("test", "input", 0.25, 0.5)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if (tc.err == nil) != tc.ok {
				t.Fatalf("error: %v", tc.err)
			}
		})
	}
}

func TestPrepareRejectsInvalidInputs(t *testing.T) {
	for _, in := range []seqInput{
		{inputSpec: inputSpec{Name: "outside-alphabet", Alphabet: "ACGT", Length: 4}, DNA: "ATGX", RNA: "AUGX"},
		{inputSpec: inputSpec{Name: "wrong-length", Alphabet: "ACGT", Length: 5}, DNA: "ATGC", RNA: "AUGC"},
		{inputSpec: inputSpec{Name: "rna-mismatch", Alphabet: "ACGT", Length: 4}, DNA: "ATGC", RNA: "ATGC"},
	} {
		for _, build := range []func(seqInput) []opCase{
			newDNACases, newRNACases, complementCases, complementInPlaceCases,
			reverseComplementCases, reverseComplementInPlaceCases, gcCases, translateCases, sixFrameCases,
		} {
			for _, c := range build(in) {
				if _, err := c.prepare(); err == nil {
					t.Errorf("%s: prepare passed", c.Name())
				}
			}
		}
	}
}

// TestRunCaseFailsBenchmark checks that each phase error stops the benchmark.
// A failed benchmark returns a zero result.
func TestRunCaseFailsBenchmark(t *testing.T) {
	failure := errors.New("injected failure")
	pass := func() error { return nil }
	runPass := func(int) error { return nil }
	for _, tc := range []struct {
		name    string
		prepare func() (measuredOp, error)
	}{
		{"prepare error", func() (measuredOp, error) { return measuredOp{}, failure }},
		{"preflight mismatch", func() (measuredOp, error) {
			return measuredOp{check: func() error { return compareOutput("test", "op", "input", "AC", "AG") }, run: runPass}, nil
		}},
		{"run error", func() (measuredOp, error) {
			return measuredOp{check: pass, run: func(int) error { return failure }}, nil
		}},
		{"final state error", func() (measuredOp, error) {
			return measuredOp{check: pass, run: runPass, after: func(int) error { return failure }}, nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := opCase{Op: "Injected", Impl: "test", Input: "injected", Mode: modeNew, prepare: tc.prepare}
			if r := testing.Benchmark(func(b *testing.B) { runCase(b, c) }); r.N != 0 {
				t.Fatalf("the benchmark passed with N=%d", r.N)
			}
		})
	}
}

func TestFASTAFixtures(t *testing.T) {
	want := map[string]int{"datasetA-small": 34, "datasetB-small": 1}
	for _, f := range fastaFixtures {
		t.Run(f.Name, func(t *testing.T) {
			fixture, err := loadFixture(f)
			if err != nil {
				t.Fatal(err)
			}
			if len(fixture.Records) != want[f.Name] || fixture.Bases == 0 {
				t.Fatalf("%d records and %d bases", len(fixture.Records), fixture.Bases)
			}
			for i, r := range fixture.Records {
				if r.ID == "" || r.Seq == "" {
					t.Errorf("record %d has an empty ID or sequence", i)
				}
			}
		})
	}
}

// TestFASTAReaderOnFixtures checks the record reader without case changes.
// Both files have 60 bases in each complete sequence line, so a writer with
// this line width must restore the complete file.
func TestFASTAReaderOnFixtures(t *testing.T) {
	for _, f := range fastaFixtures {
		t.Run(f.Name, func(t *testing.T) {
			fixture, err := loadFixture(f)
			if err != nil {
				t.Fatal(err)
			}
			var records []fastaRecord
			var output bytes.Buffer
			reader := bioio.NewFASTAReader(bytes.NewReader(fixture.Data))
			writer := bioio.NewFASTAWriter(&output)
			writer.SetLineWidth(60)
			for {
				r, err := reader.Read()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				records = append(records, fastaRecord{ID: string(r.Header), Seq: strings.ToUpper(string(r.Sequence))})
				if err := writer.Write(r); err != nil {
					t.Fatal(err)
				}
			}
			if err := compareRecords("ribosome reader", f.Name, records, fixture.Records); err != nil {
				t.Error(err)
			}
			if err := writer.Flush(); err != nil || !bytes.Equal(output.Bytes(), fixture.Data) {
				t.Errorf("the writer does not restore the file: %d bytes, want %d, %v", output.Len(), len(fixture.Data), err)
			}
		})
	}
}
