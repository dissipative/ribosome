package sets

import (
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"testing"

	"github.com/dissipative/ribosome/pkg/sequence"
)

func TestFindORFs(t *testing.T) {
	table, err := sequence.GetCodonTable(1)
	if err != nil {
		t.Fatalf("Unexpected error while getting codon table: %v", err)
	}

	tt := []struct {
		name        string
		minCodons   int
		sequences   []record.Record
		expectedLen int
		expectedErr error
	}{
		{
			name:      "TwoRecords",
			minCodons: 1,
			sequences: []record.Record{
				{
					ID:       "Seq1",
					Sequence: record.NewSequence("AUGGUGAUGGUGUGA"),
				},
				{
					ID:       "Seq2",
					Sequence: record.NewSequence("AUGCCCAUGGUGUGA"),
				},
			},
			expectedLen: 2,
		},
		{
			name:      "CatchError",
			minCodons: 5,
			sequences: []record.Record{
				{
					ID:       "Seq1",
					Sequence: record.NewSequence("AUGGUGAUGGUGUGA"),
				},
				{
					ID:       "Seq2",
					Sequence: record.NewSequence("AUGCCCATGGTGUGA"),
				},
				{
					ID:       "Seq3",
					Sequence: record.NewSequence("AUGGUGAUGGUGUGA"),
				},
				{
					ID:       "Seq4",
					Sequence: record.NewSequence("AUGGUGAUGGUGUGA"),
				},
				{
					ID:       "Seq5",
					Sequence: record.NewSequence("AUGGUGAUGGUGUGA"),
				},
			},
			expectedErr: sequence.ErrRNAContainsT,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			set := NewRNASet(tc.sequences)
			orfs, err := set.FindORFs(tc.minCodons, &table)
			if tc.expectedErr != nil && err == nil {
				t.Errorf("Expected error, but got no error")
			} else if tc.expectedErr == nil && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if tc.expectedErr == nil && len(orfs.mapped) != tc.expectedLen {
				t.Fatalf("Expected length of mapped ORFs: %d, got: %d", tc.expectedLen, len(orfs.mapped))
			}
		})
	}
}

func TestNilCodonTable(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  *Set
	}{
		{"empty RNA", NewRNASet(nil)},
		{"RNA", NewRNASet([]record.Record{{ID: "coding", Sequence: record.NewSequence("AUGUUUUAA")}})},
		{"DNA", NewDNASet(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.set.FindORFs(1, nil); err != sequence.ErrNilCodonTable {
				t.Fatal(err)
			}
		})
	}
}
