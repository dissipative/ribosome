# Ribosome benchmarks

This document describes the benchmark inputs, the case boundaries, the correctness checks, the reproduction steps, and the comparison limits.
The [benchmark overview](benchmark-overview.md) compares the recorded time and allocation costs.
A result applies only to the stated case, input, source revision, and environment.

## Scope

The `benchmark` package compares Ribosome with `github.com/shenwei356/bio` v0.18.3, as pinned in `benchmark/go.mod`.
The package measures seven operation groups:

1. DNA and RNA constructors.
2. Complement.
3. Reverse complement.
4. GC content.
5. Translation under NCBI table 1.
6. FASTA file read with retention of every record.
7. FASTA parse of preloaded bytes with retention of every record.

Two more groups measure `bio` only: in-place complement operations and a FASTA read that discards records.
These groups have no Ribosome counterpart and do not support a comparison.

Complete FASTA-to-protein transformations, FASTA output, CLI runs, and peak memory are outside this package.
The file transformation task in the roadmap owns those measurements.

## Modules

The `benchmark/` directory is a nested Go module, `github.com/dissipative/ribosome/benchmark`:

- `benchmark/go.mod` declares Go 1.25.5, because `bio` v0.18.3 requires this version.
- A `replace` directive points to the repository root. The benchmarks therefore measure the library source in the same checkout.
- The root module declares Go 1.20 and does not require `bio`. A library user does not receive the benchmark dependencies.

A `go test ./...` command in the repository root does not include the nested module.
Use `go -C benchmark` for each benchmark command.

## Generated sequence inputs

`benchmark/sequences.go` defines all generated inputs in one table:

| Input | Alphabet | Length | Stream | Seed |
| --- | --- | --- | --- | --- |
| `unamb-small` | `ACGT` | 100 | 1 | 20261011 |
| `unamb-medium` | `ACGT` | 10000 | 2 | 20261012 |
| `unamb-large` | `ACGT` | 1000000 | 3 | 20261013 |
| `amb-small` | `ACGTRYWKMBDHVN` | 100 | 4 | 20261014 |
| `amb-medium` | `ACGTRYWKMBDHVN` | 10000 | 5 | 20261015 |

The generation rules are:

1. The seed of each input is the base seed `20261010` plus the stream number.
2. A local SplitMix64 generator starts from that seed. The constants are in `benchmark/sequences.go`.
3. Each DNA byte is `alphabet[next % len(alphabet)]`.
4. The RNA counterpart is the DNA input with each `T` replaced by `U`.

The generator does not use `math/rand`, so its output does not depend on the Go version.
`TestSplitMix64KnownAnswer` checks the first three outputs for seed zero against the published SplitMix64 values.
Generation occurs once at package initialization. Test and benchmark selection cannot change the content.

Each length leaves one byte after the last complete codon. Translation therefore always ignores a partial final codon.
Random coding sequences contain stop codons, but the generated inputs do not guarantee a stop codon.
The independent fixtures cover stops and partial codons explicitly.

The ambiguity alphabet contains only symbols that give equal results in both libraries for every compared operation:

- `S` is absent because `bio` `GC()` counts `S` as G or C. Ribosome counts only literal `G` and `C`.
- The gap `-` is absent because `bio` translates `---` as `-`. Ribosome returns `X`.

Every run of `benchmark/reproduce.sh` writes manifest files with the SHA-256 checksums of each DNA and RNA input.
The manifest columns for an input are `input`, name, alphabet, length, seed, generation rule, DNA SHA-256, RNA SHA-256, and a `used` flag.
All recorded runs produced these checksums:

| Input | DNA SHA-256 | RNA SHA-256 |
| --- | --- | --- |
| `unamb-small` | `67be3bedf3ed1431fffc44bc624188fe81ff9c1c6cb1a1e4dae2ddedb05b1889` | `45e63eb18afdbd327ce8d2a654f9ec686d6f7f7ca8e1ee5c1791d0b0d0bf17a8` |
| `unamb-medium` | `3cc12e4ed01ac99086a9a16fe775dc64b27efd69a2bb7be0ddc7ec9605be643a` | `354cc45f054d735ce7bed89ef79b46633428423faf1671e859a003665da4f369` |
| `unamb-large` | `6c8303f8d6e6519e10bb940716dd9eaec477be81ec7838e8b8714adce488851f` | `c37180ae156801d288895af85614f70bcebb01cb4d61592f2073748b5063881e` |
| `amb-small` | `10596525e1bcc1054d0d88023781bd65607185906c6d9a2b8400ed2ff454bb3c` | `f4c6c9c2c5a7b5105c73152c2394e38112cbc214f0fb146dad6b826cf6d11fa6` |
| `amb-medium` | `507c28b3c07077269a81c71ad6acd3d194f6300fd8b901d46feaeffd527685f2` | `e2968cc03132096f6b0a99b4265b8973c2e6dfb273084072a640bcadeb275faf` |

