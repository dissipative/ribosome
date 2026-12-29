package record

// Feature is one entry of a feature table, such as a gene or a CDS. The feature
// table is the same for GenBank, EMBL, and DDBJ.
type Feature struct {
	Key        string // for example CDS
	Location   Location
	Qualifiers []Qualifier // in the order of the source, with repeated names
}

// Qualifier gives information about a feature, for example /gene="COI".
type Qualifier struct {
	Name  string // without the slash
	Value string // The text without the quotation marks around it. Two marks in the source are one mark here.
	Form  QualifierForm
}

// QualifierForm tells how the source writes the value of a qualifier.
type QualifierForm int

const (
	Quoted   QualifierForm = iota // /gene="COI", also for the empty value /note=""
	Unquoted                      // /codon_start=2
	NoValue                       // /pseudo
)

// Value returns the value of the first qualifier with a name. ok is false if the
// feature has no such qualifier. A qualifier without a value gives "" and true.
func (f Feature) Value(name string) (value string, ok bool) {
	for _, q := range f.Qualifiers {
		if q.Name == name {
			return q.Value, true
		}
	}
	return "", false
}

// Values returns the values of all qualifiers with a name, for example of each
// /db_xref, in the order of the source.
func (f Feature) Values(name string) []string {
	var values []string
	for _, q := range f.Qualifiers {
		if q.Name == name {
			values = append(values, q.Value)
		}
	}
	return values
}
