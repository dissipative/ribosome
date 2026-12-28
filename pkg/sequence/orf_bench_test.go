package sequence

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// BenchmarkFindORFs measures input with many start codons for one stop codon,
// or without a stop codon, and a random sequence. The time for 20,000 start
// codons must be about twice the time for 10,000.
func BenchmarkFindORFs(b *testing.B) {
	table, _ := GetCodonTable(1)
	random := make([]byte, 1_000_000)
	source := rand.New(rand.NewSource(1))
	for i := range random {
		random[i] = "ACGU"[source.Intn(4)]
	}

	type benchmark struct {
		name string
		rna  RNASequence
	}
	benchmarks := []benchmark{{"random", RNASequence(random)}}
	for _, starts := range []int{10_000, 20_000} {
		rna := RNASequence(strings.Repeat("AUG", starts))
		benchmarks = append(benchmarks,
			benchmark{fmt.Sprintf("noStop/starts=%d", starts), rna},
			benchmark{fmt.Sprintf("oneStop/starts=%d", starts), rna + "UAA"},
		)
	}

	for _, bc := range benchmarks {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(bc.rna)))
			for i := 0; i < b.N; i++ {
				if _, err := bc.rna.FindORFs(1, &table); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
