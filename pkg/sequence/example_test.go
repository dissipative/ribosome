package sequence_test

import (
	"fmt"
	"github.com/dissipative/ribosome/pkg/sequence"
)

func ExampleDNASequence_Transcribe() {
	dna, err := sequence.NewDNASequence("ATGTTTTAA")
	if err != nil {
		panic(err)
	}
	rna := dna.Transcribe()
	table, err := sequence.GetCodonTable(1)
	if err != nil {
		panic(err)
	}
	protein, err := rna.Translate(&table)
	if err != nil {
		panic(err)
	}
	fmt.Println(dna)
	fmt.Println(rna)
	fmt.Println(protein)
	// Output:
	// ATGTTTTAA
	// AUGUUUUAA
	// MF*
}
