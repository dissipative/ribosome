# Ribosome contract

Status: sequence behavior, ORF lookup, record-at-a-time input and output of FASTA and GenBank files, the translation of CDS features, and the command `ribo translate` are implemented.
The options `--threads` and `--in-format` of this command and the commands `ribo gc`, `ribo orf`, and `ribo tables` are new in v0.2.0. `GenbankReader`, `GenbankWriter`, the GenBank fields that they use, `Record.Extract`, and `Record.TranslateCDS` are also new in v0.2.0.

The sections about compatibility changes compare the code before and after each change. Some of that earlier code was never public.
The [changelog](../CHANGELOG.md) lists all changes since the public version of 2023.

## Direction, validation, and ownership

DNA and RNA strings represent the 5-prime to 3-prime direction.
For example, coding DNA `ATGTTTTAA` produces RNA `AUGUUUUAA` and protein `MF*` under table 1.
The exported sequence types are strings. Their methods do not change the source string or reuse caller buffers.
Separate sequence operations can run concurrently.

`NewDNASequence` accepts the bytes `ACGTRYSWKMBDHVN-` in both cases and returns uppercase.
`NewRNASequence` accepts the bytes `ACGURYSWKMBDHVN-` in both cases and returns uppercase.
Both constructors accept empty input and return an empty sequence without an error.
Whitespace, punctuation other than `-`, opposite bases, digits, and nonalphabet bytes produce an error and an empty result.
RNA input with `T` returns `ErrRNAContainsT`. Other invalid input returns an error with the position of the first invalid byte in the source.
For example, DNA input `atgn-` returns `ATGN-`, and DNA input `AU` returns an error.
Uppercase input returns without a copy. Input with lowercase symbols returns in a new string.

Both constructors reject each non-ASCII character. The error gives the position of its first byte and an ASCII form of the character.
For example, DNA input `aſg` with U+017F returns `invalid DNA symbol at byte 1: '\u017f'`.
This rule is a compatibility change. Before it, the constructors converted U+017F to `S`: `ſ` returned `S`, and `aſg` returned `ASG`.
No other accepted input changed. The error text now shows the source symbol, not its uppercase form.

Direct conversion, such as `DNASequence("X")`, bypasses validation.
Length and reverse use bytes. Complement converts supported lowercase letters to uppercase and replaces each unknown byte with `-`.
Transcription normalizes case, replaces `T` with `U`, and replaces unknown bytes with `-`.
Translation normalizes each complete three-byte codon. Invalid codons return `X` without a new panic.
ORF lookup uses exact source case. Lowercase direct RNA conversion does not normalize start or stop lookup.
Use constructors for validated input.

## Complement and reverse complement

Input: a DNA sequence. Output: a new DNA sequence. Neither method returns an error.
`Complement` maps `A/T`, `C/G`, `R/Y`, `K/M`, `B/V`, and `D/H` pairs.
`S`, `W`, `N`, and `-` retain their symbols. Unknown bytes become gaps.
`ReverseComplement` reverses the byte order and applies complement.
For example, `ATG` produces complement `TAC` and reverse complement `CAT`.
Empty input produces empty output. Two reverse complements restore valid normalized DNA.
Each call makes one allocation, the result.
Previous transcription calls do not affect either result.

## Transcription

Input: coding DNA. Output: a new RNA string. The method returns no error.
`Transcribe` replaces `T` with `U` and preserves all supported ambiguity symbols and gaps.
For example, `ATGRY-` produces `AUGRY-`. Empty input produces empty output.
Each unknown byte becomes one gap, so the length does not change. `U` is also an unknown byte in DNA.
Each call makes one allocation, the result.
For an opposite strand, use `ReverseComplement` explicitly before transcription.

This convention changes the old complementary-RNA result.
Callers that require the old same-order complement can use `dna.Complement().Transcribe()`.

The result for non-ASCII bytes also changed. The constructors reject such bytes, so only a direct conversion can hold them.
For example, `DNASequence("\xff").Transcribe()` returned `---` and now returns `-`.
`DNASequence("ſ").Transcribe()` with U+017F returned `S` and now returns `--`, one gap for each byte.

## GC content

Input: a `NucleotideSequence`. Output: a `float64` fraction. The function returns no error and changes no sequence.
The numerator counts literal `G` and `C` after case normalization.
The denominator includes all sequence positions, including ambiguity symbols and gaps.
For example, `GCN-` returns `0.5`, `GCGC` returns `1`, and `AT--` returns `0`.
Empty input returns zero. A nil interface is unsupported.
For custom interface implementations, `Length` must match the byte length of `String`.

## Translation

Input: RNA and a `*CodonTable`. Output: a new protein string and an error.
A nil table returns `ErrNilCodonTable` before the length check.
Input shorter than three bytes returns `ErrTooShortSequence`.
Translation uses complete codons and ignores the final one or two bytes.
For example, `AUGUU` returns `M`, and `AUGUAAUUU` returns `M*F` under table 1.
Ordinary translation retains internal and terminal stops as `*`. The constants `Stop` and `Unknown` hold the symbols `*` and `X`.

Ambiguous codons produce one amino acid only when every expansion exists and all expansions agree.
For example, `CUY` returns `L`, `URA` returns `*`, and `AAM` returns `X` under table 1.
An unknown codon, a gap, a missing expansion, or multiple amino acids returns `X`.
Table 2 translates `UGA` as `W`. Table 1 translates `UGA` as `*`.
`TranslateCodon` returns `X` for a nil receiver or a normalized codon length other than three bytes.

Each `Translate` call compiles the codon table once and then reads the compiled table.
The call makes one allocation, the protein, for every sequence length and every table that the package supplies or `ModifyCodonUsage` changes.
The compile step costs more than the translation of a short sequence. Use a `Translator` for many short sequences.

## Compiled translation

`NewTranslator` accepts a `*CodonTable` and returns a `*Translator` and an error. A nil table returns `ErrNilCodonTable`.
A `Translator` owns a snapshot of `CodonTable.Codons`.
`NewTranslator` reads the map before it returns. Later edits of the map do not change the `Translator`.
To apply an edit, create a new `Translator`. `CodonTable` holds no cache, so `RNASequence.Translate` always uses the current map.
A `Translator` does not hold start or stop codons, the table ID, or the table name.

A `Translator` is immutable. Many goroutines can use one `Translator` without synchronization.
The source maps must not change during a `NewTranslator` call. After the call, edits need no synchronization with the `Translator`.
The zero value holds no codons and returns `X` for each codon.

`AppendTranslate(dst, rna []byte) []byte` appends one amino acid for each complete codon of `rna` to `dst` and returns the extended slice.
The codon rules are the rules of `RNASequence.Translate`. For example, `augcuy` appends `ML`, and `ATG` appends `X` because `T` is not `U`.
The method validates nothing and returns no error:

- Input shorter than three bytes appends nothing. The result is `dst`, and a nil `dst` stays nil.
- A partial final codon of one or two bytes appends nothing. For example, `AUGUU` appends `M`.

