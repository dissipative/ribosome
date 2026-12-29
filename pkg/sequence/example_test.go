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
	table, err := sequence.GetCodonTable(sequence.Standard)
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

func ExampleTranslator_AppendTranslate() {
	table, _ := sequence.GetCodonTable(sequence.Standard)
	translator, err := sequence.NewTranslator(&table)
	if err != nil {
		panic(err)
	}

	var protein []byte
	for _, rna := range []string{"AUGUUUUAA", "AUGCUYAAM"} {
		protein = translator.AppendTranslate(protein[:0], []byte(rna))
		fmt.Println(string(protein))
	}
	// Output:
	// MF*
	// MLX
}

func ExampleTranslator_AppendTranslateFrame() {
	table, _ := sequence.GetCodonTable(sequence.Standard)
	translator, err := sequence.NewTranslator(&table)
	if err != nil {
		panic(err)
	}

	dna := []byte("ATGTTTTAA")
	var protein []byte
	for _, frame := range []int{1, 2, 3, -1, -2, -3} {
		protein, err = translator.AppendTranslateFrame(protein[:0], dna, sequence.DNA, frame)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%2d %s\n", frame, protein)
	}
	// Output:
	//  1 MF*
	//  2 CF
	//  3 VL
	// -1 LKH
	// -2 *N
	// -3 KT
}

// This example prints the GC content and the longest ORF of the forward strand.
func ExampleRNASequence_FindORFs() {
	rna, err := sequence.NewRNASequence("CAUGGCCUGAAUGUUUGGCUAA")
	if err != nil {
		panic(err)
	}
	table, err := sequence.GetCodonTable(sequence.Standard)
	if err != nil {
		panic(err)
	}
	orfs, err := rna.FindORFs(1, &table)
	if err != nil {
		panic(err)
	}
	var longest sequence.ORF
	for _, orf := range orfs {
		if orf.Codons > longest.Codons {
			longest = orf
		}
	}
	fmt.Printf("GC content %.3f, %d ORFs\n", sequence.GCContent(rna), len(orfs))
	fmt.Printf("%d to %d, frame %d: %s\n", longest.Start, longest.End, longest.Frame, longest.ProteinSeq)
	// Output:
	// GC content 0.455, 2 ORFs
	// 10 to 22, frame 2: MFG*
}
