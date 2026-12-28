# Benchmark overview

Ribosome has the lower median time in 37 of 41 paired comparisons with `github.com/shenwei356/bio` v0.18.3 in the current recorded run.
`bio` has the lower median time in the other four pairs:

- Translation of one frame at 100 bases, in two pairs.
- FASTA read of one record at a time for `datasetB-small`. The medians differ by 3 percent.
- RNA construction at 1,000,000 bases.

DNA and RNA construction at 1,000,000 bases show no winner. The medians differ by 0.3 percent or less, and the sample ranges overlap.

Ribosome makes fewer allocations in all 41 pairs.
It allocates fewer bytes in 35 of 41 pairs. The six exceptions are the FASTA pairs.
The tables cover all 92 cases: 41 paired comparisons and 10 cases without a Ribosome counterpart.

A separate run compares the complete command `ribosome translate` with `seqkit translate` v2.14.0.
The outputs are equal, and Ribosome has the lower time and the lower peak memory in all measured cases.
See [FASTA to protein FASTA against SeqKit](#fasta-to-protein-fasta-against-seqkit).

![Translation speed of Ribosome and bio for ten inputs](charts/library.svg)

![Speed and peak memory of ribosome translate and seqkit translate for 14 cases](charts/command.svg)

The run used Go 1.27.3 on an Apple M1 Pro, darwin/arm64, with eight logical CPUs and `GOMAXPROCS=8`.
Each case has six samples from 2026-12-28, 16:23 UTC. The benchmark interval was 500 ms.
The measured source is commit `ed99d9a` without a change.
The [source evidence](../benchmark/results/20261228T162337Z/source.sha256) identifies the exact measured files.

Seven older runs are historical. See [Historical runs](#historical-runs).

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
The [complete summary](../benchmark/results/20261228T162337Z/summary.md) gives throughput, minima, maxima, and spread for every case.
The [raw results](../benchmark/results/20261228T162337Z/raw.txt) contain all samples.
No statistical significance test was run.

All six samples of a case come from one process. The spread does not show differences between processes or between binaries.
The [comparison limits](benchmarks.md#comparison-limits) describe such effects in both libraries.

## DNA construction

The case validates uppercase DNA and returns a sequence value. The string-to-byte conversion for `bio` occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.026 | 0.066 | Ribosome | 2.51× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 2.372 | 4.699 | Ribosome | 1.98× | 0 / 80 | 0 / 1 |
| `unamb-large` | 241.139 | 241.232 | Ribosome | 1.00× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.026 | 0.066 | Ribosome | 2.51× | 0 / 80 | 0 / 1 |
| `amb-medium` | 2.370 | 4.694 | Ribosome | 1.98× | 0 / 80 | 0 / 1 |

Ribosome has lower median time at 100 and 10,000 bases. At 1,000,000 bases, the medians are equal within 0.3 percent.
Ribosome uses one goroutine for each size. At 1,000,000 bases, `bio` uses eight validation goroutines.
Ribosome allocates zero bytes on these uppercase inputs. `bio` allocates one 80-byte wrapper, and more for its goroutines at 1,000,000 bases.

Do not use the 2.0× ratios at 10,000 bases as a property of the operation. The `bio` time depends on the binary:
it is 4.7 µs in the binary of this run. In the four runs before, it was 6.2 to 6.5 µs with the same `bio` source. With 6.5 µs, the ratio is 2.7×.

## RNA construction

The case validates uppercase RNA and returns a sequence value. RNA inputs replace each DNA `T` with `U`.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.026 | 0.066 | Ribosome | 2.54× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 2.370 | 4.694 | Ribosome | 1.98× | 0 / 80 | 0 / 1 |
| `unamb-large` | 241.153 | 240.563 | bio | 1.00× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.026 | 0.066 | Ribosome | 2.55× | 0 / 80 | 0 / 1 |
| `amb-medium` | 2.371 | 4.699 | Ribosome | 1.98× | 0 / 80 | 0 / 1 |

The result matches DNA construction. The medians at 1,000,000 bases differ by 0.2 percent.
The limit for the `bio` time at 10,000 bases also applies here.

## Complement with new output

The case replaces each DNA symbol with its complement and returns a new output. Input construction occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.071 | 0.445 | Ribosome | 6.25× | 112 / 672 | 1 / 10 |
| `unamb-medium` | 4.819 | 21.997 | Ribosome | 4.57× | 10,240 / 10,800 | 1 / 10 |
| `unamb-large` | 435.223 | 619.693 | Ribosome | 1.42× | 1,007,617 / 1,009,011 | 1 / 28 |
| `amb-small` | 0.070 | 0.473 | Ribosome | 6.74× | 112 / 800 | 1 / 11 |
| `amb-medium` | 4.891 | 22.224 | Ribosome | 4.54× | 10,240 / 10,928 | 1 / 11 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation, the result.
At 1,000,000 bases, Ribosome uses one goroutine, and `bio` splits the work across eight goroutines. The ratio is smallest at this size.

## Reverse complement with new output

The case reverses the sequence and replaces each DNA symbol with its complement. Both libraries allocate new output.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.077 | 0.675 | Ribosome | 8.73× | 112 / 1,344 | 1 / 20 |
| `unamb-medium` | 5.603 | 25.056 | Ribosome | 4.47× | 10,240 / 21,600 | 1 / 20 |
| `unamb-large` | 523.976 | 859.942 | Ribosome | 1.64× | 1,007,620 / 2,017,189 | 1 / 38 |
| `amb-small` | 0.076 | 0.723 | Ribosome | 9.48× | 112 / 1,600 | 1 / 22 |
| `amb-medium` | 5.662 | 25.212 | Ribosome | 4.45× | 10,240 / 21,856 | 1 / 22 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation, the result.
`bio` copies the sequence twice. The goroutines of limit 7 apply to `bio` at 1,000,000 bases.

## GC content

The case returns the fraction of literal `G` and `C` positions. Input preparation occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` * | 0.046 | 0.191 | Ribosome | 4.12× | 0 / 48 | 0 / 6 |
| `unamb-medium` | 0.779 | 1.250 | Ribosome | 1.60× | 0 / 48 | 0 / 6 |
| `unamb-large` | 77.704 | 116.707 | Ribosome | 1.50× | 0 / 48 | 0 / 6 |
| `amb-small` * | 0.046 | 0.191 | Ribosome | 4.12× | 0 / 48 | 0 / 6 |
| `amb-medium` | 0.780 | 1.248 | Ribosome | 1.60× | 0 / 48 | 0 / 6 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap.
Both libraries use the byte count of the Go standard library. Ribosome uses it from 128 bases and makes four counts, and `bio` makes six, because it also counts `S`.
Ribosome allocates zero bytes in every case, while `bio` allocates 48 bytes across six allocations per operation.

## RNA translation

The case translates RNA with NCBI table 1, frame 1, and all optional flags false. Both APIs retain stops and ignore the partial final codon.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.757 | 0.361 | bio | 2.10× | 48 / 128 | 1 / 2 |
| `unamb-medium` | 5.359 | 83.585 | Ribosome | 15.60× | 3,456 / 3,536 | 1 / 2 |
| `unamb-large` | 456.438 | 8,473.297 | Ribosome | 18.56× | 335,872 / 335,952 | 1 / 2 |
| `amb-small` * | 0.939 | 0.379 | bio | 2.47× | 48 / 128 | 1 / 2 |
| `amb-medium` * | 29.602 | 96.689 | Ribosome | 3.27× | 3,456 / 3,536 | 1 / 2 |

Ribosome has lower median time at 10,000 and 1,000,000 bases, and the sample ranges do not overlap. `bio` has lower median time at 100 bases.
Ribosome makes one allocation, the protein, for every input. It allocates fewer bytes than `bio` for all five inputs.

Each Ribosome call compiles the codon table before it translates. This step takes most of the time at 100 bases, and it does not depend on the sequence length.
A caller can compile a `Translator` once and reuse it for many sequences. The six-frame cases measure that use.
Random input with 14 equally frequent symbols is an extreme case. About 98 percent of its codons have an ambiguity symbol.

The `amb-medium` time of Ribosome depends on the position of the code in the binary. It was between 27.7 and 34.6 µs in six runs with the same translation loop.
The [comparison limits](benchmarks.md#comparison-limits) describe this effect.

## Six-frame translation

The case translates frames 1, 2, 3, -1, -2, and -3 of DNA with NCBI table 1 and returns six new proteins.
The codon tables of both libraries are ready before the timer starts.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.461 | 2.992 | Ribosome | 6.49× | 256 / 768 | 6 / 12 |
| `unamb-medium` | 32.667 | 561.539 | Ribosome | 17.19× | 20,736 / 21,216 | 6 / 12 |
| `unamb-large` | 3,140.102 | 55,801.664 | Ribosome | 17.77× | 2,015,233 / 2,015,712 | 6 / 12 |
| `amb-small` | 1.300 | 3.004 | Ribosome | 2.31× | 256 / 2,368 | 6 / 34 |
| `amb-medium` | 305.139 | 613.387 | Ribosome | 2.01× | 20,736 / 43,072 | 6 / 34 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation for each protein.
A caller that reuses one buffer makes no allocation. A caller that compiles a new `Translator` for each sequence adds about 0.7 µs, which is more than the 100-base time.

The `bio` reverse frames do not complement ambiguity symbols and give wrong amino acids for such codons.
For the ambiguity inputs, the `bio` case therefore translates the forward frames of one `RevCom` result. See [Six frames](benchmarks.md#six-frames).

## FASTA file read with retention

Each operation opens, reads, parses, and closes the file. It retains all records. Both adapters return full headers and uppercase sequences.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 445.865 | 1,168.331 | Ribosome | 2.62× | 970,315 / 713,151 | 125 / 128 |
| `datasetB-small` | 840.836 | 1,127.598 | Ribosome | 1.34× | 3,252,129 / 675,918 | 24 / 57 |

Ribosome has lower median time for both fixtures, and the sample ranges do not overlap. It also makes fewer allocations.
`fastx` allocates fewer bytes. Its byte count excludes about 31 MB of reader buffers. The preflight allocates these buffers, and the timed loop reuses them from a pool.
Ribosome has no buffer pool. Its byte count includes a 64 KiB input buffer and a sequence buffer that doubles its capacity up to the longest record.
For `datasetB-small`, one record holds all bases, so this buffer is the largest part of the 3.3 MB.

The adapters do different work. `fastx` validates each base, and Ribosome does not validate in this case.
Ribosome searches each record for whitespace and digits and detects a molecule type for each record. `fastx` parses an ID. The cases with validation in both libraries are in the section about records without retention.
Do not read these ratios as the speed of two equal parsers.
An earlier check with six alternating processes added the validation of each base to the Ribosome adapter. The times were 600.2 µs and 1,011.1 µs.
With this validation, Ribosome was still 2.10× and 1.12× faster than `fastx`. The reader with an alphabet did not change after this check.
These results describe the complete adapters. They do not isolate parser speed or disk speed. The OS file cache is uncontrolled.

## FASTA parse from preloaded bytes

The case parses the same preloaded bytes and retains all records. File input occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 397.921 | 1,132.949 | Ribosome | 2.85× | 970,226 / 712,824 | 123 / 124 |
| `datasetB-small` | 773.404 | 1,079.966 | Ribosome | 1.40× | 3,252,041 / 675,590 | 22 / 53 |

Ribosome has lower median time for both fixtures, and the sample ranges do not overlap.
The validation, record representation, and buffer pool differences from the file-read cases still apply.
With validation in both adapters, the earlier check gave ratios of 2.17× and 1.14×.

## FASTA read without retained records

Each operation opens, reads, parses, and closes the file. Both readers return one record at a time and validate each base. The adapters keep only counts.
Ribosome uses a `FASTAReader` with the DNA alphabet.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 397.056 | 564.788 | Ribosome | 1.42× | 319,592 / 69,578 | 18 / 54 |
| `datasetB-small` | 485.382 | 471.184 | fastx | 1.03× | 2,039,725 / 69,577 | 20 / 54 |

Ribosome has lower median time for `datasetA-small`, which holds 34 records.
For `datasetB-small`, `fastx` has lower median time by 3 percent, and the sample ranges do not overlap.
In an earlier check with ten alternating processes, the medians were 480.7 µs for Ribosome and 472.1 µs for `fastx`, a difference of 2 percent.
The one record of `datasetB-small` has 599,940 bases. `fastx` validates it in parallel, and Ribosome uses one goroutine.
`fastx` reuses its pooled buffers of about 31 MB in each operation. Ribosome allocates its buffers again, 2.0 MB for `datasetB-small`.
A program that reads many records with one `FASTAReader` allocates these buffers one time.

## FASTA to protein FASTA against SeqKit

This section compares two complete processes, not library calls. Each process reads a FASTA file, translates it, and writes protein FASTA to a new file.
The time includes the process start. Both commands write byte-identical files in all 14 cases, and each timed output has the same checksum.

The run used SeqKit v2.14.0 with `bio` v0.15.2, the same Apple M1 Pro, and five samples in alternating order on 2026-12-28, 16:33 UTC.
Both commands used table 1, 60 amino acids in each line, the frame suffix, and `X` for unknown codons.
The measured Ribosome source is commit `ed99d9a` without a change, as in the [source evidence](../benchmark/results/seqkit-20261228T163300Z/source.sha256).
The [complete summary](../benchmark/results/seqkit-20261228T163300Z/summary.md) gives the minimum, the maximum, and the CPU time. The [raw results](../benchmark/results/seqkit-20261228T163300Z/raw.tsv) contain all samples.

| Input | Content |
| --- | --- |
| `short-small`, `short-large` | 20,000 and 100,000 records of 150 to 450 random `ACGT` bases, 6.0 and 30.0 million bases. |
| `long-small`, `long-large` | 2 and 10 records of 3,000,000 random `ACGT` bases, 6.0 and 30.0 million bases. |
| `one-record-large` | One record of 30,000,000 random `ACGT` bases. |
| `very-short` | 300,000 records of 9 to 30 random `ACGT` bases, 5.9 million bases. |
| `only-n` | 2 records of 3,000,000 `N`. |

### One thread

Both processes used `GOMAXPROCS=1`, and SeqKit used `--threads 1`. The values are medians.

| Input | Frames | Ribosome ms | SeqKit ms | SeqKit / Ribosome | Ribosome peak MB | SeqKit peak MB |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 1 | 16 | 75 | 4.72× | 4.3 | 34.6 |
| `short-small` | 6 | 46 | 392 | 8.59× | 4.3 | 56.0 |
| `short-large` | 1 | 63 | 311 | 4.96× | 4.3 | 48.3 |
| `short-large` | 6 | 210 | 1,895 | 9.02× | 4.4 | 54.4 |
| `long-small` | 1 | 14 | 67 | 4.85× | 11.9 | 26.5 |
| `long-small` | 6 | 33 | 357 | 10.67× | 12.0 | 47.9 |
| `long-large` | 1 | 46 | 279 | 6.11× | 12.0 | 36.6 |
| `long-large` | 6 | 146 | 1,719 | 11.78× | 12.0 | 49.8 |
| `one-record-large` | 1 | 57 | 288 | 5.07× | 66.8 | 102.7 |
| `one-record-large` | 6 | 158 | 1,731 | 10.95× | 66.8 | 143.4 |
| `very-short` | 1 | 66 | 151 | 2.27× | 4.3 | 71.4 |
| `very-short` | 6 | 223 | 730 | 3.28× | 4.4 | 68.8 |
| `only-n` | 1 | 20 | 32 | 1.58× | 12.0 | 26.6 |
| `only-n` | 6 | 76 | 145 | 1.91× | 12.0 | 47.8 |

- Random DNA with records of 150 bases or more: Ribosome is 4.7 to 6.1 times faster for one frame and 8.6 to 11.8 times faster for six frames.
- `very-short`: the ratio is 2.3 to 3.3, because the cost of each record and header is a larger part of the time.
- `only-n`: the ratio is 1.6 to 1.9. This is the smallest difference in the run.
- The library ratio for one-frame translation of 1,000,000 bases is 18.6. The file read and the file write take most of the Ribosome time, so the ratio of the commands is smaller.

### SeqKit default threads

SeqKit used its default, `--threads 4`, and Ribosome had no limit for `GOMAXPROCS`. Ribosome still translates in one goroutine.

| Input | Frames | Ribosome ms | SeqKit ms | SeqKit / Ribosome | Ribosome peak MB | SeqKit peak MB |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-large` | 1 | 63 | 311 | 4.95× | 4.7 | 50.3 |
| `short-large` | 6 | 211 | 1,887 | 8.93× | 4.6 | 61.9 |
| `long-large` | 1 | 46 | 282 | 6.13× | 12.7 | 51.4 |
| `long-large` | 6 | 147 | 1,720 | 11.74× | 12.7 | 64.9 |

The setting does not change the times of either command by more than 1 percent.
The CPU time of SeqKit equals its wall time, so its translation does not run in parallel.

### Peak memory and file size

The peak memory of Ribosome depends on the longest record and not on the file size:

- `short-small` and `short-large` differ by a factor of 5 in size. The peak is 4.3 to 4.4 MB for both.
- `long-small` and `long-large` differ by a factor of 5 in size. The peak is 12.0 MB for both.
- `long-large` and `one-record-large` have the same number of bases. The peak rises from 12 to 67 MB, because the longest record is ten times longer.

The peak memory of SeqKit is 1.5 to 16.5 times higher in the one-thread cases. The smallest difference is one long record with one frame.

### Cases where SeqKit is better

No measured case shows a lower time or a lower peak memory for SeqKit.
A short check outside the recorded runs used nine other inputs: one line for a complete record, 10 bases in each line, lowercase, gaps, ambiguity symbols, CRLF, output without line breaks, stdin, and a file with one short record. It also found no such case.

SeqKit is the better choice for these requirements, because `ribosome translate` does not support them:

- Compressed input or output, FASTQ input, and more than one input file.
- Options that trim the protein, replace stops with `X`, translate the first codon as `M`, set a minimum length, or split the protein at stops.
- Output for a file with symbols outside the nucleotide alphabet. With `--allow-unknown-codon`, SeqKit writes `X` for them if they come after the first 10,000 bases of the first record. Ribosome stops with an error.

The commands give different output for some input that the timed cases do not contain. See [Different output of the commands](benchmarks.md#different-output-of-the-commands).

## Search for whitespace and digits in FASTA input

The [run from 2026-12-28, 00:36 UTC](../benchmark/results/20261228T003634Z/summary.md) measured a reader that searched each sequence line for ASCII whitespace and digits.
The current reader searches each complete record once if it has no alphabet. It also passes 32 letters or gaps in one step.
The search in the writer uses the same function.

Two recorded runs do not measure this change exactly, because the speed of the machine differs between runs by some percent.
The table therefore gives a separate check with ten alternating processes of three binaries. The first binary has no rule for numbered lines.

| Operation | Input | Before the rule µs/op | Search in each line µs/op | Search in each record µs/op | Current / before the rule |
| --- | --- | ---: | ---: | ---: | ---: |
| `FASTAReadFile` | `datasetA-small` | 438.3 | 501.6 | 457.3 | 1.04× |
| `FASTAReadFile` | `datasetB-small` | 874.4 | 941.9 | 900.6 | 1.03× |
| `FASTAParseBytes` | `datasetA-small` | 403.6 | 467.3 | 420.0 | 1.04× |
| `FASTAParseBytes` | `datasetB-small` | 812.2 | 874.5 | 834.0 | 1.03× |
| `FASTADiscardOnly` | `datasetA-small` | 406.4 | 414.4 | 415.8 | 1.02× |
| `FASTADiscardOnly` | `datasetB-small` | 527.9 | 540.7 | 533.8 | 1.01× |

The rule for numbered lines cost 8 to 16 percent in the cases with retention. It now costs 3 to 4 percent.
The `FASTADiscardOnly` cases use an alphabet, so a valid line needs no search. The change has no clear effect there.

A second check used the benchmarks in `pkg/bioio` with 1,000,000 bases in memory and six alternating processes:

| Case | Before the rule µs | Search in each line µs | Search in each record µs |
| --- | ---: | ---: | ---: |
| Read lines of 60 bases, no alphabet | 288 | 390 | 317 |
| Read lines with gaps, no alphabet | 289 | 562 | 326 |
| Read lines with numbers and blocks of ten bases, no alphabet | 322 | 1,527 | 899 |
| Read lines of 60 bases with `DNAAlphabet` | 594 | 600 | 605 |
| Write lines of 60 bases | 176 | 247 | 188 |
| Write each sequence in one line | 40 | 117 | 54 |

For numbered lines, the reader before the rule was faster because it kept the numbers in the sequence.

## In-place complement

`bio` changes one private operand. A second application restores the original sequence. The loop has no reset cost.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.219 | 457.15 | 0 | 0 | 1.9% |
| `unamb-medium` | bio | 20.852 | 479.62 | 0 | 0 | 3.2% |
| `unamb-large` | bio | 526.587 | 1,899.03 | 832 | 18 | 2.8% |
| `amb-small` | bio | 0.216 | 462.44 | 0 | 0 | 2.4% |
| `amb-medium` | bio | 20.690 | 483.33 | 0 | 0 | 0.7% |

## In-place reverse complement

`bio` reverses and complements one private operand. A second application restores the original sequence.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.234 | 427.09 | 0 | 0 | 0.9% |
| `unamb-medium` | bio | 22.258 | 449.29 | 0 | 0 | 0.3% |
| `unamb-large` | bio | 759.096 | 1,317.36 | 832 | 18 | 0.9% |
| `amb-small` | bio | 0.236 | 423.56 | 0 | 0 | 1.3% |
| `amb-medium` | bio | 22.273 | 448.96 | 0 | 0 | 2.6% |

## Historical runs

The [run from 2026-12-28, 13:53 UTC](../benchmark/results/20261228T135325Z/summary.md) was the first run with one search in each record. The source of the measured operations did not change after it.
Its times are higher in most cases, for Ribosome and for `bio`. The median difference is between 2 and 3 percent.

The [command run from 2026-12-28, 09:17 UTC](../benchmark/results/seqkit-20261228T091724Z/summary.md) came before this search. Its Ribosome times are not current.

The [run from 2026-12-28, 00:36 UTC](../benchmark/results/20261228T003634Z/summary.md) was the first run with the rule for numbered lines. Its reader searched each sequence line.
Its Ribosome FASTA results are not current.

The [run from 2026-12-28, 00:01 UTC](../benchmark/results/20261228T000133Z/summary.md) was the first run with the record reader. Its reader kept whitespace and digits inside sequence lines.
Its Ribosome FASTA results are not current.

The [run from 2026-12-27, 23:35 UTC](../benchmark/results/20261227T233553Z/summary.md) compared `bio` v0.18.3 with Ribosome before the record reader.
Its Ribosome FASTA results do not describe the current library. It has no Ribosome case for a read of one record at a time.
Between this run and the next run, the record reader reduced the time of the retain cases by factors from 15.10 to 31.99.
It reduced the allocated bytes by factors from 9.3 to 23.9.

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
For `datasetB-small`, `fastx` is 2 to 5 percent faster.
Construction at 1,000,000 bases shows a difference of 2 percent or less: one Ribosome goroutine against eight `bio` goroutines.
The FASTA results with retention include different validation and record work in the two libraries.
The library results do not establish behavior for other versions, hardware, alphabets, record layouts, or complete commands. They do not include FASTA output or peak memory.

For complete files, `ribosome translate` has a lower time and a lower peak memory than `seqkit translate` v2.14.0 in all measured cases.
This result applies to uncompressed FASTA, table 1, and one machine. SeqKit has more functions.

See [benchmark methods and reproduction](benchmarks.md) for exact boundaries, correctness checks, provenance limits, and reproduction commands.
