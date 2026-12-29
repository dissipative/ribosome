package record

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dissipative/ribosome/pkg/sequence"
)

// cds makes a feature from a location and from qualifiers such as codon_start=2.
func cds(t *testing.T, location string, qualifiers ...string) Feature {
	t.Helper()
	f := Feature{Key: "CDS", Location: mustParse(t, location)}
	for _, q := range qualifiers {
		name, value, hasValue := strings.Cut(q, "=")
		form := Unquoted
		if !hasValue {
			form = NoValue
		}
		f.Qualifiers = append(f.Qualifiers, Qualifier{Name: name, Value: value, Form: form})
	}
	return f
}

func TestTranslateCDS(t *testing.T) {
	list := func(texts ...string) []string { return texts }
	for _, tc := range []struct {
		name, bases, location string
		qualifiers            []string
		want                  string
	}{
		{"stop codon at the end", "ATGTTTTAA", "1..9", nil, "MF"},
		{"no stop codon", "ATGTTTGGG", "1..9", nil, "MFG"},
		{"stop codon inside", "ATGTAATTTTAA", "1..12", nil, "M*F"},
		{"two stop codons at the end", "ATGTAATAA", "1..9", nil, "M*"},
		{"incomplete codon at the end", "ATGTTTGG", "1..8", nil, "MF"},
		{"stop codon before an incomplete codon", "ATGTAAGG", "1..8", nil, "M"},
		{"part of the record", "CCATGTTTTAACC", "3..11", nil, "MF"},
		{"fewer than three bases", "AT", "1..2", nil, ""},
		{"only a stop codon", "TAA", "1..3", nil, ""},
		{"ambiguous codons and gaps", "ATGCTNNNN---", "1..12", nil, "MLXX"},

		{"other start codon", "TTGTTGTAA", "1..9", nil, "ML"},
		{"codon that is not a start codon", "GTGTTTTAA", "1..9", nil, "VF"},
		{"start codon of table 5", "GTGATATGA", "1..9", list("transl_table=5"), "MMW"},
		{"start codon of table 2 and of no other codon", "ATTATTAGA", "1..9", list("transl_table=2"), "MI"},
		{"ambiguous start codon", "YTGTTTTAA", "1..9", nil, "LF"},
		{"partial start", "TTGTTTTAA", "<1..9", nil, "LF"},
		{"partial end", "TTGTTTTAA", "1..>9", nil, "MF"},
		{"partial start of the opposite strand", "TTAAAACAA", "complement(1..>9)", nil, "LF"},
		{"partial end of the opposite strand", "TTAAAACAA", "complement(<1..9)", nil, "MF"},
		{"partial start of a join", "TTGCCTTTTAA", "join(<1..3,6..11)", nil, "LF"},
		{"partial start of a complement of a join", "TTAAAACCCAA", "complement(join(1..6,9..>11))", nil, "LF"},

		{"codon start 2", "ATTGTTTTAA", "1..10", list("codon_start=2"), "LF"},
		{"codon start 3", "AATTGTTTTAA", "1..11", list("codon_start=3"), "LF"},
		{"codon start 2 after a start codon", "TTGTTTTAA", "1..9", list("codon_start=2"), "CF"},
		{"codon start 1", "TTGTTTTAA", "1..9", list("codon_start=1"), "MF"},
		{"codon start 3 of two bases", "AT", "1..2", list("codon_start=3"), ""},

		{"intron", "ATGTTCCCCCCTTAA", "join(1..5,12..15)", nil, "MF"},
		{"complement of a join", "TTAAGGGGGGAACAT", "complement(join(1..4,11..15))", nil, "MF"},
		{"join of complements", "TTAAGGGGGGAACAT", "join(complement(11..15),complement(1..4))", nil, "MF"},
		{"two strands", "ATGTTCCCTTGA", "join(1..5,complement(9..12))", nil, "MFQ"}, // TTGA gives TCAA
		{"origin", "TTTTAACCATG", "9..6", nil, "MF"},
		{"origin of the opposite strand", "AACATCCTTAA", "complement(8..5)", nil, "MF"},

		{"origin and a partial start", "TTTTAACCTTG", "<9..6", nil, "LF"},
		{"origin and a partial end", "TTTTAACCTTG", "9..>6", nil, "MF"},
		{"origin and a partial start of the opposite strand", "AACAACCTTAA", "complement(8..>5)", nil, "LF"},
		{"origin and a partial end of the opposite strand", "AACAACCTTAA", "complement(<8..5)", nil, "MF"},

		{"selenocysteine", "ATGTGATTTTAA", "1..12", list("transl_except=(pos:4..6,aa:Sec)"), "MUF"},
		{"several exceptions", "ATGTGATAGCTGTAA", "1..15", list("transl_except=(pos:4..6,aa:Sec)", "transl_except=(pos:7..9,aa:Pyl)", "transl_except=(pos:10..12,aa:OTHER)"), "MUOX"},
		{"spaces and lowercase", "ATGTGATAA", "1..9", list("transl_except=(pos: 4 .. 6, aa: trp)"), "MW"},
		{"exception for the first codon", "TTGTTTTAA", "1..9", list("transl_except=(pos:1..3,aa:Leu)"), "LF"},
		{"exception with codon start 2", "ATTGTGATAA", "1..10", list("codon_start=2", "transl_except=(pos:5..7,aa:Sec)"), "LU"},
		{"exception with an intron", "ATGTCCCCGATAA", "join(1..4,9..13)", list("transl_except=(pos:join(4,9..10),aa:Sec)"), "MU"},
		{"exception on the opposite strand", "TTATCACAT", "complement(1..9)", list("transl_except=(pos:complement(4..6),aa:Sec)"), "MU"},
		{"exception without the operator complement", "TTATCACAT", "complement(1..9)", list("transl_except=(pos:4..6,aa:Sec)"), "MU"},
		{"exception for a codon with a base that is read twice", "ATGTTTGGCCTAA", "join(1..7,7..13)", list("transl_except=(pos:join(7,7..8),aa:Ala)"), "MFAP"},
		{"stop codon inside from an exception", "ATGTTTTTT", "1..9", list("transl_except=(pos:4..6,aa:TERM)"), "M*F"},

		{"incomplete stop codon of one base", "ATGTTTT", "1..7", list("transl_except=(pos:7,aa:TERM)"), "MF"},
		{"incomplete stop codon after another one", "ATGTAAT", "1..7", list("transl_except=(pos:7,aa:TERM)"), "M*"},
		{"incomplete stop codon of two bases", "ATGTAATA", "1..8", list("transl_except=(pos:7..8,aa:TERM)"), "M*"},
		{"incomplete stop codon on the opposite strand", "TATTACAT", "complement(1..8)", list("transl_except=(pos:complement(1..2),aa:TERM)"), "M*"},

		{"qualifiers without an effect", "ATGTTTTAA", "1..9", list("pseudo", "pseudogene=unitary", "exception=RNA editing", "translation=AAAA"), "MF"},
	} {
		r := Record{Metadata: &Metadata{Locus: Locus{Unit: BasePairs, Molecule: "mRNA"}}, Sequence: NewSequence(tc.bases)}
		if got, err := r.TranslateCDS(cds(t, tc.location, tc.qualifiers...)); err != nil || string(got) != tc.want {
			t.Errorf("%s: got %s and error %v, want %s", tc.name, got, err, tc.want)
		}
	}
}

