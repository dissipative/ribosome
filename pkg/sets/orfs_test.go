package sets_test

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio/record"
	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/dissipative/ribosome/pkg/sets"
)

func rnaRecord(id, rna string) record.Record {
	return record.Record{ID: id, Sequence: record.NewSequence(rna)}
}

// TestFindORFs reads the results from outside the package. The expected ORFs
// were determined by hand.
func TestFindORFs(t *testing.T) {
	table, err := sequence.GetCodonTable(1)
	if err != nil {
		t.Fatal(err)
	}
	short := sequence.ORF{Start: 0, End: 6, Codons: 2, Frame: 1, ProteinSeq: "M*"}
	proline := sequence.ORF{Start: 0, End: 9, Codons: 3, Frame: 1, ProteinSeq: "MP*"}

	for _, tc := range []struct {
		name      string
		records   []record.Record
		minCodons int
		want      []sets.RecordORFs
	}{
		{
			name:    "record order",
			records: []record.Record{rnaRecord("z", "AUGCCCUAA"), rnaRecord("a", "AUGUAA"), rnaRecord("m", "augcccuaa")},
			want:    []sets.RecordORFs{{"z", []sequence.ORF{proline}}, {"a", []sequence.ORF{short}}, {"m", []sequence.ORF{proline}}},
		},
		{
			name:    "equal IDs",
			records: []record.Record{rnaRecord("a", "AUGUAA"), rnaRecord("a", "AUGCCCUAA"), rnaRecord("", "AUGUAA"), rnaRecord("", "")},
			want:    []sets.RecordORFs{{"a", []sequence.ORF{short}}, {"a", []sequence.ORF{proline}}, {"", []sequence.ORF{short}}, {"", nil}},
		},
		{
			name:      "minimum and records without ORFs",
			records:   []record.Record{rnaRecord("a", "AUGUAA"), rnaRecord("b", "AUGCCCUAA"), rnaRecord("c", "CCC")},
			minCodons: 3,
			want:      []sets.RecordORFs{{"a", nil}, {"b", []sequence.ORF{proline}}, {"c", nil}},
		},
		{
			name:    "nested starts",
			records: []record.Record{rnaRecord("a", "AUGGUGAUGGUGUGA")},
			want: []sets.RecordORFs{{"a", []sequence.ORF{
				{Start: 0, End: 15, Codons: 5, Frame: 1, ProteinSeq: "MVMV*"},
				{Start: 6, End: 15, Codons: 3, Frame: 1, ProteinSeq: "MV*"},
			}}},
		},
		{name: "no records", want: []sets.RecordORFs{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sets.NewRNASet(tc.records).FindORFs(tc.minCodons, &table)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

// numberedRecord returns a record with one ORF of n+2 codons, so the ORF shows
// the record that it belongs to.
func numberedRecord(n int) record.Record {
	return rnaRecord("equal ID", "AUG"+strings.Repeat("CCC", n)+"UAA")
}

func TestFindORFsManyRecords(t *testing.T) {
	table, _ := sequence.GetCodonTable(1)
	records := make([]record.Record, 2000)
	for i := range records {
		records[i] = numberedRecord(i % 300)
	}
	results, err := sets.NewRNASet(records).FindORFs(1, &table)
	if err != nil || len(results) != len(records) {
		t.Fatalf("%d results, %v", len(results), err)
	}
	for i, result := range results {
		if len(result.ORFs) != 1 || result.ORFs[0].Codons != i%300+2 || result.ID != "equal ID" {
			t.Fatalf("result %d is of another record: %v", i, result)
		}
	}
}

func TestFindORFsErrors(t *testing.T) {
	table, _ := sequence.GetCodonTable(1)
	valid := make([]record.Record, 500)
	for i := range valid {
		valid[i] = numberedRecord(i)
	}
	with := func(changes map[int]record.Record) []record.Record {
		records := append([]record.Record(nil), valid...)
		for i, rec := range changes {
			records[i] = rec
		}
		return records
	}

	for _, tc := range []struct {
		name  string
		set   *sets.Set
		table *sequence.CodonTable
		text  string
		cause error
	}{
		{"DNA symbol", sets.NewRNASet(with(map[int]record.Record{250: rnaRecord("bad", "ATG")})), &table,
			`record 251 ("bad"): `, sequence.ErrRNAContainsT},
		{"invalid symbol", sets.NewRNASet(with(map[int]record.Record{0: rnaRecord("bad", "AU?")})), &table,
			`record 1 ("bad"): invalid RNA symbol at byte 2: '?'`, nil},
		// The result is the first invalid record, not the first record to fail.
		{"many invalid records", sets.NewRNASet(with(map[int]record.Record{
			3: rnaRecord("first", strings.Repeat("A", 1_000_000)+"T"), 4: rnaRecord("second", "?"), 5: rnaRecord("third", "?"), 499: rnaRecord("last", "?"),
		})), &table, `record 4 ("first"): `, sequence.ErrRNAContainsT},
		{"record without a sequence", sets.NewRNASet(with(map[int]record.Record{499: {ID: "bad"}})), &table,
			`record 500 ("bad"): no sequence`, nil},
		{"DNA set", sets.NewDNASet(valid), &table, "transcribe records to RNA first", nil},
		{"nil table, RNA", sets.NewRNASet(valid), nil, "", sequence.ErrNilCodonTable},
		{"nil table, no records", sets.NewRNASet(nil), nil, "", sequence.ErrNilCodonTable},
		{"nil table, DNA", sets.NewDNASet(nil), nil, "", sequence.ErrNilCodonTable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			results, err := tc.set.FindORFs(1, tc.table)
			if err == nil || results != nil || !strings.HasPrefix(err.Error(), tc.text) || tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("%d results, error %v; want %q, %v", len(results), err, tc.text, tc.cause)
			}
		})
	}
}

// TestFindORFsFirstError repeats a search in which each record is invalid. The
// error must not depend on the order in which the searches fail.
func TestFindORFsFirstError(t *testing.T) {
	table, _ := sequence.GetCodonTable(1)
	records := make([]record.Record, 16)
	for i := range records {
		records[i] = rnaRecord("bad", "?")
	}
	set := sets.NewRNASet(records)
	for i := 0; i < 10_000; i++ {
		if _, err := set.FindORFs(1, &table); err == nil || !strings.HasPrefix(err.Error(), "record 1 ") {
			t.Fatalf("search %d: error %v, want the error of record 1", i, err)
		}
	}
}

// TestFindORFsWorkerLimit observes the goroutines of a search. The old search
// started one goroutine for each record.
func TestFindORFsWorkerLimit(t *testing.T) {
	table, _ := sequence.GetCodonTable(1)
	records := make([]record.Record, 2000)
	for i := range records {
		records[i] = numberedRecord(2000)
	}
	limit := runtime.NumGoroutine() + 1 + runtime.GOMAXPROCS(0) // one goroutine for the call below

	done := make(chan error)
	go func() {
		_, err := sets.NewRNASet(records).FindORFs(1, &table)
		done <- err
	}()
	most := 0
	for {
		select {
		case err := <-done:
			if err != nil || most > limit {
				t.Fatalf("%d goroutines, want at most %d; error %v", most, limit, err)
			}
			return
		default:
			if n := runtime.NumGoroutine(); n > most {
				most = n
			}
			runtime.Gosched()
		}
	}
}

func ExampleSet_FindORFs() {
	table, err := sequence.GetCodonTable(1)
	if err != nil {
		panic(err)
	}
	set := sets.NewRNASet([]record.Record{
		{ID: "seq1", Sequence: record.NewSequence("AUGCCCUAA")},
		{ID: "seq2", Sequence: record.NewSequence("CCCCCC")},
		{ID: "seq1", Sequence: record.NewSequence("CAUGUUUGUGUAG")}, // IDs can be equal
	})
	results, err := set.FindORFs(1, &table)
	if err != nil {
		panic(err)
	}
	for i, result := range results {
		fmt.Printf("record %d, %s: %d ORFs\n", i+1, result.ID, len(result.ORFs))
		for _, orf := range result.ORFs {
			fmt.Printf("  %d to %d, frame %d: %s\n", orf.Start, orf.End, orf.Frame, orf.ProteinSeq)
		}
	}
	// Output:
	// record 1, seq1: 1 ORFs
	//   0 to 9, frame 1: MP*
	// record 2, seq2: 0 ORFs
	// record 3, seq1: 1 ORFs
	//   1 to 13, frame 2: MFV*
}
