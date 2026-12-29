package bioio

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// checkGenbankCycle writes a record and reads it back.
func checkGenbankCycle(r record.Record) error {
	var output bytes.Buffer
	writer := NewGenbankWriter(&output)
	if err := errors.Join(writer.Write(r), writer.Flush()); err != nil {
		return err
	}
	text := output.String()
	again, err := readGenbank(&output)
	if want := readBack(r); err != nil || len(again) != 1 || !reflect.DeepEqual(again[0], want) {
		return fmt.Errorf("after a write and read cycle: %+v and error %v, want %+v, text:\n%s", again, err, want, text)
	}
	return nil
}

// readBack returns the record that a reader must return after a write of r. The
// writer corrects the stated length, and the metadata of a reader is never nil.
func readBack(r record.Record) record.Record {
	metadata := record.Metadata{}
	if r.Metadata != nil {
		metadata = *r.Metadata
	}
	if length := len(r.Sequence.String()); length > 0 && metadata.Locus.Unit != "" {
		metadata.Locus.Length = length
	}
	r.Metadata = &metadata
	return r
}

// completeRecord has a value in each field.
func completeRecord() record.Record {
	quoted := func(name, value string) record.Qualifier { return record.Qualifier{Name: name, Value: value} }
	return record.Record{
		ID: "AB000001", Metadata: &record.Metadata{
			Accession: "AB000001", Version: 2, GI: "123", SecondaryAccessions: []string{"AB3", "AB5-AB9"}, Region: "5..75",
			Locus:       record.Locus{Length: 9, Unit: record.BasePairs, Strands: record.DoubleStranded, Molecule: "DNA", Topology: record.Circular, Division: "INV", Date: "22-SEP-2009"},
			Description: "Parnassius mnemosyne mitochondrial partial COI gene for cytochrome oxidase subunit I.",
			DBLinks:     []string{"BioProject: PRJNA1", "Sequence Read Archive: SRR1, SRR2"}, Keywords: []string{"COI gene", "RefSeq"},
			Source: "mitochondrion Parnassius mnemosyne", Organism: "Parnassius mnemosyne",
			Taxonomy: "Eukaryota; Metazoa; Ecdysozoa; Arthropoda; Hexapoda; Insecta; Pterygota; Neoptera.",
			References: []record.Reference{
				{Number: 1, Range: "bases 1 to 75", Authors: []string{"Roemer,T.", "Madden,K.", "Snyder,M."}, Consortium: "iBOL", Title: "A title", Journal: "Yeast 10",
					Medline: "95176709", PubMed: "7871890", Remark: "Erratum", Other: []record.Field{{Keyword: "STATUS", Text: "new\n  text"}}},
				{Number: 2, Range: "sites"}, {Number: 3}, {Range: "unnumbered"}, {Authors: []string{"Roemer,T."}},
			},
			Comments: []string{"##Start##\n\nKey    :: value", "  indented"},
			Other:    []record.Field{{Text: "text after LOCUS"}, {Keyword: "TITLE", Text: "first\nsecond"}, {Keyword: "SEGMENT", Text: "1 of 2"}},
			Features: []record.Feature{
				{Key: "source", Location: record.Location{End: 75}, Qualifiers: []record.Qualifier{quoted("organism", "Parnassius mnemosyne"), {Name: "pseudo", Form: record.NoValue}}},
				{Key: "a_very_long_feature_key", Location: record.Location{Start: 6, End: 7}},
				{Key: "CDS", Location: record.Location{Kind: record.Join, Complement: true, Parts: []record.Location{
					{End: 5, StartMark: record.Before}, {Start: 1000000, End: 1000010}, {Start: 2000000, End: 2000010}, {Kind: record.Site, Start: 7, End: 7}}},
					Qualifiers: []record.Qualifier{
						{Name: "codon_start", Value: "2", Form: record.Unquoted}, quoted("db_xref", "a:1"), quoted("db_xref", "b:2"), quoted("empty", ""),
						quoted("note", `a "quoted" word, and a text that needs more than one line of the file`),
						{Name: "transl_except", Value: "(pos:join(100001..100002,200001..200002),aa:Met,and,more)", Form: record.Unquoted},
						quoted("translation", strings.Repeat("MFLKV", 21)+"W"),
					}},
			},
			Contig: "join(AB000002.1:1..1000000,gap(100),AB000003.1:1..2000000,AB000004.1:1..3000000)",
			Origin: "1 bp upstream of EcoRI site",
		}, Sequence: record.NewSequence(strings.Repeat("acgtn", 15)),
	}
}

