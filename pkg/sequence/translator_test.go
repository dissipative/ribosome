package sequence

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func mustTranslator(t testing.TB, table *CodonTable) *Translator {
	t.Helper()
	translator, err := NewTranslator(table)
	if err != nil {
		t.Fatal(err)
	}
	return translator
}

// checkTranslation compares each translation path with the reference.
func checkTranslation(t *testing.T, rna string, table *CodonTable) {
	t.Helper()
	want, wantErr := referenceTranslate(RNASequence(rna), table)
	got, err := RNASequence(rna).Translate(table)
	if got != want || err != wantErr {
		t.Fatalf("Translate: %s", firstDifference(rna, string(got), string(want), err, wantErr))
	}
	appended := string(mustTranslator(t, table).AppendTranslate(nil, []byte(rna)))
	if appended != string(want) {
		t.Fatalf("AppendTranslate: %s", firstDifference(rna, appended, string(want), nil, nil))
	}
}

func firstDifference(rna, got, want string, err, wantErr error) string {
	for i := 0; i < len(got) && i < len(want); i++ {
		if got[i] != want[i] {
			return "codon " + strings.ToValidUTF8(rna[3*i:3*i+3], "?") + ": got " + got[i:i+1] + ", want " + want[i:i+1]
		}
	}
	return "got " + got + ", want " + want + ", errors " + errString(err) + " and " + errString(wantErr)
}

func errString(err error) string {
	if err == nil {
		return "nil"
	}
	return err.Error()
}

func allCodons(symbols string) string {
	var b strings.Builder
	for i := 0; i < len(symbols); i++ {
		for j := 0; j < len(symbols); j++ {
			for k := 0; k < len(symbols); k++ {
				b.Write([]byte{symbols[i], symbols[j], symbols[k]})
			}
		}
	}
	return b.String()
}

func TestTranslatorAllCodons(t *testing.T) {
	rna := allCodons(rnaSymbols)
	codons := 0
	for _, table := range CodonTables() {
		table := table
		checkTranslation(t, rna, &table)
		checkTranslation(t, strings.ToLower(rna), &table)
		for i := 0; i < len(rna); i += 3 {
			codon := rna[i : i+3]
			if got, want := table.TranslateCodon(codon), referenceCodon(&table, codon); got != want {
				t.Fatalf("table %d: TranslateCodon(%q) = %q, want %q", table.ID, codon, got, want)
			}
			codons++
		}
	}
	if codons != 27*16*16*16 {
		t.Fatalf("compared %d codons, want 110592", codons)
	}
}

// TestTranslatorAllBytes sets each byte value in each codon position.
func TestTranslatorAllBytes(t *testing.T) {
	const context = "ACGUaugtTN-X\x00\xc3\xc5\xff"
	table, _ := GetCodonTable(1)
	var rna []byte
	for b := 0; b < 256; b++ {
		for i := 0; i < len(context); i++ {
			for j := 0; j < len(context); j++ {
				x, y := context[i], context[j]
				rna = append(rna, byte(b), x, y, x, byte(b), y, x, y, byte(b))
			}
		}
	}
	checkTranslation(t, string(rna), &table)
}

