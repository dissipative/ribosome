# Benchmark overview

Ribosome and `github.com/shenwei356/bio` v0.9.0 show different time and allocation costs in this recorded run.
The tables cover all 80 cases: 34 paired comparisons and 12 cases without a Ribosome counterpart.

The run used Go 1.26.6 on an Apple M1 Pro, darwin/arm64, with eight logical CPUs and `GOMAXPROCS=8`.
Each case has six samples from 2026-10-11. The benchmark interval was 500 ms.
The measured source became local commit `f953d6b`.
The [source evidence](../benchmark/results/20261011T001502Z/source.sha256) identifies the exact measured files.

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
The [complete summary](../benchmark/results/20261011T001502Z/summary.md) gives throughput, minima, maxima, and spread for every case.
The [raw results](../benchmark/results/20261011T001502Z/raw.txt) contain all samples.
No statistical significance test was run.

## DNA construction

The case validates uppercase DNA and returns a sequence value. The string-to-byte conversion for `bio` occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` * | 0.367 | 0.077 | bio | 4.74× | 0 / 80 | 0 / 1 |
| `unamb-medium` * | 35.833 | 7,497.910 | Ribosome | 209.25× | 0 / 1,366,099 | 0 / 20,007 |
| `unamb-large` * | 3,494.429 | 771,339.938 | Ribosome | 220.73× | 0 / 136,011,088 | 0 / 2,000,007 |
| `amb-small` | 0.405 | 0.082 | bio | 4.91× | 0 / 80 | 0 / 1 |
| `amb-medium` | 86.894 | 7,469.971 | Ribosome | 85.97× | 0 / 1,366,090 | 0 / 20,007 |

`bio` has lower median time at 100 bases. Ribosome has lower median time at 10,000 and 1,000,000 bases.
Ribosome allocates zero bytes on these uppercase inputs. `bio` starts one validation goroutine per byte at 10,000 bases or more.

## RNA construction

The case validates uppercase RNA and returns a sequence value. RNA inputs replace each DNA `T` with `U`.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.386 | 0.083 | bio | 4.62× | 0 / 80 | 0 / 1 |
| `unamb-medium` * | 36.947 | 7,551.910 | Ribosome | 204.40× | 0 / 1,366,093 | 0 / 20,007 |
| `unamb-large` * | 3,682.863 | 776,742.458 | Ribosome | 210.91× | 0 / 136,011,088 | 0 / 2,000,007 |
| `amb-small` | 0.389 | 0.085 | bio | 4.60× | 0 / 80 | 0 / 1 |
| `amb-medium` | 36.968 | 7,673.693 | Ribosome | 207.58× | 0 / 1,366,092 | 0 / 20,007 |

The time pattern matches DNA construction. Ribosome allocates zero bytes, while `bio` allocates a wrapper and validation work.

## Complement with new output

The case replaces each DNA symbol with its complement and returns a new output. Input construction occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` * | 0.788 | 0.499 | bio | 1.58× | 224 / 672 | 2 / 10 |
| `unamb-medium` | 76.384 | 21.565 | bio | 3.54× | 20,480 / 11,632 | 2 / 28 |
| `unamb-large` * | 7,548.988 | 624.874 | bio | 12.08× | 2,015,232 / 1,009,010 | 2 / 28 |
| `amb-small` | 0.779 | 0.507 | bio | 1.54× | 224 / 800 | 2 / 11 |
| `amb-medium` * | 75.041 | 22.096 | bio | 3.40× | 20,480 / 11,760 | 2 / 29 |

`bio` has lower median time for all five inputs. Ribosome has fewer allocations for every input.
Ribosome allocates fewer bytes at 100 bases. `bio` allocates fewer bytes at larger sizes.

## Reverse complement with new output

The case reverses the sequence and replaces each DNA symbol with its complement. Both libraries allocate new output.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.902 | 0.805 | bio | 1.12× | 448 / 1,344 | 4 / 20 |
| `unamb-medium` * | 86.422 | 31.387 | bio | 2.75× | 40,960 / 22,432 | 4 / 38 |
| `unamb-large` | 8,470.978 | 1,082.065 | bio | 7.83× | 4,030,464 / 2,017,185 | 4 / 38 |
| `amb-small` | 0.906 | 0.835 | bio | 1.08× | 448 / 1,600 | 4 / 22 |
| `amb-medium` | 85.703 | 30.732 | bio | 2.79× | 40,960 / 22,688 | 4 / 40 |

`bio` has lower median time for all five inputs. Ribosome has fewer allocations for every input.
Ribosome allocates fewer bytes at 100 bases. `bio` allocates fewer bytes at larger sizes.

## GC content

