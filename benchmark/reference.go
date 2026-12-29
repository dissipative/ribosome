package benchmark

import (
	"fmt"
	"strings"
)

// The reference functions compute expected benchmark outputs without
// Ribosome or bio. They accept only uppercase input from the benchmark
// alphabets and return an error for other bytes.

var referencePairs = map[byte]byte{
	'A': 'T', 'T': 'A', 'C': 'G', 'G': 'C',
	'R': 'Y', 'Y': 'R', 'K': 'M', 'M': 'K',
	'B': 'V', 'V': 'B', 'D': 'H', 'H': 'D',
	'S': 'S', 'W': 'W', 'N': 'N', '-': '-',
}

func referenceComplement(dna string) (string, error) {
	out := make([]byte, len(dna))
	for i := 0; i < len(dna); i++ {
		pair, ok := referencePairs[dna[i]]
		if !ok {
			return "", fmt.Errorf("reference complement: unsupported byte %q at %d", dna[i], i)
		}
		out[i] = pair
	}
	return string(out), nil
}

func referenceReverseComplement(dna string) (string, error) {
	complement, err := referenceComplement(dna)
	if err != nil {
		return "", err
	}
	out := make([]byte, len(complement))
	for i := range out {
		out[i] = complement[len(complement)-1-i]
	}
	return string(out), nil
}

// referenceGC divides the count of G and C by the count of all positions.
func referenceGC(dna string) float64 {
	if len(dna) == 0 {
		return 0
	}
	count := 0
	for i := 0; i < len(dna); i++ {
		if dna[i] == 'G' || dna[i] == 'C' {
			count++
		}
	}
	return float64(count) / float64(len(dna))
}

// ncbiStandardCode is NCBI genetic code table 1.
// The index is 16*first + 4*second + third, with the base order U, C, A, G.
const ncbiStandardCode = "FFLLSSSSYY**CC*WLLLLPPPPHHQQRRRRIIIMTTTTNNKKSSRRVVVVAAAADDEEGGGG"

var referenceBaseIndex = map[byte]int{'U': 0, 'C': 1, 'A': 2, 'G': 3}

var referenceExpansions = map[byte]string{
	'A': "A", 'C': "C", 'G': "G", 'U': "U",
	'R': "AG", 'Y': "CU", 'S': "CG", 'W': "AU", 'K': "GU", 'M': "AC",
	'B': "CGU", 'D': "AGU", 'H': "ACU", 'V': "ACG", 'N': "ACGU",
}

// referenceTranslate translates frame 1 under table 1.
// It keeps every stop as '*', ignores the final one or two bytes,
// and returns 'X' for a codon without exactly one amino acid.
func referenceTranslate(rna string) (string, error) {
	if len(rna) < 3 {
		return "", fmt.Errorf("reference translate: length %d is shorter than one codon", len(rna))
	}
	out := make([]byte, len(rna)/3)
	for i := range out {
		out[i] = referenceCodon(rna[3*i : 3*i+3])
	}
	return string(out), nil
}

// referenceSixFrames translates frames 1, 2, 3, -1, -2, and -3 of a DNA sequence.
// Frame -k is frame k of the complete reverse complement.
func referenceSixFrames(dna string) (proteins [6]string, err error) {
	reverse, err := referenceReverseComplement(dna)
	if err != nil {
		return proteins, err
	}
	for i, strand := range []string{dna, dna, dna, reverse, reverse, reverse} {
		rna := strings.ReplaceAll(strand[i%3:], "T", "U")
		if proteins[i], err = referenceTranslate(rna); err != nil {
			return proteins, err
		}
	}
	return proteins, nil
}

func referenceCodon(codon string) byte {
	first, second, third := referenceExpansions[codon[0]], referenceExpansions[codon[1]], referenceExpansions[codon[2]]
	if first == "" || second == "" || third == "" {
		return 'X'
	}
	var aa byte
	for i := 0; i < len(first); i++ {
		for j := 0; j < len(second); j++ {
			for k := 0; k < len(third); k++ {
				index := 16*referenceBaseIndex[first[i]] + 4*referenceBaseIndex[second[j]] + referenceBaseIndex[third[k]]
				if aa == 0 {
					aa = ncbiStandardCode[index]
				} else if aa != ncbiStandardCode[index] {
					return 'X'
				}
			}
		}
	}
	return aa
}

// fastaRecord is the content that both FASTA readers must retain:
// the complete header text after '>' and the uppercase sequence.
type fastaRecord struct {
	ID  string
	Seq string
}

// referenceParseFASTA parses the strict FASTA subset of the benchmark fixtures.
// It rejects CR bytes, blank lines, surrounding whitespace, empty headers,
// sequence text before the first header, and nonletter sequence bytes.
// A fixture change outside this subset therefore fails the preflight.
func referenceParseFASTA(data []byte) ([]fastaRecord, error) {
	lines := strings.Split(string(data), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	var records []fastaRecord
	var sequence []byte
	for i, line := range lines {
		if line == "" || strings.IndexByte(line, '\r') >= 0 || strings.TrimSpace(line) != line {
			return nil, fmt.Errorf("reference FASTA: line %d is blank or has CR or surrounding whitespace", i+1)
		}
		if line[0] == '>' {
			if len(line) == 1 {
				return nil, fmt.Errorf("reference FASTA: line %d has an empty header", i+1)
			}
			if len(records) > 0 {
				records[len(records)-1].Seq = string(sequence)
			}
			records = append(records, fastaRecord{ID: line[1:]})
			sequence = sequence[:0]
			continue
		}
		if len(records) == 0 {
			return nil, fmt.Errorf("reference FASTA: line %d has sequence text before the first header", i+1)
		}
		var err error
		if sequence, err = appendReferenceBases(sequence, line); err != nil {
			return nil, fmt.Errorf("reference FASTA: line %d has %w", i+1, err)
		}
	}
	if len(records) > 0 {
		records[len(records)-1].Seq = string(sequence)
	}
	return records, nil
}

// appendReferenceBases appends the letters of a sequence line in uppercase.
func appendReferenceBases(dst []byte, line string) ([]byte, error) {
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c < 'A' || c > 'Z' {
			return nil, fmt.Errorf("unsupported sequence byte %q", line[i])
		}
		dst = append(dst, c)
	}
	return dst, nil
}
