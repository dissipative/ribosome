package sequence

import (
	"fmt"
	"strings"
)

type CodonTable struct {
	ID          TableID
	Name        string
	Description string
	Codons      map[string]AminoAcid
	StartCodons map[string]AminoAcid
	StopCodons  map[string]AminoAcid
}

// GetCodonTable returns a copy of a table, for example GetCodonTable(Standard).
// It returns an error for an unknown ID.
func GetCodonTable(id TableID) (CodonTable, error) {
	for _, c := range codonTables {
		if id == c.ID {
			return c.Copy(), nil
		}
	}

	return CodonTable{}, fmt.Errorf("codon table no. %d not found", id)
}

func CodonTables() []CodonTable {
	tables := make([]CodonTable, len(codonTables))
	for i := range codonTables {
		tables[i] = codonTables[i].Copy()
	}
	return tables
}

func (c *CodonTable) Copy() CodonTable {
	tableCopy := *c
	tableCopy.Codons = copyCodonMap(c.Codons)
	tableCopy.StartCodons = copyCodonMap(c.StartCodons)
	tableCopy.StopCodons = copyCodonMap(c.StopCodons)
	return tableCopy
}

func copyCodonMap(source map[string]AminoAcid) map[string]AminoAcid {
	if source == nil {
		return nil
	}
	result := make(map[string]AminoAcid, len(source))
	for k, v := range source {
		result[k] = v
	}
	return result
}

func (c *CodonTable) ModifyCodonUsage(customCodons map[string]AminoAcid) error {
	if c == nil {
		return ErrNilCodonTable
	}
	for codon, aa := range customCodons {
		// Check if the codon is 3 characters long
		if len(codon) != 3 {
			return fmt.Errorf("invalid codon length for '%s': expected 3 characters", codon)
		}

		// Ensure all characters in the codon are uppercase RNA nucleotides or ambiguous symbols
		for i := 0; i < len(codon); i++ {
			ch := codon[i]
			if !isValidRNANucleotide(Nucleotide(ch)) {
				return fmt.Errorf("invalid character '%c' in codon '%s': expected uppercase RNA nucleotide or ambiguous symbol", ch, codon)
			}
		}

		// Validate the amino acid
		if !isValidAminoAcid(aa) {
			return fmt.Errorf("invalid amino acid '%c' for codon '%s'", aa, codon)
		}
	}

	if c.Codons == nil {
		c.Codons = make(map[string]AminoAcid)
	}
	// Modify the codon table
	for codon, aa := range customCodons {
		c.Codons[codon] = aa
	}

	return nil
}

func isValidRNANucleotide(base Nucleotide) bool {
	_, isAmbiguous := ambiguousNucleotidesMap[base]
	isBasic := false
	for _, b := range ambiguousNucleotidesMap['N'] {
		if b == base {
			isBasic = true
		}
	}

	return isBasic || isAmbiguous
}

func isValidAminoAcid(aa AminoAcid) bool {
	_, isAmbiguous := ambiguousAminoAcidsMap[aa]
	isBasic := false
	for _, a := range ambiguousAminoAcidsMap['X'] {
		if a == aa {
			isBasic = true
		}
	}

	return isBasic || isAmbiguous
}

func (c *CodonTable) TranslateCodon(codon string) AminoAcid {
	if c == nil {
		return Unknown
	}
	expander := codonExpander{codons: c.Codons, ambiguity: ambiguousNucleotidesMap}
	return expander.translate(codon)
}

// codonExpander translates a codon through lookups of all its expansions.
type codonExpander struct {
	codons    map[string]AminoAcid
	ambiguity map[Nucleotide][]Nucleotide
}

func (e *codonExpander) translate(codon string) AminoAcid {
	codon = strings.ToUpper(codon)
	if len(codon) != 3 {
		return Unknown
	}
	possibleBases := make([][]Nucleotide, len(codon))

	codonsCount := 1

	for i := 0; i < len(codon); i++ {
		b := codon[i]
		base := Nucleotide(b)

		variants, isAmbiguous := e.ambiguity[base]
		if isAmbiguous {
			possibleBases[i] = variants
			codonsCount = codonsCount * len(variants)
		} else {
			possibleBases[i] = []Nucleotide{base}
		}
	}

	possibleCodons := make([]string, 0)
	allCombinations(possibleBases, 0, make([]Nucleotide, len(possibleBases)), &possibleCodons)

	var aa AminoAcid
	var aminoAcids = map[AminoAcid]struct{}{}

	for _, codon := range possibleCodons {
		var found bool

		aa, found = e.codons[codon]
		if !found {
			return Unknown
		}

		aminoAcids[aa] = struct{}{}
	}
	// Amino acid is not found or ambiguous
	if len(aminoAcids) != 1 {
		return Unknown
	}

	return aa
}

func allCombinations(bases [][]Nucleotide, index int, currCombination []Nucleotide, result *[]string) {
	// If the index is equal to the length of the input,
	// it means we have processed all byte slices and built a valid combination
	if index == len(currCombination) {
		newCombination := make([]Nucleotide, len(currCombination))
		copy(newCombination, currCombination)
		*result = append(*result, string(newCombination))
		return
	}

	for _, b := range bases[index] {
		currCombination[index] = b
		allCombinations(bases, index+1, currCombination, result)
	}
}
