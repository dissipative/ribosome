package record

// Record is one record of a sequence file. FASTA input sets only ID and
// Sequence. A field that the file does not hold is empty.
type Record struct {
	ID          string
	Accession   string // The primary accession number, without the version.
	Version     int
	Organism    string
	Taxonomy    string
	Keywords    []string
	Source      string
	Description string
	Sequence    *Sequence
}
