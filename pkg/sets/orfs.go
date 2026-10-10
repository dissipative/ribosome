package sets

import (
	"context"
	"errors"
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"sync"

	"github.com/dissipative/ribosome/pkg/sequence"
)

const (
	DNA = iota
	RNA
)

type Set struct {
	records []record.Record
	molType int
}

func NewDNASet(sequences []record.Record) *Set {
	return &Set{
		records: sequences,
		molType: DNA,
	}
}

func NewRNASet(sequences []record.Record) *Set {
	return &Set{
		records: sequences,
		molType: RNA,
	}
}

type ORFs struct {
	sync.Mutex
	mapped map[string][]sequence.ORF // record ID -> []ORF
}

func (s *Set) FindORFs(minCodons int, codonTable *sequence.CodonTable) (*ORFs, error) {
	if codonTable == nil {
		return nil, sequence.ErrNilCodonTable
	}
	if s.molType == DNA {
		return nil, errors.New("transcribe records to RNA first")
	}

	var orfs ORFs
	orfs.mapped = make(map[string][]sequence.ORF)

	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	var wg sync.WaitGroup
	wg.Add(len(s.records))

	for _, rec := range s.records {
		go func(rec record.Record) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				return // if context is done, return immediately
			default:
				rna, err := sequence.NewRNASequence(rec.Sequence.String())
				if err != nil {
					cancel(err)
					return
				}

				orfs.Lock()
				orfs.mapped[rec.ID], err = rna.FindORFs(minCodons, codonTable)
				orfs.Unlock()

				if err != nil {
					cancel(err)
				}
			}
		}(rec)
	}

	wg.Wait()

	if ctx.Err() != nil {
		return nil, context.Cause(ctx)
	}

	return &orfs, nil
}
