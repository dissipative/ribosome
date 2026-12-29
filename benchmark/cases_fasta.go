package benchmark

import (
	"fmt"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// FASTA cases. The file cases open, read, and close the file in every iteration.
// The bytes cases parse preloaded file bytes. All retain cases keep every
// record's full ID and uppercase sequence.

func checkRibosomeRead(fixture loadedFixture, records []record.Record, err error) error {
	if err != nil {
		return fmt.Errorf("ribosome on %s: %w", fixture.Name, err)
	}
	got, err := ribosomeRecords(records)
	if err != nil {
		return fmt.Errorf("ribosome on %s: %w", fixture.Name, err)
	}
	return compareRecords("ribosome", fixture.Name, got, fixture.Records)
}

func checkFastxRead(fixture loadedFixture, records []retainedRecord, err error) error {
	if err != nil {
		return fmt.Errorf("fastx on %s: %w", fixture.Name, err)
	}
	return compareRecords("fastx", fixture.Name, fastxRecords(records), fixture.Records)
}

func fastaReadFileCases(f fastaFixture) []opCase {
	return []opCase{
		{Op: "FASTAReadFile", Impl: "ribosome", Input: f.Name, Mode: modeRetain, prepare: func() (measuredOp, error) {
			fixture, err := loadFixture(f)
			if err != nil {
				return measuredOp{}, err
			}
			path := f.Path
			return measuredOp{
				bytes: int64(len(fixture.Data)),
				check: func() error {
					records, err := readRibosomeFile(path)
					return checkRibosomeRead(fixture, records, err)
				},
				run: func(n int) error {
					var records []record.Record
					var err error
					for i := 0; i < n; i++ {
						if records, err = readRibosomeFile(path); err != nil {
							return err
						}
					}
					sinkRecords = records
					return nil
				},
			}, nil
		}},
		{Op: "FASTAReadFile", Impl: "fastx", Input: f.Name, Mode: modeRetain, prepare: func() (measuredOp, error) {
			fixture, err := loadFixture(f)
			if err != nil {
				return measuredOp{}, err
			}
			path := f.Path
			return measuredOp{
				bytes: int64(len(fixture.Data)),
				check: func() error {
					records, err := readFastxFile(path)
					return checkFastxRead(fixture, records, err)
				},
				run: func(n int) error {
					var records []retainedRecord
					var err error
					for i := 0; i < n; i++ {
						if records, err = readFastxFile(path); err != nil {
							return err
						}
					}
					sinkRetained = records
					return nil
				},
			}, nil
		}},
	}
}

func fastaParseBytesCases(f fastaFixture) []opCase {
	return []opCase{
		{Op: "FASTAParseBytes", Impl: "ribosome", Input: f.Name, Mode: modeRetain, prepare: func() (measuredOp, error) {
			fixture, err := loadFixture(f)
			if err != nil {
				return measuredOp{}, err
			}
			data := fixture.Data
			return measuredOp{
				bytes: int64(len(data)),
				check: func() error {
					records, err := parseRibosomeBytes(data)
					return checkRibosomeRead(fixture, records, err)
				},
				run: func(n int) error {
					var records []record.Record
					var err error
					for i := 0; i < n; i++ {
						if records, err = parseRibosomeBytes(data); err != nil {
							return err
						}
					}
					sinkRecords = records
					return nil
				},
			}, nil
		}},
		{Op: "FASTAParseBytes", Impl: "fastx", Input: f.Name, Mode: modeRetain, prepare: func() (measuredOp, error) {
			fixture, err := loadFixture(f)
			if err != nil {
				return measuredOp{}, err
			}
			data := fixture.Data
			return measuredOp{
				bytes: int64(len(data)),
				check: func() error {
					records, err := parseFastxBytes(data)
					return checkFastxRead(fixture, records, err)
				},
				run: func(n int) error {
					var records []retainedRecord
					var err error
					for i := 0; i < n; i++ {
						if records, err = parseFastxBytes(data); err != nil {
							return err
						}
					}
					sinkRetained = records
					return nil
				},
			}, nil
		}},
	}
}

// fastaDiscardOnlyCases reads one record at a time and keeps only counts.
// Both readers validate each base.
func fastaDiscardOnlyCases(f fastaFixture) []opCase {
	return []opCase{
		fastaDiscardOnlyCase(f, "ribosome", countRibosomeFile),
		fastaDiscardOnlyCase(f, "fastx", countFastxFile),
	}
}

func fastaDiscardOnlyCase(f fastaFixture, impl string, count func(path string) (records, bases int, err error)) opCase {
	return opCase{Op: "FASTADiscardOnly", Impl: impl, Input: f.Name, Mode: modeDiscard, prepare: func() (measuredOp, error) {
		fixture, err := loadFixture(f)
		if err != nil {
			return measuredOp{}, err
		}
		path := f.Path
		return measuredOp{
			bytes: int64(len(fixture.Data)),
			check: func() error {
				records, bases, err := count(path)
				if err != nil {
					return fmt.Errorf("%s on %s: %w", impl, f.Name, err)
				}
				if records != len(fixture.Records) || bases != fixture.Bases {
					return fmt.Errorf("%s on %s: %d records and %d bases, want %d and %d",
						impl, f.Name, records, bases, len(fixture.Records), fixture.Bases)
				}
				return nil
			},
			run: func(n int) error {
				var records, bases int
				var err error
				for i := 0; i < n; i++ {
					if records, bases, err = count(path); err != nil {
						return err
					}
				}
				sinkCount = records + bases
				return nil
			},
		}, nil
	}}
}
