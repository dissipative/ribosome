package benchmark

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"github.com/shenwei356/bio/seqio/fastx"
)

// fastaFixture is one FASTA file that both readers parse.
type fastaFixture struct {
	Name   string
	Path   string
	Source string
}

// fastaFixtures lists the FASTA fixtures. The paths are relative to this package.
// Each file holds the first 10000 lines of a SeqKit benchmark dataset, as
// described at https://bioinf.shenwei.me/seqkit/benchmark/.
// The download URLs and checksums of the original datasets are not recorded.
var fastaFixtures = []fastaFixture{
	{Name: "datasetA-small", Path: "datasets/dataset_A_small.fas", Source: "head -n 10000 of SeqKit benchmark dataset_A.fa"},
	{Name: "datasetB-small", Path: "datasets/dataset_B_small.fas", Source: "head -n 10000 of SeqKit benchmark dataset_B.fa"},
}

// loadedFixture holds the file bytes and the reference records of a fixture.
type loadedFixture struct {
	fastaFixture
	Data    []byte
	Records []fastaRecord
	Bases   int
}

func loadFixture(f fastaFixture) (loadedFixture, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return loadedFixture{}, fmt.Errorf("fixture %s: %w", f.Name, err)
	}
	records, err := referenceParseFASTA(data)
	if err != nil {
		return loadedFixture{}, fmt.Errorf("fixture %s: %w", f.Name, err)
	}
	bases := 0
	for _, r := range records {
		bases += len(r.Seq)
	}
	return loadedFixture{fastaFixture: f, Data: data, Records: records, Bases: bases}, nil
}

// readRibosomeFile opens the file and retains every record through the Ribosome API.
// Each record holds the uppercase sequence and a molecule type.
func readRibosomeFile(path string) ([]record.Record, error) {
	return bioio.ReadFile(path, bioio.Fasta)
}

// parseRibosomeBytes parses preloaded bytes and retains every record.
func parseRibosomeBytes(data []byte) ([]record.Record, error) {
	return bioio.ReadFASTAStream(bytes.NewReader(data))
}

// retainedRecord is the retained content of one fastx record.
type retainedRecord struct {
	ID  string
	Seq []byte
}

// readFastxFile opens the file and retains every record through fastx.
// The fastx reader reuses one record value, and Close returns its buffers to a
// pool. The adapter therefore copies the full header and the sequence before
// the next Read. The sequence copy is uppercase, as in Ribosome.
func readFastxFile(path string) ([]retainedRecord, error) {
	reader, err := fastx.NewDefaultReader(path)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return retainFastx(reader)
}

// parseFastxBytes parses preloaded bytes and retains every record.
func parseFastxBytes(data []byte) ([]retainedRecord, error) {
	reader, err := fastx.NewReaderFromIO(nil, bytes.NewReader(data), "")
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return retainFastx(reader)
}

func retainFastx(reader *fastx.Reader) ([]retainedRecord, error) {
	var records []retainedRecord
	for {
		rec, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return records, nil
		}
		if err != nil {
			return nil, err
		}
		records = append(records, retainedRecord{ID: string(rec.Name), Seq: bytes.ToUpper(rec.Seq.Seq)})
	}
}

// countRibosomeFile reads every record and keeps only the record and base counts.
// The reader validates each base, because fastx also validates each base.
func countRibosomeFile(path string) (records, bases int, err error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()
	reader := bioio.NewFASTAReader(file)
	reader.SetAlphabet(bioio.DNAAlphabet)
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			return records, bases, nil
		}
		if err != nil {
			return 0, 0, err
		}
		records++
		bases += len(rec.Sequence)
	}
}

// countFastxFile reads every record and keeps only the record and base counts.
func countFastxFile(path string) (records, bases int, err error) {
	reader, err := fastx.NewDefaultReader(path)
	if err != nil {
		return 0, 0, err
	}
	defer reader.Close()
	for {
		rec, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return records, bases, nil
		}
		if err != nil {
			return 0, 0, err
		}
		records++
		bases += len(rec.Seq.Seq)
	}
}

func ribosomeRecords(records []record.Record) ([]fastaRecord, error) {
	out := make([]fastaRecord, len(records))
	for i, r := range records {
		if r.Sequence == nil {
			return nil, fmt.Errorf("record %d (%q) has a nil sequence", i, r.ID)
		}
		out[i] = fastaRecord{ID: r.ID, Seq: r.Sequence.String()}
	}
	return out, nil
}

func fastxRecords(records []retainedRecord) []fastaRecord {
	out := make([]fastaRecord, len(records))
	for i, r := range records {
		out[i] = fastaRecord{ID: r.ID, Seq: string(r.Seq)}
	}
	return out
}

// compareRecords checks the record count, the order, the full IDs, and the sequence bytes.
func compareRecords(impl, fixture string, got, want []fastaRecord) error {
	if len(got) != len(want) {
		return fmt.Errorf("%s on %s: %d records, want %d", impl, fixture, len(got), len(want))
	}
	for i := range want {
		if got[i].ID != want[i].ID {
			return fmt.Errorf("%s on %s: record %d has ID %q, want %q", impl, fixture, i, got[i].ID, want[i].ID)
		}
		if err := compareOutput(impl, fmt.Sprintf("record %d sequence", i), fixture, got[i].Seq, want[i].Seq); err != nil {
			return err
		}
	}
	return nil
}
