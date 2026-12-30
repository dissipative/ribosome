# Changelog

## v0.2.0

This release adds complete GenBank input and output, the translation of CDS features, three commands, and a thread option.
`bioio.ReadFile` and `bioio.WriteFile` give a different result for some GenBank records, as the list shows.

### Read this change first

**The GenBank fields of a record are now in `Record.Metadata`.** This applies to `Accession`, `Version`, `Keywords`, `Source`, `Organism`, `Taxonomy`, and `Description`.
Write `r.Metadata.Organism` in place of `r.Organism`. All other public declarations of v0.1.0 are still present.
`Metadata` is a pointer, and it is nil for FASTA input. A FASTA record therefore needs no memory for these fields: it has 32 bytes, and it had 136 bytes in v0.1.0.
The contract gives [the rules](docs/contract.md#records-and-their-metadata).

### Changes

- `ribo translate` has the option `-j`, `--threads`. The default is one thread, as in v0.1.0, and `max` selects all CPUs. The output does not depend on the option. On a Linux machine with 4 CPUs, `max` makes six frames [2.0 to 4.0 times faster](docs/benchmark-overview.md#more-threads-and-processes).
- `ribo orf` finds the ORFs of each record in six frames, and it writes proteins or a table with the positions.
- `ribo gc` writes a table with the length and the GC content of each record.
- `ribo translate`, `ribo orf`, and `ribo gc` also read GenBank files. The option `-i`, `--in-format` selects the format. With the default `auto`, `LOCUS` as the first word selects GenBank. Version v0.1.0 returned an error for such input.
- `ribo tables` lists the genetic code tables, or the start and stop codons of one table. The message for an unknown table names this command.
- `bioio.GenbankReader` reads one GenBank record at a time, with all fields. `Line` gives the line of the record. `record.Metadata` also has fields for features, references, comments, and other data, and `record.ParseLocation` reads a location. An error for malformed input is a `*bioio.GenbankError` with the line number and the record ID.
- `bioio.GenbankWriter` writes one GenBank record at a time, with all fields. A reader returns an equal record from its output. For a record without such a form, it returns `ErrUnwritableRecord` and writes nothing.
- `bioio.WriteFile` with the format `Genbank` writes all fields. Version v0.1.0 wrote only the ID, the description, and the sequence. It now returns `ErrUnwritableRecord` for a record that a reader cannot read back, also for a nil sequence, which caused a panic.
- The text of `bioio.ErrUnwritableRecord` is now `record has no equal form in the file format`. It named only FASTA.
- `record.Record.Extract` returns the bases of a location, and `record.Record.TranslateCDS` returns the protein of a CDS feature in the form of `/translation`. The contract gives [the rules](docs/contract.md#bases-and-proteins-of-features).
- `bioio.ReadFile` returns an error for a damaged GenBank feature table. Version v0.1.0 ignored the table. The contract lists [all changes](docs/contract.md#genbank-changes-after-v010).
- `bioio.ReadFile` and `bioio.ReadFASTAStream` make the array of the records one time, at the end of the input. Before, the array grew, and each step copied all earlier records.
- The contract is now in `docs/contract.md`, a name without a version.
- The packages have descriptions in the Go documentation.
- `cmd/example_app` is removed. `ribo orf`, `ribo gc`, and `ribo tables` do its work, also for GenBank files.

## v0.1.0

This is the first release with a version number.
The list compares it with the public version of 2023-08-18, commit `593b348`, which Go tools show as `v0.0.0-20230817222117-593b3487ef6a`.
All commits received one author address on 2026-12-28 and therefore have new hashes. In the current history, this commit is `ab7522d`.
The [contract](docs/contract.md) gives the current rules.

### Read these two changes first

1. **`DNASequence.Transcribe` reads the coding strand.** It replaces `T` with `U` and keeps all other symbols.
   `ATGTTTTAA` gives `AUGUUUUAA`. The version of 2023 gave the complement, `UACAAAAUU`, so each translation after `Transcribe` changes.
   To get the earlier result, use `dna.Complement().Transcribe()`.
2. **The constructors reject invalid symbols.** `NewDNASequence` accepts `ACGTRYSWKMBDHVN-` and `NewRNASequence` accepts `ACGURYSWKMBDHVN-`, in both cases.
   The version of 2023 rejected only `U` in DNA and only `T` in RNA. It accepted spaces, digits, `*`, `X`, and all other text.
   The error gives the position of the first invalid byte.

### Requirements

- Go 1.27 or later. The version of 2023 declared Go 1.20.
- The module has a new dependency, `github.com/jessevdk/go-flags`, for the command.

### Sequences and codon tables

| Part of `pkg/sequence` | Version of 2023 | v0.1.0 |
| --- | --- | --- |
| `Complement` and `ReverseComplement` after a `Transcribe` call | `U` in the place of `T`, for the rest of the process | Correct DNA |
| `Translate` and `FindORFs` with a nil table | A panic. For fewer than three bases, `ErrTooShortSequence` from `Translate` and no error from `FindORFs`. | `ErrNilCodonTable` |
| `TranslateCodon` and `ModifyCodonUsage` with a nil receiver | A panic | `X`, and `ErrNilCodonTable` |
| `GetCodonTable` and `Copy` | The start and stop maps were shared with the package. An edit changed later results. | Each result owns its three maps. |
| `CodonTables` | The internal tables of the package | Independent copies |
| `ModifyCodonUsage` with the amino acid `J` | Accepted | An error |
| `ModifyCodonUsage` with a non-ASCII codon of three bytes, such as `ŁA` | Accepted | An error |
| `ModifyCodonUsage` with a nil `Codons` map | A panic | Creates the map |
| Translation of a codon with non-ASCII bytes | A zero byte, or a panic in `TranslateCodon` | `X` |
| `GetCodonTable` and `CodonTable.ID` | The type `int` | The type `TableID`, with a constant for each table, such as `Standard`. `GetCodonTable(1)` still compiles. An `int` variable needs the conversion `TableID(n)`. |
| `GCContent` | A generic function | A function with an interface parameter. A call with a type argument, such as `GCContent[DNASequence](dna)`, does not compile. |
| `AmbiguousNucleotidesMap`, `AmbiguousAminoAcidsMap` | Exported | Removed. A caller edit changed all translations. |

The content of the 27 codon tables did not change.
The results of `Translate`, `FindORFs`, `Reverse`, and `GCContent` are equal for all ASCII input. This is also true for `Complement` and `ReverseComplement` before a `Transcribe` call.

`RNASequence.FindORFs` now takes linear time. ORFs with the same stop codon share the memory of one protein string.

### ORFs of many records

- `sets.DNA` and `sets.RNA` are removed. Use `sets.NewDNASet` and `sets.NewRNASet`, and `sequence.DNA` and `sequence.RNA` for `AppendTranslateFrame`.
- `sets.Set.FindORFs` returns `[]RecordORFs`, one result for each record, in record order. It returned `*ORFs`, a type without access to its results. The type `ORFs` does not exist now.
- Records with equal IDs keep separate results.
- A record with a symbol outside the RNA alphabet is an error. The version of 2023 rejected only `T`.
- The error holds the number and the ID of the record. Use `errors.Is(err, sequence.ErrRNAContainsT)`, not `==`.
- At most `GOMAXPROCS` searches run at the same time. The version of 2023 started one goroutine for each record, but only one search ran at a time.

### Records

- `bioio.Record` is now `record.Record` in the package `pkg/bioio/record`. `bioio.ReadFile`, `bioio.WriteFile`, `sets.NewDNASet`, and `sets.NewRNASet` use the new type.
- `Record.Sequence` is a `*record.Sequence`, not a `string`. Create it with `record.NewSequence(text)`, and read the text with `String()`.
- `record.NewSequence` converts ASCII letters to uppercase. `ReadFile` therefore returns uppercase sequences, and `WriteFile` writes them. The version of 2023 kept the case of the source.
- `bioio.Feature`, `bioio.Reference`, `Record.Features`, and `Record.References` are removed, because no function filled them. A complete GenBank parser is planned after v0.1.

### FASTA files

The table names the errors of `pkg/bioio`. Use `errors.Is` to identify them.

| Case | Version of 2023 | v0.1.0 |
| --- | --- | --- |
| Text before the first header | The text entered the first record. | `ErrMissingHeader` |
| Input without a header | No records and no error | `ErrMissingHeader` |
| Empty header | The bases entered the next record. | `ErrEmptyHeader` |
| A line longer than 64 KiB | The error `token too long` | The complete record |
| Whitespace or digits inside a sequence line | Kept | Removed |
| `WriteFile` with a record that a reader cannot read back, such as an empty ID, a line feed in the ID, or a space or a digit in the sequence | An incorrect file | `ErrUnwritableRecord` |
| `WriteFile` with an error of the file close | No error | The error |

### GenBank files

GenBank support stays partial. These results changed:

- `ReadFile` fills `Accession`, `Keywords`, and `Source`.
- It reads all lines of `DEFINITION`, lines longer than 64 KiB, and a `VERSION` or `ORIGIN` line directly after the taxonomy.
- Only `LOCUS` in a line is an error, and only `VERSION` gives version 0. Both caused a panic.
- `VERSION     .` gives version 0. It was an error.
- `-` and `*` stay in the sequence. Other symbols, such as `?`, are an error. All of them were removed.
- A keyword in the text of another field, such as `ORIGIN` in a comment, does not start a field.
- These inputs are now an error: a missing `//`, each record without a sequence, a supported field outside a record, and text without a record.
- One space separates the words of the taxonomy.
- Each error for malformed input gives the line number.

The contract has the [complete table](docs/contract.md#genbank-compatibility-changes).

### Commands in this repository

- `cmd/example_app` reads the input as the coding strand and prints the longest protein. It read a reversed strand and printed the shortest protein.
- `cmd/codon_tables_gen` returns a nonzero exit code after each error.

### New

- `ribo translate`, a command that translates FASTA files to protein FASTA. The release has archives for Linux and macOS, and the [guide](docs/ribo.md) explains the command.
- `sequence.Translator` with `AppendTranslate` and `AppendTranslateFrame`: compiled codon tables, six frames, and caller buffers.
- `bioio.FASTAReader` and `bioio.FASTAWriter` for one record at a time, and `bioio.ReadFASTAStream`.
- `sequence.TableID` with 27 constants, and the symbols `sequence.Stop` (`*`) and `sequence.Unknown` (`X`).
- `sequence.ErrNilCodonTable`, `sequence.ErrInvalidFrame`, `sequence.ErrInvalidMolecule`, and the errors of `pkg/bioio`.
- The MIT license file, the [contract](docs/contract.md), and [recorded benchmarks](docs/benchmark-overview.md).
