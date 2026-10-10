package sequence

import (
	"strings"
	"sync"
	"testing"
)

func TestComplementAfterTranscription(t *testing.T) {
	for _, tc := range []struct{ input, want DNASequence }{{"ATG", "TAC"}, {"AAA", "TTT"}, {"ATGTTTTAA", "TACAAAATT"}} {
		t.Run(string(tc.input), func(t *testing.T) {
			if got := tc.input.Complement(); got != tc.want {
				t.Fatalf("complement before: %q", got)
			}
			for i := 0; i < 3; i++ {
				tc.input.Transcribe()
				DNASequence("AAA").Transcribe()
			}
			if got := tc.input.Complement(); got != tc.want {
				t.Fatalf("complement after: %q", got)
			}
		})
	}
}

func TestConstructors(t *testing.T) {
	for _, tc := range []struct {
		input, dna, rna string
		dnaOK, rnaOK    bool
	}{
		{"", "", "", true, true}, {"acg", "ACG", "ACG", true, true},
		{"tryswkmbdhvn-", "TRYSWKMBDHVN-", "", true, false},
		{"uryswkmbdhvn-", "", "URYSWKMBDHVN-", false, true},
		{"X", "", "", false, false}, {"A C", "", "", false, false},
		{"é", "", "", false, false}, {".123", "", "", false, false},
	} {
		t.Run(tc.input, func(t *testing.T) {
			d, de := NewDNASequence(tc.input)
			r, re := NewRNASequence(tc.input)
			if (de == nil) != tc.dnaOK || string(d) != tc.dna {
				t.Errorf("DNA: %q, %v", d, de)
			}
			if (re == nil) != tc.rnaOK || string(r) != tc.rna {
				t.Errorf("RNA: %q, %v", r, re)
			}
		})
	}
}

func TestSequenceContract(t *testing.T) {
	table, _ := GetCodonTable(1)
	for _, tc := range []struct {
		input      DNASequence
		complement DNASequence
		rna        RNASequence
		gc         float64
	}{
		{"", "", "", 0}, {"ATGTTTTAA", "TACAAAATT", "AUGUUUUAA", 1.0 / 9},
		{"GCSWN-", "CGSWN-", "GCSWN-", 1.0 / 3}, {"GCGC", "CGCG", "GCGC", 1},
		{"AT--", "TA--", "AU--", 0}, {"RYKMBVDHN", "YRMKVBHDN", "RYKMBVDHN", 0},
	} {
		t.Run(string(tc.input), func(t *testing.T) {
			if tc.input.Complement() != tc.complement {
				t.Fatal("wrong complement")
			}
			if tc.input.ReverseComplement().ReverseComplement() != tc.input {
				t.Fatal("wrong reverse complement")
			}
			if tc.input.Transcribe() != tc.rna {
				t.Fatal("wrong transcription")
			}
			if GCContent(tc.input) != tc.gc {
				t.Fatal("wrong GC fraction")
			}
		})
	}
	d, _ := NewDNASequence("ATGTTTTAA")
	p, err := d.Transcribe().Translate(&table)
	if err != nil || p != "MF*" {
		t.Fatalf("protein: %q, %v", p, err)
	}
}

func TestTranslationEdges(t *testing.T) {
	standard, _ := GetCodonTable(1)
	mitochondrial, _ := GetCodonTable(2)
	for _, tc := range []struct {
		input RNASequence
		table *CodonTable
		want  ProteinSequence
		err   error
	}{
		{"", &standard, "", ErrTooShortSequence}, {"A", &standard, "", ErrTooShortSequence},
		{"AU", &standard, "", ErrTooShortSequence}, {"AUG", &standard, "M", nil},
		{"AUGU", &standard, "M", nil}, {"AUGUU", &standard, "M", nil},
		{"AUGUAAUUUUAG", &standard, "M*F*", nil}, {"CUYAAMURA", &standard, "LX*", nil},
		{"UGA", &standard, "*", nil}, {"UGA", &mitochondrial, "W", nil},
		{"aug???é", &standard, "MX", nil}, {"AUG", nil, "", ErrNilCodonTable},
		{"", nil, "", ErrNilCodonTable},
	} {
		t.Run(string(tc.input)+string(tc.want), func(t *testing.T) {
			got, err := tc.input.Translate(tc.table)
			if got != tc.want || err != tc.err {
				t.Fatalf("got %q, %v; want %q, %v", got, err, tc.want, tc.err)
			}
		})
	}
	for _, r := range []RNASequence{"", "AU", "AUGUAA"} {
		if _, err := r.FindORFs(1, nil); err != ErrNilCodonTable {
			t.Fatal(err)
		}
	}
}