The caller owns both slices. The method does not change `rna` and retains neither slice after the call.
If the capacity of `dst` is sufficient, the result uses the same array, and the method makes no allocation.
Otherwise, the result uses a new array, as with the Go `append` function.
The spare capacity of `dst` must not overlap `rna`.

An edit of the exported maps can add a codon that `ModifyCodonUsage` rejects, such as `---` or `ATG`.
It can also add an ambiguity symbol. Translation applies such edits, as `TranslateCodon` does.
Codons with a symbol outside the known bases and ambiguity symbols then use a slower path with allocations for each codon.

## Frame translation

`(*Translator).AppendTranslateFrame(dst, src []byte, molecule Molecule, frame int) ([]byte, error)` translates one of six frames.
It appends one amino acid for each complete codon of the frame to `dst` and returns the extended slice.
The rules of `AppendTranslate` for ownership, allocation, and overlap apply. The method does not allocate a reverse complement.

`molecule` states how the frame reads `src`. The zero value is invalid, so each caller must choose:

| Molecule | Fourth base | Unknown byte |
| --- | --- | --- |
| `DNA` | `T` | `U` and each byte outside the DNA alphabet |
| `RNA` | `U` | `T` and each byte outside the RNA alphabet |

Both cases of a symbol are equal. A codon with a gap or an unknown byte returns `X`. The method validates nothing.
The rule of `RNASequence.Translate` and `AppendTranslate` does not change: `T` is not `U`, and `ATG` returns `X`.

### Frame rule

Frames 1, 2, and 3 start at the first, second, and third byte of `src`.
Frame `-k` is frame `k` of the reverse complement of `src`. It starts at the last, second last, or third last byte.
The codon limits of frame `-k` therefore depend on the sequence length.
For ASCII DNA, frame `k` gives the result of `Transcribe`, a slice from byte `k-1`, and translation.
Frame `-k` gives the result of the same steps after `ReverseComplement`.

For example, DNA `ATGTTTTAA` has the reverse complement `TTAAAACAT` and these proteins under table 1:

| Frame | 1 | 2 | 3 | -1 | -2 | -3 |
| --- | --- | --- | --- | --- | --- | --- |
| Protein | `MF*` | `CF` | `VL` | `LKH` | `*N` | `KT` |

A frame of `L` source bytes holds `(L-(k-1))/3` complete codons, rounded down. It ignores one or two bytes after the last codon.
A frame without a complete codon appends nothing and returns no error. The result is `dst`, and a nil `dst` stays nil.
`RNASequence.Translate` still returns `ErrTooShortSequence` for such input.

A frame other than 1, 2, 3, -1, -2, and -3 returns `ErrInvalidFrame`. A molecule other than `DNA` and `RNA` returns `ErrInvalidMolecule`.
Both errors also apply to empty input. The result with an error is `dst` without a change. Use `errors.Is` to identify the error.

### Source coordinates

All positions start at zero, and each end is exclusive, as in the ORF results.
`L` is the length of `src`, and `i` is a position in the protein of one call.

| Frame | Source bytes of position `i` | Order |
| --- | --- | --- |
| `k` = 1, 2, 3 | `k-1+3*i` to `k+2+3*i` | From the low byte to the high byte. |
| `-k` = -1, -2, -3 | `L-(k-1)-3*i-3` to `L-(k-1)-3*i` | From the high byte to the low byte, with the complement of each symbol. |

In the example, position 1 of frame 2 is `F`, from bytes 4 to 7, `TTT`.
Position 0 of frame -1 is `L`, from bytes 6 to 9. These bytes are `TAA`, and their reverse complement is `TTA`.
If `dst` already holds amino acids, subtract their count from the index in the result.

### Direct map edits

A direct edit of `CodonTable.Codons` can add a codon such as `---`. RNA frames 1, 2, and 3 apply such an edit as `AppendTranslate` does.
DNA frames and reverse frames read each byte outside their alphabet as a gap, as `Complement` and `Transcribe` do.
An added codon `---` therefore also matches unknown bytes in these frames.

## ORF lookup

Input: RNA, a minimum codon count, and a `*CodonTable`. Output: a slice of `ORF` and an error.
`RNASequence.FindORFs` reads the three forward frames with the exact start and stop maps of the table.
It returns complete segments from a start codon to the first stop codon after it, with zero-based start and exclusive end positions.
For example, `AUGCCCUAA` returns positions `0` to `9`, frame `1`, three codons, and protein `MP*`.

- The order of the ORFs is by frame and then by start position.
- Each start codon gives its own ORF. `AUGGUGAUGGUGUGA` returns `MVMV*` from position 0 and the nested `MV*` from position 6.
- The minimum codon count includes the start codon and the stop codon. Values below one become one.
- A start codon without a later stop codon in its frame gives no ORF. An absent complete ORF returns no entries.
- A custom codon can be a start codon and a stop codon. It then ends the ORFs before it and starts a new one.
- A nil table returns `ErrNilCodonTable`.

The time is linear in the sequence length plus the number of ORFs.
ORFs with the same stop codon share the memory of one protein string. One nested ORF therefore keeps the longest protein of its group in memory.
To keep only a short protein, copy its text with `strings.Clone`.
One call compiles the codon table at most once, for the first segment that it returns.
The method does not find reverse-strand ORFs or partial ORFs.

### Many records

`Set.FindORFs` returns one `RecordORFs` for each record, in the order of the records in the set.
`RecordORFs` holds the record `ID` and the slice `ORFs` with the rules above. `ORFs` is nil for a record without ORFs.

```go
results, err := sets.NewRNASet(records).FindORFs(100, &table)
if err != nil {
    return err
}
for i, result := range results { // result i belongs to records[i]
    fmt.Println(i, result.ID, len(result.ORFs))
}
```

Records with equal IDs keep separate results. A set without records returns an empty slice.
At most `runtime.GOMAXPROCS(0)` searches run at the same time, and no lock is held during a search.
The caller owns the results. The caller must not change the records or the codon table during the call.

A DNA set returns an error, because the search requires RNA. A nil table returns `ErrNilCodonTable`.
A record with a symbol outside the RNA alphabet, or without a sequence, stops the search. The method then returns nil results.
The error gives the number and the ID of the first invalid record in the set, for example `record 251 ("seq9"): string contains T base and is not valid RNA sequence`.
Use `errors.Is` to identify `ErrRNAContainsT`.

### ORF compatibility changes

The results of `RNASequence.FindORFs` and their order did not change.

| Part of `pkg/sets` | Earlier behavior | Current behavior |
| --- | --- | --- |
| Result of `Set.FindORFs` | `*ORFs`, a type without access to its results | `[]RecordORFs` |
| Type `ORFs` with `Lock`, `TryLock`, and `Unlock` | Exported | Removed. The result needs no lock. |
| Records with equal IDs | One result for all of them | One result for each record |
| Error for an invalid record | The first error in time, without the record. `err == ErrRNAContainsT` was true. | The error of the first invalid record in the set, with its number and ID. Use `errors.Is`. |
| Record with a nil `Sequence` | A panic in a goroutine, which ended the process | An error |

## Codon table ownership and custom changes

