package record

type Alphabet struct {
	molType MolType
	letters map[byte]struct{}
}

var alphabets = []Alphabet{
	{
		molType: dna,
		letters: map[byte]struct{}{
			'A': {}, 'T': {}, 'G': {}, 'C': {}, '-': {},
		},
	},
	{
		molType: dnaRebundant,
		letters: map[byte]struct{}{
			'A': {}, 'T': {}, 'G': {}, 'C': {}, 'R': {}, 'Y': {}, 'S': {}, 'W': {}, 'K': {}, 'M': {}, 'B': {}, 'D': {}, 'H': {}, 'V': {}, '-': {}, 'N': {},
		},
	},
	{
		molType: rna,
		letters: map[byte]struct{}{
			'A': {}, 'U': {}, 'G': {}, 'C': {}, '-': {},
		},
	},
	{
		molType: rnaRebundant,
		letters: map[byte]struct{}{
			'A': {}, 'U': {}, 'G': {}, 'C': {}, 'R': {}, 'Y': {}, 'S': {}, 'W': {}, 'K': {}, 'M': {}, 'B': {}, 'D': {}, 'H': {}, 'V': {}, '-': {}, 'N': {},
		},
	},
	{
		molType: aa,
		letters: map[byte]struct{}{
			'A': {}, 'C': {}, 'D': {}, 'E': {}, 'F': {}, 'G': {}, 'H': {}, 'I': {}, 'K': {}, 'L': {}, 'M': {}, 'N': {}, 'P': {}, 'Q': {}, 'R': {}, 'S': {}, 'T': {}, 'V': {}, 'W': {}, 'Y': {}, '-': {},
		},
	},
	{
		molType: aaRebundant,
		letters: map[byte]struct{}{
			'A': {}, 'C': {}, 'D': {}, 'E': {}, 'F': {}, 'G': {}, 'H': {}, 'I': {}, 'K': {}, 'L': {}, 'M': {}, 'N': {}, 'P': {}, 'Q': {}, 'R': {}, 'S': {}, 'T': {}, 'V': {}, 'W': {}, 'Y': {}, 'B': {}, 'Z': {}, '-': {}, 'X': {},
		},
	},
}