const completeText = `LOCUS       AB000001                  75 bp ds-DNA     circular INV 22-SEP-2009
            text after LOCUS
DEFINITION  Parnassius mnemosyne mitochondrial partial COI gene for cytochrome
            oxidase subunit I.
ACCESSION   AB000001 AB3 AB5-AB9 REGION: 5..75
VERSION     AB000001.2  GI:123
DBLINK      BioProject: PRJNA1
            Sequence Read Archive: SRR1, SRR2
TITLE       first
            second
SEGMENT     1 of 2
KEYWORDS    COI gene; RefSeq.
SOURCE      mitochondrion Parnassius mnemosyne
  ORGANISM  Parnassius mnemosyne
            Eukaryota; Metazoa; Ecdysozoa; Arthropoda; Hexapoda; Insecta;
            Pterygota; Neoptera.
REFERENCE   1  (bases 1 to 75)
  AUTHORS   Roemer,T., Madden,K. and Snyder,M.
  CONSRTM   iBOL
  TITLE     A title
  JOURNAL   Yeast 10
  MEDLINE   95176709
   PUBMED   7871890
  REMARK    Erratum
  STATUS    new
              text
REFERENCE   2  (sites)
REFERENCE   3
REFERENCE   (unnumbered)
REFERENCE   ()
  AUTHORS   Roemer,T.
COMMENT     ##Start##
            |
            Key    :: value
COMMENT     |
              indented
FEATURES             Location/Qualifiers
     source          1..75
                     /organism="Parnassius mnemosyne"
                     /pseudo
     a_very_long_feature_key 7
     CDS             complement(join(<1..5,1000001..1000010,2000001..2000010,
                     7^8))
                     /codon_start=2
                     /db_xref="a:1"
                     /db_xref="b:2"
                     /empty=""
                     /note="a ""quoted"" word, and a text that needs more than
                     one line of the file"
                     /transl_except=(pos:join(100001..100002,200001..200002),
                     aa:Met,and,more)
                     /translation="MFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMFLK
                     VMFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMFLKVMF
                     LKVW"
CONTIG      join(AB000002.1:1..1000000,gap(100),AB000003.1:1..2000000,
            AB000004.1:1..3000000)
ORIGIN      1 bp upstream of EcoRI site
        1 acgtnacgtn acgtnacgtn acgtnacgtn acgtnacgtn acgtnacgtn acgtnacgtn
       61 acgtnacgtn acgtn
//
`

// TestGenbankWriterText compares the output with a literal text. A mark "|" shows
// spaces at the end of a line.
func TestGenbankWriterText(t *testing.T) {
	var output bytes.Buffer
	writer := NewGenbankWriter(&output)
	small := record.Record{ID: "a", Metadata: &record.Metadata{Version: 3}, Sequence: record.NewSequence("MF-*")}
	if err := errors.Join(writer.Write(completeRecord()), writer.Write(small), writer.Flush()); err != nil {
		t.Fatal(err)
	}
	want := strings.ReplaceAll(completeText, "|", "") + "LOCUS       a\nACCESSION   .\nVERSION     a.3\nKEYWORDS    .\nORIGIN      \n        1 mf-*\n//\n"
	got, lines := strings.Split(output.String(), "\n"), strings.Split(want, "\n")
	for i := range max(len(got), len(lines)) {
		if i >= len(got) || i >= len(lines) || got[i] != lines[i] {
			t.Fatalf("line %d is different:\n%s", i+1, output.String())
		}
	}
	for _, r := range []record.Record{completeRecord(), small} {
		if err := checkGenbankCycle(r); err != nil {
			t.Error(err)
		}
	}
	// Each field of the complete record has a value, so the comparison covers it.
	for _, part := range []any{completeRecord(), *completeRecord().Metadata} {
		complete := reflect.ValueOf(part)
		for i := range complete.NumField() {
			if complete.Field(i).IsZero() {
				t.Errorf("%s has no value", complete.Type().Field(i).Name)
			}
		}
	}
}