## FASTA fixtures

Both readers parse the same two files:

| Fixture | Path | Records | Lines | Longest sequence line | Sequence letters |
| --- | --- | --- | --- | --- | --- |
| `datasetA-small` | `benchmark/datasets/dataset_A_small.fas` | 34 | 10000 | 60 | uppercase `ACGTN` |
| `datasetB-small` | `benchmark/datasets/dataset_B_small.fas` | 1 | 10000 | 60 | `ACGTN` in both cases, soft-masked |

The files contain no CR bytes, no blank lines, and no trailing whitespace.
The reference parser rejects these structures, so a fixture change outside this subset fails the preflight.

Provenance and its limits:

- The benchmark source records that each file holds the first 10000 lines of a dataset from the SeqKit benchmark page, https://bioinf.shenwei.me/seqkit/benchmark/.
  The recorded command is `head -n 10000 <set name>.fa > <set name>_small.fas`.
- The download URL, the dataset version, and the checksum of each original dataset are not recorded. This limitation cannot be repaired from the repository.
- The headers of `datasetA-small` name Bacteroides xylanisolvens contigs with accessions `ADMP01000001` to `ADMP01000034`.
- The header of `datasetB-small` is `1 dna_sm:chromosome chromosome:GRCh38:1:1:248956422:1 REF`.
- A line-count truncation can cut the last record of a fixture. The benchmarks use each file as it is.

Each manifest records the byte count, the SHA-256 checksum, the record count, and the total sequence length of each fixture.
The manifest columns for a fixture are `fixture`, name, path, bytes, SHA-256, records, bases, source, and a `used` flag.
All recorded runs produced these values:

| Fixture | Bytes | SHA-256 | Records | Bases |
| --- | --- | --- | --- | --- |
| `datasetA-small` | 611478 | `cb67be66a6407d8fbc0af1a6a8d60bd3f43b417c45bfc94db7653c473618b539` | 34 | 597092 |
| `datasetB-small` | 609998 | `8e98e3d8c8e1d62bd0a839f20f18ac1a61c66a8a6f9d70779445dbfa0bdeb419` | 1 | 599940 |

## Case names and modes

A case name has the form `Benchmark<Operation>/impl=<library>/input=<input>/mode=<mode>`.
The Go test runner adds `-N` for a GOMAXPROCS value N above one.

| Mode | Meaning |
| --- | --- |
| `construct` | The loop validates the source and returns a sequence value. |
| `new` | The loop returns a new output. The operand does not change. |
| `inplace` | The loop changes the operand and returns it. |
| `readonly` | The loop returns a scalar. The operand does not change. |
| `retain` | The loop returns every record with its full header text and uppercase sequence. |
| `discard` | The loop keeps only record and base counts. |

## Measurement boundaries

Every case uses `b.ReportAllocs` and `b.SetBytes` with the input byte count.
The results therefore include `ns/op`, `MB/s`, `B/op`, and `allocs/op`.
The input byte count is the sequence length for sequence cases and the file size for FASTA cases.

Preparation and the preflight occur before `b.ResetTimer`. The final state check occurs after `b.StopTimer`.
The timed loop contains only the operation, an error check where the API returns an error, and a result assignment.

| Benchmark | Timed work | Work outside the timer |
| --- | --- | --- |
| `NewDNA`, `NewRNA` | Ribosome: uppercase normalization and alphabet check. Uppercase input returns without a copy. `bio`: `NewSeq` alphabet check. The result keeps the caller slice. | `bio`: the string-to-byte conversion of the source. |
| `Complement` | Ribosome: one map lookup for each byte, an output slice, and a string conversion. `bio`: `Clone` of the sequence, the quality slices, and the alphabet, then one table lookup for each byte. | Construction, validation, and the reference output. |
| `ReverseComplement` | Ribosome: `Reverse`, then `Complement`. Each step allocates a new output. `bio`: `Reverse` and `Complement`, each with a `Clone`. | Same as `Complement`. |
| `ComplementInPlace`, `ReverseComplementInPlace` | `bio` only: one in-place operation on one private operand. | Operand copy and the final state check. |
| `GCContent` | Ribosome: `GCContent` on a prepared interface value, with uppercase normalization and a rune loop. `bio`: `GC()`, which counts `g`, `c`, and `s` in both cases with `bytes.Count`. | Construction and the interface conversion. |
| `Translate` | Ribosome: `Translate`, which compiles the codon table in each call, reads one array entry for each unambiguous codon, and expands each ambiguous codon. `bio`: `Translate(1, 1, false, false, false, false)`, with the alphabet name check, the table lookup by ID, the frame check, an array lookup for each codon, and the result wrapper. | Construction, validation, and the Ribosome table retrieval. |
| `FASTAReadFile` | File open, read, parse, retention, and close in each iteration. | Reference parse of the fixture. |
| `FASTAParseBytes` | Parse and retention from a `bytes.Reader` over preloaded file bytes. | File read and reference parse. |
| `FASTADiscardOnly` | `fastx` only: file open, read, parse, and validation, with only counts kept. | Reference parse. |

