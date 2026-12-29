# ribo

`ribo` is the command of the [Ribosome](https://github.com/dissipative/ribosome) library.
- `ribo translate` reads DNA or RNA records from a FASTA file and writes their proteins as FASTA.
- `ribo gc` writes a table with the GC content of each record.
- `ribo tables` lists the genetic codes.

The commands `gc` and `tables` are not in v0.1.0.

## Installation

The [releases page](https://github.com/dissipative/ribosome/releases) has one archive for each system. An archive needs no Go installation.

| System | Archive |
| --- | --- |
| Linux, Intel or AMD | `ribo_<version>_linux_amd64.tar.gz` |
| Linux, ARM | `ribo_<version>_linux_arm64.tar.gz` |
| macOS, Apple silicon | `ribo_<version>_darwin_arm64.tar.gz` |
| macOS, Intel | `ribo_<version>_darwin_amd64.tar.gz` |

This example installs v0.1.0 on a Mac with Apple silicon:

```sh
name=ribo_v0.1.0_darwin_arm64
curl -LO "https://github.com/dissipative/ribosome/releases/download/v0.1.0/$name.tar.gz"
curl -LO "https://github.com/dissipative/ribosome/releases/download/v0.1.0/SHA256SUMS"
grep "$name" SHA256SUMS | shasum -a 256 -c   # on Linux: sha256sum -c
tar -xzf "$name.tar.gz"
sudo mv "$name/ribo" /usr/local/bin/
ribo --version
```

The binaries have no Apple signature. macOS blocks such a file if a browser downloaded it. A download with `curl` has no such block.
To remove the block, run `xattr -d com.apple.quarantine ribo`.

With Go 1.27 or later, this command installs `ribo` from the source:

```sh
go install github.com/dissipative/ribosome/cmd/ribo@latest
```

## First translation

```sh
printf '>gene1 first gene\nATGTTTTAA\n>gene2\nauggcnuag\n' > genes.fas
ribo translate genes.fas
```

Output:

```text
>gene1 first gene
MF*
>gene2
MA*
```

## Frames and genetic codes

This example translates the first forward frame and the first reverse frame with table 5, the invertebrate mitochondrial code.

```sh
printf '>coi\nATAGGATGATCATAA\n' | ribo translate --transl-table 5 --frame 1,-1 --append-frame
```

Output:

```text
>coi_frame=1
MGWS*
>coi_frame=-1
LWSSY
```

Table 1 is the default. `ribo tables` lists all tables, and `ribo tables 5` shows the start and stop codons of table 5.
The NCBI page [The Genetic Codes](https://www.ncbi.nlm.nih.gov/Taxonomy/Utils/wprintgc.cgi) has the complete tables.

## GC content

```sh
printf '>a first\nGCGCNNNN\n>b\natgn\n' | ribo gc
```

Output:

```text
id	length	gc	other
a	8	0.500000	4
b	4	0.250000	1
```

`gc` is a fraction from 0 to 1. Its denominator is `length`, which includes gaps and ambiguity symbols. `other` is the number of these symbols.

## Start and stop codons

```sh
ribo tables 5
```

Output:

```text
id	5
name	Invertebrate Mitochondrial
start	AUA AUC AUG AUU GUG UUG
stop	UAA UAG
```

## Options of ribo translate

| Option | Effect | Default |
| --- | --- | --- |
| `-T`, `--transl-table` | Number of the NCBI genetic code table. | `1` |
| `-f`, `--frame` | Frames, separated by commas: `1`, `2`, `3`, `-1`, `-2`, `-3`, or `6` for all six frames. | `1` |
| `-F`, `--append-frame` | Adds the frame to each record ID, for example `seq1_frame=-1`. | off |
| `-o`, `--out-file` | Output file, or `-` for stdout. | `-` |
| `-w`, `--line-width` | Maximum length of a sequence line, or `0` for one line. | `60` |
| `-j`, `--threads` | Maximum number of CPUs, or `max` for all of them. It has an effect from 1 MiB of input. | `1` |

The option `--threads` is not in v0.1.0. The output does not depend on it. It helps most for six frames of a large file:

```sh
ribo translate --frame 6 --append-frame --threads max --out-file proteins.fas genes.fas
```

Without a file, or with `-`, the command reads stdin. This command reads a compressed file:

```sh
gzip -dc genes.fas.gz | ribo translate --frame 6 --append-frame --out-file proteins.fas
```

The only option of `ribo gc` is `--out-file`.

## Result and errors

- `*` is a stop codon. `X` is a codon with a gap, or an ambiguous codon with more than one possible amino acid.
- The command removes spaces and digits inside sequence lines, so numbered sequence blocks are valid input.
- It stops at a record with both `T` and `U`, or with a symbol outside the nucleotide alphabet. The output then holds the records before this record.
- The exit code is 0 for success, 1 for an input or output error, and 2 for an incorrect option. Messages go to stderr.
- The peak memory depends on the longest record, not on the file size. This is also true with `--threads`.

The [contract](https://github.com/dissipative/ribosome/blob/main/docs/v0.1-contract.md#command-ribo-translate) gives all rules.