// TestTranslateCDSAminoAcids checks each name of an amino acid.
func TestTranslateCDSAminoAcids(t *testing.T) {
	const names = "Ala Arg Asn Asp Cys Gln Glu Gly His Ile Leu Lys Met Phe Pro Ser Thr Trp Tyr Val Sec Pyl Asx Glx Xle Xaa OTHER TERM"
	const symbols = "ARNDCQEGHILKMFPSTWYVUOBZJXX*"
	r := Record{Sequence: NewSequence("ATGCCCGGG")}
	for i, name := range strings.Fields(names) {
		got, err := r.TranslateCDS(cds(t, "1..9", "transl_except=(pos:4..6,aa:"+name+")"))
		if want := "M" + symbols[i:i+1] + "G"; err != nil || string(got) != want {
			t.Errorf("%s: got %s and error %v, want %s", name, got, err, want)
		}
	}
	if len(aminoAcidNames) != len(symbols) {
		t.Errorf("%d names, want %d", len(aminoAcidNames), len(symbols))
	}
}

func TestTranslateCDSErrors(t *testing.T) {
	const prefix = "invalid coding sequence: "
	r := Record{Sequence: NewSequence("ATGTTTTAA")}
	protein := Record{Metadata: &Metadata{Locus: Locus{Unit: AminoAcids}}, Sequence: NewSequence("MKLV")}
	for _, tc := range []struct {
		name    string
		record  Record
		feature Feature
		want    string
	}{
		{"protein", protein, cds(t, "1..4"), "the record is a protein"},
		{"position after the sequence", r, cds(t, "1..12"), "location without bases of this record: 1..12: the sequence has 9 bases"},
		{"order", r, cds(t, "order(1..3,7..9)"), "location without bases of this record: order(1..3,7..9): only a span and a join of spans state the bases"},
		{"codon start 0", r, cds(t, "1..9", "codon_start=0"), "/codon_start=0 is not 1, 2, or 3"},
		{"codon start 4", r, cds(t, "1..9", "codon_start=4"), "/codon_start=4 is not 1, 2, or 3"},
		{"codon start that is not a number", r, cds(t, "1..9", "codon_start=x"), "/codon_start=x is not a number"},
		{"codon start without a value", r, cds(t, "1..9", "codon_start"), "/codon_start= is not a number"},
		{"table that is not a number", r, cds(t, "1..9", "transl_table=x"), "/transl_table=x is not a number"},
		{"unknown table", r, cds(t, "1..9", "transl_table=7"), "/transl_table: codon table no. 7 not found"},
		{"exception in another form", r, cds(t, "1..9", "transl_except=pos:4..6,aa:Sec"), "/transl_except=pos:4..6,aa:Sec: the form is not (pos:location,aa:amino_acid)"},
		{"text around an exception", r, cds(t, "1..9", "transl_except=a(pos:4..6,aa:Sec)b"), "/transl_except=a(pos:4..6,aa:Sec)b: the form is not (pos:location,aa:amino_acid)"},
		{"exception without a value", r, cds(t, "1..9", "transl_except"), "/transl_except=: the form is not (pos:location,aa:amino_acid)"},
		{"exception with an invalid location", r, cds(t, "1..9", "transl_except=(pos:4..x,aa:Sec)"), `/transl_except=(pos:4..x,aa:Sec): invalid location "4..x": "x" is not the number of a base`},
		{"exception in another record", r, cds(t, "1..9", "transl_except=(pos:J1:4..6,aa:Sec)"), "/transl_except=(pos:J1:4..6,aa:Sec): location without bases of this record: J1:4..6: the bases are in another record"},
		{"exception with four bases", r, cds(t, "1..9", "transl_except=(pos:4..7,aa:Sec)"), "/transl_except=(pos:4..7,aa:Sec): a codon has at most three bases"},
		{"unknown amino acid", r, cds(t, "1..9", "transl_except=(pos:4..6,aa:Foo)"), "/transl_except=(pos:4..6,aa:Foo): unknown amino acid \"Foo\""},
		{"exception without an amino acid", r, cds(t, "1..9", "transl_except=(pos:4..6,aa:)"), "/transl_except=(pos:4..6,aa:): unknown amino acid \"\""},
		{"exception without the first parenthesis", r, cds(t, "1..9", "transl_except=pos:4..6,aa:Sec)"), "/transl_except=pos:4..6,aa:Sec): the form is not (pos:location,aa:amino_acid)"},
		{"exception without the last parenthesis", r, cds(t, "1..9", "transl_except=(pos:4..6,aa:Sec"), "/transl_except=(pos:4..6,aa:Sec: the form is not (pos:location,aa:amino_acid)"},
		{"exception without aa", r, cds(t, "1..9", "transl_except=(pos:4..6)"), "/transl_except=(pos:4..6): the form is not (pos:location,aa:amino_acid)"},
		{"exception between two codons", r, cds(t, "1..9", "transl_except=(pos:4..6,aa:Sec)", "transl_except=(pos:5..7,aa:Sec)"), "/transl_except=(pos:5..7,aa:Sec) does not name a codon of the feature"},
		{"exception outside the feature", r, cds(t, "1..6", "transl_except=(pos:7..9,aa:Sec)"), "/transl_except=(pos:7..9,aa:Sec) does not name a codon of the feature"},
		{"exception for a base of a complete codon", r, cds(t, "1..9", "transl_except=(pos:7,aa:TERM)"), "/transl_except=(pos:7,aa:TERM) does not name a codon of the feature"},
		{"amino acid of an incomplete codon", r, cds(t, "1..8", "transl_except=(pos:7..8,aa:Tyr)"), "/transl_except=(pos:7..8,aa:Tyr) does not name a codon of the feature"},
		{"base before the codon start", r, cds(t, "1..9", "codon_start=2", "transl_except=(pos:1..3,aa:Sec)"), "/transl_except=(pos:1..3,aa:Sec) does not name a codon of the feature"},
	} {
		got, err := tc.record.TranslateCDS(tc.feature)
		if got != "" || !errors.Is(err, ErrInvalidCDS) || err.Error() != prefix+tc.want {
			t.Errorf("%s: got %q and error %v, want %s", tc.name, got, err, prefix+tc.want)
		}
	}
	if _, err := r.TranslateCDS(cds(t, "1..12")); !errors.Is(err, ErrUnresolvedLocation) {
		t.Errorf("got error %v, want also the cause of the location", err)
	}
}

