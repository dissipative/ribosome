# Ribosome

[![CI](https://github.com/dissipative/ribosome/actions/workflows/ci.yml/badge.svg)](https://github.com/dissipative/ribosome/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/dissipative/ribosome.svg)](https://pkg.go.dev/github.com/dissipative/ribosome)
[![Go Report Card](https://goreportcard.com/badge/github.com/dissipative/ribosome)](https://goreportcard.com/report/github.com/dissipative/ribosome)

Ribosome is a Go library and a command for verified translation of DNA and RNA to protein.
Tests compare each codon of the 27 NCBI genetic code tables, in all six frames, with a separate reference implementation.
They also compare real genes, and each CDS of three GenBank records, with the proteins that NCBI publishes.

- Translation of one frame or all six frames, with ambiguity symbols and custom codon tables.
- Transcription, reverse complement, GC content, and ORFs in the three forward frames.
- FASTA input and output, one record at a time.
- The command `ribo` for FASTA and GenBank files: `translate` writes proteins, `orf` finds ORFs in both strands, and `gc` writes the GC content. `ribo tables` lists the genetic codes. Version v0.1.0 has only `translate` and reads only FASTA.
- GenBank input and output with all fields, features, and locations, one record at a time. Version v0.1.0 reads and writes only a part of the fields.
- Translation of the CDS features of a GenBank record, with introns, both strands, partial ends, and `/transl_except`. It is not in v0.1.0.

## Installation

The [releases page](https://github.com/dissipative/ribosome/releases) has the command `ribo` for Linux and macOS. It needs no Go installation. The [ribo guide](docs/ribo.md) shows each step.

The library needs Go 1.27 or later. Go 1.21 and later versions download Go 1.27 automatically, unless `GOTOOLCHAIN=local` is set.

```sh
go get github.com/dissipative/ribosome@latest                  # the library, in your module
go install github.com/dissipative/ribosome/cmd/ribo@latest      # the command, from its source
```

In a clone of this repository, `go install ./cmd/ribo` installs the command.

## Library example

This program translates the six frames of one DNA sequence.

```go
package main

import (
	"fmt"
	"log"

	"github.com/dissipative/ribosome/pkg/sequence"
)

func main() {
	table, err := sequence.GetCodonTable(sequence.Standard)
	if err != nil {
		log.Fatal(err)
	}
	translator, err := sequence.NewTranslator(&table)
	if err != nil {
		log.Fatal(err)
	}

	dna := []byte("ATGTTTTAA")
	var protein []byte // one buffer for all frames
	for _, frame := range []int{1, 2, 3, -1, -2, -3} {
		protein, err = translator.AppendTranslateFrame(protein[:0], dna, sequence.DNA, frame)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%2d %s\n", frame, protein)
	}
}
```

Output:

```text
 1 MF*
 2 CF
 3 VL
-1 LKH
-2 *N
-3 KT
```

The [package documentation](https://pkg.go.dev/github.com/dissipative/ribosome) has more examples, such as `bioio.FASTAReader`, `record.Record.TranslateCDS`, and `sets.Set.FindORFs`.

## Command example

```sh
printf '>gene1 first gene\nATGTTTTAA\n>gene2\nauggcnuag\n' > genes.fas
ribo translate --transl-table 1 --frame 1,-1 --append-frame genes.fas
```

Output:

```text
>gene1_frame=1 first gene
MF*
>gene1_frame=-1 first gene
LKH
>gene2_frame=1
MA*
>gene2_frame=-1
LXH
```

The command reads DNA and RNA records from a FASTA or GenBank file. It stops with an error at an invalid symbol.
The [ribo guide](docs/ribo.md) explains all options, and the [contract](docs/v0.1-contract.md#commands-of-ribo) gives all rules.

## Measured speed

![Translation speed of Ribosome and bio for ten inputs](docs/charts/library.svg)

`bio` is the Go library of SeqKit, `github.com/shenwei356/bio`. The [recorded run](benchmark/results/20261228T171525Z/summary.md) gives these results:

- From 10,000 bases, Ribosome translates `ACGT` sequences 15 to 18 times faster than `bio` v0.18.3, and highly ambiguous sequences 2.0 to 3.0 times faster.
- For one frame of 100 bases, `bio` is 2.1 to 2.4 times faster. See [the next section](#where-bio-or-seqkit-is-better).

![Speed and peak memory of ribo translate and seqkit translate for 14 cases](docs/charts/command.svg)

The [recorded run](benchmark/results/seqkit-20261228T172253Z/summary.md) compares complete processes with SeqKit v2.14.0, with one thread:

- Both commands write equal files in all 14 cases.
- `ribo translate` is 1.6 to 11.8 times faster, and its peak memory is 1.5 to 15.9 times lower.

A [third comparison](docs/benchmark-overview.md#comparison-with-tools-in-other-languages) covers tools in C, Rust, and Python on a Linux arm64 machine:

- For `ACGT` input, `ribo translate` is faster than EMBOSS `transeq`, Easel `esl-translate`, OrfM, and Biopython.
- The Rust crates `needletail` and `seq_io` read FASTA faster in most cases, and `esl-translate` uses less memory.

Limits of these results:

- The measurements against `bio` and SeqKit come from one computer, an Apple M1 Pro with Go 1.27.3. The third comparison comes from one virtual machine.
- The sequences are random, and the input files are in the file cache. Real data and other computers give other ratios.
- The results apply only to the measured operations. The [benchmark overview](docs/benchmark-overview.md) has all cases, and [the procedure](docs/benchmarks.md#comparison-limits) lists the comparison limits.

## Where bio or SeqKit is better

- One frame of a short sequence: `RNASequence.Translate` compiles the codon table in each call, and `bio` has prepared tables. For many short sequences, use one `Translator`.
- One very long FASTA record: `fastx` of `bio` validates it in parallel. For a record of 599,940 bases, it is 4 percent faster than `FASTAReader`.
- Allocated bytes for FASTA input: `fastx` allocates less in all six measured pairs, because it reuses large buffers.
- Changes in place: `bio` can complement a sequence without a new output. Ribosome has no such function.
- General work with sequence files: SeqKit reads FASTQ and compressed files, and it has many other commands. `ribo` has four commands.

## Design

- **Compiled codon table.** `NewTranslator` converts the codon maps to an array with 64 entries. The translation of an `ACGU` codon reads no map. An ambiguous codon gives an amino acid only if all its expansions agree.
- **Caller buffers.** `AppendTranslateFrame` appends to a slice of the caller. If the slice has sufficient capacity, the call makes no allocation. The reverse frames read the source from its end, without a copy of the reverse complement.
- **One record at a time.** `FASTAReader` uses its buffers again for each record. The memory depends on the longest record, not on the file size. A caller must copy a record to keep it.
- **Contract tests.** The [contract](docs/v0.1-contract.md) states each rule. The tests take their expected results from literal values, reference implementations, and NCBI data, not from the measured code. Fuzz tests cover the sequence operations and the file readers.

## Reproduction

```sh
make check         # all checks of the library and of the benchmark module
make docker-check  # the same checks in the official Go image
sh benchmark/reproduce.sh                        # comparison with bio
sh benchmark/compare-seqkit.sh /path/to/seqkit   # comparison with SeqKit
sh benchmark/compare-tools.sh                    # comparison with C, Rust, and Python tools, needs Docker on arm64
make charts        # new charts from the newest recorded results
```

The directory [benchmark/results](benchmark/results) holds the raw samples, the environment, and the source checksums of each recorded run.

## Documents

- [Guide to ribo](docs/ribo.md): installation, examples, and options of the commands.
- [Contract of v0.1](docs/v0.1-contract.md): behavior, error rules, and limits of each operation.
- [Benchmark overview](docs/benchmark-overview.md) and [benchmark procedure](docs/benchmarks.md).
- [Changelog](CHANGELOG.md): all compatibility changes since the public version of 2023.

Use a GitHub issue for a question or a fault report.

## License

[MIT License](LICENSE), copyright (c) 2023-2026 Artem Frolov.
