# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Ribosome is a Go bioinformatics library for DNA/RNA sequence processing and protein translation. Core functionality includes DNA to RNA transcription, RNA to protein translation using NCBI genetic code tables, ORF (Open Reading Frame) finding, and GC-content calculation.

## Build and Test Commands

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./pkg/sequence/...
go test ./pkg/bioio/...
go test ./pkg/sets/...

# Run tests with verbose output
go test -v ./pkg/sequence/...

# Run a single test
go test -v -run TestTranslate ./pkg/sequence/...

# Build the CLI tool
go build ./cmd/ribosome/

# Run example application
go run cmd/example_app/main.go --input=test/mitochondrions.raw.fas --table-id=5
```

## Architecture

### Package Structure

- **pkg/sequence/** - Core biological sequence types and operations
  - `DNASequence` - DNA string type with `Transcribe()`, `Reverse()`, `Complement()`, `ReverseComplement()`
  - `RNASequence` - RNA string type with `Translate()`, `FindORFs()`
  - `CodonTable` - Genetic code translation tables (NCBI standard)
  - `GCContent()` - Calculate G+C percentage

- **pkg/bioio/** - File I/O for FASTA and GenBank formats
  - `ReadFile(filename, format)` / `WriteFile()`
  - `ReadFASTAStream()` - Stream-based reading

- **pkg/bioio/record/** - Data structures for sequence records
  - `Record` - Complete sequence with metadata (ID, organism, features, references)
  - `Sequence` - Biological sequence representation

- **pkg/sets/** - Collection operations with concurrent processing
  - `Set` - Wrapper for Record slices with batch `FindORFs()`
  - `ORFs` - Thread-safe results container

- **cmd/ribosome/** - CLI tool with subcommand pattern
- **cmd/codon_tables_gen/** - Code generator for codon tables from NCBI data

### Key Patterns

- **Type aliases for sequences**: `type DNASequence string` - allows method receivers while maintaining efficient memory usage
- **Method chaining**: `dna.Transcribe().Translate(table)`
- **Table-driven tests**: Standard pattern used throughout test files
- **Named error variables**: `ErrTooShortSequence`, `ErrRNAContainsT`

## Current Branch Notes

The `benchmarks` branch has refactored `pkg/bioio/record/` (moved from flat `record.go` to a subpackage). There are currently compiler errors in test files due to type mismatches - the `Sequence` field in `Record` is now `*record.Sequence` instead of a string literal.
