# Benchmark overview

Ribosome has the lower median time in 36 of 41 paired comparisons with `github.com/shenwei356/bio` v0.18.3 in the current recorded run.
`bio` has the lower median time in the other five pairs:

- DNA and RNA construction at 1,000,000 bases. The medians differ by 0.7 percent or less.
- Translation of one frame at 100 bases, in two pairs.
- FASTA read of one record at a time for `datasetB-small`. The medians differ by 0.7 percent.

Ribosome makes fewer allocations in 40 of 41 pairs. One FASTA pair has an equal count.
It allocates fewer bytes in 35 of 41 pairs. The six exceptions are the FASTA pairs.
The tables cover all 92 cases: 41 paired comparisons and 10 cases without a Ribosome counterpart.

The run used Go 1.27.3 on an Apple M1 Pro, darwin/arm64, with eight logical CPUs and `GOMAXPROCS=8`.
Each case has six samples from 2026-12-28, 00:01 UTC. The benchmark interval was 500 ms.
The measured source is commit `4f54b65` plus the [changes in tracked files](../benchmark/results/20261228T000133Z/measured.patch) and eight new files in `pkg/bioio/`, such as `fasta_reader.go`.
The [source evidence](../benchmark/results/20261228T000133Z/source.sha256) identifies the exact measured files.

