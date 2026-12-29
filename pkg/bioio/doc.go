// Package bioio reads and writes FASTA files and reads GenBank files. GenBank output
// is partial.
//
// FASTAReader and GenbankReader return one record for each call, so their memory
// depends on the longest record. ReadFile and ReadFASTAStream keep all records in
// memory.
package bioio
