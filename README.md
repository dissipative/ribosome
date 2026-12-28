# Ribosome

[![Go Report Card](https://goreportcard.com/badge/github.com/dissipative/ribosome)](https://goreportcard.com/report/github.com/dissipative/ribosome)

The Ribosome package is a Go library designed for efficient transcription and translation of DNA and RNA sequences, inspired by the real processes in living cells. 
The package provides an easy-to-use API for handling DNA, RNA, and Protein sequences, as well as functionality to work with different genetic code translation tables.

Disclaimer: Go language is not a popular choice for bioinformatics library such as this and there are much better solutions written in other languages. 
This library was written just for fun and as proof of concept. 

## Features

- DNA, RNA, and Protein sequence handling
- Support for ambiguous nucleotides and amino acids
- Transcription of DNA to RNA
- Translation of RNA to Protein
- `ribosome translate`, a command that translates FASTA files to protein FASTA
- Genetic code translation tables with custom codon usage modification
- ORF finding in the three forward frames, for one sequence or for many records at the same time
- GC-content calculation
- FASTA input and output, one record at a time
- Partial GenBank input: ID, accession, version, definition, keywords, source, organism, taxonomy, and sequence, without features and references
- GenBank output of the ID, the definition, and the sequence

## Installation

To install the Ribosome package, use the following command:
```
go get github.com/dissipative/ribosome
```

## Command

`ribosome translate` reads DNA or RNA records from a FASTA file or stdin and writes protein FASTA to stdout or a file.

```
go build -o ribosome ./cmd/ribosome
./ribosome translate --transl-table 5 --frame 6 --append-frame --out-file proteins.fas genes.fas
```

| Option | Effect | Default |
| --- | --- | --- |
| `-T`, `--transl-table` | NCBI genetic code table. | `1` |
| `-f`, `--frame` | Frames, separated by commas: `1`, `2`, `3`, `-1`, `-2`, `-3`, or `6` for all six frames. | `1` |
| `-F`, `--append-frame` | Adds the frame to each record ID, for example `seq1_frame=-1`. | off |
| `-o`, `--out-file` | Output file, or `-` for stdout. | `-` |
| `-w`, `--line-width` | Maximum length of a sequence line, or `0` for one line. | `60` |

The command keeps one record in memory, so the peak memory depends on the longest record and not on the file size.
It stops with exit code 1 at a record with both `T` and `U` or with a symbol outside the IUPAC nucleotide alphabet.
A codon with a gap, or an ambiguous codon with more than one possible amino acid, gives `X`.
The command does not read compressed files or FASTQ, and it accepts one input file.
The [v0.1 contract](docs/v0.1-contract.md#command-ribosome-translate) gives all rules.

In the [recorded comparison](docs/benchmark-overview.md#fasta-to-protein-fasta-against-seqkit) with SeqKit v2.14.0, the outputs are equal and Ribosome has the lower time and peak memory in all measured cases.
It is 4.2 to 9.3 times faster for random DNA with records of 150 bases or more, and 1.6 to 3.3 times faster for very short records and for records with only `N`.
SeqKit has more functions, such as compressed input, FASTQ input, and options that trim the protein.

## Usage

The `sequence` package interprets DNA and RNA in the 5-prime to 3-prime direction.
`Transcribe` replaces `T` with `U` on the coding strand.
The constructors accept IUPAC ambiguity symbols and `-`, normalize case, and reject other symbols.

```go
package main

import (
    "fmt"
    "github.com/dissipative/ribosome/pkg/sequence"
)

func main() {
    dna, err := sequence.NewDNASequence("ATGTTTTAA")
    if err != nil { panic(err) }
    rna := dna.Transcribe()
    table, err := sequence.GetCodonTable(1)
    if err != nil { panic(err) }
    protein, err := rna.Translate(&table)
    if err != nil { panic(err) }
    fmt.Println(dna)
    fmt.Println(rna)
    fmt.Println(protein)
}
```

Output:

```text
ATGTTTTAA
AUGUUUUAA
MF*
```

`dna.ReverseComplement()` returns the opposite strand in the 5-prime to 3-prime direction.
`sequence.GCContent(dna)` returns a fraction from zero to one.
`rna.FindORFs(1, &table)` returns complete start-to-stop ORFs, with nested ORFs included.
`sets.NewRNASet(records).FindORFs(1, &table)` searches many records concurrently and returns one result for each record, in record order.

## Custom codon tables

Each retrieved table owns independent maps.
`ModifyCodonUsage` accepts uppercase RNA codons and supported amino acids.
The method changes only `Codons`.

```go
err = table.ModifyCodonUsage(map[string]sequence.AminoAcid{
    "AUA": 'M',
})
```

The [v0.1 contract](docs/v0.1-contract.md) states implemented behavior, compatibility changes, and limits.
`bioio.FASTAReader` returns one FASTA record at a time. `bioio.ReadFile` and `bioio.ReadFASTAStream` keep all records in memory.
GenBank support is partial. The contract lists the [supported and unsupported fields](docs/v0.1-contract.md#genbank-input-and-output).

## Documentation

For more detailed documentation and examples, please visit the GoDoc page.

## Contributing

Contributions are welcome! If you have suggestions, bug reports, or want to contribute to the code, please open an issue or submit a pull request on the GitHub repository.

## License

The Ribosome package is released under the MIT License. See the LICENSE file for details.
