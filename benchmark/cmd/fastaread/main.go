// Command fastaread reads a FASTA file with FASTAReader and prints the number
// of records and bases. The program benchmark/tools/fastaread-rust does the same
// work with two Rust crates.
//
// Usage: fastaread <mode> <file>
//
//	validate  one contiguous sequence for each record, and a check of each base
//	sequence  one contiguous sequence for each record
//	hash      one contiguous sequence, and a checksum of all headers and sequences
package main

import (
	"fmt"
	"hash/fnv"
	"io"
	"os"

	"github.com/dissipative/ribosome/pkg/bioio"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: fastaread <validate|sequence|hash> <file>")
		os.Exit(2)
	}
	result, err := read(os.Args[1], os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "fastaread:", err)
		os.Exit(1)
	}
	fmt.Println(result)
}

func read(mode, name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	reader := bioio.NewFASTAReader(f)
	switch mode {
	case "validate":
		reader.SetAlphabet(bioio.DNAAlphabet)
	case "sequence", "hash":
	default:
		return "", fmt.Errorf("unknown mode %s", mode)
	}
	records, bases := 0, 0
	h := fnv.New64a()
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		records++
		bases += len(record.Sequence)
		if mode == "hash" {
			fmt.Fprintf(h, "%s\n%s\n", record.Header, record.Sequence)
		}
	}
	if mode == "hash" {
		return fmt.Sprintf("%016x", h.Sum64()), nil
	}
	return fmt.Sprint(records, " ", bases), nil
}
