// Package sequence transcribes, complements, and translates DNA and RNA, and it
// finds open reading frames. It holds the genetic code tables of NCBI.
//
// Sequences are in the 5-prime to 3-prime direction. All positions start at zero,
// and each end is exclusive. The constructors NewDNASequence and NewRNASequence
// validate the symbols. A direct conversion of a string does not.
//
// To translate many sequences, make one Translator with NewTranslator. It holds
// a compiled codon table, and goroutines can share it.
package sequence
