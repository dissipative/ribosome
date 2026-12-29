// Package bioio reads and writes FASTA files and GenBank files.
//
// FASTAReader and GenbankReader return one record for each call, and FASTAWriter and
// GenbankWriter write one record for each call. Their memory depends on the longest
// record. ReadFile and ReadFASTAStream keep all records in
// memory.
package bioio
