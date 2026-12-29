package record_test

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// This example translates the CDS of a small record. The gene has an intron, and
// table 5 is the invertebrate mitochondrial code. In this code, ATT is a start codon
// and TGA gives W.
func ExampleRecord_TranslateCDS() {
	const input = `LOCUS       AB1                       20 bp    DNA     linear   INV 22-SEP-2009
FEATURES             Location/Qualifiers
     gene            3..20
                     /gene="COI"
     CDS             join(3..7,14..20)
                     /gene="COI"
                     /transl_table=5
ORIGIN
        1 ccatttggta agtaatataa
//
`
	r, err := bioio.NewGenbankReader(strings.NewReader(input)).Read()
	if err != nil {
		panic(err)
	}
	for _, feature := range r.Metadata.Features {
		if feature.Key != "CDS" {
			continue
		}
		protein, err := r.TranslateCDS(feature)
		if errors.Is(err, record.ErrInvalidCDS) {
			fmt.Println(err) // For example, a part of the gene is in another record.
			continue
		}
		bases, _ := r.Extract(feature.Location)
		gene, _ := feature.Value("gene")
		fmt.Println(gene, bases, protein)
	}
	// Output:
	// COI ATTTGAATATAA MWM
}
