package sets

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio/record"
	"github.com/dissipative/ribosome/pkg/sequence"
)

// BenchmarkSetFindORFs measures 512 random records of 15,000 bases, about the
// length of a mitochondrial genome.
func BenchmarkSetFindORFs(b *testing.B) {
	const count, length = 512, 15_000
	table, err := sequence.GetCodonTable(1)
	if err != nil {
		b.Fatal(err)
	}
	source := rand.New(rand.NewSource(1))
	records := make([]record.Record, count)
	for i := range records {
		rna := make([]byte, length)
		for j := range rna {
			rna[j] = "ACGU"[source.Intn(4)]
		}
		records[i] = record.Record{ID: fmt.Sprint(i), Sequence: record.NewSequence(string(rna))}
	}
	set := NewRNASet(records)

	for _, workers := range []int{1, 2, 4, 8} {
		b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(count * length)
			for i := 0; i < b.N; i++ {
				if _, err := set.findORFs(1, &table, workers); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
