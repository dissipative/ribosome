package sequence

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"
)

// TestFindORFsRules holds results that were determined by hand.
func TestFindORFsRules(t *testing.T) {
	standard, _ := GetCodonTable(1)
	mitochondrial, _ := GetCodonTable(2)
	custom := standard.Copy()
	custom.StartCodons["UAA"] = 'M' // is also a stop codon
	custom.StartCodons["NNN"] = 'M'
	custom.StopCodons["---"] = '*'

	for _, tc := range []struct {
		name      string
		rna       RNASequence
		minCodons int
		table     *CodonTable
		want      []ORF
	}{
		{"nested starts", "AUGGUGAUGGUGUGA", 1, &standard, []ORF{{0, 15, 5, 1, "MVMV*"}, {6, 15, 3, 1, "MV*"}}},
		{"minimum between nested starts", "AUGGUGAUGGUGUGA", 4, &standard, []ORF{{0, 15, 5, 1, "MVMV*"}}},
		{"minimum equal to the longest", "AUGGUGAUGGUGUGA", 5, &standard, []ORF{{0, 15, 5, 1, "MVMV*"}}},
		{"minimum above the longest", "AUGGUGAUGGUGUGA", 6, &standard, nil},
		{"negative minimum", "AUGUAA", -1, &standard, []ORF{{0, 6, 2, 1, "M*"}}},
		{"start after the last stop", "AUGUAAAUGCCC", 1, &standard, []ORF{{0, 6, 2, 1, "M*"}}},
		{"starts without a stop", "AUGAUGCUAA", 1, &standard, nil},
		{"order by frame", "CAUGUAAUGUAA", 1, &standard, []ORF{{6, 12, 2, 1, "M*"}, {1, 7, 2, 2, "M*"}}},
		{"two stops", "AUGUAAUAG", 1, &standard, []ORF{{0, 6, 2, 1, "M*"}}},
		{"partial codon at the end", "AUGCCCUA", 1, &standard, nil},
		{"bases after the stop", "AUGUAACC", 1, &standard, []ORF{{0, 6, 2, 1, "M*"}}},
		{"ambiguity symbols and gaps", "AUGCUYAAM---NNNUAA", 1, &standard, []ORF{{0, 18, 6, 1, "MLXXX*"}}},
		{"ambiguous start and stop", "AURAUGUARUAA", 1, &standard, []ORF{{3, 12, 3, 1, "M**"}}},
		{"lowercase start", "augAUGcccUAA", 1, &standard, []ORF{{3, 12, 3, 1, "MP*"}}},
		{"lowercase stop", "AUGuaaUAA", 1, &standard, []ORF{{0, 9, 3, 1, "M**"}}},
		{"DNA symbols", "ATGAUGTAAUAA", 1, &standard, []ORF{{3, 12, 3, 1, "MX*"}}},
		{"table 1 reads UGA as a stop", "AUGUGAAGA", 1, &standard, []ORF{{0, 6, 2, 1, "M*"}}},
		{"table 2 reads AGA as a stop", "AUGUGAAGA", 1, &mitochondrial, []ORF{{0, 9, 3, 1, "MW*"}}},
		{"start codon that is a stop codon", "AUGUAACCCUAA", 1, &custom, []ORF{{0, 6, 2, 1, "M*"}, {3, 12, 3, 1, "*P*"}}},
		{"added codons with other symbols", "NNNAUG---", 1, &custom, []ORF{{0, 9, 3, 1, "XMX"}, {3, 9, 2, 1, "MX"}}},
		{"no codon", "AU", 1, &standard, nil},
		{"empty", "", 1, &standard, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.rna.FindORFs(tc.minCodons, tc.table)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
			// The old scan must agree with the results by hand too.
			if old, _ := referenceORFs(tc.rna, tc.minCodons, tc.table); !reflect.DeepEqual(old, tc.want) {
				t.Fatalf("old scan: got %v, want %v", old, tc.want)
			}
		})
	}
}

// TestFindORFsLinearTime has a large distance to the limit. The search takes
// some milliseconds, and the old scan took more than two minutes.
func TestFindORFsLinearTime(t *testing.T) {
	const starts, limit = 200_000, 10 * time.Second
	table, _ := GetCodonTable(1)
	noStop := RNASequence(strings.Repeat("AUG", starts))
	for _, tc := range []struct {
		name string
		rna  RNASequence
		want int
	}{
		{"no stop codon", noStop, 0},
		{"one stop codon", noStop + "UAA", starts},
	} {
		found := make(chan int, 1)
		go func() {
			orfs, _ := tc.rna.FindORFs(1, &table)
			found <- len(orfs)
		}()
		select {
		case got := <-found:
			if got != tc.want {
				t.Errorf("%s: %d ORFs, want %d", tc.name, got, tc.want)
			}
		case <-time.After(limit):
			t.Fatalf("%s: no result after %v", tc.name, limit)
		}
	}
}

