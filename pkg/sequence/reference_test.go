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

// referenceORFs is the scan of FindORFs before the linear scan. It reads the
// codons from each start to the next stop, so its time can be quadratic.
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

// The functions below keep the strand, GC, and constructor algorithms that
// preceded the byte tables. Do not call the tables or the frame code here.

var referenceComplementMap = map[byte]byte{
	'A': 'T', 'a': 'T',
	'T': 'A', 't': 'A',
	'C': 'G', 'c': 'G',
	'G': 'C', 'g': 'C',
	'R': 'Y', 'r': 'Y',
	'Y': 'R', 'y': 'R',
	'S': 'S', 's': 'S',
	'W': 'W', 'w': 'W',
	'K': 'M', 'k': 'M',
	'M': 'K', 'm': 'K',
	'B': 'V', 'b': 'V',
	'D': 'H', 'd': 'H',
	'H': 'D', 'h': 'D',
	'V': 'B', 'v': 'B',
	'N': 'N', 'n': 'N',
	'-': '-',
}

func referenceComplement(dna string) string {
	out := make([]byte, len(dna))
	for i := range out {
		if pair, ok := referenceComplementMap[dna[i]]; ok {
			out[i] = pair
		} else {
			out[i] = '-'
		}
	}
	return string(out)
}

func referenceReverseComplement(dna string) string {
	complement := referenceComplement(dna)
	out := make([]byte, len(complement))
	for i := range out {
		out[i] = complement[len(out)-1-i]
	}
	return string(out)
}

// referenceTranscribe applies the contract to each byte. It does not decode
// characters, as the scan before the byte tables did.
func referenceTranscribe(dna string) string {
	rna := make([]byte, len(dna))
	for i := range rna {
		switch b := dna[i]; {
		case b == 'T' || b == 't':
			rna[i] = 'U'
		case strings.IndexByte("ACGRYSWKMBDHVN-", b) >= 0:
			rna[i] = b
		case strings.IndexByte("acgryswkmbdhvn", b) >= 0:
			rna[i] = b - 'a' + 'A'
		default:
			rna[i] = '-'
		}
	}
	return string(rna)
}

func referenceGC(s string) int {
	count := 0
	for _, nucleotide := range strings.ToUpper(s) {
		if nucleotide == 'G' || nucleotide == 'C' {
			count++
		}
	}
	return count
}

// referenceNormalize returns the uppercase input and -1, or the position of the
// first byte outside the alphabet. It does not convert non-ASCII bytes.
func referenceNormalize(input, alphabet string) (string, int) {
	out := make([]byte, len(input))
	for i := range out {
		out[i] = input[i]
		if out[i] >= 'a' && out[i] <= 'z' {
			out[i] -= 'a' - 'A'
		}
		if strings.IndexByte(alphabet, out[i]) < 0 {
			return "", i
		}
	}
	return string(out), -1
}

// referenceFrame translates one frame through a complete reverse complement, a
// slice, and referenceTranslate.
func referenceFrame(src string, molecule Molecule, frame int, c *CodonTable) string {
	toRNA := func(s string) string { return strings.ReplaceAll(s, "T", "U") }
	offset := frame - 1
	switch {
	case frame < 0 && molecule == RNA:
		dna := strings.NewReplacer("T", "?", "t", "?", "U", "T", "u", "t").Replace(src)
		src, offset = toRNA(referenceReverseComplement(dna)), -frame-1
	case frame < 0:
		src, offset = toRNA(referenceReverseComplement(src)), -frame-1
	case molecule == DNA:
		// Two complements restore each known symbol and turn other bytes into gaps.
		src = toRNA(referenceComplement(referenceComplement(src)))
	}
	if len(src) < offset {
		return ""
	}
	protein, err := referenceTranslate(RNASequence(src[offset:]), c)
	if err != nil {
		return "" // no complete codon
	}
	return string(protein)
}