`GetCodonTable` takes a `TableID`, the number of an NCBI table. The package has one constant for each of the 27 tables, for example `Standard` for 1 and `InvertebrateMitochondrial` for 5.
The name of a constant is the first NCBI name of the table. A number such as `GetCodonTable(5)` compiles, and an `int` variable needs the conversion `TableID(n)`.
`GetCodonTable` returns an error for an unknown ID, because `TableID(99)` also compiles.
The 27 tables equal version 4.6 of the NCBI file `gc.prt`, for amino acids, start codons, and stop codons. The check was on 2026-12-28.
Each retrieval, `Copy`, and `CodonTables` enumeration owns independent `Codons`, `StartCodons`, and `StopCodons` maps.
Enumeration also owns its result slice. Caller edits do not change internal tables or later retrievals.
An ordinary Go assignment of a table still shares its maps. Use `Copy` for an independent table.
Concurrent reads are supported. Concurrent writes to the same caller-owned map require caller synchronization.

`ModifyCodonUsage` validates all entries before any change.
It accepts three-character uppercase RNA codons, including ambiguity symbols, and the supported amino acids `ACDEFGHIKLMNPQRSTVWYBZX`.
It rejects lowercase codons, DNA `T`, gaps, invalid lengths, and unsupported amino acids, including `*`.
A nil receiver returns `ErrNilCodonTable`. A nil `Codons` map becomes a new map after successful validation.
For example, custom `AUA: M` changes ordinary translation of `AUA` to `M`.
Only `Codons` changes. Start and stop maps require explicit caller edits.
Ambiguous custom keys do not override expansion lookup. `CUY: F` stores the key but translation still resolves `CUU` and `CUC`.
The expansions of the ambiguity symbols are fixed. A caller cannot read or change them.

## FASTA input: one record at a time

`NewFASTAReader(io.Reader)` returns a `*FASTAReader`. Each `Read` call returns one `FASTARecord` or one error, and `io.EOF` after the last record.
The caller owns the source and closes it. The reader can read more bytes from the source than the records that it returned.

| Part of `FASTARecord` | Content |
| --- | --- |
| `Header` | The complete header text after `>`, as `[]byte`. |
| `Sequence` | The symbols of all sequence lines, as `[]byte`, in the case of the source. It holds no line break, no other ASCII whitespace, and no digit. |
| `Line` | The line number of the header. The first line of the input is line 1. |
| `ID()` | The first word of `Header`. A space or a tab ends the word. The ID is never empty for a record of a reader. |
| `Copy()` | A record with its own memory. |

For example, `>seq1 first record` with the lines `ATGC` and `atgn` gives the ID `seq1`, the header `seq1 first record`, and the sequence `ATGCatgn`.

### Ownership and memory

`Header`, `Sequence`, and the result of `ID()` are valid until the next `Read` call. The reader then uses their memory again.
Use `Copy` to keep a record. The caller can change the bytes of a record. Such a change does not reach a later record.

The memory of the reader depends on the longest record, not on the input size or the record count.
The reader holds a 64 KiB input buffer, two header buffers, and one sequence buffer.
The capacity of the sequence buffer is at most two times the text of the longest record. The buffer does not become smaller.
After the buffers have their final size, a `Read` call makes no allocation.
A record or a line has no length limit. A line of 100,000,000 bases gives one record.
One goroutine at a time can use a reader.

### Lines

- LF and CRLF end a line. The last line can end without a line break.
- The reader removes whitespace at both ends of each line, by the rules of `bytes.TrimSpace`, and ignores blank lines.
- A line with `>` as its first byte after this step is a header. A `>` at a later position is a part of the header or the sequence.
- A carriage return inside a line does not end the line. It stays in a header.
- The reader removes ASCII whitespace and the digits 0 to 9 inside each sequence line. It returns no error for them.

The last rule reads numbered sequence blocks. For example, `1 ACGT ACGT 60` gives `ACGTACGT`. A line with only digits adds no symbol.
The removed bytes are space, tab, carriage return, vertical tab, form feed, and `0` to `9`.
The rule is the same with and without an alphabet, and it does not apply to headers.
Non-ASCII whitespace inside a line stays in the sequence. A line such as `1 >AC` is not a header, and it adds `>AC`.

### Rules for malformed input

| Case | Example | Rule |
| --- | --- | --- |
| Text before the first header | `ACGT`, then `>a` | `ErrMissingHeader` with the number of the first line that is not blank. Digits are also such text. |
| Input without a header | `ACGT` | The same rule. A byte order mark before the first `>` is also such text. |
| Empty header | `>` or `>` with only whitespace | `Read` first returns the records before it, and then `ErrEmptyHeader` with the number of the header line. |
| Header without sequence lines | `>a`, then `>b` | A valid record with an empty sequence. |
| Symbol outside each alphabet | `AC*?` | Accepted without a change by default. With an alphabet, `ErrInvalidSymbol` with the line number. |
| Whitespace or digits inside a sequence line | `1 ACGT ACGT 60` | Removed without an error, with and without an alphabet. |
| Empty input, or only blank lines | | No record and no error, only `io.EOF`. |

Validation of symbols is off by default. `SetAlphabet(symbols)` starts it, before the first `Read` call.
The constants `DNAAlphabet` and `RNAAlphabet` hold the symbols that `NewDNASequence` and `NewRNASequence` accept.
The caller can combine alphabets, for example `DNAAlphabet + "U"`, or supply other symbols. The case of ASCII letters has no effect.
Whitespace and digits in `symbols` also have no effect, because no sequence of a reader holds them.
The reader removes only line breaks, whitespace, and digits. It never changes or removes another byte of a sequence line.

Each error for malformed input is a `*FASTAError` with the fields `Line`, `ID`, and `Err`. Use `errors.Is` to identify the cause.
`ID` holds the ID of the record for `ErrInvalidSymbol`, and is empty for the other causes.
The text of `ErrInvalidSymbol` also gives the symbol and its position in the sequence.
This position starts at zero and counts only the bytes that stay in the sequence.
For example, `fasta: line 5: record "b": invalid symbol at byte 6 of the sequence: '*'`.

`Read` returns an error of the source without a change, and it does not return the record that it did not complete.
An error is final. Each later call returns the same error.

## FASTA input: all records

`ReadFASTAStream(io.Reader)` returns all records as `[]record.Record` and an error. It uses a `FASTAReader` without an alphabet.
Despite its name, the function keeps the complete dataset in memory. Use a `FASTAReader` for large input.
The caller owns the source and closes it. `ReadFile` opens and closes its file.
Each error returns nil records, even after earlier records. An empty input returns no records and no error.

`ID` of a `record.Record` holds the complete header text, not only the first word.
The sequence holds its ASCII letters in uppercase. For example, `>id x` with `atgc` gives the ID `id x` and the sequence `ATGC`.

`record.NewSequence` returns an immutable `*record.Sequence` with the text and a molecule type. It holds no position index.
`NewSequence` changes only lowercase ASCII letters, keeps the length, and validates nothing. For example, `aſg` with U+017F gives `AſG`.
Input without lowercase ASCII letters shares the memory of the source string.
`String` returns the text without a copy. Copies of a record share one `*record.Sequence`.

