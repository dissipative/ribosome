# Benchmark overview

Ribosome has the lower median time in 36 of 41 paired comparisons with `github.com/shenwei356/bio` v0.18.3 in the current recorded run.
`bio` has the lower median time in the other five pairs:

- Translation of one frame at 100 bases, in two pairs.
- FASTA read of one record at a time for `datasetB-small`. The medians differ by 4 percent.
- DNA and RNA construction at 1,000,000 bases.

The two construction pairs show no winner. The medians differ by 0.3 percent or less, and the sample ranges overlap.

Ribosome makes fewer allocations in all 41 pairs.
It allocates fewer bytes in 35 of 41 pairs. The six exceptions are the FASTA pairs.
The tables cover all 92 cases: 41 paired comparisons and 10 cases without a Ribosome counterpart.

A separate run compares the complete command `ribo translate` with `seqkit translate` v2.14.0.
The outputs are equal, and Ribosome has the lower time and the lower peak memory in all measured cases.
See [FASTA to protein FASTA against SeqKit](#fasta-to-protein-fasta-against-seqkit).

A third run compares complete processes with tools in C, Rust, and Python in a Linux container.
Ribosome is faster than EMBOSS `transeq`, Easel `esl-translate`, OrfM, Biopython, and orfipy, with one exception: OrfM and `transeq` are faster for six frames of a sequence that contains only `N`.
The Rust crates `needletail` and `seq_io` read FASTA faster than Ribosome in all cases except one, and some tools use less memory.
On 4 CPUs, `ribo translate --threads max` takes 25 to 51 percent of the time of one thread for six frames.
See [Comparison with tools in other languages](#comparison-with-tools-in-other-languages).

![Translation speed of Ribosome and bio for ten inputs](charts/library.svg)

![Speed and peak memory of ribo translate and seqkit translate for 14 cases](charts/command.svg)

The run used Go 1.27.3 on an Apple M1 Pro, darwin/arm64, with eight logical CPUs and `GOMAXPROCS=8`.
Each case has six samples from 2026-12-28, 17:15 UTC. The benchmark interval was 500 ms.
The measured source is commit `0cd1239` without a change.
The [source evidence](../benchmark/results/20261228T171525Z/source.sha256) identifies the exact measured files.

Eight older runs are historical. See [Historical runs](#historical-runs).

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
The [complete summary](../benchmark/results/20261228T171525Z/summary.md) gives throughput, minima, maxima, and spread for every case.
The [raw results](../benchmark/results/20261228T171525Z/raw.txt) contain all samples.
No statistical significance test was run.

All six samples of a case come from one process. The spread does not show differences between processes or between binaries.
The [comparison limits](benchmarks.md#comparison-limits) describe such effects in both libraries.

## DNA construction

The case validates uppercase DNA and returns a sequence value. The string-to-byte conversion for `bio` occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.026 | 0.066 | Ribosome | 2.52× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 2.372 | 4.691 | Ribosome | 1.98× | 0 / 80 | 0 / 1 |
| `unamb-large` | 241.312 | 240.891 | bio | 1.00× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.026 | 0.065 | Ribosome | 2.49× | 0 / 80 | 0 / 1 |
| `amb-medium` | 2.371 | 4.692 | Ribosome | 1.98× | 0 / 80 | 0 / 1 |

Ribosome has lower median time at 100 and 10,000 bases. At 1,000,000 bases, the medians are equal within 0.3 percent.
Ribosome uses one goroutine for each size. At 1,000,000 bases, `bio` uses eight validation goroutines.
Ribosome allocates zero bytes on these uppercase inputs. `bio` allocates one 80-byte wrapper, and more for its goroutines at 1,000,000 bases.

Do not use the 2.0× ratios at 10,000 bases as a property of the operation. The `bio` time depends on the binary:
it is 4.7 µs in the binary of this run. In four older runs, it was 6.2 to 6.5 µs with the same `bio` source. With 6.5 µs, the ratio is 2.7×.

## RNA construction

The case validates uppercase RNA and returns a sequence value. RNA inputs replace each DNA `T` with `U`.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.026 | 0.066 | Ribosome | 2.54× | 0 / 80 | 0 / 1 |
| `unamb-medium` | 2.370 | 4.697 | Ribosome | 1.98× | 0 / 80 | 0 / 1 |
| `unamb-large` | 241.428 | 240.810 | bio | 1.00× | 0 / 872 | 0 / 19 |
| `amb-small` | 0.026 | 0.066 | Ribosome | 2.56× | 0 / 80 | 0 / 1 |
| `amb-medium` | 2.372 | 4.691 | Ribosome | 1.98× | 0 / 80 | 0 / 1 |

The result matches DNA construction. The medians at 1,000,000 bases differ by 0.3 percent.
The limit for the `bio` time at 10,000 bases also applies here.

## Complement with new output

The case replaces each DNA symbol with its complement and returns a new output. Input construction occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.071 | 0.444 | Ribosome | 6.25× | 112 / 672 | 1 / 10 |
| `unamb-medium` | 4.824 | 21.996 | Ribosome | 4.56× | 10,240 / 10,800 | 1 / 10 |
| `unamb-large` | 435.202 | 626.412 | Ribosome | 1.44× | 1,007,618 / 1,009,009 | 1 / 28 |
| `amb-small` | 0.070 | 0.470 | Ribosome | 6.73× | 112 / 800 | 1 / 11 |
| `amb-medium` | 4.857 | 22.207 | Ribosome | 4.57× | 10,240 / 10,928 | 1 / 11 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation, the result.
At 1,000,000 bases, Ribosome uses one goroutine, and `bio` splits the work across eight goroutines. The ratio is smallest at this size.

## Reverse complement with new output

The case reverses the sequence and replaces each DNA symbol with its complement. Both libraries allocate new output.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.078 | 0.681 | Ribosome | 8.77× | 112 / 1,344 | 1 / 20 |
| `unamb-medium` | 5.665 | 25.200 | Ribosome | 4.45× | 10,240 / 21,600 | 1 / 20 |
| `unamb-large` | 523.961 | 851.575 | Ribosome | 1.63× | 1,007,619 / 2,017,187 | 1 / 38 |
| `amb-small` | 0.076 | 0.719 | Ribosome | 9.49× | 112 / 1,600 | 1 / 22 |
| `amb-medium` | 5.681 | 25.213 | Ribosome | 4.44× | 10,240 / 21,856 | 1 / 22 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation, the result.
`bio` copies the sequence twice. The goroutines of limit 7 apply to `bio` at 1,000,000 bases.

## GC content

The case returns the fraction of literal `G` and `C` positions. Input preparation occurs outside the timer.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.046 | 0.191 | Ribosome | 4.15× | 0 / 48 | 0 / 6 |
| `unamb-medium` | 0.780 | 1.249 | Ribosome | 1.60× | 0 / 48 | 0 / 6 |
| `unamb-large` | 77.689 | 116.740 | Ribosome | 1.50× | 0 / 48 | 0 / 6 |
| `amb-small` | 0.046 | 0.191 | Ribosome | 4.17× | 0 / 48 | 0 / 6 |
| `amb-medium` | 0.779 | 1.249 | Ribosome | 1.60× | 0 / 48 | 0 / 6 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap.
Both libraries use the byte count of the Go standard library. Ribosome uses it from 128 bases and makes four counts, and `bio` makes six, because it also counts `S`.
Ribosome allocates zero bytes in every case, while `bio` allocates 48 bytes across six allocations per operation.

## RNA translation

The case translates RNA with NCBI table 1, frame 1, and all optional flags false. Both APIs retain stops and ignore the partial final codon.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.751 | 0.362 | bio | 2.07× | 48 / 128 | 1 / 2 |
| `unamb-medium` | 5.362 | 82.621 | Ribosome | 15.41× | 3,456 / 3,536 | 1 / 2 |
| `unamb-large` | 452.456 | 8,363.726 | Ribosome | 18.49× | 335,873 / 335,952 | 1 / 2 |
| `amb-small` | 0.906 | 0.379 | bio | 2.39× | 48 / 128 | 1 / 2 |
| `amb-medium` | 31.681 | 95.238 | Ribosome | 3.01× | 3,456 / 3,536 | 1 / 2 |

Ribosome has lower median time at 10,000 and 1,000,000 bases, and the sample ranges do not overlap. `bio` has lower median time at 100 bases.
Ribosome makes one allocation, the protein, for every input. It allocates fewer bytes than `bio` for all five inputs.

Each Ribosome call compiles the codon table before it translates. This step takes most of the time at 100 bases, and it does not depend on the sequence length.
A caller can compile a `Translator` once and reuse it for many sequences. The six-frame cases measure that use.
Random input with 14 equally frequent symbols is an extreme case. About 98 percent of its codons have an ambiguity symbol.

The `amb-medium` time of Ribosome depends on the position of the code in the binary. It was between 27.7 and 34.6 µs in seven runs with the same translation loop.
The [comparison limits](benchmarks.md#comparison-limits) describe this effect.

## Six-frame translation

The case translates frames 1, 2, 3, -1, -2, and -3 of DNA with NCBI table 1 and returns six new proteins.
The codon tables of both libraries are ready before the timer starts.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `unamb-small` | 0.461 | 2.938 | Ribosome | 6.37× | 256 / 768 | 6 / 12 |
| `unamb-medium` | 32.587 | 557.997 | Ribosome | 17.12× | 20,736 / 21,216 | 6 / 12 |
| `unamb-large` | 3,144.492 | 55,775.124 | Ribosome | 17.74× | 2,015,234 / 2,015,712 | 6 / 12 |
| `amb-small` | 1.300 | 3.007 | Ribosome | 2.31× | 256 / 2,368 | 6 / 34 |
| `amb-medium` | 302.769 | 612.658 | Ribosome | 2.02× | 20,736 / 43,072 | 6 / 34 |

Ribosome has lower median time for all five inputs, and the sample ranges do not overlap. It makes one allocation for each protein.
A caller that reuses one buffer makes no allocation. A caller that compiles a new `Translator` for each sequence adds about 0.7 µs, which is more than the 100-base time.

The `bio` reverse frames do not complement ambiguity symbols and give wrong amino acids for such codons.
For the ambiguity inputs, the `bio` case therefore translates the forward frames of one `RevCom` result. See [Six frames](benchmarks.md#six-frames).

## FASTA file read with retention

Each operation opens, reads, parses, and closes the file. It retains all records. Both adapters return full headers and uppercase sequences.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` * | 446.548 | 1,182.238 | Ribosome | 2.65× | 970,315 / 713,153 | 125 / 128 |
| `datasetB-small` | 838.632 | 1,125.201 | Ribosome | 1.34× | 3,252,130 / 675,919 | 24 / 57 |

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
| `datasetA-small` | 405.390 | 1,135.532 | Ribosome | 2.80× | 970,226 / 712,822 | 123 / 124 |
| `datasetB-small` | 772.516 | 1,080.222 | Ribosome | 1.40× | 3,252,035 / 675,590 | 22 / 53 |

Ribosome has lower median time for both fixtures, and the sample ranges do not overlap.
The validation, record representation, and buffer pool differences from the file-read cases still apply.
With validation in both adapters, the earlier check gave ratios of 2.17× and 1.14×.

## FASTA read without retained records

Each operation opens, reads, parses, and closes the file. Both readers return one record at a time and validate each base. The adapters keep only counts.
Ribosome uses a `FASTAReader` with the DNA alphabet.

| Input | Ribosome µs/op | Competitor µs/op | Lower median time | Time ratio | B/op R / competitor | allocs/op R / competitor |
| --- | ---: | ---: | --- | ---: | ---: | ---: |
| `datasetA-small` | 396.810 | 563.052 | Ribosome | 1.42× | 319,592 / 69,578 | 18 / 54 |
| `datasetB-small` | 489.278 | 470.840 | fastx | 1.04× | 2,039,726 / 69,577 | 20 / 54 |

Ribosome has lower median time for `datasetA-small`, which holds 34 records.
For `datasetB-small`, `fastx` has lower median time by 4 percent, and the sample ranges do not overlap.
In an earlier check with ten alternating processes, the medians were 480.7 µs for Ribosome and 472.1 µs for `fastx`, a difference of 2 percent.
The one record of `datasetB-small` has 599,940 bases. `fastx` validates it in parallel, and Ribosome uses one goroutine.
`fastx` reuses its pooled buffers of about 31 MB in each operation. Ribosome allocates its buffers again, 2.0 MB for `datasetB-small`.
A program that reads many records with one `FASTAReader` allocates these buffers one time.

## FASTA to protein FASTA against SeqKit

This section compares two complete processes, not library calls. Each process reads a FASTA file, translates it, and writes protein FASTA to a new file.
The time includes the process start. Both commands write byte-identical files in all 14 cases, and each timed output has the same checksum.

The run used SeqKit v2.14.0 with `bio` v0.15.2, the same Apple M1 Pro, and five samples in alternating order on 2026-12-28, 17:22 UTC.
Both commands used table 1, 60 amino acids in each line, the frame suffix, and `X` for unknown codons.
The measured Ribosome source is commit `0cd1239` without a change, as in the [source evidence](../benchmark/results/seqkit-20261228T172253Z/source.sha256).
The [complete summary](../benchmark/results/seqkit-20261228T172253Z/summary.md) gives the minimum, the maximum, and the CPU time. The [raw results](../benchmark/results/seqkit-20261228T172253Z/raw.tsv) contain all samples.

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
| `short-small` | 1 | 16 | 74 | 4.66× | 4.3 | 23.9 |
| `short-small` | 6 | 46 | 391 | 8.44× | 4.3 | 45.6 |
| `short-large` | 1 | 63 | 313 | 4.94× | 4.3 | 55.3 |
| `short-large` | 6 | 211 | 1,892 | 8.97× | 4.3 | 65.3 |
| `long-small` | 1 | 14 | 67 | 4.94× | 12.0 | 33.6 |
| `long-small` | 6 | 34 | 356 | 10.55× | 12.0 | 40.9 |
| `long-large` | 1 | 46 | 279 | 6.12× | 12.0 | 43.8 |
| `long-large` | 6 | 146 | 1,717 | 11.76× | 12.1 | 51.9 |
| `one-record-large` | 1 | 56 | 288 | 5.10× | 66.8 | 102.8 |
| `one-record-large` | 6 | 156 | 1,731 | 11.10× | 66.8 | 143.3 |
| `very-short` | 1 | 66 | 148 | 2.24× | 4.3 | 68.5 |
| `very-short` | 6 | 221 | 740 | 3.34× | 4.3 | 62.4 |
| `only-n` | 1 | 20 | 32 | 1.59× | 12.0 | 26.6 |
| `only-n` | 6 | 75 | 145 | 1.93× | 12.1 | 40.9 |

- Random DNA with records of 150 bases or more: Ribosome is 4.7 to 6.1 times faster for one frame and 8.4 to 11.8 times faster for six frames.
- `very-short`: the ratio is 2.2 to 3.3, because the cost of each record and header is a larger part of the time.
- `only-n`: the ratio is 1.6 to 1.9. This is the smallest difference in the run.
- The library ratio for one-frame translation of 1,000,000 bases is 18.5. The file read and the file write take most of the Ribosome time, so the ratio of the commands is smaller.

### SeqKit default threads

SeqKit used its default, `--threads 4`, and Ribosome had no limit for `GOMAXPROCS`. Ribosome still translates in one goroutine.

| Input | Frames | Ribosome ms | SeqKit ms | SeqKit / Ribosome | Ribosome peak MB | SeqKit peak MB |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-large` | 1 | 63 | 311 | 4.97× | 4.6 | 60.4 |
| `short-large` | 6 | 209 | 1,876 | 8.99× | 4.8 | 51.2 |
| `long-large` | 1 | 45 | 282 | 6.22× | 12.7 | 44.5 |
| `long-large` | 6 | 146 | 1,718 | 11.78× | 12.9 | 64.6 |

The setting does not change the times of either command by more than 2 percent.
The CPU time of SeqKit equals its wall time, so its translation does not run in parallel.

### Peak memory and file size

The peak memory of Ribosome depends on the longest record and not on the file size:

- `short-small` and `short-large` differ by a factor of 5 in size. The peak is 4.3 to 4.4 MB for both.
- `long-small` and `long-large` differ by a factor of 5 in size. The peak is 12.0 MB for both.
- `long-large` and `one-record-large` have the same number of bases. The peak rises from 12 to 67 MB, because the longest record is ten times longer.

The peak memory of SeqKit is 1.5 to 15.9 times higher in the one-thread cases. The smallest difference is one long record with one frame.

### Cases where SeqKit is better

No measured case shows a lower time or a lower peak memory for SeqKit.
A short check outside the recorded runs used nine other inputs: one line for a complete record, 10 bases in each line, lowercase, gaps, ambiguity symbols, CRLF, output without line breaks, stdin, and a file with one short record. It also found no such case.

SeqKit is the better choice for these requirements, because `ribo translate` does not support them:

- Compressed input or output, FASTQ input, and more than one input file.
- Options that trim the protein, replace stops with `X`, translate the first codon as `M`, set a minimum length, or split the protein at stops.
- Output for a file with symbols outside the nucleotide alphabet. With `--allow-unknown-codon`, SeqKit writes `X` for them if they come after the first 10,000 bases of the first record. Ribosome stops with an error.

The commands give different output for some input that the timed cases do not contain. See [Different output of the commands](benchmarks.md#different-output-of-the-commands).

## Comparison with tools in other languages

This section compares complete processes of Ribosome with tools in C, Rust, and Python, and repeats the SeqKit cases in the same environment.
All tools ran in one Linux container on a GitHub-hosted runner on 2026-12-30, 16:56 UTC. The runner is a virtual machine with a Neoverse N2 processor and 4 CPUs.
Do not compare these times with the macOS results above.
Each output has the same content in all tools after the documented normalization. [Benchmark methods](benchmarks.md#comparison-with-tools-in-other-languages) gives the versions, the options, and the differences.

The values are medians of 10 samples, or of 40 samples for the process start and the FASTA read. The lowest value of each group is bold.
All processes used one thread, except in [More threads and processes](#more-threads-and-processes).
The [complete summary](../benchmark/results/tools-20261230T165609Z/summary.md) gives the minimum, the maximum, and the CPU time. The [raw results](../benchmark/results/tools-20261230T165609Z/raw.tsv) contain all samples.
The measured source is commit `c7b1462`, which came before the release v0.2.0. [FASTA to protein FASTA against SeqKit](#fasta-to-protein-fasta-against-seqkit) describes the inputs.

### Cases where Ribosome is slower or uses more memory

| Work | Better tool | Result |
| --- | --- | --- |
| Translation of `only-n`, six frames | OrfM, `transeq` | 48 ms and 74 ms against 112 ms. Ribosome expands each ambiguous codon again, and `transeq` reads a table. |
| Translation, six frames: peak memory | `esl-translate` | 1.6 to 31.6 MB against 2.8 to 65.1 MB, in all six inputs. |
| Reverse complement: peak memory | `revseq` | 48.8 MB against 124.5 MB for `one-record-large`. |
| FASTA read with validation | `seq_io` | 5 to 33 percent less time in six of seven inputs. The sample ranges overlap in two of them. |
| FASTA read with validation | `needletail` | 2 to 22 percent less time in all seven inputs. |
| FASTA read without validation | `seq_io` | 3 to 46 percent less time in all seven inputs. The sample ranges overlap in two of them. |
| FASTA read without validation | `needletail` | 9 to 33 percent less time in all seven inputs. The sample ranges overlap in three of them. |
| FASTA read without a copy of the sequence | Both Rust crates | 32 to 52 percent less time in all inputs, and 39 percent less memory for `one-record-large`. Ribosome has no such mode. |
| ORF search: peak memory | orfipy | Less memory in four of six inputs. For `short-large`, it is 17.6 MB against 167.7 MB. |

In all other comparisons of this section, Ribosome has the lower median time.

### FASTA to protein FASTA

Time in milliseconds:

| Input | Frames | Ribosome | SeqKit | `transeq` | `transeq -alternative` | Biopython |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 1 | **18.7** | 86 | 110 | — | 741 |
| `short-large` | 1 | **84** | 341 | 485 | — | 3,092 |
| `long-small` | 1 | **17.7** | 72 | 46 | — | 648 |
| `long-large` | 1 | **64** | 288 | 151 | — | 2,544 |
| `one-record-large` | 1 | **92** | 314 | 174 | — | 2,647 |
| `very-short` | 1 | **81** | 191 | 1,013 | — | 2,581 |
| `only-n` | 1 | **28** | 41 | 45 | — | 1,600 |
| `short-small` | 6 | **64** | 424 | 270 | 308 | 3,549 |
| `short-large` | 6 | **311** | 2,000 | 1,281 | 1,475 | 17,025 |
| `long-small` | 6 | **49** | 375 | 74 | 104 | 2,968 |
| `long-large` | 6 | **218** | 1,773 | 287 | 436 | 14,181 |
| `one-record-large` | 6 | **245** | 1,801 | 326 | 474 | 14,508 |
| `very-short` | 6 | **323** | 954 | 2,945 | 2,913 | 13,700 |
| `only-n` | 6 | 112 | 190 | **74** | 104 | 8,682 |

Peak memory in megabytes:

| Input | Frames | Ribosome | SeqKit | `transeq` | `transeq -alternative` | Biopython |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 1 | **2.8** | 34.0 | 18.3 | — | 41.7 |
| `short-large` | 1 | **2.8** | 58.7 | 18.3 | — | 41.7 |
| `long-small` | 1 | **10.3** | 26.1 | 22.4 | — | 64.7 |
| `long-large` | 1 | **10.4** | 39.1 | 22.3 | — | 73.2 |
| `one-record-large` | 1 | **65.0** | 100.7 | 68.8 | — | 252.8 |
| `very-short` | 1 | **2.8** | 54.1 | 18.3 | — | 41.6 |
| `only-n` | 1 | **10.3** | 26.1 | 22.3 | — | 64.7 |
| `short-small` | 6 | **2.8** | 53.4 | 18.3 | 18.3 | 41.7 |
| `short-large` | 6 | **2.8** | 56.9 | 18.3 | 18.3 | 41.7 |
| `long-small` | 6 | **10.4** | 40.4 | 24.3 | 24.3 | 78.1 |
| `long-large` | 6 | **10.4** | 57.5 | 24.3 | 24.3 | 78.1 |
| `one-record-large` | 6 | **65.1** | 142.9 | 98.7 | 98.7 | 368.1 |
| `very-short` | 6 | **2.8** | 61.3 | 18.3 | 18.3 | 41.6 |
| `only-n` | 6 | **10.4** | 42.7 | 24.3 | 24.3 | 77.1 |

- SeqKit takes 1.5 to 8.1 times the time of Ribosome. On the Apple M1 Pro, the range is 1.6 to 11.8.
- `transeq` takes 1.6 to 12.5 times the time for one frame. For six frames, it takes 0.7 to 9.1 times the time.
  Its cost for each record is high, so `very-short` is its slowest input. For long records with six frames, it is the closest competitor with complete frames.
- `transeq` without `-alternative` defines the reverse frames in another way. It gives the same six proteins in another order and takes up to 34 percent less time than with this option.
- Biopython takes 29 to 78 times the time. Its translation is a Python loop with one step for each codon.
- Ribosome has the lowest peak memory in all cases of these tables. The next table shows a tool with a lower peak.

### Six frames against esl-translate and OrfM

`esl-translate` and OrfM write each region between stop codons as one record. With a minimum of one amino acid, `-l 1` and `-m 3`, their output holds the same content as the six frames.
Each region has a header. For `ACGT` input, the files are therefore 2.0 to 6.1 times larger for `esl-translate` and 1.1 to 4.0 times larger for OrfM. The defaults `-l 20` and `-m 96` omit the short regions.
The times therefore do not compare equal files. `ribo` writes complete frames, and a split at the stop codons is not in its time.

Time in milliseconds:

| Input | Ribosome | `esl-translate -l 1` | `esl-translate -l 20` | `orfm -m 3` | `orfm -m 96` |
| --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | **64** | 339 | 181 | 261 | 78 |
| `short-large` | **311** | 1,679 | 898 | 1,251 | 388 |
| `long-small` | **49** | 297 | 177 | 257 | 93 |
| `long-large` | **218** | 1,470 | 875 | 1,234 | 416 |
| `one-record-large` | **245** | 1,505 | 899 | 1,244 | 441 |
| `very-short` | **323** | 926 | — | 753 | — |
| `only-n` | 112 | — | — | **48** | **48** |

Peak memory in megabytes:

| Input | Ribosome | `esl-translate -l 1` | `esl-translate -l 20` | `orfm -m 3` | `orfm -m 96` |
| --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 2.8 | **1.6** | **1.6** | 3.1 | 3.1 |
| `short-large` | 2.8 | **1.6** | **1.6** | 3.2 | 3.1 |
| `long-small` | 10.4 | **4.6** | **4.6** | 48.1 | 20.0 |
| `long-large` | 10.4 | **4.6** | **4.6** | 48.4 | 20.1 |
| `one-record-large` | 65.1 | **31.6** | **31.6** | 417.3 | 164.7 |
| `very-short` | 2.8 | **1.6** | — | 3.2 | — |
| `only-n` | **10.4** | — | — | 16.8 | 16.8 |

- For `ACGT` input, `orfm -m 3` takes 2.3 to 5.7 times the time of Ribosome, and `esl-translate -l 1` takes 2.9 to 6.8 times the time.
- With the default minimum, OrfM takes 1.2 to 1.9 times the time. Its file is 0.6 to 1.2 times as large as the file of Ribosome. `esl-translate` takes 2.8 to 4.0 times the time.
- For `only-n`, OrfM takes 43 percent of the time of Ribosome. It is the fastest tool for this input.
- The peak memory of `esl-translate` is 43 to 56 percent lower than the value of Ribosome. It writes each region at its end, so it does not hold a complete protein.
- OrfM uses more memory than Ribosome in all inputs. For `one-record-large`, it uses 417.3 MB with `-m 3` and 164.7 MB with `-m 96`.

### Reverse complement

`ribo` has no command for this work. A small program calls `FASTAReader`, `ReverseComplement`, and `FASTAWriter`.

| Input | Ribosome ms | SeqKit ms | `revseq` ms | Biopython ms | Ribosome MB | SeqKit MB | `revseq` MB | Biopython MB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `short-small` | **26** | 76 | 117 | 225 | **7.5** | 73.1 | 18.3 | 41.6 |
| `short-large` | **111** | 192 | 521 | 505 | **7.4** | 73.1 | 18.3 | 41.7 |
| `long-small` | **24** | 74 | 70 | 219 | **18.7** | 79.1 | 19.5 | 69.0 |
| `long-large` | **78** | 186 | 277 | 424 | **18.7** | 79.7 | 19.5 | 71.6 |
| `one-record-large` | **119** | 227 | 286 | 478 | 124.5 | 177.2 | **48.8** | 309.6 |
| `very-short` | **69** | 108 | 765 | 652 | **6.9** | 73.1 | 18.3 | 41.6 |
| `only-n` | **24** | 75 | 69 | 216 | **18.6** | 79.5 | 19.5 | 68.5 |

- SeqKit takes 1.6 to 3.1 times the time of Ribosome, `revseq` takes 2.4 to 11.1 times, and Biopython takes 4.0 to 9.5 times.
- The peak memory of Ribosome is high for long records. `ReverseComplement` uses strings and `FASTARecord` uses byte slices, so the program makes three new copies of each record.

### FASTA read with validation

Each program reads one record at a time, validates each base against the same alphabet, and counts records and bases.

| Input | Ribosome ms | `needletail` ms | `seq_io` ms | Ribosome MB | `needletail` MB | `seq_io` MB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 8.6 | **7.9** | 8.2 | 2.2 | **1.8** | **1.8** |
| `short-large` | **34** | **34** | 35 | 2.2 | **1.8** | **1.8** |
| `long-small` | 11.7 | 10.2 | **9.3** | 9.4 | **9.2** | **9.2** |
| `long-large` | 33 | 30 | **26** | 9.4 | **9.2** | 9.3 |
| `one-record-large` | 59 | 53 | **49** | **64.3** | 69.3 | 69.3 |
| `very-short` | 22 | 17.4 | **14.9** | 2.2 | 1.8 | **1.7** |
| `only-n` | 11.5 | 9.8 | **9.1** | 9.4 | **9.2** | **9.2** |

- `needletail` has the lower median time in all inputs. It takes 78 to 98 percent of the time of Ribosome.
- For records of 150 to 450 bases, `seq_io` takes between 5 percent less and 3 percent more time than Ribosome.
- For long and for very short records, `seq_io` is the fastest reader. It takes 67 to 82 percent of the time of Ribosome.
- The sample ranges of `seq_io` and Ribosome overlap for `long-small` and `only-n`. The ranges of `needletail` and Ribosome do not overlap.
- The peak memory is equal within 1 MB, except for `one-record-large`. There, the crates use 8 percent more.

### FASTA read without validation

The first three columns give the complete sequence of each record in one slice. The last two columns only count the bases in the input buffer, without a copy. `FASTAReader` always makes this copy.

Time in milliseconds:

| Input | Ribosome | `needletail` | `seq_io` | `needletail`, no copy | `seq_io`, no copy |
| --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 6.6 | 5.6 | 5.8 | 4.4 | **3.9** |
| `short-large` | 25 | 23 | 24 | 16.8 | **14.8** |
| `long-small` | 9.6 | 8.1 | 7.3 | 4.8 | **4.7** |
| `long-large` | 24 | 19.5 | 15.5 | 12.8 | **11.9** |
| `one-record-large` | 48 | 42 | 38 | 27 | **25** |
| `very-short` | 21 | 14.1 | 11.3 | 13.9 | **10.8** |
| `only-n` | 9.6 | 7.9 | 7.2 | 4.8 | **4.6** |

Peak memory in megabytes:

| Input | Ribosome | `needletail` | `seq_io` | `needletail`, no copy | `seq_io`, no copy |
| --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 2.2 | **1.8** | **1.8** | **1.8** | **1.8** |
| `short-large` | 2.2 | 1.8 | 1.8 | **1.7** | 1.8 |
| `long-small` | 9.4 | 9.2 | 9.2 | **6.2** | **6.2** |
| `long-large` | 9.4 | 9.2 | 9.3 | 6.3 | **6.2** |
| `one-record-large` | 64.3 | 69.3 | 69.3 | **39.2** | 39.3 |
| `very-short` | 2.2 | **1.7** | 1.8 | 1.8 | 1.8 |
| `only-n` | 9.4 | 9.2 | 9.2 | **6.2** | **6.2** |

- Both crates have the lower median time in all inputs. With a complete sequence, `needletail` takes 67 to 91 percent of the time of Ribosome, and `seq_io` takes 54 to 97 percent.
- `seq_io` is the fastest reader with a complete sequence for long and for very short records. For records of 150 to 450 bases, it is `needletail`.
- Without a copy, both crates take 48 to 68 percent of the time of Ribosome.
- Ribosome also searches each record for whitespace and digits. The crates keep these bytes in the sequence.

### ORF search in the forward strand

A small program calls `Set.FindORFs` and writes the proteins in the format of orfipy. The two files are byte-identical.
Ribosome also finds each nested ORF, and the program then keeps only the longest ORF for each stop codon, as orfipy does.

| Input | Minimum bases | Ribosome ms | orfipy ms | Ribosome MB | orfipy MB |
| --- | --- | ---: | ---: | ---: | ---: |
| `short-small` | 30 | **157** | 696 | 36.7 | **17.6** |
| `short-large` | 30 | **783** | 3,238 | 167.7 | **17.6** |
| `long-small` | 30 | **130** | 730 | **35.8** | 80.0 |
| `long-large` | 30 | **610** | 3,333 | 163.5 | **92.8** |
| `one-record-large` | 30 | **671** | 3,566 | **245.8** | 498.5 |
| `very-short` | 3 | **296** | 2,137 | 79.9 | **17.5** |

- orfipy takes 4.1 to 7.2 times the time of Ribosome.
- For files with many records, orfipy uses 2 to 10 times less memory. `Set.FindORFs` needs all records in memory and returns all ORFs, nested ORFs included.
- For `long-small` and `one-record-large`, Ribosome uses about half of the memory of orfipy.

OrfM finds regions between stop codons, not ORFs with a start codon. [Six frames against esl-translate and OrfM](#six-frames-against-esl-translate-and-orfm) has its results.

### More threads and processes

In these cases, `GOMAXPROCS` had no value, so each Go program had all 4 CPUs.
`ribo translate` uses one thread by default. The option `--threads` sets the maximum number of CPUs, and `max` selects all of them. On this machine, `4` and `max` differ only for one frame: `4` starts four goroutines that translate, and `max` starts three.
SeqKit used `--threads=4`.

Time in milliseconds:

| Input | Frames | `ribo translate` | `--threads 2` | `--threads 4` | `--threads max` | SeqKit |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 1 | 19.0 | **13.4** | 13.5 | **13.4** | 81 |
| `short-large` | 1 | 84 | 49 | **45** | **45** | 336 |
| `long-small` | 1 | 17.5 | 16.9 | 16.0 | **15.6** | 73 |
| `long-large` | 1 | 64 | 43 | 41 | **40** | 291 |
| `one-record-large` | 1 | 88 | 72 | **66** | 67 | 315 |
| `very-short` | 1 | 82 | 42 | **34** | 35 | 188 |
| `only-n` | 1 | 28 | 22 | **19.1** | **19.1** | 44 |
| `short-small` | 6 | 64 | 34 | **22** | **22** | 425 |
| `short-large` | 6 | 311 | 148 | **83** | 85 | 2,004 |
| `long-small` | 6 | 49 | 32 | **24** | 25 | 377 |
| `long-large` | 6 | 218 | 121 | **70** | **70** | 1,776 |
| `one-record-large` | 6 | 241 | 150 | **105** | **105** | 1,817 |
| `very-short` | 6 | 323 | 140 | **75** | 80 | 918 |
| `only-n` | 6 | 112 | 65 | **41** | **41** | 189 |

Peak memory in megabytes:

| Input | Frames | `ribo translate` | `--threads 2` | `--threads 4` | `--threads max` | SeqKit |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 1 | **3.0** | 7.5 | 9.1 | 8.7 | 24.9 |
| `short-large` | 1 | **3.0** | 7.6 | 9.0 | 8.7 | 48.5 |
| `long-small` | 1 | **10.5** | 16.2 | 18.6 | 17.3 | 25.0 |
| `long-large` | 1 | **10.9** | 25.0 | 27.5 | 26.5 | 41.0 |
| `one-record-large` | 1 | **65.3** | 66.6 | 66.9 | 66.7 | 100.9 |
| `very-short` | 1 | **3.0** | 10.3 | 11.4 | 11.3 | 49.9 |
| `only-n` | 1 | **11.2** | 16.0 | 18.6 | 17.5 | 31.5 |
| `short-small` | 6 | **3.0** | 7.9 | 9.6 | 9.3 | 49.8 |
| `short-large` | 6 | **3.0** | 7.8 | 9.6 | 9.8 | 50.5 |
| `long-small` | 6 | **10.7** | 16.1 | 18.6 | 18.6 | 44.0 |
| `long-large` | 6 | **10.4** | 25.1 | 27.4 | 27.5 | 54.9 |
| `one-record-large` | 6 | **65.2** | 66.4 | 66.9 | 66.7 | 170.3 |
| `very-short` | 6 | **2.9** | 10.8 | 12.3 | 12.5 | 51.1 |
| `only-n` | 6 | **10.5** | 15.9 | 18.6 | 18.5 | 41.4 |

- For six frames, `max` takes 25 to 51 percent of the time of one thread. For one frame, it takes 42 to 89 percent.
- `long-small` has the smallest gain. For one frame of this input, the sample range of each setting overlaps the range of one thread.
- More threads use at most 17.2 MB more memory. The memory does not depend on the file size.
- With `max`, the CPU time is between 13 percent lower and 31 percent higher than with one thread.
- SeqKit takes 2.3 to 25.5 times the time of `--threads max`, and 1.4 to 5.6 times the memory.

The next table gives the ORF search with a minimum of 30 bases. `Set.FindORFs` searches several records at the same time, and orfipy used its default, 3 processes.
The peak memory of orfipy is the value of its largest process, not the sum.

| Input | Ribosome ms | orfipy ms | Ribosome MB | orfipy MB |
| --- | ---: | ---: | ---: | ---: |
| `short-large` | **454** | 1,507 | 167.3 | **81.7** |
| `long-large` | **409** | 3,624 | **172.1** | 266.1 |

Against one thread or process, Ribosome is 1.7 times faster for `short-large` and 1.5 times faster for `long-large`.
orfipy is 2.1 times faster for `short-large`, and it has no gain for `long-large`.

### Process start

One record of nine bases gives the cost of the start. The times in the other tables include it.

| Command | ms | Peak MB |
| --- | ---: | ---: |
| `ribo translate` | 1.8 | 2.7 |
| SeqKit | 19.8 | 26.7 |
| `transeq` | 15.2 | 18.3 |
| Biopython script | 154 | 41.6 |
| Python, empty script | 10.9 | 7.9 |

The start is an important part of the Biopython time only for the reverse complement of the smaller inputs. The import of the modules takes most of it.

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
| `unamb-small` | bio | 0.216 | 463.75 | 0 | 0 | 0.5% |
| `unamb-medium` | bio | 20.645 | 484.38 | 0 | 0 | 0.2% |
| `unamb-large` | bio | 539.014 | 1,855.24 | 833 | 18 | 2.4% |
| `amb-small` | bio | 0.216 | 461.94 | 0 | 0 | 0.8% |
| `amb-medium` | bio | 20.651 | 484.25 | 0 | 0 | 1.8% |

## In-place reverse complement

`bio` reverses and complements one private operand. A second application restores the original sequence.
Ribosome has no matched case. No package winner applies.

| Input | Implementation | µs/op | MB/s | B/op | allocs/op | Time spread |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `unamb-small` | bio | 0.233 | 429.90 | 0 | 0 | 0.6% |
| `unamb-medium` | bio | 22.128 | 451.92 | 0 | 0 | 0.3% |
| `unamb-large` | bio | 770.202 | 1,298.37 | 832 | 18 | 0.7% |
| `amb-small` | bio | 0.236 | 424.33 | 0 | 0 | 1.2% |
| `amb-medium` | bio | 22.353 | 447.37 | 0 | 0 | 0.1% |

## Historical runs

The [library run from 16:23 UTC](../benchmark/results/20261228T162337Z/summary.md) and the [command run from 16:58 UTC](../benchmark/results/seqkit-20261228T165833Z/summary.md) of 2026-12-28 came before the types for codon table IDs. The measured operations are equal.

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

For complete files, `ribo translate` has a lower time and a lower peak memory than `seqkit translate` v2.14.0 in all measured cases.
This result applies to uncompressed FASTA, table 1, and one machine. SeqKit has more functions.

Against tools in C, Rust, and Python, `ribo translate` has the lowest time for `ACGT` input. It does not have the lowest time for six frames of `N`, and `esl-translate` uses less memory.
For a FASTA read, `needletail` is faster for all inputs. `seq_io` is also faster for all inputs, except `short-large` with validation.
These results apply to generated input and one processor model.

See [benchmark methods and reproduction](benchmarks.md) for exact boundaries, correctness checks, provenance limits, and reproduction commands.