func TestCodonTableOwnership(t *testing.T) {
	for _, source := range []string{"retrieval", "enumeration", "copy"} {
		t.Run(source, func(t *testing.T) {
			original, _ := GetCodonTable(1)
			var edited CodonTable
			switch source {
			case "retrieval":
				edited, _ = GetCodonTable(1)
			case "enumeration":
				edited = CodonTables()[0]
			case "copy":
				edited = original.Copy()
			}
			edited.Codons["AUG"] = 'X'
			edited.StartCodons["AUG"] = 'X'
			edited.StopCodons["UAA"] = 'X'
			fresh, _ := GetCodonTable(1)
			for _, table := range []CodonTable{original, fresh, CodonTables()[0]} {
				if table.Codons["AUG"] != 'M' || table.StartCodons["AUG"] != 'M' || table.StopCodons["UAA"] != '*' {
					t.Fatal("shared map")
				}
			}
			tables := CodonTables()
			tables[0].ID = -1
			if CodonTables()[0].ID != 1 {
				t.Fatal("shared slice")
			}
		})
	}
}

func TestCustomCodonContract(t *testing.T) {
	for _, tc := range []struct {
		codon string
		aa    AminoAcid
		valid bool
	}{
		{"AUG", 'L', true}, {"CUY", 'F', true}, {"AUG", '*', false}, {"ATG", 'M', false}, {"aug", 'M', false}, {"AU", 'M', false}, {"ŁA", 'M', false},
	} {
		t.Run(tc.codon+string(tc.aa), func(t *testing.T) {
			table, _ := GetCodonTable(1)
			err := table.ModifyCodonUsage(map[string]AminoAcid{tc.codon: tc.aa})
			if (err == nil) != tc.valid {
				t.Fatal(err)
			}
			if tc.valid && table.Codons[tc.codon] != tc.aa {
				t.Fatal("mutation absent")
			}
			if table.StartCodons["AUG"] != 'M' {
				t.Fatal("start map changed")
			}
		})
	}
	table, _ := GetCodonTable(1)
	delete(table.Codons, "CUC")
	if table.TranslateCodon("CUY") != 'X' {
		t.Fatal("missing expansion must return X")
	}
	if table.TranslateCodon("é") != 'X' || table.TranslateCodon("ȿA") != 'X' {
		t.Fatal("invalid codon")
	}
}

func TestConcurrentTransformations(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				d := DNASequence("ATGTTTTAA")
				if d.Transcribe() != "AUGUUUUAA" || d.Complement() != "TACAAAATT" || d.ReverseComplement() != "TTAAAACAT" {
					t.Error("wrong concurrent result")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func FuzzSequenceTransforms(f *testing.F) {
	for _, s := range []string{"", "ATGTTTTAA", "ryswkmbdhvn-", "invalid"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			t.Skip()
		}
		d, err := NewDNASequence(input)
		if err != nil {
			return
		}
		if d.ReverseComplement().ReverseComplement() != d {
			t.Fatal("reverse complement invariant")
		}
		want := strings.ReplaceAll(string(d), "T", "U")
		if string(d.Transcribe()) != want || len(d.Transcribe()) != len(d) {
			t.Fatal("transcription invariant")
		}
		r, err := NewRNASequence(want)
		if err != nil || string(r) != want {
			t.Fatal("RNA constructor")
		}
	})
}

func FuzzConstructors(f *testing.F) {
	for _, s := range []string{"", "atgc", "AU", "N-", "é", "\x00"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			t.Skip()
		}
		upper := strings.ToUpper(input)
		for _, tc := range []struct {
			alphabet string
			make     func(string) (string, error)
		}{
			{"ACGTRYSWKMBDHVN-", func(s string) (string, error) { v, e := NewDNASequence(s); return string(v), e }},
			{"ACGURYSWKMBDHVN-", func(s string) (string, error) { v, e := NewRNASequence(s); return string(v), e }},
		} {
			valid := true
			for _, b := range []byte(upper) {
				if !strings.ContainsRune(tc.alphabet, rune(b)) {
					valid = false
				}
			}
			got, err := tc.make(input)
			if (err == nil) != valid || (valid && got != upper) || (!valid && got != "") {
				t.Fatalf("constructor: %q, %v", got, err)
			}
		}
	})
}
