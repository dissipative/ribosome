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
- Genetic code translation tables with custom codon usage modification
- ORF finding
- GC-content calculation

## Installation

To install the Ribosome package, use the following command:
```
go get github.com/dissipative/ribosome
```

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
`rna.FindORFs(1, &table)` returns complete start-to-stop ORFs.

## Custom codon tables

Each retrieved table owns independent maps.
`ModifyCodonUsage` accepts uppercase RNA codons and supported amino acids.
The method changes only `Codons`.

```go
err = table.ModifyCodonUsage(map[string]sequence.AminoAcid{
    "AUA": 'M',
})
```

The [v0.1 contract](docs/v0.1-contract.md) states implemented behavior, compatibility changes, and planned work.
`bioio.FASTAReader` returns one FASTA record at a time. `bioio.ReadFile` and `bioio.ReadFASTAStream` keep all records in memory.
The main translation CLI remains incomplete.

## Documentation

For more detailed documentation and examples, please visit the GoDoc page.

## Contributing

Contributions are welcome! If you have suggestions, bug reports, or want to contribute to the code, please open an issue or submit a pull request on the GitHub repository.

## License

The Ribosome package is released under the MIT License. See the LICENSE file for details.