### In-place cases

Ribosome has no in-place sequence API. The in-place cases measure `bio` only.
An in-place result is not equivalent to a new-output result, because no output allocation occurs.

Each in-place operation restores its operand when it runs twice. The timed loop applies the operation to one private operand without reset work.
Iteration i starts from the original input when i is even and from the reference output when i is odd.
Both states have the same length and alphabet, so the work for each byte is the same.
The loop has no per-iteration timer controls.
After the loop, the final state check compares the operand with the expected state for `b.N`.

### FASTA retention

The `retain` cases keep equivalent record content: the complete header text after `>` and the uppercase sequence bytes.
The two internal record representations are different, and their allocation costs are not identical:

- Ribosome `ReadFile` and `ReadFASTAStream` build a `record.Record` for each record.
  Each record holds an uppercase copy of the sequence, a position index for each symbol, and a molecule type.
  Ribosome trims line whitespace and does not validate sequence letters.
- `fastx` reuses one record value for each `Read` call. The adapter copies the full header with `string(rec.Name)`.
  It copies the sequence with `bytes.ToUpper`, which also matches Ribosome case normalization.
- `fastx.NewDefaultReader` and `fastx.NewReaderFromIO` take a reader from a `sync.Pool`. A new pooled reader allocates three 10 MiB buffers.
  `Close` returns the reader to the pool. Each call also allocates a 64 KiB read buffer.
- The preflight opens the first reader before the timer starts. The timed loop reuses the pooled buffers, so `B/op` does not include them.
  In a separate process, the first open allocated 31.5 MB, and each later open allocated 69 KB.
- `fastx` guesses the alphabet from the first 10,000 bases of the first record. For both fixtures, it selects `DNAredundant` and validates every record.
  Validation is parallel for a record of 65,536 bases or more. One record in `datasetA-small` and the only record in `datasetB-small` have this size.

The benchmarks do not copy Ribosome records in the measured path.

The `FASTADiscardOnly` case is an architectural measurement. It does less work than any `retain` case.
It does not support a claim that one equivalent parser is faster.

## Correctness checks

The checks do not use one library as the oracle for the other.
`benchmark/reference.go` computes the expected outputs without Ribosome or `bio`:

- Complement and reverse complement use an IUPAC pair table.
- GC content divides the count of `G` and `C` by the count of all positions.
- Translation uses the NCBI table 1 string and expands each ambiguity symbol.
  A codon gets one amino acid only if all expansions agree.
- A strict FASTA parser reads the fixtures.

Each case runs a preflight before the timer starts:

- The preflight runs the measured operation once on the measured operand.
- It compares the complete output with the reference output.
- For `bio` new-output cases, it also checks that the operand did not change.
- For GC content, it checks that the result is a fraction from 0 to 1 and equals the reference value.
- For FASTA cases, it checks the record count, the record order, the full IDs, and the sequence bytes.
- For in-place cases, it checks one application and the restored operand after a second application.

A preparation error, a constructor error, an operation error, or a mismatch stops the case with `b.Fatal`.
The loop does not compare outputs or compute checksums.
Package-level variables with the result types keep the last result of each loop.

`go -C benchmark test .` runs these tests:

- `TestCasePreflight` runs the preflight and a short unmeasured run for every case.
- `TestComplementFixtures`, `TestGCFixtures`, `TestTranslateFixtures`, and `TestConstructorFixtures` check small fixtures with literal expected results.
  The fixtures cover ordinary input, ambiguity symbols, stop codons, partial codons, GC units, and GC denominators.
