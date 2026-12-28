package sets

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/dissipative/ribosome/pkg/bioio/record"
	"github.com/dissipative/ribosome/pkg/sequence"
)

type Set struct {
	records []record.Record
	molType sequence.Molecule
}

func NewDNASet(sequences []record.Record) *Set {
	return &Set{
		records: sequences,
		molType: sequence.DNA,
	}
}

func NewRNASet(sequences []record.Record) *Set {
	return &Set{
		records: sequences,
		molType: sequence.RNA,
	}
}

// RecordORFs holds the ORFs of one record.
type RecordORFs struct {
	ID   string         // ID of the record. Records of one set can have equal IDs.
	ORFs []sequence.ORF // In the order of sequence.RNASequence.FindORFs. It is nil for a record without ORFs.
}

// FindORFs finds the ORFs of each record. Result i belongs to record i of the
// set, so the order does not depend on the IDs or on the concurrent search.
//
// The number of concurrent searches is at most runtime.GOMAXPROCS(0).
// An invalid record stops the search. FindORFs then returns no results and the
// error of the first invalid record in the set, with its number and its ID.
func (s *Set) FindORFs(minCodons int, codonTable *sequence.CodonTable) ([]RecordORFs, error) {
	return s.findORFs(minCodons, codonTable, runtime.GOMAXPROCS(0))
}

func (s *Set) findORFs(minCodons int, codonTable *sequence.CodonTable, workers int) ([]RecordORFs, error) {
	if codonTable == nil {
		return nil, sequence.ErrNilCodonTable
	}
	if s.molType == sequence.DNA {
		return nil, errors.New("transcribe records to RNA first")
	}

	// Each worker writes only the entries of its own records, so the slices
	// need no lock.
	results := make([]RecordORFs, len(s.records))
	errs := make([]error, len(s.records))
	var next atomic.Int64
	var failed atomic.Bool

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			// A worker always completes the record that it took. All records
			// before a failed record therefore have a result or an error.
			for !failed.Load() {
				i := int(next.Add(1)) - 1
				if i >= len(s.records) {
					return
				}
				orfs, err := findRecordORFs(s.records[i], minCodons, codonTable)
				if err != nil {
					errs[i] = err
					failed.Store(true)
					return
				}
				results[i] = RecordORFs{ID: s.records[i].ID, ORFs: orfs}
			}
		}()
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("record %d (%q): %w", i+1, s.records[i].ID, err)
		}
	}
	return results, nil
}

func findRecordORFs(rec record.Record, minCodons int, codonTable *sequence.CodonTable) ([]sequence.ORF, error) {
	if rec.Sequence == nil {
		return nil, errors.New("no sequence")
	}
	rna, err := sequence.NewRNASequence(rec.Sequence.String())
	if err != nil {
		return nil, err
	}
	return rna.FindORFs(minCodons, codonTable)
}
