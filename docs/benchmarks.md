# Ribosome benchmarks

This document describes the benchmark inputs, the case boundaries, the correctness checks, the reproduction steps, and the comparison limits.
The [benchmark overview](benchmark-overview.md) compares the recorded time and allocation costs.
A result applies only to the stated case, input, source revision, and environment.

## Scope

The `benchmark` package compares Ribosome with `github.com/shenwei356/bio` v0.18.3, as pinned in `benchmark/go.mod`.
The package measures nine operation groups:

1. DNA and RNA constructors.
2. Complement.
3. Reverse complement.
4. GC content.
5. Translation under NCBI table 1.
6. Translation of all six frames of DNA under NCBI table 1.
7. FASTA file read with retention of every record.
8. FASTA parse of preloaded bytes with retention of every record.
9. FASTA file read of one record at a time, with validation and without retention.

Two more groups measure `bio` only: in-place complement and in-place reverse complement.
These groups have no Ribosome counterpart and do not support a comparison.

FASTA output, complete commands, and peak memory are outside this package.
A separate script compares the complete command `ribo translate` with SeqKit. See [Command comparison with SeqKit](#command-comparison-with-seqkit).
Another script compares complete processes with tools in C, Rust, and Python. See [Comparison with tools in other languages](#comparison-with-tools-in-other-languages).

## Modules

The `benchmark/` directory is a nested Go module, `github.com/dissipative/ribosome/benchmark`:

- Both modules declare Go 1.27.0. `bio` v0.18.3 requires Go 1.25.5 or later.
  The recorded runs up to `20261228T135325Z` measured the root module with the declaration `go 1.20`. `environment.txt` gives the declared versions of each run since 2026-12-27.
- A `replace` directive points to the repository root. The benchmarks therefore measure the library source in the same checkout.
- The root module does not require `bio`. A library user does not receive the benchmark dependencies.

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

One operation needs a different `bio` call for ambiguous input. See [Six frames](#six-frames).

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
| `NewDNA`, `NewRNA` | Ribosome: one table lookup for each byte, in one goroutine. Uppercase input returns without a copy. `bio`: `NewSeq` alphabet check. The result keeps the caller slice. | `bio`: the string-to-byte conversion of the source. |
| `Complement` | Ribosome: one table lookup for each byte, a copy through a 512-byte buffer, and one output string, in one goroutine. `bio`: `Clone` of the sequence, the quality slices, and the alphabet, then one table lookup for each byte. | Construction, validation, and the reference output. |
| `ReverseComplement` | Ribosome: the work of `Complement` in one pass from the last byte. `bio`: `Reverse` and `Complement`, each with a `Clone`. | Same as `Complement`. |
| `ComplementInPlace`, `ReverseComplementInPlace` | `bio` only: one in-place operation on one private operand. | Operand copy and the final state check. |
| `GCContent` | Ribosome: `GCContent` on a prepared interface value. It counts `G`, `C`, `g`, and `c` with `strings.Count` from 128 bytes, and in a byte loop below that size. `bio`: `GC()`, which counts `g`, `c`, and `s` in both cases with `bytes.Count`. | Construction and the interface conversion. |
| `Translate` | Ribosome: `Translate`, which compiles the codon table in each call, reads one array entry for each unambiguous codon, and expands each ambiguous codon. `bio`: `Translate(1, 1, false, false, false, false)`, with the alphabet name check, the table lookup by ID, the frame check, an array lookup for each codon, and the result wrapper. | Construction, validation, and the Ribosome table retrieval. |
| `TranslateSixFrames` | Ribosome: six `AppendTranslateFrame` calls on DNA bytes with a prepared `Translator` and a nil `dst`. `bio`: six `Translate` calls with the settings of the `Translate` case. For ambiguous input, `bio` also makes one `RevCom`. | Construction, the string-to-byte conversion, and the compile step of the `Translator`. `bio` compiles its tables at package initialization. |
| `FASTAReadFile` | File open, read, parse, retention, and close in each iteration. | Reference parse of the fixture. |
| `FASTAParseBytes` | Parse and retention from a `bytes.Reader` over preloaded file bytes. | File read and reference parse. |
| `FASTADiscardOnly` | File open, read, parse, validation of each base, and close in each iteration, with only counts kept. | Reference parse. |

### Six frames

Each operation returns six new proteins, in the order 1, 2, 3, -1, -2, -3. The input byte count is the DNA length, not six times this length.
Both libraries define frame `-k` as frame `k` of the reverse complement.

`bio` reads the reverse codons through the pair table of its unambiguous DNA alphabet and ignores the lookup error.
Ambiguity symbols and `U` therefore keep their value in frames -1, -2, and -3:

- DNA `RAA` has the reverse complement `TTY`, which is `F`. `bio` reads `TTR` and returns `L`.
- RNA `UUU` has the reverse complement `AAA`, which is `K`. `bio` reads `UUU` and returns `F`.

The cases use DNA for both libraries. For the ambiguity inputs, the `bio` adapter calls `RevCom` once and translates frames 1, 2, and 3 of the result.
This path gives the correct proteins. For the `ACGT` inputs, the adapter uses the `bio` reverse frames directly.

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
  Each record holds an uppercase copy of the sequence and a molecule type. The cost of the molecule type is one table lookup for each base.
  Ribosome trims line whitespace, searches each complete record once for ASCII whitespace and digits, and does not validate sequence letters in these cases.
- Each Ribosome call allocates its own 64 KiB input buffer and one sequence buffer that doubles its capacity up to the longest record.
  `B/op` includes both buffers. For `datasetB-small`, the sequence buffer is the largest part of `B/op`.
- `fastx` reuses one record value for each `Read` call. The adapter copies the full header with `string(rec.Name)`.
  It copies the sequence with `bytes.ToUpper`, which also matches Ribosome case normalization.
- `fastx.NewDefaultReader` and `fastx.NewReaderFromIO` take a reader from a `sync.Pool`. A new pooled reader allocates three 10 MiB buffers.
  `Close` returns the reader to the pool. Each call also allocates a 64 KiB read buffer.
- The preflight opens the first reader before the timer starts. The timed loop reuses the pooled buffers, so `B/op` does not include them.
  In a separate process, the first open allocated 31.5 MB, and each later open allocated 69 KB.
- `fastx` guesses the alphabet from the first 10,000 bases of the first record. For both fixtures, it selects `DNAredundant` and validates every record.
  Validation is parallel for a record of 65,536 bases or more. One record in `datasetA-small` and the only record in `datasetB-small` have this size.

The benchmarks do not copy Ribosome records in the measured path.

### FASTA read of one record at a time

The `FASTADiscardOnly` cases read one record at a time and keep only the record count and the base count.
They do less work than any `retain` case. Do not compare the two modes.
Both readers validate each base in these cases, but their work is not identical:

- Ribosome uses a `FASTAReader` with `DNAAlphabet`. It validates in one goroutine and allocates its buffers in each iteration.
  A valid line needs no separate search for whitespace and digits.
- `fastx` guesses the alphabet and validates a record of 65,536 bases or more in parallel. Its large buffers come from the pool.
- `fastx` also parses the record ID with each `Read` call. In Ribosome, the caller parses the ID on request, and the case does not request it.

## Correctness checks

The checks do not use one library as the oracle for the other.
`benchmark/reference.go` computes the expected outputs without Ribosome or `bio`:

- Complement and reverse complement use an IUPAC pair table.
- GC content divides the count of `G` and `C` by the count of all positions.
- Translation uses the NCBI table 1 string and expands each ambiguity symbol.
  A codon gets one amino acid only if all expansions agree.
- Six-frame translation makes a complete reverse complement, slices both strands, replaces `T` with `U`, and translates each slice.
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
- `TestComplementFixtures`, `TestGCFixtures`, `TestTranslateFixtures`, `TestSixFrameFixtures`, and `TestConstructorFixtures` check small fixtures with literal expected results.
  The fixtures cover ordinary input, ambiguity symbols, stop codons, partial codons, GC units, and GC denominators.
- `TestDocumentedDifferences` establishes each behavior difference in the comparison limits.
- `TestFASTAAdapters` and `TestFASTAAdapterErrors` check the FASTA adapters with an inline fixture and with failure cases.
- `TestFASTAAdaptersOnEmptyInput` checks that every FASTA adapter returns no records and no error for empty input.
- `TestFASTAReaderOnFixtures` reads both fixtures one record at a time and compares each record with the reference parser.
  It also writes the records with 60 bases in each line. The output must be equal to the fixture file, byte for byte.
- `TestCompareRecordsDetectsDifferences`, `TestOutputChecksDetectDifferences`, `TestPrepareRejectsInvalidInputs`, and `TestRunCaseFailsBenchmark` establish that the checks fail on wrong output, wrong input, and phase errors.

Under the race detector, `TestCasePreflight` runs the same 92 cases with no skip.

## Comparison limits

The comparisons have these limits:

1. `bio` `GC()` counts `S`. The ambiguity inputs exclude `S`.
2. `bio` translates `---` as `-`, and Ribosome returns `X`. The ambiguity inputs exclude the gap.
3. `bio` keeps lowercase letters in complement output, and Ribosome returns uppercase letters. The generated inputs are uppercase.
4. In the `retain` cases, `fastx` validates FASTA sequence letters, and Ribosome does not. In the `discard` cases, both validate. Both fixtures contain only valid letters.
5. Ribosome FASTA records hold a molecule type. `fastx` records do not. The `retain` cases include this difference.
6. `bio` validates input of 65,536 bytes or more with at most `runtime.NumCPU()` goroutines. The `NewDNA` and `NewRNA` large cases and all `fastx` dataset cases use parallel validation.
7. `bio` complement operations split input of 1,000,000 bytes or more across `runtime.NumCPU()` goroutines. Only the large complement cases reach this size.
   The `-cpu` setting changes GOMAXPROCS, but not the goroutine count of limits 6 and 7.
8. The `fastx` allocation results exclude the pooled reader buffers of about 31 MB. A program that reads one file pays this cost once. Ribosome has no buffer pool.
9. The in-place cases have no Ribosome counterpart.
10. The `Translate` cases use the derived RNA bytes for both libraries. The `TranslateSixFrames` cases use the DNA bytes.
11. The `Translate` cases measure one complete call. Ribosome compiles its codon table in each call, and `bio` finds a prepared table by ID.
    The `TranslateSixFrames` cases use a prepared table in both libraries. A caller that compiles a new `Translator` for each sequence adds about 0.7 µs.
12. The `bio` reverse frames are not correct for ambiguity symbols and `U`. The ambiguity cases of `TranslateSixFrames` use `RevCom` instead.
13. All samples of a case come from one process. The spread does not show differences between processes or between binaries.
14. Ribosome removes ASCII whitespace and digits inside sequence lines, and `fastx` keeps them. For `1 ACGT ACGT 60`, `fastx` returns the complete text without an error.
    The fixtures contain no such line.

Two effects show limit 13 in the recorded runs:

- The `Translate` time for `amb-medium` in Ribosome depends on the position of the code in the binary.
  It was 27.7, 34.6, 33.6, 34.1, 34.5, 29.6, and 31.7 µs in the last seven runs, and the translation loop is the same in all of them.
  An earlier check used 12 alternating processes. The binary without the byte tables took 32.0 µs, and a binary with the byte tables took 36.4 µs.
  A third binary had the old source text of the translation loop at the new code addresses. It took 36.8 µs.
- The `NewDNA` and `NewRNA` times of `bio` at 10,000 bases are 4.7 µs in the last two runs. They were 6.2 to 6.5 µs in the four runs before, and 4.8 to 4.9 µs in the run before them.
  The `bio` source is the same. In six alternating processes, two other binaries took 4.7 to 4.8 µs.
  The current run therefore shows the faster `bio` level. The ratio to Ribosome is 2.0× at this level and 2.7× at the slower level.

Do not read a difference of this size in these cases as a change of the algorithm.

The historical runs show two more effects of limit 13. The byte tables removed both causes:

- `Complement` did one map lookup for each base, and Go selects a random hash seed for each map. The time had separate levels in different processes, such as 79 and 94 µs for `amb-medium`.
- The constructors searched an alphabet constant for each byte. The `NewRNA` time for `amb-medium` was 85 to 87 µs, and `NewDNA` took 37 to 40 µs.
  The difference came from the memory position of the constant. A change to the binary moved these constants.

The earlier benchmark drafts used different inputs for the two libraries and different FASTA work.
Do not compare results of this package with results of those drafts.
Do not claim a speed change between two runs unless both runs use the same inputs, case boundaries, and environment.

## Reproduction

The commands need the module dependencies of both modules in the module cache.
If the default caches are not writable, set `GOCACHE`, `GOMODCACHE`, and `GOFLAGS=-mod=readonly` for each command.

Run all checks of both modules in the repository root:

```sh
make check
```

`make help` lists each check. `make docker-check` runs the same checks in the official Go image.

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

The [overview](benchmark-overview.md) and the README show two charts from these results. This command draws them again from the newest run of each script:

```sh
make charts
```

`go -C benchmark run ./cmd/charts -library results/<run> -command results/<run>` selects other runs.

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

## Command comparison with SeqKit

`benchmark/compare-seqkit.sh` compares `ribo translate` with `seqkit translate` as complete processes.
The script needs the path of a SeqKit binary. It does not download one:

```sh
sh benchmark/compare-seqkit.sh /path/to/seqkit
```

The recorded run used this binary:

| Property | Value |
| --- | --- |
| Source | `https://github.com/shenwei356/seqkit/releases/download/v2.14.0/seqkit_darwin_arm64.tar.gz` |
| Archive | 8,414,596 bytes, SHA-256 `7b3a6a7c9be07a06c5b308d1aad769c09762b36b387690eed8b91b00d01503b7` |
| Binary | SHA-256 `4939e4d15cca77bdfff5d1904447b7721ce93d2026462e7d302de95e6f664537`, built with Go 1.27.0 and `bio` v0.15.2 |

The script builds the Ribosome command from the checkout. The program `benchmark/cmd/seqkitcompare` then does these steps:

1. It generates seven FASTA files in a temporary directory with SplitMix64. The base seed is `20261228`, and each file adds its stream number.
   `inputs.tsv` records the alphabet, the record count, the seed, the generation rule, and the checksum of each file.
2. It runs both commands for each file, with one frame and with six frames, and compares the complete output files. A difference stops the script.
3. It measures five samples for each case. Ribosome runs first in odd samples, and SeqKit runs first in even samples.
   It compares the checksum of each timed output with the checksum of step 2, outside the timer.

| Setting | Ribosome | SeqKit |
| --- | --- | --- |
| Table | `--transl-table=1` | `--transl-table=1` |
| Frames | `--frame=1` or `--frame=6` | `--frame=1` or `--frame=6` |
| Frame suffix | `--append-frame` | `--append-frame` |
| Line width | `--line-width=60` | `--line-width=60` |
| Unknown codon | Always `X` | `--allow-unknown-codon` |
| Output | `--out-file`, a new file | `--out-file`, a new file |
| One thread | `GOMAXPROCS=1` | `GOMAXPROCS=1` and `--threads=1` |
| SeqKit default threads | One thread, the default | `--threads=4` |

The wall time starts before the process start and stops after the process end. The peak memory is the maximum resident set size that the operating system reports for the process.
For one file, `/usr/bin/time -l` reported the same level of peak memory: 12.1 MB for Ribosome and 57.2 MB for SeqKit.
The input files are in the file cache. The script does not measure disk speed.

The commands do different work in one point. Ribosome validates each base of each record. SeqKit selects the alphabet from the first 10,000 bases of the first record.
With `--allow-unknown-codon`, it then gives `X` for a codon with an invalid symbol and returns no error.

### Different output of the commands

The timed inputs give equal output. The commands differ for the input in this table. The run records each example in `differences.txt`.

| Input | Ribosome | SeqKit v2.14.0 | Reason |
| --- | --- | --- | --- |
| Ambiguity symbols in frames -1, -2, and -3: `RAA`, frame -1 | `F` | `L` | `bio` does not complement ambiguity symbols. The reverse complement is `TTY`, which is `F`. |
| RNA in frames -1, -2, and -3: `UUU`, frame -1 | `K` | `F` | `bio` does not complement `U`. The reverse complement is `AAA`. |
| The codon `---` | `X` | `-` | Different rules. |
| A record with less than three bases | An empty protein | An error | Different rules. SeqKit writes an empty protein only for a frame without a complete codon in a longer record. |
| `T` and `U` in one record after the first record | An error | Equal bases | Different rules. |
| Symbols outside the alphabet after the first record | An error | `X` | Different validation. |
| Numbered sequence lines after the first record | The numbers are removed. | The numbers stay and give `X`. | Different rules. |
| `--append-frame` for a header without a description | `>a_frame=1` | `>a_frame=1` and a space | Different header text. |

A check outside the script used 500 random records of 3 to 900 bases and each of the 24 genetic code tables that both commands support.
The output was equal for six frames of `ACGT` and for frames 1, 2, and 3 with ambiguity symbols.
Frames -1, -2, and -3 with ambiguity symbols were different for the reason in the table.
For these frames, the output of `seqkit seq --reverse --complement` and then frames 1, 2, and 3 was equal to the Ribosome output, with table 5.
Ribosome also supports the tables 15, 32, and 33, and SeqKit v2.14.0 rejects them.

### Recorded command runs

Current run, `benchmark/results/seqkit-20261228T172253Z/`: 2026-12-28, 17:22 UTC, commit `0cd1239`, measured source not dirty.
The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
All 18 cases have 5 samples for each command. The time spread is 10 percent or less in 32 of the 36 sample sets.
The highest spread is 38 percent, in the Ribosome samples of `only-n` with one frame, which are between 20 and 28 ms.

Historical run, `benchmark/results/seqkit-20261228T165833Z/`: 2026-12-28, 16:58 UTC, commit `4999878`, measured source not dirty.
It was the first run with the command name `ribo`.
The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
All 18 cases have 5 samples for each command. The time spread is 10 percent or less in 35 of the 36 sample sets.
The highest spread is 27 percent, in the Ribosome samples of `only-n` with six frames, which are between 78 and 99 ms.

Historical run, `benchmark/results/seqkit-20261228T163300Z/`: 2026-12-28, 16:33 UTC, commit `ed99d9a`, measured source not dirty.
The command had the name `ribosome` in this run and in all older runs, and its source was in `cmd/ribosome/`. Only the name and the option `--version` changed after it.
The time ratios of both runs differ by 5 percent or less.

Historical run, `benchmark/results/seqkit-20261228T091724Z/`: 2026-12-28, 09:17 UTC, commit `efa75bd`, measured source dirty.
It came before the faster search for whitespace and digits in the FASTA writer. Its Ribosome times are not current.
The measured source is the commit plus `measured.patch` and the untracked files in `source.sha256`: the new command and its tests, `benchmark/cmd/seqkitcompare`, and the script.
The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
All 18 cases have 5 samples for each command. The time spread is 10 percent or less in 34 of the 36 sample sets.
The highest spread is 26 percent, in the Ribosome samples of `long-small` with one frame, which are between 15 and 19 ms.

Each run has these files:

| File | Content |
| --- | --- |
| `environment.txt` | Date, commit, dirty state, CPU, load, and the version, Go version, and checksum of both binaries. |
| `inputs.tsv`, `outputs.tsv` | Checksums of the inputs, and of the outputs of both commands. |
| `differences.txt` | Both outputs for each input of the table above. |
| `raw.tsv`, `summary.md` | All samples, and the medians with minimum and maximum. |
| `measured-status.txt`, `measured.patch`, `source.sha256` | The identity of the measured source. |

## Comparison with tools in other languages

`benchmark/compare-tools.sh` compares Ribosome with tools in C, Rust, and Python as complete processes, and repeats the SeqKit cases in the same environment.
One command builds the image and runs all cases. It needs only Docker and Git, on a machine with an arm64 processor:

```sh
sh benchmark/compare-tools.sh
```

The workflow `.github/workflows/benchmark.yml` runs the same script on a GitHub-hosted runner. It starts only by hand and stores the result directory as an artifact:

```sh
gh workflow run benchmark.yml -f count=10
```

All tools run in one Linux container without a network. Do not compare these times with the macOS results of the other scripts.
[`benchmark/tools/Dockerfile`](../benchmark/tools/Dockerfile) pins each version. A fixed SHA-256 checksum protects each downloaded file, `Cargo.lock` protects the crates, and the archive signature protects the Debian packages.

| Tool | Version and build | Language | Source | Download |
| --- | --- | --- | --- | ---: |
| Base image | `golang:1.27.5`, Debian 13, with a fixed digest | | Docker Hub | |
| Ribosome | This checkout, built with Go 1.27.5 and two Go modules | Go | `proxy.golang.org` | 1.9 MB |
| SeqKit | 2.14.0, the release binary for linux/arm64 | Go | GitHub release | 8.2 MB |
| EMBOSS `transeq`, `revseq` | 6.6.0+dfsg-15+b1, the Debian package with 40 dependencies | C | `snapshot.debian.org`, 2026-12-18 | 87 MB |
| Easel `esl-translate` | 0.49 from HMMER 3.4, built with GCC 14.2 and `-O3` | C | `eddylab.org` | 19.7 MB |
| Biopython | 1.89, with numpy 2.5.5 and Python 3.13.5 | Python and C | PyPI | 18.5 MB |
| `needletail`, `seq_io` | 0.7.4 and 0.3.4, with 12 dependencies, built with Rust 1.100.1 | Rust | crates.io, Docker Hub | 291 MB |
| orfipy | 0.0.4, with pyfastx 2.3.1 and pyahocorasick 2.3.1, built with Cython 3.3.2 | Python, Cython, and C | PyPI, GitHub, `sqlite.org`, Debian | 27 MB |
| OrfM | 2.1.1, the release binary for linux/arm64 | Rust | GitHub release | 0.7 MB |

These libraries have no command for the compared work, so small programs call them:

| Program | Library | Work |
| --- | --- | --- |
| `benchmark/cmd/revcomp` | Ribosome | Reverse complement of each record. |
| `benchmark/cmd/fastaread` | Ribosome `FASTAReader` | FASTA read of one record at a time. |
| `benchmark/cmd/orfs` | Ribosome `Set.FindORFs` | ORF search with the output format of orfipy. |
| `benchmark/tools/biopython_fasta.py` | Biopython | Translation and reverse complement. |
| `benchmark/tools/fastaread-rust` | `needletail`, `seq_io` | FASTA read of one record at a time. |

The Biopython script uses `SimpleFastaParser` and the functions of `Bio.Seq` for strings, because they do less work than `SeqRecord` objects.
The Rust program uses `opt-level = 3`, link-time optimization, one codegen unit, and `panic = "abort"`. `needletail` has no support for compressed files in this build.

### Procedure

The program `benchmark/cmd/toolcompare` runs in the container and does these steps:

1. It generates the seven inputs of the SeqKit comparison with the same seeds. The checksums in `inputs.tsv` are equal to the checksums of the SeqKit runs.
   One more input, `start`, has one record of nine bases. It gives the time of the process start.
2. It runs each tool one time for each case and normalizes the output. A difference between two tools stops the run. `outputs.tsv` records the checksums.
3. It measures five samples for each case, or the number in `COUNT`. The cases for `start` and for the FASTA read have four times as many samples, because their processes are short.
   Each sample starts with the next tool, so the position of each tool changes.
   The program checks each timed output against the output of step 2, outside the timer.

No two measurements run at the same time. The inputs and the outputs are in a memory file system, so the times do not include a disk.
In the cases with one thread, Go programs use `GOMAXPROCS=1`, SeqKit uses `--threads=1`, numpy uses `OPENBLAS_NUM_THREADS=1`, and orfipy uses `--single-mode`. The other tools have no threads.
In the cases with more threads, `GOMAXPROCS` has no value. `ribo translate` runs without `--threads`, which is one thread, and with the values 2, 4, and `max`. SeqKit uses `--threads=4`.

The small C program `benchmark/tools/measure.c` starts and measures each tool.
On Linux, the peak memory of a new process starts at the memory of the process that calls `exec`. A Go parent of 20 MB hides the peak of a tool that uses 3 MB. The C program is small and does not hide it.
`environment.txt` records the peak of the command `true`, the lowest value that this method can show.
If a tool starts more processes, the value is the peak of the largest process and not the sum.

### Translation output of each tool

The checks normalize only the points in this table. All other content must be equal.

| Tool | Difference from `ribo translate --append-frame` | Normalization |
| --- | --- | --- |
| SeqKit | None. The files are byte-identical. | None. |
| Biopython | None. The script writes the same headers and lines. | None. |
| `transeq` | The names are `a_1` to `a_6`, not `a_frame=1` to `a_frame=-3`. | The check replaces the names. |
| `transeq` | One more symbol for one or two bases after the last codon. It is `X`, or an amino acid if two bases are sufficient: `GG` gives `G`. | The check computes the number of complete codons from the input and removes the symbol. |
| `transeq` without `-alternative` | Frame -1 has the codons of frame 1 and does not start at the last base. The six proteins are equal, but the three reverse proteins have a different order. | The check computes the order from the sequence length. |
| `esl-translate` | It writes each region between stop codons as a record, not complete frames. Its frames 4, 5, and 6 are the frames -1, -2, and -3. | See the next paragraphs. |
| OrfM | It writes each region between stop codons as a record. Its frames 4, 5, and 6 count from the first base of the forward strand, so they are not the frames -1, -2, and -3. | See the next paragraphs. |

With `esl-translate -l 1` and `orfm -m 3`, the output has each region of one or more amino acids with its position. These positions also give the position of each stop codon, so the output holds the content of the six complete frames.
The check splits the Ribosome proteins at `*` and compares the frame, the position, and the sequence of each region. The defaults are `-l 20` for `esl-translate` and `-m 96` for OrfM. For them, the check compares only the regions of 20 or more and of 32 or more amino acids.
Each region has its own header. With a minimum of one amino acid, the output is therefore up to 6.1 times larger than the output of Ribosome for `esl-translate`, and up to 4.0 times larger for OrfM. The overview therefore gives these results in separate tables.

Two inputs do not have all of these cases:

- `only-n` has no case for `esl-translate`. There, a region cannot start with a codon that can be a stop codon, so a run of `N` gives no output. OrfM writes these regions.
- `very-short` has no case for `-l 20` and `-m 96`, because no record has 20 codons.

The option `-alternative` of `transeq` gives the frame definition of Ribosome, but it uses a slower function in EMBOSS. The tables therefore show both forms.

The timed inputs contain only `ACGT` or only `N`. The tools also differ for the input in this table. The run records the output of each tool in `differences.txt`.

| Input | Ribosome | `transeq` | Biopython |
| --- | --- | --- | --- |
| Ambiguity symbols: `RAY` is `N` or `D` | `X` | `X` | `B` |
| Ambiguity symbols in frame -1: `RAA` | `F` | `F` | `F` |
| RNA in frame -1: `UUU` | `K` | `K` | `K` |
| The codon `---` | `X` | The gaps are removed before the translation. | An error |
| A record with two bases | An empty protein | `X` | An empty protein |
| `T` and `U` in one record | An error | Equal bases | Equal bases |
| The symbol `!` | An error | A warning. The symbol is removed. | An error |
| Numbered sequence lines | The numbers are removed. | A warning. The numbers are removed. | An error |

[Different output of the commands](#different-output-of-the-commands) gives the differences of SeqKit. They are the same in the container.

### FASTA read

All programs read one record at a time and print the number of records and bases. The check compares these numbers with the input.
It also compares a checksum of all headers and sequences, from a separate mode of the programs that is not timed.

| Work | Ribosome | `needletail` | `seq_io` |
| --- | --- | --- | --- |
| With validation | `FASTAReader` with `DNAAlphabet` | `seq()` and a check of each base | `full_seq()` and a check of each base |
| Without validation | `FASTAReader` without an alphabet | `seq()` | `full_seq()` |
| Without validation and without a copy | Not available | `num_bases()` | `seq_lines()` |

Neither crate validates bases. The Rust program therefore has its own check with the alphabet and the algorithm of `FASTAReader`: one table lookup for each byte, up to the first invalid byte.
In the first two rows, each program gets the sequence of a record as one contiguous slice. In the third row, the crates count the bases in their input buffer.

`FASTAReader` does one more task without an alphabet: it searches each record for whitespace and digits and removes them. The crates keep these bytes.
For `1 ACGT ACGT 8`, Ribosome returns 8 bases, and both crates return 13. For an empty file, `needletail` returns an error, and the other two return no record.

### ORF search

The three tools use different rules:

| Rule | Ribosome `FindORFs` | orfipy, default | OrfM |
| --- | --- | --- | --- |
| Frames | Three forward frames | Six frames. `--strand f` selects the forward strand. | Six frames |
| Start of an ORF | A start codon of the table | A start codon of the table | The first codon after a stop codon, or the first codon of the frame |
| End of an ORF | A stop codon | A stop codon | A stop codon or the end of the sequence. `-s` requires a stop codon. |
| Nested start codons | One ORF for each start codon | Only the longest ORF for each stop codon | Not applicable |
| Regions between stop codons | Not available | `--between-stops` | The only mode |
| Minimum length | Codons, with the stop codon | Bases, without the stop codon. The default is 30. | Bases, without the stop codon. The default is 96. |
| Protein | With `*` for the stop codon | Without the stop codon. `--include-stop` adds it. | Without `*`. `-p` adds it. |
| Lowercase input | `FindORFs` is exact, but the file readers give uppercase letters. | No ORF. `--ignore-case` changes this rule. | Read as uppercase |

`differences.txt` shows each rule on a small input.

The orfipy cases use the forward strand and a minimum of 30 bases. The start codons are `TTG`, `CTG`, and `ATG`, and the stop codons are `TAA`, `TAG`, and `TGA`.
`very-short` uses a minimum of 3 bases, because its records are too short for an ORF of 30 bases. `only-n` has no ORF and no case.
`benchmark/cmd/orfs` removes the nested ORFs from the result of `Set.FindORFs` and writes the proteins in the format of `orfipy --pep`. The outputs are byte-identical with one process.
With more processes, orfipy writes the records in an order that can change. The check then compares the sorted records.

The work is not identical: Ribosome also finds and stores each nested ORF, and it reads all records before the search. `Set.FindORFs` has no option for the longest ORF only.

Ribosome has no function that returns the regions between stop codons, and such a search is not part of the contract.
The six frames of `ribo translate --frame 6` hold the same regions, so OrfM is a tool of the translation cases and not of the ORF cases. A user of `ribo` must split each protein at `*`, and this step is not in the time.
Since version 2.0, OrfM is a Rust program. The paper of 2016 describes the older C program.

### Recorded tool run

Current run, `benchmark/results/tools-20261230T165609Z/`: 2026-12-30, 16:56 UTC, commit `c7b1462`, measured source not dirty.
The run used `COUNT=10` in the workflow `Benchmark` on a GitHub-hosted runner with the label `ubuntu-24.04-arm`.
The runner is a virtual machine with 4 CPUs of the model Neoverse N2, 16.7 GB of memory, Ubuntu 24.04.5, and Docker 28.0.4.
The run has 58 cases, 262 sample sets, and 4,450 timed processes. It took 37 minutes, with the build of the image.

The time spread is 10 percent or less in 206 of the 262 sample sets.
For the translation with one thread and the ORF search, this is true for 101 of 103 sets. For the translation with more threads, it is true for 53 of 70 sets.
It is higher for the process start and the FASTA read, where a process takes less than 160 ms and a set has 40 samples. The highest spread is for the start of `ribo translate`: one sample took 5.0 ms, and the median is 1.8 ms.
In the complete run, 99.2 percent of the samples are at most 10 percent slower than the median of their set.

GitHub selects the processor of a runner, and another start of the workflow can get another model. Compare only results with the same `cpu_model` in `environment.txt`.

Historical run, `benchmark/results/tools-20261229T122635Z/`: 2026-12-29, 12:26 UTC, commit `72b176c`, measured source not dirty.
The library and the command `ribo` are the source of v0.1.0 without a change. The runner had the same processor model.
The other tools have almost equal times in the two runs: the median ratio is between 0.98 and 1.00 for each group of cases. Ribosome has these differences:

- The ORF search of `very-short` takes 27 percent less time and 47 percent less memory. A record has 32 bytes in place of 136.
- The FASTA read with validation takes 2 to 9 percent more time. The instructions of `FASTAReader` are equal in both programs. Only their addresses and the addresses of the data changed.
- The translation with one thread takes between 8 percent less and 4 percent more time. Its peak memory is up to 0.4 MB higher.

The run has the files of the command runs above, with these differences:

| File | Content |
| --- | --- |
| `environment.txt` | Also the image ID, the base image, the version of each tool, and the checksum of each program. |
| `outputs.tsv` | The size and the checksum of each output, and the checksum of its normalized content. |
| `differences.txt` | The output of each tool for small inputs: translation, FASTA read, and ORF search. |

## Recorded runs

For each recorded run of the library benchmarks, this list gives the result directory, the date, the commit, and the dirty state:

- Current run, `benchmark/results/20261228T171525Z/`: 2026-12-28, 17:15 UTC, commit `0cd1239`, measured source not dirty.
  This run compares Ribosome with `bio` v0.18.3. It measures the source of v0.1.0.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with no value for `GOFLAGS`.
  All 92 cases have 6 samples. The measurement step took 397.205 seconds.
  The ns/op spread is 10 percent or less in 91 cases. The highest spread is 15.3 percent, in `FASTAReadFile/impl=fastx/input=datasetA-small`.
  All five manifests of the run have equal identity columns. These columns also equal the columns of all historical runs.
- Historical run, `benchmark/results/20261228T162337Z/`: 2026-12-28, 16:23 UTC, commit `ed99d9a`, measured source not dirty.
  This run compared Ribosome with `bio` v0.18.3. It was the first run with the declaration `go 1.27.0`.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with no value for `GOFLAGS`.
  All 92 cases have 6 samples. The measurement step took 398.069 seconds.
  The ns/op spread is 10 percent or less in 88 cases. The highest spread is 32.2 percent, in `GCContent/impl=bio/input=unamb-small`.
  `summary.md` lists the four cases above 10 percent. Use the median and the range together, not the fastest sample.
  All five manifests of the run have equal identity columns. These columns also equal the columns of all older runs.
- Historical run, `benchmark/results/20261228T135325Z/`: 2026-12-28, 13:53 UTC, commit `569b51b`, measured source not dirty.
  This run compared Ribosome with `bio` v0.18.3. It was the first run with one search for whitespace and digits in each record.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with no value for `GOFLAGS`.
  All 92 cases have 6 samples. The measurement step took 398.517 seconds.
  The ns/op spread is 10 percent or less in 84 cases. The highest spread is 32.4 percent, in `GCContent/impl=bio/input=amb-small`.
  `summary.md` lists the eight cases above 10 percent. Use the median and the range together, not the fastest sample.
  The Ribosome operations with unchanged source are 0.3 to 6.7 percent slower than in the run before. The `bio` cases show the same shift, so the machine was slower.
  All five manifests of the run have equal identity columns. These columns also equal the columns of all older runs.
- Historical run, `benchmark/results/20261228T003634Z/`: 2026-12-28, 00:36 UTC, commit `6713c6c`, measured source dirty.
  This run compared Ribosome with `bio` v0.18.3. It was the first run with the rule for whitespace and digits inside sequence lines.
  Its Ribosome FASTA results are not current.
  The measured source is the commit plus `measured.patch`. No untracked file belongs to it.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with `GOFLAGS=-mod=readonly`.
  All 92 cases have 6 samples. The measurement step took 397.978 seconds.
  The ns/op spread is 10 percent or less in 90 cases. The highest spread is 31.8 percent, in both `GCContent/impl=bio` cases with 100 bases.
  All five manifests of the run have equal identity columns. These columns also equal the columns of all older runs.
- Historical run, `benchmark/results/20261228T000133Z/`: 2026-12-28, 00:01 UTC, commit `71a9737`, measured source dirty.
  This run compared Ribosome with `bio` v0.18.3. It was the first run with the record reader and the Ribosome `FASTADiscardOnly` cases.
  Its Ribosome FASTA results are not current.
  The measured source is the commit plus `measured.patch` and eight untracked files in `source.sha256`, all in `pkg/bioio/`:
  `fasta_reader.go`, `fasta_writer.go`, `example_test.go`, `fasta_bench_test.go`, `fasta_reader_test.go`, `fasta_reference_test.go`, `fasta_writer_test.go`, and `file_test.go`.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with `GOFLAGS=-mod=readonly`.
  All 92 cases have 6 samples. The measurement step took 405.973 seconds.
  The ns/op spread is 10 percent or less in 91 cases. The highest spread is 32.8 percent, in `GCContent/impl=bio/input=amb-small`.
  All five manifests of the run have equal identity columns. These columns also equal the columns of all older runs.
- Historical run, `benchmark/results/20261227T233553Z/`: 2026-12-27, 23:35 UTC, commit `5c873fa`, measured source dirty.
  This run compared Ribosome with `bio` v0.18.3. It was the first run with the byte tables and the six-frame cases.
  Its Ribosome FASTA results are not current.
  The measured source is the commit plus `measured.patch` and five untracked files in `source.sha256`:
  `frames.go`, `frames_test.go`, `symbols.go`, and `symbols_test.go` in `pkg/sequence/`, and `sixframes_test.go` in `benchmark/`.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with `GOFLAGS=-mod=readonly`.
  All 90 cases have 6 samples. The measurement step took 388.479 seconds.
  The ns/op spread is 10 percent or less in 88 cases. The highest spread is 33.3 percent, in `GCContent/impl=bio/input=unamb-small`.
  `summary.md` lists the two cases above 10 percent. Use the median and the range together, not the fastest sample.
  All five manifests of the run have equal identity columns. These columns also equal the columns of all older runs.
- Historical run, `benchmark/results/20261227T230352Z/`: 2026-12-27, 23:03 UTC, commit `51f8280`, measured source dirty.
  This run compared Ribosome with `bio` v0.18.3. It was the first run with the compiled translation table.
  Its Ribosome results for constructors, complement, reverse complement, and GC content are not current.
  The measured source is the commit plus `measured.patch` and three untracked files in `source.sha256`:
  `translator.go`, `translator_test.go`, and `reference_test.go` in `pkg/sequence/`.
  The run used `go1.27.3 darwin/arm64` on an Apple M1 Pro with 8 logical CPUs.
  It used `BENCHTIME=500ms`, `COUNT=6`, and `CPU=8`, with `GOFLAGS=-mod=readonly`.
  All 80 cases have 6 samples. The measurement step took 361.500 seconds.
  The ns/op spread is 10 percent or less in 67 cases. The highest spread is 38.7 percent, in `NewRNA/impl=ribosome/input=unamb-large`.
  `summary.md` lists the 13 cases above 10 percent. Use the median and the range together, not the fastest sample.
  All five manifests of the run have equal identity columns. These columns also equal the columns of both older runs.
- Historical run, `benchmark/results/20261227T223304Z/`: 2026-12-27, 22:33 UTC, commit `b218f73`, measured source dirty.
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

The eight runs of 2026-12-27 and 2026-12-28 have the same environment, inputs, and `bio` version. The 34 pairs that they share have the same case boundaries.
In time order, each of the next five runs has one change of the measured Ribosome operations: the translation, the other sequence operations, the FASTA input, the rule for numbered lines, and the search for whitespace and digits.
The last two runs have no such change. The first of them has the new Go version declaration, and the second has the types for codon table IDs.
Do not attribute a difference between the 2026-10-11 run and a later run to `bio` alone.
The Go version, the `bio` dependencies, and the benchmark module also changed.

### Commit hashes of the recorded runs

On 2026-12-28, all commits received one author name and one author address. The files and the dates of the commits did not change, but each commit has a new hash.
The result files are evidence, so they keep the old hashes. This document uses the new hashes. Later runs are not in the table:

| Result directory | Hash in `environment.txt` | Hash in the current history |
| --- | --- | --- |
| `20261011T001502Z` | `08e245d` | Not in the history. `measured.patch` and `source.sha256` identify the source. |
| `20261227T223304Z` | `28f3b3e` | `b218f73` |
| `20261227T230352Z` | `0fbccd6` | `51f8280` |
| `20261227T233553Z` | `575be9c` | `5c873fa` |
| `20261228T000133Z` | `4f54b65` | `71a9737` |
| `20261228T003634Z` | `5017e14` | `6713c6c` |
| `20261228T135325Z` | `b7e8df2` | `569b51b` |
| `seqkit-20261228T091724Z` | `1680e18` | `efa75bd` |
