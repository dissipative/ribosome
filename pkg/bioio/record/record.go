package record

// Record is one record of a sequence file. It is small, so a program can hold and
// copy many records. Copies of a record share its Sequence and its Metadata.
type Record struct {
	ID       string
	Sequence *Sequence
	Metadata *Metadata // nil for FASTA input, and never nil for GenBank input
}

// Metadata holds the fields of a GenBank record, except its name and its sequence. A
// field that the file does not hold is empty.
type Metadata struct {
	Locus               Locus
	Accession           string   // The primary accession number, without the version.
	SecondaryAccessions []string // A range such as AE000111-AE000510 is one item.
	Version             int
	Region              string // The part of a longer record, for example 5..8 or complement(5..8).
	GI                  string // The old sequence number of NCBI.
	Description         string
	Keywords            []string
	Source              string
	Organism            string
	Taxonomy            string
	DBLinks             []string // For example "BioProject: PRJNA927338".
	References          []Reference
	Comments            []string // With the line breaks of the source.
	Features            []Feature
	Contig              string  // The records that make the sequence, without whitespace.
	Origin              string  // The text after ORIGIN.
	Other               []Field // All other fields, in the order of the source.
}

// locus returns the line LOCUS, or an empty Locus for a record without metadata.
func (r Record) locus() Locus {
	if r.Metadata == nil {
		return Locus{}
	}
	return r.Metadata.Locus
}

// Locus is the content of the line LOCUS after the name.
type Locus struct {
	Length   int // The stated length. It can differ from the length of the sequence.
	Unit     Unit
	Strands  Strands
	Molecule string // for example DNA or mRNA
	Topology Topology
	Division string // for example INV
	Date     string // for example 22-SEP-2009
}

// Unit is the unit of the length of a sequence.
type Unit string

const (
	BasePairs  Unit = "bp"
	AminoAcids Unit = "aa"
)

// Strands is the number of strands of a molecule, or "" if the file does not
// state it.
type Strands string

const (
	SingleStranded Strands = "ss"
	DoubleStranded Strands = "ds"
	MixedStranded  Strands = "ms"
)

// Topology is the form of a molecule, or "" if the file does not state it.
type Topology string

const (
	Linear   Topology = "linear"
	Circular Topology = "circular"
)

// Reference is a publication about a record.
type Reference struct {
	Number     int
	Range      string // The text in parentheses, for example "bases 1 to 5028".
	Authors    []string
	Consortium string
	Title      string
	Journal    string
	Medline    string
	PubMed     string
	Remark     string
	Other      []Field
}

// Field is a field that has no field of its own in Metadata or Reference.
type Field struct {
	Keyword string
	Text    string // With the line breaks of the source.
}