// TestGenbankWriterKeepsRecord checks that a write does not change the record of
// the caller, because copies of a record share the metadata.
func TestGenbankWriterKeepsRecord(t *testing.T) {
	fasta := record.Record{ID: "a", Sequence: record.NewSequence("ACGT")}
	complete := completeRecord() // Its stated length is not the length of the sequence.
	if err := writeGenbank(io.Discard, []record.Record{complete, fasta}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(complete, completeRecord()) || fasta.Metadata != nil {
		t.Errorf("after a write: %+v and %+v", complete.Metadata, fasta.Metadata)
	}
	if err := checkGenbankCycle(fasta); err != nil {
		t.Error(err)
	}
}

// TestGenbankWriterUnusualRecords checks records that the reader makes from unusual
// lines. A normal layout of their text gives another record.
func TestGenbankWriterUnusualRecords(t *testing.T) {
	line := func(text string) string { return "            " + text + "\n" }
	long, words := strings.Repeat("x", 90), strings.Repeat("words ", 14)
	for name, fields := range map[string]string{
		"long name without a taxonomy":            "  ORGANISM  " + words + long + "\n",
		"long name with a semicolon":              "  ORGANISM  " + words + "a; b\n" + line("Bacteria."),
		"long name and a taxonomy without one":    "  ORGANISM  " + strings.Repeat("a", 60) + "\n" + line(words+words),
		"taxonomy without a name":                 "  ORGANISM\n" + line(words+"; a"),
		"link with a colon after a long text":     "DBLINK      a: " + words + "b:c " + words + "\n",
		"links without a colon":                   "DBLINK      a\n" + line("b: c") + "DBLINK      d\n",
		"accession number with periods":           "ACCESSION   A.1.2\nVERSION     A.7\n",
		"version without an accession number":     "VERSION     B.7\n",
		"GI without a version":                    "ACCESSION   .5\nVERSION     .  GI:5\n",
		"more words after the version":            "VERSION     B.7 GI:5 GI:6 " + words + "\nTITLE       x\nVERSION     . b\n",
		"empty comment":                           "COMMENT\nCOMMENT     a\n",
		"comment that starts on the next line":    "COMMENT\n" + line("  a") + line("") + line("\tb"),
		"text of other fields":                    line("  after LOCUS") + "X           a\n" + line(" b") + "BASE COUNT  1 a\nA_LONG_KEYWORD_X a\n",
		"keyword BASE":                            "BASE\n" + line("COUNT 5"),
		"subfield keywords in a range":            "REFERENCE   1 (" + words[:60] + "TITLE a)\n  TITLE     b\n",
		"range with spaces":                       "REFERENCE   ( a )\n",
		"authors without the last separator":      "REFERENCE   1\n  AUTHORS   A,B., C,D.\n",
		"authors with more separators":            "REFERENCE   1\n  AUTHORS   A and B, C and D and E\n",
		"empty author":                            "REFERENCE   1\n  AUTHORS   , A, B\n",
		"space after an author":                   "REFERENCE   1\n  AUTHORS   A , B\n",
		"unknown subfield BASE COUNT":             "REFERENCE   1\n  BASE COUNT a\n",
		"long words, spaces, and tabs in a value": "FEATURES\n     a    1\n                     /note=\" " + words + long + "  " + words + "\t " + words + " \"\n",
		"quotation marks in a protein":            "FEATURES\n     a    1\n                     /translation=\"" + strings.Repeat(`""`, 40) + "M " + long + "\"\n",
		"open parenthesis in the last value":      "FEATURES\n     a    1\n                     /b=(c\n",
		"spaces after commas in a value":          "FEATURES\n     a    1\n                     /b=(" + strings.Repeat("ab, cd,", 20) + ")\n",
		"commas outside parentheses":              "FEATURES\n     a    1\n                     /b=" + strings.Repeat("ab,", 40) + "\n",
		"quotation marks in an unquoted value":    "FEATURES\n     a    1\n                     /b=(" + strings.Repeat("ab,", 40) + "\"c d\")\n",
		"commas after quotation marks":            "FEATURES\n     a    1\n                     /b=(\"c d\"," + strings.Repeat("ab,", 40) + ")\n",
		"two spaces between words":                "FEATURES\n     a    1\n                     /b=\"" + strings.Repeat("word  ", 40) + "\"\n",
		"spaces in a protein":                     "FEATURES\n     a    1\n                     /translation=\"" + strings.Repeat("M  K ", 40) + "\"\n",
	} {
		for _, locus := range []string{"LOCUS       A", "LOCUS       A.B    5 bp a-b-DNA UNA", "LOCUS       " + long + " 5 aa"} {
			r, err := NewGenbankReader(strings.NewReader(locus + "\n" + fields + "ORIGIN\n        1 acgt\n//\n")).Read()
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if err := checkGenbankCycle(r); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
}

// TestGenbankWriterLongName writes a name that the reader cannot divide, because no
// taxonomy follows it.
func TestGenbankWriterLongName(t *testing.T) {
	name := strings.TrimSpace(strings.Repeat("words ", 20))
	var output bytes.Buffer
	if err := writeGenbank(&output, []record.Record{{ID: "A", Metadata: &record.Metadata{Organism: name}, Sequence: record.NewSequence("ACGT")}}); err != nil {
		t.Fatal(err)
	}
	if want := "KEYWORDS    .\n  ORGANISM  " + name + "\nORIGIN"; !strings.Contains(output.String(), want) {
		t.Errorf("got %s", output.String())
	}
}

// TestGenbankWriterContig writes records without a sequence.
func TestGenbankWriterContig(t *testing.T) {
	for _, locus := range []string{"LOCUS A", "LOCUS A 0 bp", "LOCUS A 2274 bp", "LOCUS A 5 aa"} {
		for _, origin := range []string{"", "ORIGIN\n", "ORIGIN      text\n"} {
			r, err := NewGenbankReader(strings.NewReader(locus + "\nCONTIG      join(X1.1:1..2274)\n" + origin + "//\n")).Read()
			if err != nil {
				t.Fatal(err)
			}
			if err := checkGenbankCycle(r); err != nil {
				t.Error(err)
			}
			var output bytes.Buffer
			if err := writeGenbank(&output, []record.Record{r}); err != nil || strings.Contains(output.String(), "ORIGIN") != strings.Contains(origin, "text") {
				t.Errorf("%q: got error %v and %s", origin, err, output.String())
			}
		}
	}
}

// TestGenbankWriterLineLength checks that a line has more than 79 columns only if it
// holds one word.
func TestGenbankWriterLineLength(t *testing.T) {
	words, long := strings.TrimSpace(strings.Repeat("some words of a text ", 20)), strings.Repeat("x", 90)
	r := completeRecord()
	r.Metadata.Description, r.Metadata.Source, r.Metadata.Region = words, words, ""
	r.Metadata.Keywords, r.Metadata.DBLinks = []string{words, words}, []string{"a: " + words}
	r.Metadata.References[0].Title, r.Metadata.References[0].Range, r.Metadata.References[0].Authors = words, words, strings.Split(words, " ")
	r.Metadata.Features[0].Qualifiers[0].Value = words
	r.Metadata.References[1].Title, r.Metadata.Features[1].Qualifiers = words+" "+long+" "+words, []record.Qualifier{{Name: "note", Value: long + " " + words + " " + long}}
	var output bytes.Buffer
	if err := writeGenbank(&output, []record.Record{r}); err != nil {
		t.Fatal(err)
	}
	full, longLines := 0, 0
	for i, text := range strings.Split(output.String(), "\n") {
		if len(text) > 79 {
			if longLines++; strings.Contains(strings.TrimLeft(text, " "), " ") {
				t.Errorf("line %d has %d columns: %s", i+1, len(text), text)
			}
		}
		if len(text) > 74 {
			full++
		}
	}
	if full < 30 || longLines != 3 {
		t.Errorf("%d lines are full, and %d lines have one long word", full, longLines)
	}
}

// TestGenbankWriterPublicRecords compares the output with the files of NCBI.
func TestGenbankWriterPublicRecords(t *testing.T) {
	files, err := filepath.Glob(genbankData + "*.g[bp]")
	if err != nil || len(files) != 5 {
		t.Fatalf("%d files, error %v", len(files), err)
	}
	for _, file := range files {
		r := readOneGenbank(t, filepath.Base(file))
		if err := checkGenbankCycle(r); err != nil {
			t.Errorf("%s: %v", file, err)
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var output bytes.Buffer
		if err := writeGenbank(&output, []record.Record{r}); err != nil {
			t.Fatal(err)
		}
		// In two titles of the protein, the line of NCBI ends before it is full. The
		// record does not hold this. NCBI adds a blank line after the record.
		want := strings.ReplaceAll(string(source), "GENEREVIEWS(R);\n            (1993)", "GENEREVIEWS(R); (1993)")
		if want = strings.TrimSuffix(want, "\n"); output.String() != want {
			t.Errorf("%s: %d bytes are different from the %d bytes of the source", file, output.Len(), len(want))
		}
	}
}
