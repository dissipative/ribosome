# Benchmark overview

`github.com/shenwei356/bio` v0.18.3 has the lower median time in 32 of 34 paired comparisons in the current recorded run.
Ribosome has the lower median time only for GC content at 100 bases. Ribosome makes fewer allocations in 25 of 34 pairs.
The tables cover all 80 cases: 34 paired comparisons and 12 cases without a Ribosome counterpart.

The run used Go 1.27.3 on an Apple M1 Pro, darwin/arm64, with eight logical CPUs and `GOMAXPROCS=8`.
Each case has six samples from 2026-12-27. The benchmark interval was 500 ms.
The measured source is commit `28f3b3e` plus the [recorded changes](../benchmark/results/20261227T223304Z/measured.patch).
The [source evidence](../benchmark/results/20261227T223304Z/source.sha256) identifies the exact measured files.

The run from 2026-10-11 used `bio` v0.9.0 and is historical. See [Historical run](#historical-run).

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
The [complete summary](../benchmark/results/20261227T223304Z/summary.md) gives throughput, minima, maxima, and spread for every case.
The [raw results](../benchmark/results/20261227T223304Z/raw.txt) contain all samples.
No statistical significance test was run.

All six samples of a case come from one process. The spread does not show differences between processes or between binaries.
The [comparison limits](benchmarks.md#comparison-limits) describe two such effects in the Ribosome cases.

## DNA construction

The case validates uppercase DNA and returns a sequence value. The string-to-byte conversion for `bio` occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.390 | 0.070 | bio | 5.55× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 37.827 | 4.791 | bio | 7.90× | 0 / 80 | 0 / 1 |
| `unamb-large` | 3,766.942 | 246.470 | bio | 15.28× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.391 | 0.070 | bio | 5.62× | 0 / 80 | 0 / 1 |
| `amb-medium` | 37.986 | 4.795 | bio | 7.92× | 0 / 80 | 0 / 1 |

`bio` has lower median time for all five inputs. Ribosome allocates zero bytes on these uppercase inputs.
`bio` allocates one 80-byte wrapper. At 1,000,000 bases, it also starts eight validation goroutines.

## RNA construction

The case validates uppercase RNA and returns a sequence value. RNA inputs replace each DNA `T` with `U`.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` * | 0.403 | 0.071 | bio | 5.70× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 38.114 | 4.764 | bio | 8.00× | 0 / 80 | 0 / 1 |
| `unamb-large` | 3,798.147 | 247.208 | bio | 15.36× | 0 / 872 | 0 / 19 |
| `amb-small` * | 0.447 | 0.071 | bio | 6.33× | 0 / 80 | 0 / 1 |
| `amb-medium` * | 87.222 | 4.782 | bio | 18.24× | 0 / 80 | 0 / 1 |

`bio` has lower median time for all five inputs. The allocation pattern matches DNA construction.
The Ribosome time for `amb-medium` is 2.3 times the time for `unamb-medium`. The DNA constructor does not show this step.
This step depends on the memory position of the alphabet constant in the test binary. Do not use the 18.24× ratio as a property of the operation.

## Complement with new output

The case replaces each DNA symbol with its complement and returns a new output. Input construction occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.836 | 0.466 | bio | 1.80× | 224 / 672 | 2 / 10 |
| `unamb-medium` | 79.112 | 22.151 | bio | 3.57× | 20,480 / 10,800 | 2 / 10 |
| `unamb-large` | 7,916.726 | 658.077 | bio | 12.03× | 2,015,234 / 1,009,009 | 2 / 28 |
| `amb-small` * | 1.008 | 0.499 | bio | 2.02× | 224 / 800 | 2 / 11 |
| `amb-medium` | 95.036 | 22.701 | bio | 4.19× | 20,480 / 10,928 | 2 / 11 |

`bio` has lower median time for all five inputs. Ribosome has fewer allocations for every input.
Ribosome allocates fewer bytes at 100 bases. `bio` allocates fewer bytes at larger sizes.

## Reverse complement with new output

The case reverses the sequence and replaces each DNA symbol with its complement. Both libraries allocate new output.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` * | 0.926 | 0.703 | bio | 1.32× | 448 / 1,344 | 4 / 20 |
| `unamb-medium` | 83.753 | 24.872 | bio | 3.37× | 40,960 / 21,600 | 4 / 20 |
| `unamb-large` | 8,250.411 | 851.739 | bio | 9.69× | 4,030,466 / 2,017,185 | 4 / 38 |
| `amb-small` | 1.077 | 0.699 | bio | 1.54× | 448 / 1,600 | 4 / 22 |
| `amb-medium` * | 100.535 | 25.167 | bio | 3.99× | 40,960 / 21,856 | 4 / 22 |

`bio` has lower median time for all five inputs. Ribosome has fewer allocations for every input.
Ribosome allocates fewer bytes at 100 bases. `bio` allocates fewer bytes at larger sizes.

## GC content

The case returns the fraction of literal `G` and `C` positions. Input preparation occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.146 | 0.195 | Ribosome | 1.33× | 0 / 48 | 0 / 6 |
| `unamb-medium` | 14.030 | 1.258 | bio | 11.15× | 0 / 48 | 0 / 6 |
| `unamb-large` * | 1,406.937 | 117.153 | bio | 12.01× | 0 / 48 | 0 / 6 |
| `amb-small` | 0.146 | 0.191 | Ribosome | 1.31× | 0 / 48 | 0 / 6 |
| `amb-medium` * | 13.905 | 1.303 | bio | 10.67× | 0 / 48 | 0 / 6 |

Ribosome has lower median time at 100 bases, and the sample ranges do not overlap. `bio` has lower median time at larger sizes.
Ribosome allocates zero bytes in every case, while `bio` allocates 48 bytes across six allocations per operation.

## RNA translation

The case translates RNA with NCBI table 1, frame 1, and all optional flags false. Both APIs retain stops and ignore the partial final codon.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 4.168 | 0.379 | bio | 10.99× | 3,475 / 128 | 200 / 2 |
| `unamb-medium` | 403.269 | 84.573 | bio | 4.77× | 348,212 / 3,536 | 20,000 / 2 |
| `unamb-large` * | 41,068.857 | 8,680.728 | bio | 4.73× | 34,805,129 / 335,952 | 2,000,000 / 2 |
| `amb-small` * | 20.176 | 0.398 | bio | 50.67× | 14,936 / 128 | 473 / 2 |
| `amb-medium` | 2,569.706 | 98.787 | bio | 26.01× | 1,884,230 / 3,536 | 55,829 / 2 |

`bio` has lower median time, allocated bytes, and allocation count for all five inputs.

## FASTA file read with retention

Each operation opens, reads, parses, and closes the file. It retains all records. Both adapters return full headers and uppercase sequences.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` * | 13,221.198 | 1,271.758 | fastx | 10.40× | 23,543,814 / 713,149 | 12,531 / 128 |
| `datasetB-small` | 13,314.438 | 1,158.414 | fastx | 11.49× | 30,349,986 / 675,917 | 10,182 / 57 |

`fastx` has lower median time, allocated bytes, and allocation count for both fixtures.
The APIs do different internal work: `fastx` validates bases, while Ribosome builds symbol indexes and detects molecule types.
The `fastx` byte count excludes about 31 MB of reader buffers. The preflight allocates these buffers, and the timed loop reuses them from a pool.
These results describe the complete adapters. They do not isolate parser speed or disk speed. The OS file cache is uncontrolled.

## FASTA parse from preloaded bytes

The case parses the same preloaded bytes and retains all records. File input occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 12,528.783 | 1,192.653 | fastx | 10.50× | 23,543,712 / 712,822 | 12,529 / 124 |
| `datasetB-small` | 12,831.712 | 1,090.503 | fastx | 11.77× | 30,349,872 / 675,590 | 10,180 / 53 |

`fastx` has lower median time, allocated bytes, and allocation count for both fixtures.
The validation, record representation, and buffer pool differences from the file-read cases still apply.

## In-place complement

`bio` changes one private operand. A second application restores the original sequence. The loop has no reset cost.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.217 | 460.54 | 0 | 0 | 0.7% |
| `unamb-medium` | bio | 20.971 | 476.87 | 0 | 0 | 14.9% |
| `unamb-large` | bio | 586.915 | 1,703.87 | 834 | 18 | 11.9% |
| `amb-small` | bio | 0.216 | 462.56 | 0 | 0 | 14.2% |
| `amb-medium` | bio | 20.634 | 484.63 | 0 | 0 | 1.4% |

## In-place reverse complement

`bio` reverses and complements one private operand. A second application restores the original sequence.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.238 | 420.26 | 0 | 0 | 1.8% |
| `unamb-medium` | bio | 22.763 | 439.31 | 0 | 0 | 3.4% |
| `unamb-large` | bio | 786.235 | 1,271.89 | 832 | 18 | 17.1% |
| `amb-small` | bio | 0.243 | 411.96 | 0 | 0 | 2.3% |
| `amb-medium` | bio | 23.117 | 432.58 | 0 | 0 | 6.7% |

## FASTA read without retained records

`fastx` opens, reads, parses, validates, and closes the file. The adapter keeps only record and base counts.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `datasetA-small` | fastx | 585.051 | 1,045.22 | 69,578 | 54 | 4.9% |
| `datasetB-small` | fastx | 503.064 | 1,212.62 | 69,578 | 54 | 17.0% |

## Historical run

The [run from 2026-10-11](../benchmark/results/20261011T001502Z/summary.md) compared Ribosome with `bio` v0.9.0 under Go 1.26.6.
Its ratios do not describe the current `bio` release. Do not quote them as current results.

In `bio` v0.9.0, sequence validation started one goroutine for each byte at 10,000 bases or more. This cost was part of the constructor and FASTA cases.
In v0.18.3, validation is serial below 65,536 bytes and uses at most one goroutine for each CPU above that size.

The two runs differ in more than the `bio` version. The Go version, the `bio` dependencies, and the module that owns the benchmarks also changed.
The Ribosome library source is identical in both runs, but the Ribosome medians changed by factors from 0.44 to 2.36.
A difference between the two runs therefore does not measure the change in `bio` alone.
No run of v0.9.0 under Go 1.27.3 exists.

## Scope of the conclusions

`bio` has the lower median time in most cases, and Ribosome has lower allocation costs in several of the same cases.
The FASTA results include different validation and record work in the two libraries.
The results do not establish behavior for other versions, hardware, alphabets, record layouts, or complete CLI transformations.
The measurements do not include FASTA output or peak memory.

See [benchmark methods and reproduction](benchmarks.md) for exact boundaries, correctness checks, provenance limits, and reproduction commands.
