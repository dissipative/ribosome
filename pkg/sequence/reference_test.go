package sequence

import "strings"

// This file keeps the codon algorithm that preceded Translator as an
// independent reference. Do not call Translator or TranslateCodon here.

func referenceCodon(c *CodonTable, codon string) AminoAcid {
	codon = strings.ToUpper(codon)
	if c == nil || len(codon) != 3 {
		return 'X'
	}
	possibleBases := make([][]Nucleotide, len(codon))
	for i := 0; i < len(codon); i++ {
		base := Nucleotide(codon[i])
		if variants, isAmbiguous := AmbiguousNucleotidesMap[base]; isAmbiguous {
			possibleBases[i] = variants
		} else {
			possibleBases[i] = []Nucleotide{base}
		}
	}

	possibleCodons := make([]string, 0)
	referenceCombinations(possibleBases, 0, make([]Nucleotide, len(possibleBases)), &possibleCodons)

	var aa AminoAcid
	aminoAcids := map[AminoAcid]struct{}{}
	for _, codon := range possibleCodons {
		var found bool
		aa, found = c.Codons[codon]
		if !found {
			return 'X'
		}
		aminoAcids[aa] = struct{}{}
	}
	if len(aminoAcids) != 1 {
		return 'X'
	}
	return aa
}

func referenceCombinations(bases [][]Nucleotide, index int, current []Nucleotide, result *[]string) {
	if index == len(current) {
		combination := make([]Nucleotide, len(current))
		copy(combination, current)
		*result = append(*result, string(combination))
		return
	}
	for _, b := range bases[index] {
		current[index] = b
		referenceCombinations(bases, index+1, current, result)
	}
}

func referenceTranslate(r RNASequence, c *CodonTable) (ProteinSequence, error) {
	if c == nil {
		return "", ErrNilCodonTable
	}
	if len(r) < 3 {
		return "", ErrTooShortSequence
	}
	protein := make([]AminoAcid, len(r)/3)
	for i := range protein {
		protein[i] = referenceCodon(c, strings.ToUpper(string(r[3*i:3*i+3])))
	}
	return ProteinSequence(protein), nil
}

func referenceORFs(r RNASequence, minCodons int, c *CodonTable) ([]ORF, error) {
	if c == nil {
		return nil, ErrNilCodonTable
	}
	if minCodons < 1 {
		minCodons = 1
	}
	var orfs []ORF
	for frame := 0; frame < 3; frame++ {
		for i := frame; i <= len(r)-3; i += 3 {
			if _, isStart := c.StartCodons[string(r[i:i+3])]; !isStart {
				continue
			}
			for j := i + 3; j <= len(r)-3; j += 3 {
				if _, isStop := c.StopCodons[string(r[j:j+3])]; !isStop {
					continue
				}
				if codons := (j + 3 - i) / 3; codons >= minCodons {
					protein, err := referenceTranslate(r[i:j+3], c)
					if err != nil {
						return nil, err
					}
					orfs = append(orfs, ORF{Start: i, End: j + 3, Codons: codons, Frame: frame + 1, ProteinSeq: protein})
				}
				break
			}
		}
	}
	return orfs, nil
}
