# Benchmark overview

Ribosome has the lower median time in 31 of 39 paired comparisons with `github.com/shenwei356/bio` v0.18.3 in the current recorded run.
`bio` has the lower median time in the other eight pairs:

- DNA and RNA construction at 1,000,000 bases. The medians differ by 0.4 percent or less, and the sample ranges overlap.
- Translation of one frame at 100 bases, in two pairs.
- FASTA input, in four pairs.

Ribosome makes fewer allocations and allocates fewer bytes in 35 of 39 pairs. The four exceptions are the FASTA pairs.
The tables cover all 90 cases: 39 paired comparisons and 12 cases without a Ribosome counterpart.

The run used Go 1.27.3 on an Apple M1 Pro, darwin/arm64, with eight logical CPUs and `GOMAXPROCS=8`.
Each case has six samples from 2026-12-27, 23:35 UTC. The benchmark interval was 500 ms.
The measured source is commit `575be9c` plus the [changes in tracked files](../benchmark/results/20261227T233553Z/measured.patch) and five new files, such as `pkg/sequence/frames.go` and `pkg/sequence/symbols.go`.
The [source evidence](../benchmark/results/20261227T233553Z/source.sha256) identifies the exact measured files.

Three older runs are historical. See [Historical runs](#historical-runs).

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
The [complete summary](../benchmark/results/20261227T233553Z/summary.md) gives throughput, minima, maxima, and spread for every case.
The [raw results](../benchmark/results/20261227T233553Z/raw.txt) contain all samples.
No statistical significance test was run.

All six samples of a case come from one process. The spread does not show differences between processes or between binaries.
The [comparison limits](benchmarks.md#comparison-limits) describe such effects in both libraries.

## DNA construction

The case validates uppercase DNA and returns a sequence value. The string-to-byte conversion for `bio` occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.026 | 0.082 | Ribosome | 3.14× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 2.369 | 6.252 | Ribosome | 2.64× | 0 / 80 | 0 / 1 |
| `unamb-large` | 241.337 | 240.427 | bio | 1.00× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.026 | 0.082 | Ribosome | 3.16× | 0 / 80 | 0 / 1 |
| `amb-medium` | 2.399 | 6.245 | Ribosome | 2.60× | 0 / 80 | 0 / 1 |

Ribosome has lower median time at 100 and 10,000 bases. At 1,000,000 bases, the medians are equal within 0.4 percent, and the sample ranges overlap.
Ribosome uses one goroutine for each size. At 1,000,000 bases, `bio` uses eight validation goroutines.
Ribosome allocates zero bytes on these uppercase inputs. `bio` allocates one 80-byte wrapper, and more for its goroutines at 1,000,000 bases.

Do not use the 2.6× ratios at 10,000 bases as a property of the operation. The `bio` time depends on the binary:
it is 6.3 µs in the binary of this run and 4.7 µs in two other binaries with the same `bio` source. With 4.7 µs, the ratio is 2.0×.

## RNA construction

The case validates uppercase RNA and returns a sequence value. RNA inputs replace each DNA `T` with `U`.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.026 | 0.082 | Ribosome | 3.18× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 2.370 | 6.244 | Ribosome | 2.63× | 0 / 80 | 0 / 1 |
| `unamb-large` | 241.307 | 240.666 | bio | 1.00× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.026 | 0.082 | Ribosome | 3.14× | 0 / 80 | 0 / 1 |
| `amb-medium` | 2.370 | 6.250 | Ribosome | 2.64× | 0 / 80 | 0 / 1 |

The result matches DNA construction. The medians at 1,000,000 bases differ by 0.3 percent, and the sample ranges overlap.
The limit for the `bio` time at 10,000 bases also applies here.
The previous run had a separate, slower level for `amb-medium` in the Ribosome constructor. The byte table removed this step.

## Complement with new output

The case replaces each DNA symbol with its complement and returns a new output. Input construction occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.070 | 0.442 | Ribosome | 6.28× | 112 / 672 | 1 / 10 |
| `unamb-medium` | 4.823 | 21.995 | Ribosome | 4.56× | 10,240 / 10,800 | 1 / 10 |
| `unamb-large` | 434.719 | 617.539 | Ribosome | 1.42× | 1,007,617 / 1,009,009 | 1 / 28 |
| `amb-small` | 0.070 | 0.471 | Ribosome | 6.70× | 112 / 800 | 1 / 11 |
| `amb-medium` | 4.874 | 22.168 | Ribosome | 4.55× | 10,240 / 10,928 | 1 / 11 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation, the result.
At 1,000,000 bases, Ribosome uses one goroutine, and `bio` splits the work across eight goroutines. The ratio is smallest at this size.

## Reverse complement with new output

The case reverses the sequence and replaces each DNA symbol with its complement. Both libraries allocate new output.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.073 | 0.628 | Ribosome | 8.63× | 112 / 1,344 | 1 / 20 |
| `unamb-medium` | 5.347 | 24.401 | Ribosome | 4.56× | 10,240 / 21,600 | 1 / 20 |
| `unamb-large` | 512.915 | 832.660 | Ribosome | 1.62× | 1,007,617 / 2,017,185 | 1 / 38 |
| `amb-small` | 0.073 | 0.654 | Ribosome | 9.00× | 112 / 1,600 | 1 / 22 |
| `amb-medium` | 5.327 | 24.410 | Ribosome | 4.58× | 10,240 / 21,856 | 1 / 22 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation, the result.
`bio` copies the sequence twice. The goroutines of limit 7 apply to `bio` at 1,000,000 bases.

## GC content

The case returns the fraction of literal `G` and `C` positions. Input preparation occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` * | 0.046 | 0.192 | Ribosome | 4.16× | 0 / 48 | 0 / 6 |
| `unamb-medium` | 0.779 | 1.252 | Ribosome | 1.61× | 0 / 48 | 0 / 6 |
| `unamb-large` | 77.696 | 116.682 | Ribosome | 1.50× | 0 / 48 | 0 / 6 |
| `amb-small` * | 0.046 | 0.191 | Ribosome | 4.16× | 0 / 48 | 0 / 6 |
| `amb-medium` | 0.779 | 1.250 | Ribosome | 1.60× | 0 / 48 | 0 / 6 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap.
Both libraries use the byte count of the Go standard library. Ribosome uses it from 128 bases and makes four counts, and `bio` makes six, because it also counts `S`.
Ribosome allocates zero bytes in every case, while `bio` allocates 48 bytes across six allocations per operation.

## RNA translation

The case translates RNA with NCBI table 1, frame 1, and all optional flags false. Both APIs retain stops and ignore the partial final codon.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.750 | 0.358 | bio | 2.09× | 48 / 128 | 1 / 2 |
| `unamb-medium` | 5.293 | 83.428 | Ribosome | 15.76× | 3,456 / 3,536 | 1 / 2 |
| `unamb-large` | 454.606 | 8,525.011 | Ribosome | 18.75× | 335,872 / 335,952 | 1 / 2 |
| `amb-small` | 0.919 | 0.375 | bio | 2.45× | 48 / 128 | 1 / 2 |
| `amb-medium` | 34.583 | 95.671 | Ribosome | 2.77× | 3,456 / 3,536 | 1 / 2 |

Ribosome has lower median time at 10,000 and 1,000,000 bases, and the sample ranges do not overlap. `bio` has lower median time at 100 bases.
Ribosome makes one allocation, the protein, for every input. It allocates fewer bytes than `bio` for all five inputs.

Each Ribosome call compiles the codon table before it translates. This step takes most of the time at 100 bases, and it does not depend on the sequence length.
A caller can compile a `Translator` once and reuse it for many sequences. The six-frame cases measure that use.
Random input with 14 equally frequent symbols is an extreme case. About 98 percent of its codons have an ambiguity symbol.

The Ribosome translation loop did not change from the previous run. The `amb-medium` median changed from 27.7 to 34.6 µs.
The [comparison limits](benchmarks.md#comparison-limits) show that the position of the code in the binary causes a difference of this type.

## Six-frame translation

The case translates frames 1, 2, 3, -1, -2, and -3 of DNA with NCBI table 1 and returns six new proteins.
The codon tables of both libraries are ready before the timer starts.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.449 | 2.931 | Ribosome | 6.53× | 256 / 768 | 6 / 12 |
| `unamb-medium` | 32.089 | 560.337 | Ribosome | 17.46× | 20,736 / 21,216 | 6 / 12 |
| `unamb-large` | 3,122.028 | 55,830.965 | Ribosome | 17.88× | 2,015,233 / 2,015,712 | 6 / 12 |
| `amb-small` | 1.296 | 2.912 | Ribosome | 2.25× | 256 / 2,368 | 6 / 34 |
| `amb-medium` | 304.752 | 611.926 | Ribosome | 2.01× | 20,736 / 43,072 | 6 / 34 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation for each protein.
A caller that reuses one buffer makes no allocation. A caller that compiles a new `Translator` for each sequence adds about 0.7 µs, which is more than the 100-base time.

The `bio` reverse frames do not complement ambiguity symbols and give wrong amino acids for such codons.
For the ambiguity inputs, the `bio` case therefore translates the forward frames of one `RevCom` result. See [Six frames](benchmarks.md#six-frames).

## Change from the previous run

The [previous run](../benchmark/results/20261227T230352Z/summary.md) measured the Ribosome operations before the byte tables, with the same inputs, case boundaries, and environment.
Six-frame translation did not exist in that run. The operations of the FASTA cases did not change.

| Operation | Input | Previous µs/op | Current µs/op | Time ratio | allocs/op previous / current |
| --- | --- | ---: | ---: | ---: | ---: |
| `NewDNA` | `unamb-small` | 0.395 | 0.026 | 15.05× | 0 / 0 |
| `NewDNA` | `unamb-medium` | 37.981 | 2.369 | 16.03× | 0 / 0 |
| `NewDNA` | `unamb-large` | 3,866.664 | 241.337 | 16.02× | 0 / 0 |
| `NewDNA` | `amb-small` | 0.396 | 0.026 | 15.25× | 0 / 0 |
| `NewDNA` | `amb-medium` | 38.221 | 2.399 | 15.93× | 0 / 0 |
| `NewRNA` | `unamb-small` | 0.409 | 0.026 | 15.81× | 0 / 0 |
| `NewRNA` | `unamb-medium` | 39.127 | 2.370 | 16.51× | 0 / 0 |
| `NewRNA` | `unamb-large` | 3,950.506 | 241.307 | 16.37× | 0 / 0 |
| `NewRNA` | `amb-small` | 0.458 | 0.026 | 17.56× | 0 / 0 |
| `NewRNA` | `amb-medium` | 88.646 | 2.370 | 37.40× | 0 / 0 |
| `Complement` | `unamb-small` | 0.843 | 0.070 | 11.97× | 2 / 1 |
| `Complement` | `unamb-medium` | 81.070 | 4.823 | 16.81× | 2 / 1 |
| `Complement` | `unamb-large` | 7,970.543 | 434.719 | 18.33× | 2 / 1 |
| `Complement` | `amb-small` | 0.847 | 0.070 | 12.05× | 2 / 1 |
| `Complement` | `amb-medium` | 80.059 | 4.874 | 16.43× | 2 / 1 |
| `ReverseComplement` | `unamb-small` | 0.906 | 0.073 | 12.45× | 4 / 1 |
| `ReverseComplement` | `unamb-medium` | 85.112 | 5.347 | 15.92× | 4 / 1 |
| `ReverseComplement` | `unamb-large` | 8,370.585 | 512.915 | 16.32× | 4 / 1 |
| `ReverseComplement` | `amb-small` | 0.922 | 0.073 | 12.69× | 4 / 1 |
| `ReverseComplement` | `amb-medium` | 85.060 | 5.327 | 15.97× | 4 / 1 |
| `GCContent` | `unamb-small` | 0.149 | 0.046 | 3.23× | 0 / 0 |
| `GCContent` | `unamb-medium` | 14.132 | 0.779 | 18.13× | 0 / 0 |
| `GCContent` | `unamb-large` | 1,408.629 | 77.696 | 18.13× | 0 / 0 |
| `GCContent` | `amb-small` | 0.148 | 0.046 | 3.24× | 0 / 0 |
| `GCContent` | `amb-medium` | 14.181 | 0.779 | 18.19× | 0 / 0 |
| `Translate` | `unamb-small` | 0.780 | 0.750 | 1.04× | 1 / 1 |
| `Translate` | `unamb-medium` | 5.383 | 5.293 | 1.02× | 1 / 1 |
| `Translate` | `unamb-large` | 451.363 | 454.606 | 0.99× | 1 / 1 |
| `Translate` | `amb-small` | 0.931 | 0.919 | 1.01× | 1 / 1 |
| `Translate` | `amb-medium` | 27.686 | 34.583 | 0.80× | 1 / 1 |

A ratio above one means that the current library takes less time. The `Translate` rows have no source change in the translation loop.
The complement of one single base takes 22 ns instead of 10 ns. The recorded cases do not include this length.

## FASTA file read with retention

Each operation opens, reads, parses, and closes the file. It retains all records. Both adapters return full headers and uppercase sequences.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 12,389.522 | 1,249.638 | fastx | 9.91× | 23,543,807 / 713,150 | 12,531 / 128 |
| `datasetB-small` | 12,852.935 | 1,128.582 | fastx | 11.39× | 30,349,975 / 675,918 | 10,182 / 57 |

`fastx` has lower median time, allocated bytes, and allocation count for both fixtures.
The APIs do different internal work: `fastx` validates bases, while Ribosome builds symbol indexes and detects molecule types.
The `fastx` byte count excludes about 31 MB of reader buffers. The preflight allocates these buffers, and the timed loop reuses them from a pool.
These results describe the complete adapters. They do not isolate parser speed or disk speed. The OS file cache is uncontrolled.

## FASTA parse from preloaded bytes

The case parses the same preloaded bytes and retains all records. File input occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 12,047.541 | 1,209.330 | fastx | 9.96× | 23,543,706 / 712,821 | 12,529 / 124 |
| `datasetB-small` | 12,450.659 | 1,079.879 | fastx | 11.53× | 30,349,887 / 675,590 | 10,180 / 53 |

`fastx` has lower median time, allocated bytes, and allocation count for both fixtures.
The validation, record representation, and buffer pool differences from the file-read cases still apply.

## In-place complement

`bio` changes one private operand. A second application restores the original sequence. The loop has no reset cost.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.217 | 460.80 | 0 | 0 | 3.5% |
| `unamb-medium` | bio | 20.854 | 479.51 | 0 | 0 | 3.4% |
| `unamb-large` | bio | 530.833 | 1,883.84 | 832 | 18 | 9.1% |
| `amb-small` | bio | 0.214 | 466.64 | 0 | 0 | 0.5% |
| `amb-medium` | bio | 20.567 | 486.23 | 0 | 0 | 0.6% |

## In-place reverse complement

`bio` reverses and complements one private operand. A second application restores the original sequence.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.234 | 428.06 | 0 | 0 | 0.5% |
| `unamb-medium` | bio | 22.196 | 450.53 | 0 | 0 | 0.2% |
| `unamb-large` | bio | 777.521 | 1,286.18 | 832 | 18 | 2.3% |
| `amb-small` | bio | 0.237 | 422.55 | 0 | 0 | 1.5% |
| `amb-medium` | bio | 22.262 | 449.20 | 0 | 0 | 1.5% |

## FASTA read without retained records

`fastx` opens, reads, parses, validates, and closes the file. The adapter keeps only record and base counts.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `datasetA-small` | fastx | 639.578 | 956.07 | 69,578 | 54 | 0.6% |
| `datasetB-small` | fastx | 471.406 | 1,294.00 | 69,578 | 54 | 0.7% |

## Historical runs

The [run from 2026-12-27, 23:03 UTC](../benchmark/results/20261227T230352Z/summary.md) compared `bio` v0.18.3 with Ribosome before the byte tables.
Its Ribosome results for constructors, complement, reverse complement, and GC content do not describe the current library.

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
`bio` has the lower median time for one-frame translation at 100 bases and for FASTA input.
Construction at 1,000,000 bases shows no difference: one Ribosome goroutine against eight `bio` goroutines.
The FASTA results include different validation and record work in the two libraries.
The results do not establish behavior for other versions, hardware, alphabets, record layouts, or complete CLI transformations.
The measurements do not include FASTA output or peak memory.

See [benchmark methods and reproduction](benchmarks.md) for exact boundaries, correctness checks, provenance limits, and reproduction commands.