// TestTranslatorEditedMaps covers source maps that only a direct edit can make.
func TestTranslatorEditedMaps(t *testing.T) {
	rna := allCodons("ACGUTRYN-aug") + "\u00c9A\u00e9A\u017fA\xff\xff\xff" + allCodons("AI\xc3\x89")
	for _, tc := range []struct {
		name      string
		codons    map[string]AminoAcid
		ambiguity map[Nucleotide][]Nucleotide
		remove    string
	}{
		{name: "gap codon", codons: map[string]AminoAcid{"---": '-', "AU-": 'B'}},
		{name: "codon with T", codons: map[string]AminoAcid{"ATG": 'M', "TTT": 'F'}},
		{name: "partly missing T expansion", codons: map[string]AminoAcid{"CTC": 'L', "CTU": 'L'}},
		{name: "lowercase codon", codons: map[string]AminoAcid{"aug": 'K', "AuG": 'K'}},
		{name: "ambiguous codon", codons: map[string]AminoAcid{"CUY": 'F', "NNN": 'F'}},
		{name: "wrong key length", codons: map[string]AminoAcid{"": 'F', "AU": 'F', "AUGA": 'F'}},
		{name: "non-ASCII codon", codons: map[string]AminoAcid{"\u00c9A": 'E', "\xc3\x89I": 'E'}},
		{name: "zero amino acid", codons: map[string]AminoAcid{"AUG": 0, "GCU": 'X'}},
		{name: "new symbol for one base", ambiguity: map[Nucleotide][]Nucleotide{'T': {'U'}}},
		{name: "new symbol for three bases", ambiguity: map[Nucleotide][]Nucleotide{'I': {'A', 'C', 'U'}}},
		{name: "repeated base", ambiguity: map[Nucleotide][]Nucleotide{'R': {'A', 'A'}}},
		{name: "replaced base", ambiguity: map[Nucleotide][]Nucleotide{'A': {'G'}}},
		{name: "empty expansion", ambiguity: map[Nucleotide][]Nucleotide{'R': {}, 'A': nil}},
		{name: "lowercase symbol", ambiguity: map[Nucleotide][]Nucleotide{'a': {'G'}, 'u': {'C'}}},
		{name: "expansion to T", ambiguity: map[Nucleotide][]Nucleotide{'Y': {'C', 'T'}}},
		{name: "expansion to T with codons", ambiguity: map[Nucleotide][]Nucleotide{'Y': {'C', 'T'}}, codons: map[string]AminoAcid{"CUT": 'L'}},
		{name: "expansion to an ambiguity symbol", ambiguity: map[Nucleotide][]Nucleotide{'R': {'Y'}}, codons: map[string]AminoAcid{"CUY": 'F'}},
		{name: "non-ASCII symbol", ambiguity: map[Nucleotide][]Nucleotide{0xc3: {'A'}, 0x89: {'U'}}},
		{name: "removed symbol", remove: "Y", codons: map[string]AminoAcid{"CUY": 'F'}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			editAmbiguity(t, tc.ambiguity, tc.remove)
			table, _ := GetCodonTable(1)
			for codon, aa := range tc.codons {
				table.Codons[codon] = aa
			}
			checkTranslation(t, rna, &table)
			checkFrames(t, rna, &table)
		})
	}

	t.Run("nil codon map", func(t *testing.T) { checkTranslation(t, rna, &CodonTable{}) })
	t.Run("nil ambiguity map", func(t *testing.T) {
		original := ambiguousNucleotidesMap
		t.Cleanup(func() { ambiguousNucleotidesMap = original })
		ambiguousNucleotidesMap = nil
		table, _ := GetCodonTable(1)
		checkTranslation(t, rna, &table)
	})
}

// editAmbiguity installs an edited copy of ambiguousNucleotidesMap for one test.
func editAmbiguity(t *testing.T, set map[Nucleotide][]Nucleotide, remove string) {
	t.Helper()
	original := ambiguousNucleotidesMap
	t.Cleanup(func() { ambiguousNucleotidesMap = original })
	edited := make(map[Nucleotide][]Nucleotide)
	for symbol, bases := range original {
		if strings.IndexByte(remove, byte(symbol)) < 0 {
			edited[symbol] = append([]Nucleotide(nil), bases...)
		}
	}
	for symbol, bases := range set {
		edited[symbol] = bases
	}
	ambiguousNucleotidesMap = edited
}

func TestNewTranslatorNilTable(t *testing.T) {
	translator, err := NewTranslator(nil)
	if translator != nil || !errors.Is(err, ErrNilCodonTable) {
		t.Fatalf("got %v, %v; want nil, ErrNilCodonTable", translator, err)
	}
	if got := new(Translator).AppendTranslate(nil, []byte("AUGNNN---")); string(got) != "XXX" {
		t.Fatalf("zero Translator: %q", got)
	}
}

func TestTranslatorSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name    string
		prepare func(*CodonTable)
		rna     string
		want    string
		edit    func(*CodonTable)
		edited  string
	}{
		{
			name: "codon", rna: "AUGCUY", want: "ML", edited: "KL",
			edit: func(c *CodonTable) { c.Codons["AUG"] = 'K' },
		},
		{
			name: "removed codon", rna: "AUGCUY", want: "ML", edited: "MX",
			edit: func(c *CodonTable) { delete(c.Codons, "CUC") },
		},
		{
			name: "literal codon", rna: "--- AU", want: "-X", edited: "BX",
			prepare: func(c *CodonTable) { c.Codons["---"] = '-' },
			edit:    func(c *CodonTable) { c.Codons["---"] = 'B' },
		},
		{
			name: "ambiguity entry", rna: "CUY", want: "L", edited: "X",
			edit: func(*CodonTable) { ambiguousNucleotidesMap['Y'] = []Nucleotide{'-'} },
		},
		{
			name: "ambiguity base in place", rna: "UUY", want: "F", edited: "X",
			edit: func(*CodonTable) { ambiguousNucleotidesMap['Y'][0] = 'G' },
		},
		{
			name: "ambiguity base in place with literal codons", rna: "AAQ", want: "K", edited: "X",
			prepare: func(c *CodonTable) {
				ambiguousNucleotidesMap['Q'] = []Nucleotide{'A', 'T'}
				c.Codons["AAT"] = 'K'
			},
			edit: func(*CodonTable) { ambiguousNucleotidesMap['Q'][0] = 'C' },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			editAmbiguity(t, nil, "")
			table, _ := GetCodonTable(1)
			if tc.prepare != nil {
				tc.prepare(&table)
			}
			translator := mustTranslator(t, &table)
			tc.edit(&table)
			if got := string(translator.AppendTranslate(nil, []byte(tc.rna))); got != tc.want {
				t.Errorf("Translator after the edit: got %q, want %q", got, tc.want)
			}
			if got, err := RNASequence(tc.rna).Translate(&table); string(got) != tc.edited || err != nil {
				t.Errorf("Translate after the edit: got %q, %v; want %q", got, err, tc.edited)
			}
		})
	}
}

func TestAppendTranslate(t *testing.T) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(t, &table)
	for _, tc := range []struct{ name, dst, rna, want string }{
		{"empty", "", "", ""}, {"one byte", "", "A", ""}, {"two bytes", "", "AU", ""},
		{"short input keeps dst", "MK", "AU", "MK"},
		{"one codon", "", "AUG", "M"}, {"one extra byte", "", "AUGU", "M"}, {"two extra bytes", "", "AUGUU", "M"},
		{"append", "MK", "UUUUAA", "MKF*"}, {"lowercase", ">", "augcuy", ">ML"},
		{"T is not U", "", "ATGAUt", "XX"}, {"unknown", "", "---???\xff\xff\xff", "XXX"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, spare := range []int{0, 1, 64} {
				dst := append(make([]byte, 0, len(tc.dst)+spare), tc.dst...)
				rna := []byte(tc.rna)
				got := translator.AppendTranslate(dst, rna)
				if string(got) != tc.want {
					t.Fatalf("spare %d: got %q, want %q", spare, got, tc.want)
				}
				if string(dst) != tc.dst || string(rna) != tc.rna {
					t.Fatalf("spare %d: changed an argument", spare)
				}
				if spare == 64 && len(got) > 0 && &got[:1][0] != &dst[:1][0] {
					t.Fatal("did not use the spare capacity")
				}
			}
		})
	}

	t.Run("nil dst", func(t *testing.T) {
		if got := translator.AppendTranslate(nil, []byte("AU")); got != nil {
			t.Fatalf("got %v, want nil", got)
		}
	})
	t.Run("bytes after the result", func(t *testing.T) {
		buffer := []byte("........")
		translator.AppendTranslate(buffer[:1], []byte("AUGUUU"))
		if !bytes.Equal(buffer, []byte(".MF.....")) {
			t.Fatalf("got %q", buffer)
		}
	})
	t.Run("retains neither slice", func(t *testing.T) {
		rna := []byte("AUGUUU")
		first := translator.AppendTranslate(nil, rna)
		copy(rna, "GGGGGG")
		second := translator.AppendTranslate(nil, rna)
		if string(first) != "MF" || string(second) != "GG" {
			t.Fatalf("got %q and %q", first, second)
		}
	})
}

// TestTranslateLengths crosses the internal buffer boundary of 512 codons.
func TestTranslateLengths(t *testing.T) {
	table, _ := GetCodonTable(1)
	rna := strings.Repeat("AUGNCUYAAMURA-GAu", 200)
	for n := 0; n <= 32; n++ {
		checkTranslation(t, rna[:n], &table)
	}
	for _, codons := range []int{511, 512, 513, 1023, 1024, 1025} {
		for extra := 0; extra < 3; extra++ {
			checkTranslation(t, rna[:3*codons+extra], &table)
		}
	}
}

func TestTranslationAllocations(t *testing.T) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(t, &table)
	for _, pattern := range []string{"ACGU", "ACGURYWKMBDHVN-"} {
		for _, length := range []int{3, 100, 10_000, 1_000_000} {
			rna := RNASequence(strings.Repeat(pattern, length/len(pattern)+1)[:length])
			if got := testing.AllocsPerRun(5, func() { _, _ = rna.Translate(&table) }); got != 1 {
				t.Errorf("Translate, %q, %d bases: %v allocations, want 1", pattern, length, got)
			}
			src, dst := []byte(rna), make([]byte, 0, length/3)
			if got := testing.AllocsPerRun(5, func() { translator.AppendTranslate(dst, src) }); got != 0 {
				t.Errorf("AppendTranslate, %q, %d bases: %v allocations, want 0", pattern, length, got)
			}
		}
	}
}

