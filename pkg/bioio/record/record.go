package record

// Record is one record of a sequence file. FASTA input sets only ID and
// Sequence. A field that the file does not hold is empty. No reader sets
// Features and References.
type Record struct {
	ID          string
	Accession   string // The primary accession number, without the version.
	Version     int
	Organism    string
	Taxonomy    string
	Keywords    []string
	Source      string
	Description string
	Features    []Feature
	References  []Reference
	Sequence    *Sequence
}

type Feature struct {
	Type       string
	Location   string
	Qualifiers map[string]string
}

type Reference struct {
	Number  int
	Authors []string
	Title   string
	Journal string
	Medline string
	PubMed  string
	Remarks string
}
