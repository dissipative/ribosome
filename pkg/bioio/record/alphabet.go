package record

type Alphabet struct {
	molType MolType
	letters map[byte]struct{}
	pairs   map[byte]byte
}

var alphabets = []Alphabet{
	{
		molType: dna,
		letters: map[byte]struct{}{
			'A': {}, 'T': {}, 'G': {}, 'C': {}, '-': {},
		},
		pairs: map[byte]byte{
			'A': 'T',
			'T': 'A',
			'C': 'G',
			'G': 'C',
			'-': '-',
		},
	},
	{
		molType: dnaRebundant,
		letters: map[byte]struct{}{
			'A': {}, 'T': {}, 'G': {}, 'C': {}, 'R': {}, 'Y': {}, 'S': {}, 'W': {}, 'K': {}, 'M': {}, 'B': {}, 'D': {}, 'H': {}, 'V': {}, '-': {}, 'N': {},
		},
		pairs: map[byte]byte{
			'A': 'T',
			'T': 'A',
			'C': 'G',
			'G': 'C',
			'R': 'Y',
			'Y': 'R',
			'S': 'S',
			'W': 'W',
			'K': 'M',
			'M': 'K',
			'B': 'V',
			'D': 'H',
			'H': 'D',
			'V': 'B',
			'N': 'N',
			'-': '-',
		},
	},
	{
		molType: rna,
		letters: map[byte]struct{}{
			'A': {}, 'U': {}, 'G': {}, 'C': {}, '-': {},
		},
		pairs: map[byte]byte{
			'A': 'U',
			'U': 'A',
			'C': 'G',
			'G': 'C',
			'-': '-',
		},
	},
	{
		molType: rnaRebundant,
		letters: map[byte]struct{}{
			'A': {}, 'U': {}, 'G': {}, 'C': {}, 'R': {}, 'Y': {}, 'S': {}, 'W': {}, 'K': {}, 'M': {}, 'B': {}, 'D': {}, 'H': {}, 'V': {}, '-': {}, 'N': {},
		},
		pairs: map[byte]byte{
			'A': 'U',
			'U': 'A',
			'C': 'G',
			'G': 'C',
			'R': 'Y',
			'Y': 'R',
			'S': 'S',
			'W': 'W',
			'K': 'M',
			'M': 'K',
			'B': 'V',
			'D': 'H',
			'H': 'D',
			'V': 'B',
			'N': 'N',
			'-': '-',
		},
	},
	{
		molType: aa,
		letters: map[byte]struct{}{
			'A': {}, 'C': {}, 'D': {}, 'E': {}, 'F': {}, 'G': {}, 'H': {}, 'I': {}, 'K': {}, 'L': {}, 'M': {}, 'N': {}, 'P': {}, 'Q': {}, 'R': {}, 'S': {}, 'T': {}, 'V': {}, 'W': {}, 'Y': {}, '-': {},
		},
		pairs: nil,
	},
	{
		molType: aaRebundant,
		letters: map[byte]struct{}{
			'A': {}, 'C': {}, 'D': {}, 'E': {}, 'F': {}, 'G': {}, 'H': {}, 'I': {}, 'K': {}, 'L': {}, 'M': {}, 'N': {}, 'P': {}, 'Q': {}, 'R': {}, 'S': {}, 'T': {}, 'V': {}, 'W': {}, 'Y': {}, 'B': {}, 'Z': {}, '-': {}, 'X': {},
		},
		pairs: nil,
	},
}
