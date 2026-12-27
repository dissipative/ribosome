package sequence

import "strings"

type NucleotideSequence interface {
	String() string
	Length() int
}

// GCContent returns the fraction of G and C, in both cases, in all positions.
// The length of seq is the denominator. An empty sequence returns zero.
func GCContent(seq NucleotideSequence) float64 {
	if seq.Length() == 0 {
		return 0.0
	}

	return float64(countGC(seq.String())) / float64(seq.Length())
}

// countGC returns the number of G and C bytes in both cases.
func countGC(s string) int {
	if len(s) >= 128 {
		// Four counts with vector instructions take less time than one loop.
		return strings.Count(s, "G") + strings.Count(s, "C") + strings.Count(s, "g") + strings.Count(s, "c")
	}
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i]&^0x24 == 'C' { // C, G, c, and g differ only in these two bits
			count++
		}
	}
	return count
}
