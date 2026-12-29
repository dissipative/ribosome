// Package bioio reads and writes FASTA files and reads a part of GenBank files.
//
// FASTAReader returns one record for each call, so its memory depends on the
// longest record. ReadFile and ReadFASTAStream keep all records in memory.
package bioio