Four older runs are historical. See [Historical runs](#historical-runs).

## Parameters and result columns

| Parameter | Meaning | Interpretation |
| --- | --- | --- |
| `impl` | `ribosome`, `bio`, or `fastx` from the `bio` module. | Compare only matched operations and modes. |
| `input` | A generated sequence or a FASTA fixture. | Each pair receives the same source content. |
| `unamb-small`, `unamb-medium`, `unamb-large` | Uppercase `ACGT`, with 100, 10,000, or 1,000,000 bases. | Three sequence sizes. |
| `amb-small`, `amb-medium` | Uppercase `ACGTRYWKMBDHVN`, with 100 or 10,000 bases. | Ambiguous bases exclude `S` and gaps because the APIs differ. |
| `datasetA-small` | 611,478 file bytes, 34 records, 597,092 bases. | Bacteroides contig fixture. |
| `datasetB-small` | 609,998 file bytes, one record, 599,940 bases. | Human chromosome fragment with lowercase letters. |
| `mode=construct` | Validate input and return a sequence value. | Includes constructor costs. |
| `mode=new` | Return a new output without a change to the input. | Includes output allocation. |
| `mode=readonly` | Return a scalar without a change to the input. | Used for GC content. |
| `mode=inplace` | Change a private input buffer. | No equivalent Ribosome API. |
| `mode=retain` | Keep every full header and uppercase sequence. | Used for matched FASTA record content. |
| `mode=discard` | Read one record at a time and keep only record and base counts. | Both libraries validate each base. |
| `ns/op` | Nanoseconds per operation. | Lower is better for time. Overview tables convert this value to microseconds (`µs/op`). |
| `MB/s` | Input bytes processed per second, in decimal megabytes. | Higher is better for throughput. It follows time for a fixed input size. |
| `B/op` | Bytes allocated per operation. | Lower means less allocation. This value does not measure peak or retained memory. |
| `allocs/op` | Allocation count per operation. | Lower means fewer allocations. It does not establish faster execution. |
| Samples | Six measurements of each case. | Table values are medians. |
| Spread | `(maximum - minimum) / median` for time. | A large value shows variable samples. It is not a confidence interval. |
| `-8` | Go case suffix for `GOMAXPROCS=8`. | It does not mean that each operation uses eight workers. |

## How to read the comparisons

Each paired table gives Ribosome first and the competitor second in the allocation columns.
The time ratio divides the slower median by the faster median. It describes this run, not a universal package ranking.
An asterisk marks a pair with time spread above 10 percent in either package.
The [complete summary](../benchmark/results/20261228T000133Z/summary.md) gives throughput, minima, maxima, and spread for every case.
The [raw results](../benchmark/results/20261228T000133Z/raw.txt) contain all samples.
No statistical significance test was run.

All six samples of a case come from one process. The spread does not show differences between processes or between binaries.
The [comparison limits](benchmarks.md#comparison-limits) describe such effects in both libraries.

## DNA construction

The case validates uppercase DNA and returns a sequence value. The string-to-byte conversion for `bio` occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.026 | 0.083 | Ribosome | 3.19× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 2.374 | 6.250 | Ribosome | 2.63× | 0 / 80 | 0 / 1 |
| `unamb-large` | 241.589 | 239.911 | bio | 1.01× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.026 | 0.083 | Ribosome | 3.15× | 0 / 80 | 0 / 1 |
| `amb-medium` | 2.392 | 6.247 | Ribosome | 2.61× | 0 / 80 | 0 / 1 |

Ribosome has lower median time at 100 and 10,000 bases. At 1,000,000 bases, the medians are equal within 0.7 percent.
Ribosome uses one goroutine for each size. At 1,000,000 bases, `bio` uses eight validation goroutines.
Ribosome allocates zero bytes on these uppercase inputs. `bio` allocates one 80-byte wrapper, and more for its goroutines at 1,000,000 bases.

Do not use the 2.6× ratios at 10,000 bases as a property of the operation. The `bio` time depends on the binary:
it is 6.2 µs in the binary of this run. In an earlier check, two other binaries with the same `bio` source took 4.7 µs. With 4.7 µs, the ratio is 2.0×.

## RNA construction

The case validates uppercase RNA and returns a sequence value. RNA inputs replace each DNA `T` with `U`.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.026 | 0.083 | Ribosome | 3.19× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 2.455 | 6.264 | Ribosome | 2.55× | 0 / 80 | 0 / 1 |
| `unamb-large` | 241.185 | 240.217 | bio | 1.00× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.026 | 0.083 | Ribosome | 3.18× | 0 / 80 | 0 / 1 |
| `amb-medium` | 2.406 | 6.407 | Ribosome | 2.66× | 0 / 80 | 0 / 1 |

The result matches DNA construction. The medians at 1,000,000 bases differ by 0.4 percent.
The limit for the `bio` time at 10,000 bases also applies here.

## Complement with new output

The case replaces each DNA symbol with its complement and returns a new output. Input construction occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.071 | 0.442 | Ribosome | 6.22× | 112 / 672 | 1 / 10 |
| `unamb-medium` | 4.824 | 22.015 | Ribosome | 4.56× | 10,240 / 10,800 | 1 / 10 |
| `unamb-large` | 435.686 | 617.760 | Ribosome | 1.42× | 1,007,617 / 1,009,009 | 1 / 28 |
| `amb-small` | 0.074 | 0.476 | Ribosome | 6.47× | 112 / 800 | 1 / 11 |
| `amb-medium` | 4.918 | 22.143 | Ribosome | 4.50× | 10,240 / 10,928 | 1 / 11 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation, the result.
At 1,000,000 bases, Ribosome uses one goroutine, and `bio` splits the work across eight goroutines. The ratio is smallest at this size.

## Reverse complement with new output

The case reverses the sequence and replaces each DNA symbol with its complement. Both libraries allocate new output.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.077 | 0.672 | Ribosome | 8.74× | 112 / 1,344 | 1 / 20 |
| `unamb-medium` | 5.601 | 25.146 | Ribosome | 4.49× | 10,240 / 21,600 | 1 / 20 |
| `unamb-large` | 522.678 | 862.146 | Ribosome | 1.65× | 1,007,619 / 2,017,189 | 1 / 38 |
| `amb-small` | 0.075 | 0.710 | Ribosome | 9.42× | 112 / 1,600 | 1 / 22 |
| `amb-medium` | 5.612 | 25.241 | Ribosome | 4.50× | 10,240 / 21,856 | 1 / 22 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation, the result.
`bio` copies the sequence twice. The goroutines of limit 7 apply to `bio` at 1,000,000 bases.

## GC content

The case returns the fraction of literal `G` and `C` positions. Input preparation occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.046 | 0.191 | Ribosome | 4.20× | 0 / 48 | 0 / 6 |
| `unamb-medium` | 0.779 | 1.250 | Ribosome | 1.60× | 0 / 48 | 0 / 6 |
| `unamb-large` | 78.000 | 118.185 | Ribosome | 1.52× | 0 / 48 | 0 / 6 |
| `amb-small` * | 0.046 | 0.192 | Ribosome | 4.20× | 0 / 48 | 0 / 6 |
| `amb-medium` | 0.779 | 1.250 | Ribosome | 1.60× | 0 / 48 | 0 / 6 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap.
Both libraries use the byte count of the Go standard library. Ribosome uses it from 128 bases and makes four counts, and `bio` makes six, because it also counts `S`.
Ribosome allocates zero bytes in every case, while `bio` allocates 48 bytes across six allocations per operation.

## RNA translation

The case translates RNA with NCBI table 1, frame 1, and all optional flags false. Both APIs retain stops and ignore the partial final codon.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.747 | 0.361 | bio | 2.07× | 48 / 128 | 1 / 2 |
| `unamb-medium` | 5.324 | 83.395 | Ribosome | 15.66× | 3,456 / 3,536 | 1 / 2 |
| `unamb-large` | 449.135 | 8,368.525 | Ribosome | 18.63× | 335,872 / 335,952 | 1 / 2 |
| `amb-small` | 0.917 | 0.380 | bio | 2.42× | 48 / 128 | 1 / 2 |
| `amb-medium` | 33.630 | 95.504 | Ribosome | 2.84× | 3,456 / 3,536 | 1 / 2 |

Ribosome has lower median time at 10,000 and 1,000,000 bases, and the sample ranges do not overlap. `bio` has lower median time at 100 bases.
Ribosome makes one allocation, the protein, for every input. It allocates fewer bytes than `bio` for all five inputs.

Each Ribosome call compiles the codon table before it translates. This step takes most of the time at 100 bases, and it does not depend on the sequence length.
A caller can compile a `Translator` once and reuse it for many sequences. The six-frame cases measure that use.
Random input with 14 equally frequent symbols is an extreme case. About 98 percent of its codons have an ambiguity symbol.

The `amb-medium` time of Ribosome depends on the position of the code in the binary. It was between 27.7 and 34.6 µs in three runs with the same translation loop.
The [comparison limits](benchmarks.md#comparison-limits) describe this effect.

## Six-frame translation

The case translates frames 1, 2, 3, -1, -2, and -3 of DNA with NCBI table 1 and returns six new proteins.
The codon tables of both libraries are ready before the timer starts.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.467 | 2.948 | Ribosome | 6.31× | 256 / 768 | 6 / 12 |
| `unamb-medium` | 33.484 | 557.183 | Ribosome | 16.64× | 20,736 / 21,216 | 6 / 12 |
| `unamb-large` | 3,214.287 | 55,758.056 | Ribosome | 17.35× | 2,015,234 / 2,015,712 | 6 / 12 |
| `amb-small` | 1.301 | 3.001 | Ribosome | 2.31× | 256 / 2,368 | 6 / 34 |
| `amb-medium` | 306.132 | 612.362 | Ribosome | 2.00× | 20,736 / 43,072 | 6 / 34 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation for each protein.
A caller that reuses one buffer makes no allocation. A caller that compiles a new `Translator` for each sequence adds about 0.7 µs, which is more than the 100-base time.

The `bio` reverse frames do not complement ambiguity symbols and give wrong amino acids for such codons.
For the ambiguity inputs, the `bio` case therefore translates the forward frames of one `RevCom` result. See [Six frames](benchmarks.md#six-frames).

## FASTA file read with retention

Each operation opens, reads, parses, and closes the file. It retains all records. Both adapters return full headers and uppercase sequences.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 427.743 | 1,277.763 | Ribosome | 2.99× | 985,371 / 781,351 | 126 / 128 |
| `datasetB-small` | 851.346 | 1,137.652 | Ribosome | 1.34× | 3,252,168 / 675,918 | 24 / 57 |

Ribosome has lower median time for both fixtures, and the sample ranges do not overlap. It also makes fewer allocations.
`fastx` allocates fewer bytes. Its byte count excludes about 31 MB of reader buffers. The preflight allocates these buffers, and the timed loop reuses them from a pool.
Ribosome has no buffer pool. Its byte count includes a 64 KiB input buffer and a sequence buffer that doubles its capacity up to the longest record.
For `datasetB-small`, one record holds all bases, so this buffer is the largest part of the 3.3 MB.

The adapters do different work. `fastx` validates each base, and Ribosome does not validate in this case.
Ribosome detects a molecule type for each record, and `fastx` parses an ID. The cases with validation in both libraries are in the section about records without retention.
Do not read these ratios as the speed of two equal parsers.
A separate check with six alternating processes added the validation of each base to the Ribosome adapter. The times were 592.8 µs and 1,002.0 µs.
With this validation, Ribosome is still 2.14× and 1.13× faster than `fastx`.
These results describe the complete adapters. They do not isolate parser speed or disk speed. The OS file cache is uncontrolled.

## FASTA parse from preloaded bytes

The case parses the same preloaded bytes and retains all records. File input occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 376.574 | 1,221.409 | Ribosome | 3.24× | 985,282 / 712,824 | 124 / 124 |
| `datasetB-small` | 764.246 | 1,084.177 | Ribosome | 1.42× | 3,252,078 / 675,589 | 22 / 53 |

Ribosome has lower median time for both fixtures, and the sample ranges do not overlap.
The validation, record representation, and buffer pool differences from the file-read cases still apply.
With validation in both adapters, the separate check gave ratios of 2.19× and 1.16×.

## FASTA read without retained records

Each operation opens, reads, parses, and closes the file. Both readers return one record at a time and validate each base. The adapters keep only counts.
Ribosome uses a `FASTAReader` with the DNA alphabet.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 389.079 | 638.646 | Ribosome | 1.64× | 319,593 / 69,577 | 18 / 54 |
| `datasetB-small` | 474.496 | 471.342 | fastx | 1.01× | 2,039,725 / 69,577 | 20 / 54 |

Ribosome has lower median time for `datasetA-small`, which holds 34 records.
For `datasetB-small`, the medians differ by 0.7 percent. In ten alternating processes, they were 473.3 µs for Ribosome and 473.7 µs for `fastx`. The two libraries therefore need the same time for this file.
The one record of `datasetB-small` has 599,940 bases. `fastx` validates it in parallel, and Ribosome uses one goroutine.
`fastx` reuses its pooled buffers of about 31 MB in each operation. Ribosome allocates its buffers again, 2.0 MB for `datasetB-small`.
A program that reads many records with one `FASTAReader` allocates these buffers one time.

## Change of the FASTA cases from the previous run

The [previous run](../benchmark/results/20261227T233553Z/summary.md) measured `ReadFile` and `ReadFASTAStream` before the record reader, with the same inputs, case boundaries, and environment.
The old records held the position of each symbol. The new records hold only the text and the molecule type.

| Operation | Input | Previous µs/op | Current µs/op | Time ratio | B/op previous / current | allocs/op previous / current |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `FASTAReadFile` | `datasetA-small` | 12,389.522 | 427.743 | 28.96× | 23,543,807 / 985,371 | 12,531 / 126 |
| `FASTAReadFile` | `datasetB-small` | 12,852.935 | 851.346 | 15.10× | 30,349,975 / 3,252,168 | 10,182 / 24 |
| `FASTAParseBytes` | `datasetA-small` | 12,047.541 | 376.574 | 31.99× | 23,543,706 / 985,282 | 12,529 / 124 |
| `FASTAParseBytes` | `datasetB-small` | 12,450.659 | 764.246 | 16.29× | 30,349,887 / 3,252,078 | 10,180 / 22 |

A ratio above one means that the current library takes less time. The record content that the preflight checks is equal in both runs.
Ten alternating processes of the old and the new binary gave ratios of 29.56, 15.64, 31.63, and 16.49 in the order of the table.
The source of the other Ribosome operations did not change. Their medians differ from the previous run by factors from 0.95 to 1.03.

## In-place complement

`bio` changes one private operand. A second application restores the original sequence. The loop has no reset cost.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.216 | 462.37 | 0 | 0 | 2.5% |
| `unamb-medium` | bio | 20.665 | 483.91 | 0 | 0 | 0.1% |
| `unamb-large` | bio | 533.460 | 1,874.55 | 832 | 18 | 3.8% |
| `amb-small` | bio | 0.213 | 469.50 | 0 | 0 | 1.0% |
| `amb-medium` | bio | 20.439 | 489.25 | 0 | 0 | 1.0% |

## In-place reverse complement

`bio` reverses and complements one private operand. A second application restores the original sequence.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.234 | 427.92 | 0 | 0 | 0.8% |
| `unamb-medium` | bio | 22.253 | 449.38 | 0 | 0 | 0.5% |
| `unamb-large` | bio | 762.774 | 1,311.01 | 832 | 18 | 1.5% |
| `amb-small` | bio | 0.235 | 425.98 | 0 | 0 | 1.0% |
| `amb-medium` | bio | 22.230 | 449.86 | 0 | 0 | 0.6% |

## Historical runs

The [run from 2026-12-27, 23:35 UTC](../benchmark/results/20261227T233553Z/summary.md) compared `bio` v0.18.3 with Ribosome before the record reader.
Its Ribosome FASTA results do not describe the current library. It has no Ribosome case for a read of one record at a time.

The [run from 2026-12-27, 23:03 UTC](../benchmark/results/20261227T230352Z/summary.md) came before the byte tables.
Its Ribosome results for constructors, complement, reverse complement, and GC content are not current.
The byte tables reduced the time of these operations by factors from 3.23 to 37.40 between these two runs.

The [run from 2026-12-27, 22:33 UTC](../benchmark/results/20261227T223304Z/summary.md) also came before the compiled translation table. Its Ribosome translation results are not current.
The compiled table reduced the `Translate` time by factors from 5.35 to 92.81 between these two runs.

The [run from 2026-10-11](../benchmark/results/20261011T001502Z/summary.md) compared Ribosome with `bio` v0.9.0 under Go 1.26.6.
Its ratios do not describe the current `bio` release. Do not quote them as current results.

In `bio` v0.9.0, sequence validation started one goroutine for each byte at 10,000 bases or more. This cost was part of the constructor and FASTA cases.
In v0.18.3, validation is serial below 65,536 bytes and uses at most one goroutine for each CPU above that size.

The 2026-10-11 run and the 22:33 UTC run differ in more than the `bio` version. The Go version, the `bio` dependencies, and the module that owns the benchmarks also changed.
The Ribosome library source is identical in these two runs, but the Ribosome medians changed by factors from 0.44 to 2.36.
A difference between them therefore does not measure the change in `bio` alone.
No run of v0.9.0 under Go 1.27.3 exists.

## Scope of the conclusions

Ribosome has the lower median time for complement, reverse complement, GC content, and six-frame translation at all measured sizes.
It also has the lower median time for one-frame translation from 10,000 bases and for construction at 100 and 10,000 bases.
The same is true for FASTA input with retention of all records.
`bio` has the lower median time for one-frame translation at 100 bases.
For a FASTA read of one record at a time with validation, Ribosome is faster for `datasetA-small`.
Both libraries need the same time for `datasetB-small`.
Construction at 1,000,000 bases shows no difference: one Ribosome goroutine against eight `bio` goroutines.
The FASTA results with retention include different validation and record work in the two libraries.
The results do not establish behavior for other versions, hardware, alphabets, record layouts, or complete CLI transformations.
The measurements do not include FASTA output or peak memory.

See [benchmark methods and reproduction](benchmarks.md) for exact boundaries, correctness checks, provenance limits, and reproduction commands.
