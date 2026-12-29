package bioio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

func readGenbankText(t *testing.T, fields string) (record.Record, error) {
	t.Helper()
	return NewGenbankReader(strings.NewReader("LOCUS       A\n" + fields + "ORIGIN\n        1 acgt\n//\n")).Read()
}

func TestGenbankLocus(t *testing.T) {
	for text, want := range map[string]record.Locus{
		"": {},
		"             16569 bp    DNA     circular PRI 03-APR-2023": {Length: 16569, Unit: record.BasePairs, Molecule: "DNA", Topology: record.Circular, Division: "PRI", Date: "03-APR-2023"},
		"  147 aa            linear   PRI 06-SEP-2026":              {Length: 147, Unit: record.AminoAcids, Topology: record.Linear, Division: "PRI", Date: "06-SEP-2026"},
		"  10 bp ss-RNA linear VRL 01-JAN-2000":                     {Length: 10, Unit: record.BasePairs, Strands: record.SingleStranded, Molecule: "RNA", Topology: record.Linear, Division: "VRL", Date: "01-JAN-2000"},
		"  10 bp ds-mRNA PLN":                                       {Length: 10, Unit: record.BasePairs, Strands: record.DoubleStranded, Molecule: "mRNA", Division: "PLN"},
		"  10 bp UNA 01-JAN-2000":                                   {Length: 10, Unit: record.BasePairs, Division: "UNA", Date: "01-JAN-2000"},
		"  5386 bp ss-DNA circular PHG 1-JAN-2000 unknown":          {Length: 5386, Unit: record.BasePairs, Strands: record.SingleStranded, Molecule: "DNA", Topology: record.Circular, Division: "PHG"},
		"  file 100 bp ds-DNA linear SYN 01-JAN-2000":               {Length: 100, Unit: record.BasePairs, Strands: record.DoubleStranded, Molecule: "DNA", Topology: record.Linear, Division: "SYN", Date: "01-JAN-2000"},
		"  bp x aa": {},
	} {
		r, err := NewGenbankReader(strings.NewReader("LOCUS       A" + text + "\nORIGIN\n        1 acgt\n//\n")).Read()
		if err != nil {
			t.Errorf("%q: %v", text, err)
		} else if r.Metadata.Locus != want || r.ID != "A" {
			t.Errorf("%q: got %+v, want %+v", text, r.Metadata.Locus, want)
		}
	}
}

func TestGenbankOrganism(t *testing.T) {
	line := func(text string) string { return "            " + text + "\n" }
	name := "Bacillus " + strings.Repeat("a", 58) // the line has 79 columns
	for _, tc := range []struct{ title, fields, organism, taxonomy string }{
		{"one line", "  ORGANISM  Homo sapiens\n" + line("Eukaryota; Metazoa;") + line("Chordata."), "Homo sapiens", "Eukaryota; Metazoa; Chordata."},
		{"no taxonomy", "  ORGANISM  Homo sapiens\n", "Homo sapiens", ""},
		{"name with two lines", "  ORGANISM  " + name + "\n" + line("strain X") + line("Bacteria; Firmicutes."), name + " strain X", "Bacteria; Firmicutes."},
		{"name with three lines", "  ORGANISM  " + name + "\n" + line(name) + line("strain X") + line("Bacteria; Firmicutes."), name + " " + name + " strain X", "Bacteria; Firmicutes."},
		{"the next word fits", "  ORGANISM  Bacillus\n" + line("Unclassified") + line("Bacteria."), "Bacillus", "Unclassified Bacteria."},
		{"the last line is the taxonomy", "  ORGANISM  " + name + "\n" + line("Viruses."), name, "Viruses."},
		{"blank line at the end", "  ORGANISM  " + name + "\n" + line("Viruses.") + "\n", name, "Viruses."},
	} {
		r, err := readGenbankText(t, "SOURCE      x\n"+tc.fields)
		if err != nil {
			t.Errorf("%s: %v", tc.title, err)
		} else if m := r.Metadata; m.Organism != tc.organism || m.Taxonomy != tc.taxonomy || m.Source != "x" {
			t.Errorf("%s: got %q and %q", tc.title, m.Organism, m.Taxonomy)
		}
	}
}

func TestGenbankReferences(t *testing.T) {
	r, err := readGenbankText(t, `REFERENCE   1  (bases 1 to 40; 50 to
            60)
  AUTHORS   Torpey,L.E., Gibbs,P.E.,
            Nelson,J. and Lawrence,C.W.
  CONSRTM   A Consortium and
            Friends
  TITLE     Cloning and
            sequence
  JOURNAL   Yeast 10 (11)
  MEDLINE   95176709
   PUBMED   7871890
  REMARK    Erratum:[x]
  STATUS    new
            text
REFERENCE   2
            CONSRTM   iBOL
  AUTHORS   Van der Berg,J.
REFERENCE   3  (sites)
REFERENCE   unnumbered text
BASE COUNT      1 a   2 c
SEGMENT     1 of 2
`)
	want := []record.Reference{
		{Number: 1, Range: "bases 1 to 40; 50 to 60", Authors: []string{"Torpey,L.E.", "Gibbs,P.E.", "Nelson,J.", "Lawrence,C.W."}, Consortium: "A Consortium and Friends",
			Title: "Cloning and sequence", Journal: "Yeast 10 (11)", Medline: "95176709", PubMed: "7871890", Remark: "Erratum:[x]", Other: []record.Field{{Keyword: "STATUS", Text: "new\ntext"}}},
		{Number: 2, Consortium: "iBOL", Authors: []string{"Van der Berg,J."}},
		{Number: 3, Range: "sites"},
		{Range: "unnumbered text"},
	}
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Metadata.References, want) {
		t.Errorf("got %+v, want %+v", r.Metadata.References, want)
	}
	if want := []record.Field{{Keyword: "BASE COUNT", Text: "1 a   2 c"}, {Keyword: "SEGMENT", Text: "1 of 2"}}; !reflect.DeepEqual(r.Metadata.Other, want) {
		t.Errorf("got %q, want %q", r.Metadata.Other, want)
	}
}

// TestGenbankOtherText checks that the reader keeps each text without a rule.
func TestGenbankOtherText(t *testing.T) {
	r, err := readGenbankText(t, `            text after LOCUS
TITLE       in the first column
            and more
DBLINK      BioProject: PRJ1
            Sequence Read Archive: SRR1, SRR2,
            SRR3
VERSION     A.2  GI:55 extra
COMMENT     ##Start##
            Key        :: value

              indented
COMMENT     second
CONTIG      join(X1.1:1..5,
            gap(10))
`)
	if err != nil {
		t.Fatal(err)
	}
	want := record.Record{ID: "A", Metadata: &record.Metadata{
		Version:  2,
		GI:       "55",
		Contig:   "join(X1.1:1..5,gap(10))",
		DBLinks:  []string{"BioProject: PRJ1", "Sequence Read Archive: SRR1, SRR2, SRR3"},
		Comments: []string{"##Start##\nKey        :: value\n\n  indented", "second"},
		Other:    []record.Field{{Text: "text after LOCUS"}, {Keyword: "TITLE", Text: "in the first column\nand more"}, {Keyword: "VERSION", Text: "extra"}},
	}, Sequence: record.NewSequence("ACGT")}
	if !reflect.DeepEqual(r, want) {
		t.Errorf("got %+v, want %+v", r, want)
	}
}
