package record

import (
	"reflect"
	"testing"
)

func TestNewSequence(t *testing.T) {

	tests := []struct {
		name string
		seq  string
		want *Sequence
	}{
		{
			name: "LowerCase",
			seq:  "atgca",
			want: &Sequence{
				mm:         []byte("ATGCA"),
				len:        5,
				molType:    dna,
				monomerPos: map[byte][]int{'A': {0, 4}, 'T': {1}, 'G': {2}, 'C': {3}},
				monomerNum: 4,
			},
		},
		{
			name: "SingleType",
			seq:  "aaaaa",
			want: &Sequence{
				mm:         []byte("AAAAA"),
				len:        5,
				molType:    dna,
				monomerPos: map[byte][]int{'A': {0, 1, 2, 3, 4}},
				monomerNum: 1,
			},
		},
		{
			name: "MixedCase",
			seq:  "aTGca",
			want: &Sequence{
				mm:         []byte("ATGCA"),
				len:        5,
				molType:    dna,
				monomerPos: map[byte][]int{'A': {0, 4}, 'T': {1}, 'G': {2}, 'C': {3}},
				monomerNum: 4,
			},
		},
		{
			name: "DNA_Redundant",
			seq:  "atwgcn",
			want: &Sequence{
				mm:         []byte("ATWGCN"),
				len:        6,
				molType:    dnaRebundant,
				monomerPos: map[byte][]int{'A': {0}, 'T': {1}, 'W': {2}, 'G': {3}, 'C': {4}, 'N': {5}},
				monomerNum: 6,
			},
		},
		{
			name: "RNA",
			seq:  "augc",
			want: &Sequence{
				mm:         []byte("AUGC"),
				len:        4,
				molType:    rna,
				monomerPos: map[byte][]int{'A': {0}, 'U': {1}, 'G': {2}, 'C': {3}},
				monomerNum: 4,
			},
		},
		{
			name: "RNA_Redundant",
			seq:  "akugcn",
			want: &Sequence{
				mm:         []byte("AKUGCN"),
				len:        6,
				molType:    rnaRebundant,
				monomerPos: map[byte][]int{'A': {0}, 'K': {1}, 'U': {2}, 'G': {3}, 'C': {4}, 'N': {5}},
				monomerNum: 6,
			},
		},
		{
			name: "AminoAcids",
			seq:  "ACDEFG",
			want: &Sequence{
				mm:         []byte("ACDEFG"),
				len:        6,
				molType:    aa,
				monomerPos: map[byte][]int{'A': {0}, 'C': {1}, 'D': {2}, 'E': {3}, 'F': {4}, 'G': {5}},
				monomerNum: 6,
			},
		},
		{
			name: "AminoAcids_Redundant",
			seq:  "ACDX",
			want: &Sequence{
				mm:         []byte("ACDX"),
				len:        4,
				molType:    aaRebundant,
				monomerPos: map[byte][]int{'A': {0}, 'C': {1}, 'D': {2}, 'X': {3}},
				monomerNum: 4,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewSequence(tt.seq); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewSequence() = %v, want %v", got, tt.want)
			}
		})
	}
}