func TestTranslatorConcurrentUse(t *testing.T) {
	table, _ := GetCodonTable(1)
	table.Codons["---"] = '-' // selects the literal path too
	rna := []byte("AUGCUYAAM---UUUURA???")
	const want, wantReverse = "MLX-F*X", "-XK-XXH"
	translator := mustTranslator(t, &table)

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var buffer []byte
			for j := 0; j < 100; j++ {
				buffer = translator.AppendTranslate(buffer[:0], rna)
				if string(buffer) != want {
					t.Errorf("got %q, want %q", buffer, want)
					return
				}
				buffer, _ = translator.AppendTranslateFrame(buffer[:0], rna, RNA, -1)
				if string(buffer) != wantReverse {
					t.Errorf("frame -1: got %q, want %q", buffer, wantReverse)
					return
				}
			}
		}()
	}
	// The snapshot permits edits of the source table during translation.
	for i := 0; i < 100; i++ {
		table.Codons["AUG"] = AminoAcid('A' + i%26)
		table.Codons["---"] = AminoAcid('A' + i%26)
	}
	wg.Wait()
}

func TestFindORFsMatchesReference(t *testing.T) {
	custom, _ := GetCodonTable(1)
	if err := custom.ModifyCodonUsage(map[string]AminoAcid{"AUG": 'K', "CUY": 'F'}); err != nil {
		t.Fatal(err)
	}
	custom.StartCodons["CUY"] = 'M'
	custom.StopCodons["---"] = '*'
	rna := RNASequence(strings.Repeat("AUGCCCUAAxAUGCUYNNNUGACUYAAA---augcccuaaUUGAUG", 40))
	for _, table := range append(CodonTables(), custom) {
		table := table
		for _, minCodons := range []int{-1, 1, 3, 5, 100} {
			want, _ := referenceORFs(rna, minCodons, &table)
			got, err := rna.FindORFs(minCodons, &table)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("table %d, minimum %d: got %d entries, %v; want %d", table.ID, minCodons, len(got), err, len(want))
			}
		}
	}
}

func FuzzTranslator(f *testing.F) {
	for _, s := range []string{"", "AU", "AUGUUUUAA", "augcuyaamura", "ATGAUt---NNN", "CTYNAcatguRTAA", "\xff\xff\xff\u00c9A\u017fA", "AUGCCCUAAAUGNNNUGA"} {
		f.Add([]byte(s), uint8(0), "AUA", uint8('M'))
		f.Add([]byte(s), uint8(1), "---", uint8('-'))
	}
	tables := CodonTables()
	f.Fuzz(func(t *testing.T, rna []byte, tableIndex uint8, codon string, aa uint8) {
		if len(rna) > 4096 {
			t.Skip()
		}
		table := tables[int(tableIndex)%len(tables)].Copy()
		table.Codons[codon] = AminoAcid(aa)
		checkTranslation(t, string(rna), &table)
		checkFrames(t, string(rna), &table)

		got, err := RNASequence(rna).FindORFs(1, &table)
		want, wantErr := referenceORFs(RNASequence(rna), 1, &table)
		if err != wantErr || !reflect.DeepEqual(got, want) {
			t.Fatalf("FindORFs: got %v, %v; want %v, %v", got, err, want, wantErr)
		}
	})
}

func BenchmarkNewTranslator(b *testing.B) {
	table, _ := GetCodonTable(1)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := NewTranslator(&table); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAppendTranslate(b *testing.B) {
	table, _ := GetCodonTable(1)
	translator := mustTranslator(b, &table)
	for _, bc := range []struct{ name, pattern string }{
		{"unambiguous", "AUGGCCUUUACGGAUCCA"}, {"ambiguous", "CUYAAMURAGCNRAYMGR"},
	} {
		rna := []byte(strings.Repeat(bc.pattern, 1000))
		b.Run(bc.name, func(b *testing.B) {
			var protein []byte
			b.ReportAllocs()
			b.SetBytes(int64(len(rna)))
			for i := 0; i < b.N; i++ {
				protein = translator.AppendTranslate(protein[:0], rna)
			}
		})
	}
}