## FASTA output

`NewFASTAWriter(io.Writer)` returns a `*FASTAWriter`. `Write` adds one `FASTARecord` to a buffer, and `Flush` writes the buffer.
Call `Flush` after the last record. The caller owns the output and closes it.
`SetLineWidth(n)` sets the maximum number of bytes in a sequence line. Zero is the default and writes each sequence in one line.
An empty sequence gives one empty line. `Write` keeps no part of the record after the call.
An output error is final. Each later `Write` or `Flush` call returns it.

`Write` returns `ErrUnwritableRecord` and writes no part of the record if a `FASTAReader` cannot read the same text again:

- The header is empty or holds only whitespace.
- The header contains a line feed.
- The sequence contains ASCII whitespace or a digit. A reader removes these bytes.
- A sequence line of the output starts with `>`, or has non-ASCII whitespace at one end.

The check guarantees the write and read cycle: a reader returns the same sequence for each record that `Write` accepts, for each line width.
The writer accepts other records after this error. It validates no alphabet.
The text of this error is now `record has no equal form in the file format`, because `GenbankWriter` also uses it. In v0.1.0, it was `record has no equal FASTA form`.
A reader removes whitespace at the end of a header, so such whitespace does not survive the cycle.
Each record of a `FASTAReader` with only ASCII symbols and without `>` in its sequence is writable for each line width.

`WriteFile` creates or truncates the file, writes all records without line breaks in a sequence, and closes the file.
It returns the first write error, or the error of the file close. After an error, the file is not complete.

## Records and their metadata

A `record.Record` has three fields:

| Field | Content | FASTA input | GenBank input |
| --- | --- | --- | --- |
| `ID` | The name of the record | The complete header text | The name in `LOCUS` |
| `Sequence` | A pointer to the immutable sequence | Not nil | Not nil |
| `Metadata` | A pointer to all other fields | Nil | Not nil |

On a 64-bit system, a record has 32 bytes, and the metadata is a separate part of the memory. A program can therefore hold many FASTA records without memory for empty GenBank fields.
`Set.FindORFs` does not read the metadata.

Check that `Metadata` is not nil before you read a field, if the record can come from FASTA input:

```go
if r.Metadata != nil {
	fmt.Println(r.Metadata.Organism)
}
```

Copies of a record share one `Sequence` and one `Metadata`. A change of a metadata field is therefore visible in all copies. To change only one copy, first copy the struct:

```go
metadata := *r.Metadata
metadata.Organism = "Homo sapiens"
r.Metadata = &metadata
```

`Record.Extract`, `Record.TranslateCDS`, and `GenbankWriter.Write` accept a record with nil metadata. They use empty fields for it, and they do not change the record.

## GenBank input: one record at a time

`NewGenbankReader(io.Reader)` returns a `*GenbankReader`. Each `Read` call returns one `record.Record` or one error, and `io.EOF` after the last record.
The caller owns each record, and later calls do not change it. The caller also owns the source and closes it.
`Line` returns the number of the `LOCUS` line of the last record, or 0 before the first record.
The memory depends on the longest record, not on the input size. A line has no length limit. One goroutine at a time can use a reader.
`ReadFile` with the format `Genbank` uses this reader and keeps all records in memory.