The case returns the fraction of literal `G` and `C` positions. Input preparation occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` * | 0.157 | 0.209 | Ribosome (ranges overlap) | 1.34× | 0 / 48 | 0 / 6 |
| `unamb-medium` | 13.999 | 1.296 | bio | 10.80× | 0 / 48 | 0 / 6 |
| `unamb-large` | 1,395.611 | 119.677 | bio | 11.66× | 0 / 48 | 0 / 6 |
| `amb-small` * | 0.157 | 0.208 | Ribosome (ranges overlap) | 1.33× | 0 / 48 | 0 / 6 |
| `amb-medium` | 14.030 | 1.323 | bio | 10.60× | 0 / 48 | 0 / 6 |

Ribosome has lower median time at 100 bases, but the sample ranges overlap. These small cases have no clear time winner.
`bio` has lower median time at larger sizes. Ribosome allocates zero bytes in every case, while `bio` allocates 48 bytes across six allocations per operation.

## RNA translation

The case translates RNA with NCBI table 1, frame 1, and all optional flags false. Both APIs retain stops and ignore the partial final codon.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 5.198 | 0.398 | bio | 13.06× | 3,475 / 128 | 200 / 2 |
| `unamb-medium` * | 529.991 | 85.178 | bio | 6.22× | 348,211 / 3,536 | 20,000 / 2 |
| `unamb-large` | 52,136.060 | 8,618.371 | bio | 6.05× | 34,805,096 / 335,952 | 2,000,000 / 2 |
| `amb-small` * | 23.023 | 0.413 | bio | 55.68× | 15,112 / 128 | 479 / 2 |
| `amb-medium` | 2,894.267 | 99.341 | bio | 29.13× | 1,893,994 / 3,536 | 56,162 / 2 |

`bio` has lower median time, allocated bytes, and allocation count for all five inputs.
The `bio` ambiguous 100-base case has 114.7 percent time spread. Treat its median ratio as a variable observation.

## FASTA file read with retention

Each operation opens, reads, parses, and closes the file. It retains all records. Both adapters return full headers and uppercase sequences.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 14,676.485 | 404,888.823 | Ribosome | 27.59× | 23,543,792 / 106,881,920 | 12,531 / 1,095,695 |
| `datasetB-small` | 15,727.584 | 453,208.480 | Ribosome | 28.82× | 30,349,950 / 113,793,524 | 10,182 / 1,199,935 |

Ribosome has lower median time, allocated bytes, and allocation count for both fixtures.
The APIs do different internal work: `fastx` validates bases, while Ribosome builds symbol indexes and detects molecule types.
These results describe the complete adapters. They do not isolate parser speed or disk speed. The OS file cache is uncontrolled.

## FASTA parse from preloaded bytes

The case parses the same preloaded bytes and retains all records. File input occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 14,263.703 | 416,463.938 | Ribosome | 29.20× | 23,543,698 / 78,569,888 | 12,529 / 1,095,689 |
| `datasetB-small` | 15,783.331 | 449,465.312 | Ribosome | 28.48× | 30,349,867 / 85,481,632 | 10,180 / 1,199,930 |

Ribosome has lower median time, allocated bytes, and allocation count for both fixtures.
The validation and record representation differences from the file-read cases still apply.

## In-place complement

`bio` changes one private operand. A second application restores the original sequence. The loop has no reset cost.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.216 | 462.91 | 0 | 0 | 9.7% |
| `unamb-medium` | bio | 18.684 | 535.34 | 832 | 18 | 75.1% |
| `unamb-large` | bio | 552.119 | 1,811.26 | 832 | 18 | 7.1% |
| `amb-small` | bio | 0.220 | 454.10 | 0 | 0 | 9.9% |
| `amb-medium` | bio | 17.904 | 558.53 | 832 | 18 | 3.7% |

## In-place reverse complement

`bio` reverses and complements one private operand. A second application restores the original sequence.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.244 | 410.57 | 0 | 0 | 0.6% |
| `unamb-medium` | bio | 24.374 | 410.27 | 832 | 18 | 3.8% |
| `unamb-large` | bio | 824.987 | 1,212.14 | 832 | 18 | 3.7% |
| `amb-small` | bio | 0.251 | 398.83 | 0 | 0 | 69.3% |
| `amb-medium` | bio | 24.306 | 411.42 | 832 | 18 | 10.2% |

## FASTA read without retained records

`fastx` opens, reads, parses, validates, and closes the file. The adapter keeps only record and base counts.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `datasetA-small` | fastx | 416,845.052 | 1.46 | 106,238,228 | 1,095,620 | 81.9% |
| `datasetB-small` | fastx | 452,511.177 | 1.35 | 113,187,176 | 1,199,932 | 9.8% |

## Scope of the conclusions

No package wins every dimension. Ribosome has lower allocation costs in several cases, while `bio` has lower operation time in several others.
The constructor and FASTA results include the validation architecture of `bio` v0.9.0.
The results do not establish behavior for other versions, hardware, alphabets, record layouts, or complete CLI transformations.
The measurements do not include FASTA output or peak memory.

See [benchmark methods and reproduction](benchmarks.md) for exact boundaries, correctness checks, provenance limits, and reproduction commands.
