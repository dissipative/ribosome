# Ribosome agent instructions

## Scope and global rules

These instructions apply to the Ribosome repository.
The global instructions apply unless this file specifies an exception.

Prefix every shell command with `rtk`.
Write documentation and commit messages in ASD-STE100 Simplified Technical English.
Use table-driven tests when a behavior has more than two cases.

## Project

Ribosome is a Go library for DNA and RNA operations and protein translation.
The module is `github.com/dissipative/ribosome` and declares Go 1.27.0.
Core operations include transcription, translation, ORF lookup, reverse complement, and GC content.

## Architecture

- `pkg/sequence/` contains sequence types, operations, and genetic code tables.
- `pkg/bioio/` reads and writes FASTA and GenBank files.
- `pkg/bioio/record/` contains record metadata, sequence storage, and features. It also translates CDS features.
- `pkg/sets/` contains record collections and concurrent ORF lookup.
- `internal/parser/` contains the parser for the NCBI genetic code file `gc.prt`.
- `cmd/ribo/` contains the CLI `ribo` with the commands `translate`, `gc`, `orf`, and `tables`.
- `cmd/codon_tables_gen/` contains the generator for NCBI genetic code tables.
- `benchmark/` contains performance comparisons and datasets in a nested Go module.

`DNASequence` and `RNASequence` are defined string types, not type aliases.
`Record.Sequence` is a `*record.Sequence`, not a string.
`record.Sequence` is immutable and stores the sequence text and a molecule type.
`Set` stores records and supports batch ORF lookup.
`Set.FindORFs` returns one `RecordORFs` for each record, in record order.

The repository has two Go modules:

- The root module contains the library and the commands. It declares Go 1.27.0 and does not require `github.com/shenwei356/bio`.
- `benchmark/go.mod` declares Go 1.27.0 and requires `bio`. It uses the root module through a `replace` directive.

Do not add a benchmark dependency to the root `go.mod`.

## API behavior and limits

DNA and RNA sequences represent the 5-prime to 3-prime direction.
`DNASequence.Transcribe` replaces coding-strand `T` with `U`.
`GCContent` returns a fraction from zero to one, not a percentage.
`GetCodonTable`, `Copy`, and `CodonTables` return independent table maps.
Named errors include `ErrTooShortSequence`, `ErrRNAContainsT`, and `ErrNilCodonTable`.

`FASTAReader` returns one record for each `Read` call. `ReadFASTAStream` retains all records before return.
The CLI commands `translate`, `gc`, and `orf` read one FASTA or GenBank file, or stdin.
The public API contract is in `docs/v0.1-contract.md`.

Read the relevant operation contract before an API change.
Keep examples consistent with package paths and method signatures.
Use independent expected results in correctness tests.
Do not claim performance gains without equivalent inputs, correct outputs, and reproducible measurements.

## Constants and types

- Use a defined type with constants for a closed set of values in the public API, for example `type TableID int`.
- Give explicit numbers to values from an external standard, such as NCBI table IDs. Use `iota` only for internal numbering.
- If the zero value is not a valid choice, start at `iota + 1`, as `Molecule` does.
- Do not export untyped constants for such a set, and do not define the same set in two packages.
- Do not create a separate type for each value if only the data differs.
- Name a literal if it has a special meaning and occurs in more than one place, for example `Unknown` for `'X'`.
- Do not add a constant if the literal is the standard notation and is clear, for example frame `-1` or amino acid `'M'`.
- Validate values of these types in exported functions, because a conversion such as `TableID(99)` compiles.

## Code quality

`make check` applies these limits to both modules. Generated files are exempt.

- The cyclomatic complexity of a function is at most 16. Tests are exempt.
- A Go file has at most 350 lines, and a test file has at most 800 lines.
- `staticcheck` gives no findings.
- If a check fails, change the structure of the code. Do not raise a limit or suppress a size finding.
- To suppress one `staticcheck` rule, write its code and the reason in the comment.
- Add a goroutine only if a recorded measurement shows the gain. Keep the serial code as the reference for the tests.

## Build and validation

Run the commands that apply to the change.

```bash
rtk go test -count=1 ./...
rtk go test -shuffle=on -count=10 ./pkg/sequence/... ./pkg/sets/...
rtk go test -race -count=1 ./pkg/...
rtk go vet ./...
rtk git diff --check
```

A root command with `./...` does not include the nested `benchmark` module.
Run these commands for the benchmark module.

```bash
rtk go -C benchmark test -count=1 ./...
rtk go -C benchmark test -race -count=1 ./...
rtk go -C benchmark vet ./...
rtk go -C benchmark test . -run '^$' -bench . -benchtime=1x -benchmem
```

Use focused tests for a specific package or test.

```bash
rtk go test ./pkg/sequence/...
rtk go test ./pkg/bioio/...
rtk go test ./pkg/sets/...
rtk go test -v -run '^TestRNASequence_Translate$' ./pkg/sequence/...
```

Build the CLI into a temporary directory.
Run the example with the repository fixture.

```bash
rtk go build -o /private/tmp/ribo ./cmd/ribo/
rtk go run ./cmd/ribo orf --transl-table 5 test/mitochondrions.raw.fas
```

If default caches are unavailable, use writable temporary caches and readonly module mode.
Report unavailable dependencies separately from test failures.

```bash
rtk proxy env GOCACHE=/private/tmp/ribosome-gocache GOMODCACHE=/private/tmp/ribosome-modcache GOFLAGS=-mod=readonly go test -count=1 ./...
rtk proxy env GOCACHE=/private/tmp/ribosome-gocache GOMODCACHE=/private/tmp/ribosome-modcache GOFLAGS=-mod=readonly go -C benchmark test -count=1 ./...
```

## Local task documents and worktree

`Tasks/` contains local task documents and remains excluded from Git.
Public documentation, examples, and test evidence belong outside `Tasks/`.

Read the applicable task specification before task work.
Preserve unrelated tracked changes and untracked files.
Stage only files that belong to the authorized change.
Check the staged paths before a commit.
Do not push or publish without user authorization.

```bash
rtk git status --short
rtk proxy git diff --cached --name-status
```

## Commit convention

The repository uses plain English commit subjects without Conventional Commits prefixes.
For example, `Add simple benchmarks` follows the existing convention.
A detailed commit can include a body after a blank line.

Read the full messages of the last five commits before each commit.
Use the style of the majority.
Start the subject with an imperative verb, such as `Add`, `Fix`, or `Refactor`.
Describe the concrete change in the subject.
Use a body when the reason or compatibility effects need an explanation.
Do not add `Co-Authored-By` trailers.

```bash
rtk proxy git log -5 --format=full
```
