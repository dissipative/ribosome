# Benchmark overview

`github.com/shenwei356/bio` v0.18.3 has the lower median time in 29 of 34 paired comparisons in the current recorded run.
Ribosome has the lower median time in five pairs: translation at 10,000 and 1,000,000 bases (three inputs), and GC content at 100 bases (two inputs).
Ribosome makes fewer allocations in 30 of 34 pairs.
The tables cover all 80 cases: 34 paired comparisons and 12 cases without a Ribosome counterpart.

The run used Go 1.27.3 on an Apple M1 Pro, darwin/arm64, with eight logical CPUs and `GOMAXPROCS=8`.
Each case has six samples from 2026-12-27, 23:03 UTC. The benchmark interval was 500 ms.
The measured source is commit `0fbccd6` plus the [changes in tracked files](../benchmark/results/20261227T230352Z/measured.patch) and three new files, such as `pkg/sequence/translator.go`.
The [source evidence](../benchmark/results/20261227T230352Z/source.sha256) identifies the exact measured files.

Two older runs are historical. See [Historical runs](#historical-runs).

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
| `mode=retain` | Keep every full header and uppercase sequence. | Used for matched FASTA output content. |
| `mode=discard` | Keep only record and base counts. | No equivalent Ribosome case. |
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
The [complete summary](../benchmark/results/20261227T230352Z/summary.md) gives throughput, minima, maxima, and spread for every case.
The [raw results](../benchmark/results/20261227T230352Z/raw.txt) contain all samples.
No statistical significance test was run.

All six samples of a case come from one process. The spread does not show differences between processes or between binaries.
The [comparison limits](benchmarks.md#comparison-limits) describe two such effects in the Ribosome cases.

## DNA construction

The case validates uppercase DNA and returns a sequence value. The string-to-byte conversion for `bio` occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.395 | 0.070 | bio | 5.64× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 37.981 | 4.856 | bio | 7.82× | 0 / 80 | 0 / 1 |
| `unamb-large` | 3,866.664 | 243.951 | bio | 15.85× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.396 | 0.067 | bio | 5.87× | 0 / 80 | 0 / 1 |
| `amb-medium` | 38.221 | 4.838 | bio | 7.90× | 0 / 80 | 0 / 1 |

`bio` has lower median time for all five inputs. Ribosome allocates zero bytes on these uppercase inputs.
`bio` allocates one 80-byte wrapper. At 1,000,000 bases, it also starts eight validation goroutines.

## RNA construction

The case validates uppercase RNA and returns a sequence value. RNA inputs replace each DNA `T` with `U`.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.409 | 0.071 | bio | 5.78× | 0 / 80 | 0 / 1 |
| `unamb-medium` * | 39.127 | 4.889 | bio | 8.00× | 0 / 80 | 0 / 1 |
| `unamb-large` * | 3,950.506 | 246.523 | bio | 16.02× | 0 / 872 | 0 / 19 |
| `amb-small` * | 0.458 | 0.072 | bio | 6.40× | 0 / 80 | 0 / 1 |
| `amb-medium` * | 88.646 | 4.872 | bio | 18.20× | 0 / 80 | 0 / 1 |

`bio` has lower median time for all five inputs. The allocation pattern matches DNA construction.
The Ribosome time for `amb-medium` is 2.3 times the time for `unamb-medium`. The DNA constructor does not show this step.
This step depends on the memory position of the alphabet constant in the test binary. Do not use the 18.20× ratio as a property of the operation.

## Complement with new output

The case replaces each DNA symbol with its complement and returns a new output. Input construction occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.843 | 0.481 | bio | 1.75× | 224 / 672 | 2 / 10 |
| `unamb-medium` * | 81.070 | 22.581 | bio | 3.59× | 20,480 / 10,800 | 2 / 10 |
| `unamb-large` | 7,970.543 | 651.136 | bio | 12.24× | 2,015,233 / 1,009,011 | 2 / 28 |
| `amb-small` * | 0.847 | 0.483 | bio | 1.75× | 224 / 800 | 2 / 11 |
| `amb-medium` | 80.059 | 22.611 | bio | 3.54× | 20,480 / 10,928 | 2 / 11 |

`bio` has lower median time for all five inputs. Ribosome has fewer allocations for every input.
Ribosome allocates fewer bytes at 100 bases. `bio` allocates fewer bytes at larger sizes.

## Reverse complement with new output

The case reverses the sequence and replaces each DNA symbol with its complement. Both libraries allocate new output.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.906 | 0.690 | bio | 1.31× | 448 / 1,344 | 4 / 20 |
| `unamb-medium` | 85.112 | 25.456 | bio | 3.34× | 40,960 / 21,600 | 4 / 20 |
| `unamb-large` | 8,370.585 | 847.045 | bio | 9.88× | 4,030,465 / 2,017,185 | 4 / 38 |
| `amb-small` * | 0.922 | 0.715 | bio | 1.29× | 448 / 1,600 | 4 / 22 |
| `amb-medium` | 85.060 | 25.367 | bio | 3.35× | 40,960 / 21,856 | 4 / 22 |

`bio` has lower median time for all five inputs. Ribosome has fewer allocations for every input.
Ribosome allocates fewer bytes at 100 bases. `bio` allocates fewer bytes at larger sizes.

## GC content

The case returns the fraction of literal `G` and `C` positions. Input preparation occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` * | 0.149 | 0.197 | Ribosome | 1.32× | 0 / 48 | 0 / 6 |
| `unamb-medium` | 14.132 | 1.283 | bio | 11.01× | 0 / 48 | 0 / 6 |
| `unamb-large` * | 1,408.629 | 120.403 | bio | 11.70× | 0 / 48 | 0 / 6 |
| `amb-small` * | 0.148 | 0.196 | Ribosome | 1.32× | 0 / 48 | 0 / 6 |
| `amb-medium` | 14.181 | 1.286 | bio | 11.02× | 0 / 48 | 0 / 6 |

Ribosome has lower median time at 100 bases, but the sample ranges overlap: `bio` was faster in one of six samples for each input. `bio` has lower median time at larger sizes.
Ribosome allocates zero bytes in every case, while `bio` allocates 48 bytes across six allocations per operation.

## RNA translation

The case translates RNA with NCBI table 1, frame 1, and all optional flags false. Both APIs retain stops and ignore the partial final codon.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.780 | 0.374 | bio | 2.09× | 48 / 128 | 1 / 2 |
| `unamb-medium` | 5.383 | 84.712 | Ribosome | 15.74× | 3,456 / 3,536 | 1 / 2 |
| `unamb-large` * | 451.363 | 8,537.808 | Ribosome | 18.92× | 335,872 / 335,952 | 1 / 2 |
| `amb-small` | 0.931 | 0.385 | bio | 2.42× | 48 / 128 | 1 / 2 |
| `amb-medium` | 27.686 | 97.322 | Ribosome | 3.52× | 3,456 / 3,536 | 1 / 2 |

Ribosome has lower median time at 10,000 and 1,000,000 bases, and the sample ranges do not overlap. `bio` has lower median time at 100 bases.
Ribosome makes one allocation, the protein, for every input. It allocates fewer bytes than `bio` for all five inputs.

Each Ribosome call compiles the codon table before it translates. This step takes most of the time at 100 bases, and it does not depend on the sequence length.
A caller can compile a `Translator` once and reuse it for many sequences. The cases do not measure that use.
Random input with 14 equally frequent symbols is an extreme case. About 98 percent of its codons have an ambiguity symbol.

The previous run measured the older Ribosome translation with the same inputs, case boundaries, and environment:

| Input | Previous Ribosome µs/op | Current Ribosome µs/op | Time ratio | allocs/op previous / current |
| --- | ---: | ---: | ---: | ---: |
| `unamb-small` | 4.168 | 0.780 | 5.35× | 200 / 1 |
| `unamb-medium` | 403.269 | 5.383 | 74.92× | 20,000 / 1 |
| `unamb-large` | 41,068.857 | 451.363 | 90.99× | 2,000,000 / 1 |
| `amb-small` | 20.176 | 0.931 | 21.68× | 473 / 1 |
| `amb-medium` | 2,569.706 | 27.686 | 92.81× | 55,829 / 1 |

The `bio` translation medians of the two runs differ by less than 4 percent.
Sequences of 15 bases or fewer are slower than before, because the compile step takes about 0.7 µs. The recorded cases do not include this length.

## FASTA file read with retention

Each operation opens, reads, parses, and closes the file. It retains all records. Both adapters return full headers and uppercase sequences.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 13,012.816 | 1,244.904 | fastx | 10.45× | 23,543,801 / 713,150 | 12,531 / 128 |
| `datasetB-small` | 13,350.046 | 1,188.142 | fastx | 11.24× | 30,349,973 / 675,917 | 10,182 / 57 |

`fastx` has lower median time, allocated bytes, and allocation count for both fixtures.
The APIs do different internal work: `fastx` validates bases, while Ribosome builds symbol indexes and detects molecule types.
The `fastx` byte count excludes about 31 MB of reader buffers. The preflight allocates these buffers, and the timed loop reuses them from a pool.
These results describe the complete adapters. They do not isolate parser speed or disk speed. The OS file cache is uncontrolled.

## FASTA parse from preloaded bytes

The case parses the same preloaded bytes and retains all records. File input occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 12,727.621 | 1,194.502 | fastx | 10.66× | 23,543,711 / 712,821 | 12,529 / 124 |
| `datasetB-small` * | 13,159.233 | 1,112.376 | fastx | 11.83× | 30,349,884 / 675,587 | 10,180 / 53 |

`fastx` has lower median time, allocated bytes, and allocation count for both fixtures.
The validation, record representation, and buffer pool differences from the file-read cases still apply.

## In-place complement

`bio` changes one private operand. A second application restores the original sequence. The loop has no reset cost.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.220 | 454.99 | 0 | 0 | 0.7% |
| `unamb-medium` | bio | 21.080 | 474.38 | 0 | 0 | 0.7% |
| `unamb-large` | bio | 531.827 | 1,880.34 | 832 | 18 | 4.1% |
| `amb-small` | bio | 0.218 | 459.11 | 0 | 0 | 0.7% |
| `amb-medium` | bio | 20.907 | 478.30 | 0 | 0 | 0.8% |

## In-place reverse complement

`bio` reverses and complements one private operand. A second application restores the original sequence.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.237 | 422.16 | 0 | 0 | 2.4% |
| `unamb-medium` | bio | 22.409 | 446.25 | 0 | 0 | 0.5% |
| `unamb-large` | bio | 781.053 | 1,280.38 | 832 | 18 | 3.4% |
| `amb-small` | bio | 0.239 | 418.95 | 0 | 0 | 1.0% |
| `amb-medium` | bio | 22.614 | 442.19 | 0 | 0 | 2.4% |

## FASTA read without retained records

`fastx` opens, reads, parses, validates, and closes the file. The adapter keeps only record and base counts.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `datasetA-small` | fastx | 604.033 | 1,012.35 | 69,578 | 54 | 3.7% |
| `datasetB-small` | fastx | 487.655 | 1,250.88 | 69,578 | 54 | 7.8% |

## Historical runs

The [run from 2026-12-27, 22:33 UTC](../benchmark/results/20261227T223304Z/summary.md) compared `bio` v0.18.3 with Ribosome before the compiled translation table.
Its Ribosome translation results do not describe the current library. The table in [RNA translation](#rna-translation) uses them as the earlier state.
No other measured library operation changed between that run and the current run.

The [run from 2026-10-11](../benchmark/results/20261011T001502Z/summary.md) compared Ribosome with `bio` v0.9.0 under Go 1.26.6.
Its ratios do not describe the current `bio` release. Do not quote them as current results.

In `bio` v0.9.0, sequence validation started one goroutine for each byte at 10,000 bases or more. This cost was part of the constructor and FASTA cases.
In v0.18.3, validation is serial below 65,536 bytes and uses at most one goroutine for each CPU above that size.

The two historical runs differ in more than the `bio` version. The Go version, the `bio` dependencies, and the module that owns the benchmarks also changed.
The Ribosome library source is identical in both historical runs, but the Ribosome medians changed by factors from 0.44 to 2.36.
A difference between these two runs therefore does not measure the change in `bio` alone.
No run of v0.9.0 under Go 1.27.3 exists.

## Scope of the conclusions

`bio` has the lower median time in most cases. Ribosome has the lower median time for translation of long sequences.
Ribosome makes fewer allocations in every pair without FASTA input.
The FASTA results include different validation and record work in the two libraries.
The results do not establish behavior for other versions, hardware, alphabets, record layouts, or complete CLI transformations.
The measurements do not include FASTA output or peak memory.

See [benchmark methods and reproduction](benchmarks.md) for exact boundaries, correctness checks, provenance limits, and reproduction commands.