// TestFindORFsShareProtein checks the reason for the linear time: nested ORFs
// do not hold copies of one protein.
func TestFindORFsShareProtein(t *testing.T) {
	table, _ := GetCodonTable(1)
	orfs, err := RNASequence("AUGGUGAUGGUGUGA").FindORFs(1, &table)
	if err != nil || len(orfs) != 2 {
		t.Fatalf("%v, %v", orfs, err)
	}
	outer, nested := string(orfs[0].ProteinSeq), string(orfs[1].ProteinSeq)
	if unsafe.StringData(outer[2:]) != unsafe.StringData(nested) {
		t.Error("the nested protein has its own memory")
	}
}

// orfAlphabet makes start codons, stop codons, and other codons frequent in
// short input. The index is a byte of the input modulo the length.
var orfAlphabet = []string{
	"AUG", "AUG", "UUG", "GUG", "AUA", "UAA", "UGA", "AGA", "CCC", "GCU", "NNN", "---", "CUY", "aug", "uaa",
	"A", "U", "G", "C", "N", "-", "a", "T",
}

func orfInput(data []byte) RNASequence {
	var rna strings.Builder
	for _, b := range data {
		rna.WriteString(orfAlphabet[int(b)%len(orfAlphabet)])
	}
	return RNASequence(rna.String())
}

// orfTables returns the tables of the package and one table with start and stop
// codons that hold other symbols or have both roles.
func orfTables() []CodonTable {
	custom, _ := GetCodonTable(1)
	custom.StartCodons["CUY"] = 'M'
	custom.StartCodons["UGA"] = 'M'
	custom.StartCodons["aug"] = 'M'
	custom.StartCodons["NNN"] = 'M'
	custom.StartCodons["AU"] = 'M'
	custom.StopCodons["---"] = '*'
	custom.StopCodons["NNN"] = '*'
	return append(CodonTables(), custom)
}

func checkORFs(t *testing.T, rna RNASequence, minCodons int, table *CodonTable) []ORF {
	t.Helper()
	got, err := rna.FindORFs(minCodons, table)
	want, _ := referenceORFs(rna, minCodons, table)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%q, table %d, minimum %d:\ngot  %v, %v\nwant %v", rna, table.ID, minCodons, got, err, want)
	}
	return got
}

// TestFindORFsMatchesOldScan compares both scans for random input, and it
// checks that the input covers the special cases.
func TestFindORFsMatchesOldScan(t *testing.T) {
	source := rand.New(rand.NewSource(8))
	tables := orfTables()
	covered := map[string]int{}
	for i := 0; i < 5000; i++ {
		data := make([]byte, source.Intn(40))
		source.Read(data)
		rna := orfInput(data)
		orfs := checkORFs(t, rna, source.Intn(6), &tables[i%len(tables)])

		if len(orfs) == 0 && strings.Contains(string(rna), "AUG") {
			covered["start without an ORF"]++
		}
		if len(rna)%3 != 0 {
			covered["partial codon"]++
		}
		for j, orf := range orfs {
			covered["frame "+string(rune('0'+orf.Frame))]++
			if j > 0 && orfs[j-1].End == orf.End {
				covered["nested start"]++
			}
			for name, symbols := range map[string]string{"ambiguity symbol": "NY", "gap": "-", "lowercase": "aug", "DNA symbol": "T"} {
				if strings.ContainsAny(string(rna[orf.Start:orf.End]), symbols) {
					covered[name]++
				}
			}
		}
	}
	for _, name := range []string{
		"start without an ORF", "partial codon", "frame 1", "frame 2", "frame 3", "nested start",
		"ambiguity symbol", "gap", "lowercase", "DNA symbol",
	} {
		if covered[name] < 100 {
			t.Errorf("%s: %d cases, want at least 100", name, covered[name])
		}
	}
}

// FuzzFindORFs compares the scan with the old scan. It reads the input as RNA
// and as indexes of orfAlphabet.
func FuzzFindORFs(f *testing.F) {
	for _, s := range []string{
		"", "AU", "AUGGUGAUGGUGUGA", "AUGAUGAUGAUG", "AUGCCCUA", "CAUGUAAUGUAA", "AUGCUYAAM---NNNUAA",
		"augAUGcccUAAuaa", "ATGTAA", "\x00\x08\x00\x05", "\x03\x0c\x0b\x0a\x0f\x00\x06", "\xff\xc5\xbf",
	} {
		f.Add([]byte(s), uint8(0), int8(1))
		f.Add([]byte(s), uint8(255), int8(3))
	}
	tables := orfTables()
	f.Fuzz(func(t *testing.T, data []byte, tableIndex uint8, minCodons int8) {
		if len(data) > 1024 {
			t.Skip()
		}
		table := &tables[int(tableIndex)%len(tables)]
		checkORFs(t, RNASequence(data), int(minCodons), table)
		checkORFs(t, orfInput(data), int(minCodons), table)
	})
}
