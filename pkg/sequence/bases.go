package sequence

type Nucleotide byte

type AminoAcid byte

// AmbiguousAminoAcidsMap is used for fast resolving ambiguous nucleotides to standard ones
// Reference:
// - https://www.dnabaser.com/articles/IUPAC%20ambiguity%20codes.html
// - https://iupac.qmul.ac.uk/AminoAcid/A2021.html#AA21
var AmbiguousAminoAcidsMap = map[AminoAcid][]AminoAcid{
	'B': {'N', 'D'},
	'Z': {'Q', 'E'},
	'X': {'A', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'K', 'L', 'M', 'N', 'P', 'Q', 'R', 'S', 'T', 'V', 'W', 'Y'},
}

// AmbiguousNucleotidesMap is used for fast resolving ambiguous nucleotides to standard ones.
// U is given instead of T as RNA code is used for translation.
// Reference: https://droog.gs.washington.edu/parc/images/iupac.html
var AmbiguousNucleotidesMap = map[Nucleotide][]Nucleotide{
	'R': {'A', 'G'},
	'Y': {'C', 'U'},
	'S': {'G', 'C'},
	'W': {'A', 'U'},
	'K': {'G', 'U'},
	'M': {'A', 'C'},
	'B': {'C', 'G', 'U'},
	'D': {'A', 'G', 'U'},
	'H': {'A', 'C', 'U'},
	'V': {'A', 'C', 'G'},
	'N': {'A', 'C', 'G', 'U'},
}

// todo: detect NC type when reading — DNA/DNA redundant/RNA/RNA redundant/AA/AA redundant