`ID` and `Sequence` are fields of `record.Record`. All other fields of the table are in its [`Metadata`](#records-and-their-metadata), which is not nil for each record of this reader.

| GenBank line | Field | Rule |
| --- | --- | --- |
| `LOCUS` | `ID`, `Locus` | The first word is the ID. The reader finds the length, the unit, the strands, the molecule, the topology, the division, and the date by their form, not by their column. It ignores other words. |
| `DEFINITION` | `Description` | The text of all lines. One space separates the words. |
| `ACCESSION` | `Accession`, `SecondaryAccessions`, `Region` | The first word is the primary number. The text after `REGION:` has no whitespace. |
| `VERSION` | `Version`, `GI` | The number after the first period, for example 7 for `AB1.7`, and the number after `GI:`. A field without a value or a number, or with the placeholder `.`, gives 0. |
| `DBLINK` | `DBLinks` | One item for each line with a colon. Other lines continue the item before them. |
| `KEYWORDS` | `Keywords` | The keywords of all lines without the final period. Semicolons separate the keywords. |
| `SOURCE` | `Source` | The text of all lines before `ORGANISM`. One space separates the words. |
| `ORGANISM` | `Organism`, `Taxonomy` | See [Organism names](#organism-names). |
| `REFERENCE` | `References` | See [References](#references). |
| `COMMENT` | `Comments` | One item for each field, with the line breaks and the blank lines of the source. |
| `FEATURES` | `Features` | See [Feature table](#feature-table). |
| `CONTIG` | `Contig` | The text without whitespace. The reader does not read the records that it names. |
| `ORIGIN` | `Origin`, `Sequence` | The text after the keyword. The sequence holds the ASCII letters, `-`, and `*` of the lines up to `//`, in uppercase. The reader removes ASCII whitespace and digits. |
| Other text in the first column | `Other` | The first word is the keyword. The text keeps its line breaks. |

The placeholder `.` gives an empty `Accession` and nil `Keywords`. The other text fields keep it.
A keyword of the table starts a field if fewer than ten blank columns are before it. Each other line with a blank first column continues the field before it.
A keyword such as `ORIGIN` in the text of a definition or a comment is therefore not a new field.
The order of the fields before `ORIGIN` has no effect. LF and CRLF end a line.
The line `//` ends a record. The reader ignores text outside a record that is not a field of the table.

A record without a sequence is valid only with `CONTIG`. Its `Sequence` is then empty, not nil, and `Locus.Length` holds the stated length.
The stated length can differ from the length of the sequence. This is not an error.

### Organism names

NCBI gives no certain rule for a name with more than one line. A line after the first one continues the name if all three conditions are true:

- The line has no semicolon.
- Another line of the field follows it.
- Its first word did not fit in the line before it, which has at most 79 columns.

All other lines are the taxonomy.

### References

`Number` is the number after `REFERENCE`, and `Range` is the text in the parentheses, for example `bases 1 to 5028`. Without a number, `Range` holds the complete text.
`Authors` has one item for each name. The separators are a comma with a space, and ` and ` before the last name.
`Consortium`, `Title`, `Journal`, `Medline`, `PubMed`, and `Remark` hold the text with one space between the words. An unknown subfield goes to `Reference.Other`.

### Locations

Positions start at zero, and each end is exclusive, so `sequence[Start:End]` holds the bases of a span. GenBank counts from one and includes the end.

| Source text | `record.Location` |
| --- | --- |
| `467` | `Span` from 466 to 467 |
| `340..565` | `Span` from 339 to 565 |
| `<1..206`, `1..>888` | `Span` with `StartMark` `Before`, or with `EndMark` `After` |
| `55^56` | `Site` with `Start` 55 and `End` 55 |
| `1000^1` | `Site` with `Start` 1000 and `End` 0, in a circular record of 1000 bases |
| `join(1..5,8..9)`, `order(...)` | `Join` or `Order` with `Parts` in the order of the source |
| `complement(join(1..5,8..9))` | `Join` with `Complement`. Its parts have no `Complement`. |
| `join(complement(8..9),complement(1..5))` | `Join` with two parts that have `Complement` |
| `J00194.1:100..202` | `Span` with `Accession` |
| `(102.110)..200`, `one-of(1,5)..20`, `bond(55,110)` | `Text` with the source text. Old records and protein records hold these forms. |

`ParseLocation` reads a location, and `Location.String` gives its text without whitespace. The text `5..5` becomes `5`.
In a circular record, a span with `Start` greater than `End` crosses the origin. In a linear record, it is an error.
More than 100 operators inside operators are an error.

### Feature table

`Feature.Qualifiers` keeps the order of the source and each repeated name. `Value` returns the first value of a name, and `Values` returns all.

- `/pseudo` has the form `NoValue`, `/codon_start=2` has `Unquoted`, and `/gene="COI"` and `/note=""` have `Quoted`.
- `Value` holds the text without the quotation marks around it. Two marks in the source are one mark in the value.
- A line break in quoted text gives one space. In `/translation`, in unquoted values, and in locations, it gives no space.
- The source does not show whether a program divided a long word, such as a URL. The value then has a space that the original text did not have.
- The reader does not check keys, qualifier names, or positions after the end of the sequence.

Three forms in real files are not standard, and the reader accepts them:

- A feature in the column of the qualifiers, such as `gap             306..325`.
- `CONSRTM` in the text column directly after `REFERENCE`.
- A keyword in the first column that GenBank does not know, such as `TITLE`. It goes to `Other`.

### Malformed GenBank input

`Read` returns a `*GenbankError` with the fields `Line`, `ID`, and `Err`. Use `errors.Is` to identify the cause.
An error of the source returns without a change. Each error is final, and `ReadFile` returns nil records, even after earlier records.
For example, `genbank: line 4: record "AB1": invalid symbol in the sequence: '?'`.
Empty input, or input with only blank lines, returns no records and no error.

| Case | Cause | Error text after the line number |
| --- | --- | --- |
| `LOCUS` without a name | `ErrMissingLocusName` | `LOCUS without a name` |
| `LOCUS` in a record that has no line `//` | `ErrUnexpectedLocus` | `LOCUS before the end line "//"` |
| End of the input in a record | `ErrMissingEnd` | `no end line "//"` |
| A field of the first table outside a record, except `LOCUS` | `ErrOutsideRecord` | For example, `VERSION outside a record` |
| Version that is not a number | `ErrInvalidVersion` | `invalid version number`, with the cause |
| Location that is not valid | `ErrInvalidFeature`, `record.ErrInvalidLocation` | For example, `invalid feature table: CDS: invalid location "1..x": "x" is not the number of a base` |
| Other error in the feature table, such as an open quotation mark | `ErrInvalidFeature` | `invalid feature table`, with the cause |
| Other symbol after `ORIGIN`, such as `?` or a non-ASCII character | `ErrInvalidSymbol` | `invalid symbol in the sequence`, with the symbol |
| Record without a sequence and without `CONTIG` | `ErrMissingSequence` | `no sequence` |
| Input with text and without a record | `ErrMissingLocus` | `no LOCUS line in the input` |

The line number of a field, a location, or a qualifier is the number of its first line.

## Bases and proteins of features

### Bases of a location

`Record.Extract(Location)` returns the bases of a location in the reading order, as uppercase text.

- It joins the parts of a `Join` in their order. Parts can overlap, as for a ribosomal frameshift, so the result can hold a base two times.
- The result has no length limit. With many overlapping parts, a file of 300 KB can give a result of 2 GB. For files from an unknown source, add the lengths of the parts before the call.
- For `Complement`, it returns the reverse complement. `complement(join(1..5,8..9))` and `join(complement(8..9),complement(1..5))` give the same bases.
- In the reverse complement, a symbol that is not a DNA symbol, such as `U`, gives a gap, as in `DNASequence.ReverseComplement`.
- In a circular record, or in a record without a topology, a span with `Start` greater than `End` continues at the first base.
- The marks `<` and `>` have no effect on the result.

These locations return `record.ErrUnresolvedLocation`. The error text has the location and the reason:

- `Order`, `Text`, and `Site`, because they do not state one sequence of bases.
- A location with an accession number, because another record holds the bases.
- A position outside the sequence. A record with only `CONTIG` has no bases.
- A span with equal `Start` and `End`, such as `6..5`. In a circular record, this text can also mean the complete molecule.
- A span across the origin of a linear molecule.
- `Complement` in a protein record.

One such part makes the complete location an error.

### Protein of a CDS

`Record.TranslateCDS(Feature)` returns the protein in the form of `/translation`:

1. It extracts the location and skips the bases before `/codon_start`. The default is 1.
2. It translates the codons with the table of `/transl_table`. The default is table 1. The letters are DNA letters, also for an mRNA record.
3. If the first codon is a start codon of the table, the first amino acid is `M`. This applies only to a complete start: the start has no mark, and `/codon_start` is 1.
4. Each `/transl_except` replaces the amino acid of its codon, also for the first codon.
5. It removes one stop codon at the end. All other stop codons stay as `*`.

For `complement(<1..9)`, base 9 is the start, so the mark is at the end of the CDS and the start is complete.

`/transl_except` has the form `(pos:213..215,aa:Trp)`. These rules apply:

- `aa` is a three-letter abbreviation, `TERM` for a stop codon, or `OTHER` for `X`. `Sec` gives `U`, and `Pyl` gives `O`. The case has no effect.
- `pos` names the bases of one codon. The operator `complement` is optional for a CDS on the opposite strand.
- A stop codon can have one or two bases at the end of the CDS, if `aa` is `TERM`. The poly(A) tail of the mRNA completes it.
- All other incomplete codons at the end give no amino acid.

These cases return `record.ErrInvalidCDS`:

- A protein record.
- A location that `Extract` does not accept. The error then also holds `ErrUnresolvedLocation`.
- `/codon_start` with another value than 1, 2, or 3, and an unknown `/transl_table`.
- `/transl_except` in another form, with an unknown amino acid, or with bases that are not a codon of the CDS.

The method does not read these data:

- `/exception`. The protein can then differ from `/translation`. For example, `/exception="RNA editing"` tells that the mRNA has other bases than the record.
- `/pseudo` and `/pseudogene`. The method translates such a feature too.
- `/translation`. A comparison is the task of the caller.
- The key of the feature. For another key than `CDS`, the caller must know that the location is a coding sequence.

## GenBank output

`NewGenbankWriter(io.Writer)` returns a `*GenbankWriter`. `Write` adds one `record.Record` with all its fields to a buffer, and `Flush` writes the buffer.
Call `Flush` after the last record. The caller owns the output and closes it. One goroutine at a time can use a writer.
An output error is final. Each later `Write` or `Flush` call returns it.
`WriteFile` with the format `Genbank` uses this writer.

### Write and read cycle

A `GenbankReader` reads an equal record from the output of each `Write` call without an error. An empty slice comes back as nil, and nil `Metadata` comes back as `Metadata` with empty fields.
There is one exception: `Locus.Length` comes back as the length of the sequence. For a record without a sequence, the writer writes the stated length.

`Write` returns `ErrUnwritableRecord` and writes no part of the record if the reader cannot read an equal record back. The error text names the first field that is different.
For example, `genbank: record "A B": record has no equal form in the file format: a reader returns another value of ID`. These records have no equal form:

- An ID, an accession number, or a feature key with a space, and a record without an ID.
- A line feed, two adjacent spaces, or a space at one end in a text without line breaks of its own, such as a title.
- A qualifier name with `=`, a value with a line feed, and a location that `ParseLocation` does not accept.
- A keyword with a semicolon, and an author name with a separator of the author list.
- A value of `Locus` in another form than the forms that the reader knows, or a length without a unit.
- A nil `Sequence`, or an empty sequence without `Contig`.
- A sequence with a symbol other than the letters `A` to `Z`, `-`, and `*`.

The writer accepts other records after this error. It does not compare positions with the length of the sequence.
Each record of a `GenbankReader` is writable, with one exception: a feature with the key `LOCUS`.

The text of the output can differ from the text of the source. The cycle does not keep these parts:

- The layout, such as the line breaks in a title, and the case of the sequence.
- The position of the fields in `Other`. The writer puts them before `KEYWORDS`.
- The accession number in `VERSION`. The writer uses the text of `Accession` before its first period, or the ID.

### Layout

- The columns are the columns of the GenBank release notes. Field text starts in column 13, a feature key in column 6, and a location or a qualifier in column 22.
- A line has at most 79 bytes. The writer breaks a text only at a single space, a location only after a comma, and a protein in `/translation` at each position.
- A longer word stays in one line, because the reader adds a space for a line break. `Comments` and `Other` keep the line breaks of their text.
- If the reader cannot find the end of a divided organism name, the name and the taxonomy stay in one line each.
- The sequence has lowercase letters, with 60 symbols in a line and groups of ten.
- `ACCESSION` and `KEYWORDS` get the placeholder `.` for an empty value. The writer omits all other empty fields.
- The writer adds no data. Without `Locus.Unit`, the line `LOCUS` has no length, and an empty `Locus.Molecule` leaves its columns blank.

### GenBank changes after v0.1.0

These fields of `record.Record` moved to `record.Metadata`: `Accession`, `Version`, `Keywords`, `Source`, `Organism`, `Taxonomy`, and `Description`.
A program for v0.1.0 that uses one of them does not compile. Write `r.Metadata.Organism` in place of `r.Organism`.
In v0.1.0, each FASTA record held these seven fields without a value. They used 112 of its 136 bytes.

Version v0.1.0 read only these fields, `ID`, and `Sequence`. Their rules did not change, except in these cases:

| Input | v0.1.0 | Current result |
| --- | --- | --- |
| Damaged feature table | Ignored | An error. A lost feature without a message is worse. |
| Organism name with more than one line | The later lines were in `Taxonomy`. | They are in `Organism`. |
| Record with `CONTIG` and without a sequence | The error `no sequence` | A record with an empty sequence |
| `DBLINK`, `REFERENCE`, `COMMENT`, `FEATURES`, or `CONTIG` outside a record | Ignored | An error |
| `VERSION` with its value on the next line | Version 0 | The version |

These results of `WriteFile` with the format `Genbank` changed:

| Record | v0.1.0 | Current result |
| --- | --- | --- |
| Record with other fields than `ID`, `Description`, and `Sequence` | The other fields were lost. | The file holds all fields. |
| Record that a reader cannot read back, such as an ID with a space | An incorrect file | `ErrUnwritableRecord` |
| Record with a nil `Sequence` | A panic | `ErrUnwritableRecord` |
| Record without a description | The line `DEFINITION` without a text | No line |
| Record without an accession number or without keywords | No line | `ACCESSION` or `KEYWORDS` with the placeholder `.` |
| Sequence lines | Uppercase, without spaces between the symbols | Lowercase, in groups of ten |

### GenBank compatibility changes

The signatures did not change. These results changed:

| Input | Earlier result | Current result |
| --- | --- | --- |
| `ACCESSION`, `KEYWORDS`, and `SOURCE` | The fields of the record stayed empty. | The fields hold the values. |
| `VERSION` or `ORIGIN` directly after the taxonomy | The line was lost. | The line is read. |
| `DEFINITION` with continuation lines | Only the first line. | All lines. |
| Only `LOCUS`, or only `VERSION`, in a line | A panic. | An error for `LOCUS`, and version 0 for `VERSION`. |
| `VERSION     .` | An error. | Version 0. |
| A keyword in the text of another field, such as `ORIGIN` in a comment | The text changed the record. | The text belongs to its field. |
| A line above 64 KiB | `empty ORIGIN field` or `bufio.Scanner: token too long`. | The complete record. |
| `-` or `*` after `ORIGIN` | Removed, so the positions changed. | Kept. |
| Other symbols after `ORIGIN` | Removed. | An error. |
| Missing `//` at the end of the input or before `LOCUS` | Accepted. The text of the next record entered the sequence. | An error. |
| Record without a sequence before another record | A record with a nil or empty `Sequence`. | An error, as for the last record. |
| Supported field outside a record | A record without an ID, or lost text. | An error. |
| Text without a record, such as a FASTA file | No records and no error. | An error. |
| More than one space between words of the taxonomy | Kept. | One space. |
| The texts `empty LOCUS field` and `empty ORIGIN field` | No line number. | The texts of the table above. |

## Commands of `ribo`

`ribo` has the commands `translate`, `orf`, `gc`, and `tables`. `ribo --version` writes the version to stdout, for example `ribo v0.2.0`.

- Stdout holds only the result. The help text and all diagnostics go to stderr.
- The exit code is 0 for success, 1 for an input or output error, and 2 for a usage error.
- An unknown genetic code table is a usage error. The message names `ribo tables`.

`translate`, `orf`, and `gc` read a nucleotide FASTA or GenBank file with equal rules:

- Without a file argument, or with `-`, the command reads stdin. More than one file argument is a usage error.
- A record with both `T` and `U`, or with a symbol outside `ACGTURYSWKMBDHVN-`, is an error. The command stops there, and the output holds the results of the records before it.
- `-o`, `--out-file` replaces an existing file. If this file is also the input, the command returns an error and changes nothing.
- `-i`, `--in-format` selects the format of the input: `auto`, `fasta`, or `genbank`. The default is `auto`. Another value is a usage error.

### Input format

With `auto`, the first word of the input selects the format. The word `LOCUS` in uppercase, with whitespace or the end of the input after it, selects GenBank. All other input is FASTA.
The command ignores whitespace before the first word. If the first 64 KiB hold no complete first word, the input is FASTA.
This check removes no bytes, so the line numbers in errors are correct. It also applies to stdin.

An NCBI release file has text before its first `LOCUS` line, so it needs `--in-format genbank`.

### GenBank records

The commands read GenBank input with `GenbankReader`, and [its rules](#genbank-input-one-record-at-a-time) apply. The results are equal to the results of a FASTA file with the same sequences and headers.

| Part of the record | Rule |
| --- | --- |
| Header of the output | `ACCESSION` with the version, and then the text of `DEFINITION`, for example `U49845.1 Saccharomyces cerevisiae TCP1-beta gene, ...`. The first word is the record ID. |
| Record without `ACCESSION`, or with the placeholder `.` | The ID is the name in `LOCUS`. |
| Record without a version | The ID is the accession number. |
| Text after `REGION:` | Not in the header. |
| Letters of an mRNA record | GenBank writes `t`, so the record is DNA for the command. |
| `FEATURES` | Not used. `/transl_table` has no effect, and `--transl-table` selects the table. A damaged feature table is still an error. |
| Protein record, with the unit `aa` in `LOCUS` | An error that names the unit. |
| Record with `CONTIG` and without a sequence | An error that names `CONTIG`. |
| `T` and `U` in one record, or a symbol outside the alphabet | An error, as for FASTA. |

Each of these errors has the name in `LOCUS` and the number of the `LOCUS` line, for example `genbank: line 1: record "NP_000509": the unit aa in LOCUS is for a protein, not for DNA or RNA`.
The memory depends on the longest record with all its fields. The command keeps this record and one copy of its sequence.

## Command: `ribo translate`

`ribo translate [options] [file]` translates each FASTA or GenBank record to protein FASTA.
Without a file argument, or with `-`, the command reads stdin. More than one file argument is a usage error.

```
ribo translate --transl-table 5 --frame 6 --append-frame --out-file proteins.fas genes.fas
```

| Option | Value | Default |
| --- | --- | --- |
| `-T`, `--transl-table` | The ID of an NCBI genetic code table that `GetCodonTable` accepts. | `1` |
| `-f`, `--frame` | A list of the frames `1`, `2`, `3`, `-1`, `-2`, and `-3`, separated by commas. `6` selects all six frames in this order. A second use of the option adds frames. | `1` |
| `-F`, `--append-frame` | Adds `_frame=` and the frame after the record ID. `>a x` gives `>a_frame=-1 x`. | off |
| `-i`, `--in-format` | The [input format](#input-format): `auto`, `fasta`, or `genbank`. | `auto` |
| `-o`, `--out-file` | The output file. `-` selects stdout. | `-` |
| `-w`, `--line-width` | The maximum number of amino acids in a line. `0` writes each protein in one line. | `60` |
| `-j`, `--threads` | The maximum number of CPUs, from 1, or `max` for all available CPUs. See [Threads](#threads). | `1` |
| `-h`, `--help` | Writes the help text to stderr. | |

### Output

- For each source record, the output holds one record for each selected frame, in the order of the option.
- The header is the complete source header, or the [header of a GenBank record](#genbank-records). Without `--append-frame`, the records of one source have equal headers.
- The codon rules are the rules of `AppendTranslateFrame`. Stops stay as `*`. The command does not change a start codon and does not remove amino acids.
- Stdout holds only protein FASTA. The help text and all diagnostics go to stderr.
- `--out-file` replaces an existing file. If this file is also the input, the command returns an error and changes nothing.

### Rules for special records

| Case | Rule |
| --- | --- |
| DNA and RNA records in one input | Each record has its own type. A record with `U` is RNA, and each other record is DNA. |
| `T` and `U` in one record | An error with the record ID and the line of its header. The library reads the opposite base as an unknown byte, so a translation loses data. |
| Symbol outside `ACGTURYSWKMBDHVN-`, in both cases | An error with the record ID, the line, and the position. |
| Codon with a gap, or an ambiguous codon with more than one possible amino acid | `X`. |
| Record or frame without a complete codon | A record with an empty sequence: the header and one empty line. This also applies to a record without bases. |
| Partial codon at the end of a frame | Ignored, as in the library. |
| Whitespace and digits inside a sequence line | Removed, as `FASTAReader` does. |
| Empty input | Empty output and exit code 0. |

### Errors and exit codes

| Exit code | Cause |
| --- | --- |
| 0 | Success, or a request for the help text. |
| 1 | An input error, a record with both `T` and `U`, or an output error. |
| 2 | An unknown option, an invalid option value, an unknown table, a frame that occurs two times, or more than one file argument. |

The command stops at the first error. The output then holds the complete records before the invalid record and no part of the invalid record.
It writes no output for an error in the first record. Always check the exit code, because the output before an error is valid FASTA.
After an output error, such as a full disk, the output can end inside a record.
If a reader closes the stdout pipe, the process ends with the signal `SIGPIPE` and writes no message. A shell reports exit code 141.

### Memory and limits

With one thread, the command keeps one source record, one protein, and fixed buffers. Its memory does not depend on the record count or the file size.
The sequence buffer rule of `FASTAReader` applies: the capacity is at most two times the text of the longest record.

It does not read compressed files or FASTQ.

### Threads

Without `--threads`, one goroutine reads, translates, and writes. With more threads, several goroutines translate, and one goroutine writes the results in the input order.

- With `max`, the command selects the number of goroutines from the number of frames and CPUs.
- A number above the available CPUs has the effect of the available CPUs. `GOMAXPROCS` and the CPU limit of a container reduce the available CPUs.
- For less than 1 MiB of input, the command uses one goroutine for each value of the option.
- One goroutine reads and validates the input. The gain for one frame is therefore smaller than the gain for six frames.

The output, the error message, and the exit code do not depend on this option, with one exception.
If the input and the output both fail, and an output line is longer than 128 KiB, the message can name the other error.

With more than one thread, the command collects 1 MiB of input before its first output. For a slow source, such as a pipe that stays open, the output therefore comes later.

The memory still does not depend on the record count or the file size. With more than one thread, the command also keeps these data:

- The first 1 MiB of the input.
- At most four copies of source records. A copy has 256 KiB, or the size of one longer record up to 4 MiB. A record above 4 MiB has no copy.
- About 256 KiB of output for each goroutine that translates.

## Command: `ribo orf`

`ribo orf [options] [file]` finds the complete ORFs of each FASTA or GenBank record with `RNASequence.FindORFs`, also in the reverse complement.

| Option | Value | Default |
| --- | --- | --- |
| `-T`, `--transl-table` | The ID of an NCBI genetic code table. | `1` |
| `-f`, `--frame` | The list of frames, as for `ribo translate`. `1,2,3` selects the forward strand. | `6` |
| `-m`, `--min-codons` | The minimum number of codons from 1, with the start codon and the stop codon. | `10` |
| `-s`, `--start` | A list of start codons, such as `AUG` or `ATG,GTG`. It replaces the start codons of the table. A second use of the option adds codons. | |
| `-a`, `--all-starts` | Writes an ORF for each start codon, also inside another ORF. | off |
| `--tsv` | Writes a table and no proteins. | off |
| `-i`, `--in-format` | The [input format](#input-format): `auto`, `fasta`, or `genbank`. | `auto` |
| `-o`, `--out-file` | The output file. `-` selects stdout. | `-` |
| `-w`, `--line-width` | The maximum number of amino acids in a line. `0` writes each protein in one line. | `60` |

### ORF search rules

- An ORF starts at a start codon and ends after the first stop codon of its frame.
- Without `--all-starts`, only the first start codon after a stop codon gives an ORF. It is the longest ORF of the stop codon.
- The case of the symbols has no effect. A codon with a gap or an ambiguity symbol does not start or end an ORF.
- A start codon of the option has three symbols of `A`, `C`, `G`, `T`, and `U`. `T` and `U` are equal, and the case has no effect.
- A record without a complete ORF gives no output and no error. The command does not find ORFs across the ends of a circular molecule.
- The output is in the order of the records, and then in the order of the frame option.
- In one frame, the ORFs are in the order of their start codons in the direction of the frame.

### ORF output

`>gene2 second` with `CCTTAAAACAT` has the reverse complement `ATGTTTTAAGG`. It gives this record:

```text
>gene2_orf=1 start=2 end=11 frame=-1 codons=3 second
MF*
```

- The number after `_orf=` counts the ORFs of one record in the output, so other options can change it.
- `start` and `end` are positions in the source record. They start at zero, `end` is exclusive, and `start` is less than `end`, also for a reverse frame.
- An ORF includes its start codon and its stop codon. `codons` counts both.
- Frame `-k` is frame `k` of the reverse complement, as in the [frame rule](#frame-rule).
- The first amino acid is `M` for each start codon, because the initiator tRNA carries methionine. `FindORFs` and `ribo translate` give the letter of the table. For example, `TTGAAATAA` gives `MK*` here and `LK*` there.
- The other amino acids are equal to `ORF.ProteinSeq`, with `*` for the stop codon.

`--tsv` writes the columns `id`, `orf`, `start`, `end`, `frame`, `codons`, `start_codon`, and `stop_codon`, with tabs between them and one header line.
Both codons are RNA in the direction of the frame. For an error in the first record, the output holds only the header line.

The command uses one goroutine. It keeps one source record, copies of its sequence, and all its ORFs in memory. The memory does not depend on the record count.

## Command: `ribo gc`

`ribo gc [options] [file]` writes a table with one header line and one row for each FASTA or GenBank record. Tabs separate the columns.

| Column | Content |
| --- | --- |
| `id` | The record ID, which is the first word of the header. See [GenBank records](#genbank-records) for GenBank input. |
| `length` | The number of symbols, with gaps and ambiguity symbols. |
| `gc` | The result of `GCContent` with six decimals, from `0.000000` to `1.000000`. |
| `other` | The number of symbols other than `A`, `C`, `G`, `T`, and `U`, in both cases. |

For example, `>a first` with `GCGCNNNN` gives the row `a`, `8`, `0.500000`, `4`.

- The denominator of `gc` is the length. Without the other symbols, the fraction is `gc * length / (length - other)`.
- `S` is `G` or `C`, but it is not one base. It adds to `other` and not to `gc`.
- A record without bases gives length 0 and `gc` 0. Empty input gives only the header line.
- For an error in the first record, the output holds only the header line. If the input file does not open, the output is empty.

The options are `-i`, `--in-format`, `-o`, `--out-file`, and `-h`, `--help`. The command uses one goroutine.
It keeps one source record and one copy of its sequence, so its memory does not depend on the record count.

## Command: `ribo tables`

`ribo tables` writes the header line `id` and `name`, and one row for each table of `CodonTables` in the order of the ID.
`ribo tables <id>` writes the ID, the name, the start codons, and the stop codons of one table. Tabs separate the label and the value.

The codons are RNA in alphabetical order, with one space between them. The output is equal in each run.
A text that is not a number, an unknown ID, and more than one argument are usage errors.

## FASTA compatibility changes

The signatures of `ReadFASTAStream`, `ReadFile`, `WriteFile`, and `record.NewSequence` did not change.
For input without the cases of this table, the records and the output bytes are equal to the earlier results. These results changed:

| Function | Input | Earlier result | Current result |
| --- | --- | --- | --- |
| `ReadFASTAStream`, `ReadFile` | Text before the first header | The text entered the first record. | `ErrMissingHeader` |
| `ReadFASTAStream`, `ReadFile` | Input without a header | No records and no error. | `ErrMissingHeader` |
| `ReadFASTAStream`, `ReadFile` | Empty header | The bases moved into the next record. | `ErrEmptyHeader` |
| `ReadFASTAStream`, `ReadFile` | A line above the `bufio.Scanner` limit of 64 KiB | `bufio.Scanner: token too long` | The complete record. |
| `ReadFASTAStream`, `ReadFile` | Whitespace or digits inside a sequence line, such as `1 ACGT ACGT 60` | The bytes stayed in the sequence. | The bytes are removed: `ACGTACGT`. |
| `NewSequence` and both readers | Non-ASCII text, such as `aſg` | Unicode uppercase in the source length: `ASG` and a zero byte. Longer uppercase text lost its end. | `AſG`. Non-ASCII bytes do not change. |
| `WriteFile`, FASTA | A record without an equal FASTA form, such as an empty ID or a digit in the sequence | An output that a reader reads in a different way. | `ErrUnwritableRecord` |
| `WriteFile`, FASTA | A nil `Sequence` | The sequence text `<nil>`. | An error with the record number. |
| `WriteFile`, both formats | An error of the file close | No error. | The error of the file close. |

## Removed exports

These exported names of earlier versions do not exist now. No code in this repository outside their own packages used them.

| Package | Name | Reason |
| --- | --- | --- |
| `pkg/sequence` | `AmbiguousNucleotidesMap`, `AmbiguousAminoAcidsMap` | Now unexported. An edit by a caller changed all translations and was not safe with concurrent calls. |
| `pkg/sets` | `DNA`, `RNA` | Removed. They had no type and other values than `sequence.DNA` and `sequence.RNA`: a call of `AppendTranslateFrame` with `sets.RNA` read RNA as DNA. `NewDNASet` and `NewRNASet` select the molecule. |
| `pkg/bioio/record` | `Alphabet`, `MolType` | Now unexported. They had no exported field, constant, or function, so a caller had no use for them. |
| `pkg/bioio/record` | `Feature`, `Reference`, `Record.Features`, `Record.References` | Removed until a reader fills them. An empty value looked like a file without features or references. |

From v0.2.0, `GenbankReader` fills the fields `Metadata.Features` and `Metadata.References`.
Their types are different: the earlier `Feature.Qualifiers` held only one value for each name, but GenBank features repeat names such as `/db_xref`.
The table for ORF results of `pkg/sets` is in [ORF compatibility changes](#orf-compatibility-changes).

## Measurement limits

A preconstructed-sequence benchmark measures only the stated operation and its output allocation.
It does not measure constructors, FASTA input, file output, or whole-process peak memory unless explicitly included.
Complete file transformation measurements must include input, transformation, output, and peak memory under equivalent settings.
Comparison inputs, output retention, validation, and genetic code choices must match.
This contract makes no performance claim. The [benchmark overview](benchmark-overview.md) holds the measurements.