- `TestDocumentedDifferences` establishes each behavior difference in the comparison limits.
- `TestFASTAAdapters` and `TestFASTAAdapterErrors` check the FASTA adapters with an inline fixture and with failure cases.
- `TestFASTAAdaptersOnEmptyInput` checks that every FASTA adapter returns no records and no error for empty input.
- `TestCompareRecordsDetectsDifferences`, `TestOutputChecksDetectDifferences`, `TestPrepareRejectsInvalidInputs`, and `TestRunCaseFailsBenchmark` establish that the checks fail on wrong output, wrong input, and phase errors.

Under the race detector, `TestCasePreflight` runs the same 80 cases with no skip.

## Comparison limits

The comparisons have these limits:

1. `bio` `GC()` counts `S`. The ambiguity inputs exclude `S`.
2. `bio` translates `---` as `-`, and Ribosome returns `X`. The ambiguity inputs exclude the gap.
3. `bio` keeps lowercase letters in complement output, and Ribosome returns uppercase letters. The generated inputs are uppercase.
4. `fastx` validates FASTA sequence letters, and Ribosome does not. Both fixtures contain only valid letters.
5. Ribosome FASTA records hold symbol position indexes and a molecule type. `fastx` records do not. The `retain` cases include this difference.
6. `bio` validates input of 65,536 bytes or more with at most `runtime.NumCPU()` goroutines. The `NewDNA` and `NewRNA` large cases and all `fastx` dataset cases use parallel validation.
7. `bio` complement operations split input of 1,000,000 bytes or more across `runtime.NumCPU()` goroutines. Only the large complement cases reach this size.
   The `-cpu` setting changes GOMAXPROCS, but not the goroutine count of limits 6 and 7.
8. The `fastx` allocation results exclude the pooled reader buffers. A program that reads one file pays this cost once.
9. The in-place and discard-only cases have no Ribosome counterpart.
10. The Ribosome translation API takes RNA. Both libraries receive the same derived RNA bytes.
11. The `Translate` cases measure one complete call. Ribosome compiles its codon table in each call, and `bio` finds a prepared table by ID.
    A Ribosome caller can compile a `Translator` once and reuse it. No case in this package measures that use.
12. All samples of a case come from one process. The spread does not show differences between processes or between binaries.

Two effects show limit 12 in the Ribosome cases:

- The `Complement` time has separate levels in different processes. In 12 short processes, the best `amb-medium` time was about 79 µs in nine processes and 94 µs in three.
  Ribosome does one map lookup for each base, and Go selects a random hash seed for each map.
  In an isolated test in one process, 13 copies of an equivalent map took 88 µs and three copies took 102 to 104 µs.
  The median for this case is 95 µs in the 22:33 UTC run of 2026-12-27 and 80 µs in the current run. The `Complement` source is the same in both runs.
- The `NewRNA` time for `amb-medium` was 85 to 87 µs in all 12 processes, and `NewDNA` took 37 to 40 µs.
  The arm64 byte search reads aligned 32-byte blocks. In the test binary, the RNA alphabet constant starts at offset 27 and crosses a block. The DNA constant starts at offset 11 and does not.
  In an isolated test, the same search took 30 µs at offset 11 and 79 µs at offset 27.
  A change to the binary can move these constants. The 2026-10-11 run showed the same step in `NewDNA` and not in `NewRNA`.

The earlier benchmark drafts used different inputs for the two libraries and different FASTA work.
Do not compare results of this package with results of those drafts.
Do not claim a speed change between two runs unless both runs use the same inputs, case boundaries, and environment.

## Reproduction

The commands need the module dependencies of both modules in the module cache.
If the default caches are not writable, set `GOCACHE`, `GOMODCACHE`, and `GOFLAGS=-mod=readonly` for each command.

Run the checks of the root module in the repository root:

```sh
go test -count=1 ./...
go test -race -count=1 ./pkg/...
go vet ./...
```

Run the checks of the benchmark module in the repository root:

```sh
go -C benchmark test -count=1 ./...
go -C benchmark test -race -count=1 ./...
go -C benchmark vet ./...
go -C benchmark test . -run '^$' -bench . -benchtime=1x -benchmem
```

Run the complete baseline procedure:

```sh
sh benchmark/reproduce.sh
```

The script uses `BENCHTIME=500ms`, `COUNT=6`, and the online logical CPU count as `CPU`.
Set these variables to change the interval, the sample count, or the GOMAXPROCS value. `COUNT` must be at least 5.
For example, this command runs eight samples of 1 second on four CPUs:

```sh
BENCHTIME=1s COUNT=8 CPU=4 sh benchmark/reproduce.sh
```

The script stops at the first failed step. It writes these files to `benchmark/results/<UTC time>/`:

