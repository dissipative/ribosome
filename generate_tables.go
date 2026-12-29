// Package ribosome holds only the command that generates the codon tables. The
// library is in the packages below pkg.
package ribosome

//go:generate go run cmd/codon_tables_gen/generator.go