// TestTranslateCDSLinearTime translates 100,000 codons with an exception for each
// one. A search for each exception needs minutes.
func TestTranslateCDSLinearTime(t *testing.T) {
	const count = 100_000
	r := Record{Sequence: NewSequence(strings.Repeat("CTG", count))}
	f := Feature{Location: Location{End: 3 * count}}
	for i := range count {
		f.Qualifiers = append(f.Qualifiers, Qualifier{Name: "transl_except", Value: fmt.Sprintf("(pos:%d..%d,aa:Sec)", 3*i+1, 3*i+3)})
	}
	begin := time.Now()
	got, err := r.TranslateCDS(f)
	if elapsed := time.Since(begin); err != nil || string(got) != strings.Repeat("U", count) || elapsed > 20*time.Second {
		t.Errorf("%d amino acids, error %v, %v", len(got), err, elapsed)
	}
}

// FuzzTranslateCDS compares the protein with a translation of the extracted bases
// codon by codon.
func FuzzTranslateCDS(f *testing.F) {
	f.Add("ATGTGATTTTAA", "1..12", "(pos:4..6,aa:Sec)", 1, 1)
	f.Add("TTATCACAT", "complement(join(1..2,<3..>9))", "", 2, 5)
	f.Add("ATGTAAT", "9..3", "(pos:7,aa:TERM)", 3, 2)
	f.Fuzz(func(t *testing.T, bases, text, exception string, codonStart, tableID int) {
		location, err := ParseLocation(text)
		if err != nil {
			return
		}
		r := Record{Sequence: NewSequence(bases)}
		feature := Feature{Location: location, Qualifiers: []Qualifier{{Name: "codon_start", Value: fmt.Sprint(codonStart)}, {Name: "transl_table", Value: fmt.Sprint(tableID)}}}
		if exception != "" {
			feature.Qualifiers = append(feature.Qualifiers, Qualifier{Name: "transl_except", Value: exception})
		}
		protein, err := r.TranslateCDS(feature)
		extracted, extractErr := r.Extract(location)
		if err != nil {
			if !errors.Is(err, ErrInvalidCDS) || protein != "" {
				t.Fatalf("got %q and error %v", protein, err)
			}
			return
		}
		if extractErr != nil {
			t.Fatalf("Extract gives the error %v, and TranslateCDS gives none", extractErr)
		}
		table, err := sequence.GetCodonTable(sequence.TableID(tableID))
		if err != nil {
			t.Fatal(err)
		}
		want := ""
		for i := codonStart - 1; i+3 <= len(extracted); i += 3 {
			want += string(rune(table.TranslateCodon(string(sequence.DNASequence(extracted[i : i+3]).Transcribe()))))
		}
		different := 0
		for i := range min(len(want), len(protein)) {
			if want[i] != protein[i] && (i > 0 || protein[i] != 'M' || codonStart != 1) {
				different++
			}
		}
		if exception == "" && (different > 0 || strings.TrimSuffix(want, "*") != want[:len(protein)]) || len(protein) > len(want) || len(protein) < len(want)-1 {
			t.Fatalf("%q, %s: got %s, want %s without its last stop codon", bases, text, protein, want)
		}
	})
}