| File | Content |
| --- | --- |
| `environment.txt` | Date, commit, branch, dirty state, Go version, OS, architecture, CPU model, CPU count, interval, sample count, CPU setting, the Go version of each module, and dependency versions. |
| `measured-status.txt` | Git status of the measured source paths. |
| `measured.patch` | Tracked changes in the measured source paths relative to `HEAD`. |
| `source.sha256` | SHA-256 checksums of all tracked and untracked files in the measured source paths. |
| `correctness.txt` | Verbose output of `go -C benchmark test ./...`. |
| `manifest-*.tsv` | Input and fixture manifests from separate processes and selections. |
| `input-identity.tsv` | The identity columns of the manifests. |
| `identity-check.txt` | The result of the manifest comparisons. |
| `smoke.txt` | One iteration of each case. |
| `raw.txt` | The repeated measurements. |
| `summary.md` | The sample count, median, minimum, maximum, and spread for each case. |

The measured source paths are:

- `go.mod` and `go.sum` of the root module and of the benchmark module.
- All `.go` files.
- `benchmark/datasets` and `benchmark/reproduce.sh`.

Other local files do not enter the evidence.

The script checks input identity in four separate processes:

1. A test run with no benchmarks.
2. A run of `BenchmarkTranslate` only.
3. A shuffled run of three other benchmark groups.
4. The smoke run and the measurement run.

The first eight manifest columns must be equal in every process. The `used` column shows the different selections.
A manual check uses the same flag:

```sh
go -C benchmark test -count=1 -run '^$' -bench '^BenchmarkGCContent$' -benchtime=1x . -args -manifest=/tmp/manifest-gc.tsv
```

## Recorded runs

For each recorded run, this list gives the result directory, the date, the commit, and the dirty state:

- Current run, `benchmark/results/20261227T230352Z/`: 2026-12-27, 23:03 UTC, commit `0fbccd6`, measured source dirty.
  This run compares Ribosome with `bio` v0.18.3. It is the first run with the compiled translation table.
  The measured source is the commit plus `measured.patch` and three untracked files in `source.sha256`:
  `translator.go`, `translator_test.go`, and `reference_test.go` in `pkg/sequence/`.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with `GOFLAGS=-mod=readonly`.
  All 80 cases have 6 samples. The measurement step took 361.500 seconds.
  The ns/op spread is 10 percent or less in 67 cases. The highest spread is 38.7 percent, in `NewRNA/impl=ribosome/input=unamb-large`.
  `summary.md` lists the 13 cases above 10 percent. Use the median and the range together, not the fastest sample.
  All five manifests of the run have equal identity columns. These columns also equal the columns of both historical runs.
- Historical run, `benchmark/results/20261227T223304Z/`: 2026-12-27, 22:33 UTC, commit `28f3b3e`, measured source dirty.
  This run compared Ribosome with `bio` v0.18.3 before the compiled translation table. Its Ribosome `Translate` results are not current.
  The measured source is the commit plus `measured.patch` and the untracked files `benchmark/go.mod` and `benchmark/go.sum` in `source.sha256`.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with `GOFLAGS=-mod=readonly`.
  All 80 cases have 6 samples. The measurement step took 364.790 seconds.
  The ns/op spread is 10 percent or less in 63 cases. The highest spread is 53.0 percent, in `NewRNA/impl=bio/input=amb-small`.
  `summary.md` lists the 17 cases above 10 percent. Use the median and the range together, not the fastest sample.
  All five manifests of the run have equal identity columns. These columns also equal the columns of the 2026-10-11 run.
- Historical run, `benchmark/results/20261011T001502Z/`: 2026-10-11, commit `08e245d`, measured source dirty.
  This run compared Ribosome with `bio` v0.9.0. Its results do not describe `bio` v0.18.3.
  The measured source is the commit plus `measured.patch` and the untracked files in `source.sha256`.
  The run used `go1.26.6 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with `GOFLAGS=-mod=readonly`.
  `summary.md` gives the median, the minimum, the maximum, and the spread of each case.
  All 80 cases have 6 samples. The measurement step took 433.961 seconds.
  The ns/op spread is 10 percent or less in 63 cases. The highest spread is 114.7 percent, in `Translate/impl=bio/input=amb-small`.
  `summary.md` lists the 17 cases above 10 percent. Use the median and the range together, not the fastest sample.
  All four manifests of the run have equal identity columns. `identity-check.txt` records the comparisons.

The two runs of 2026-12-27 have the same environment, inputs, case boundaries, and `bio` version. Only the Ribosome translation source changed.
Do not attribute a difference between the 2026-10-11 run and a later run to `bio` alone.
The Go version, the `bio` dependencies, and the benchmark module also changed.
