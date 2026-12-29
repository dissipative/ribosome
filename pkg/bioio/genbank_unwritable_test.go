package bioio

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// TestGenbankWriterUnwritable changes one field of a valid record.
func TestGenbankWriterUnwritable(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*record.Record)
		want   string // the end of the error text
	}{
		{"empty ID", func(r *record.Record) { r.ID = "" }, "another value of ID"},
		{"space in the ID", func(r *record.Record) { r.ID = "A B" }, "another value of ID"},
		{"line feed in the ID", func(r *record.Record) { r.ID = "A\nB" }, "another value of ID"},
		{"nil sequence", func(r *record.Record) { r.Sequence = nil }, "the sequence is nil"},
		{"no sequence and no Contig", func(r *record.Record) { r.Sequence = record.NewSequence("") }, "no sequence and no Contig"},
		{"digit in the sequence", func(r *record.Record) { r.Sequence = record.NewSequence("AC1") }, "'1' at byte 2 of the sequence"},
		{"line feed in the sequence", func(r *record.Record) { r.Sequence = record.NewSequence("AC\n//\n") }, `'\n' at byte 2 of the sequence`},
		{"character outside ASCII in the sequence", func(r *record.Record) { r.Sequence = record.NewSequence("A\u017f") }, `'Å' at byte 1 of the sequence`},

		{"line feed in the description", func(r *record.Record) { r.Metadata.Description = "a\nb" }, "another value of Metadata.Description"},
		{"two spaces in the description", func(r *record.Record) { r.Metadata.Description = "a  b" }, "another value of Metadata.Description"},
		{"space at the end of the description", func(r *record.Record) { r.Metadata.Description = "a " }, "another value of Metadata.Description"},
		{"field in the description", func(r *record.Record) { r.Metadata.Description = "a\nCOMMENT     b" }, "another value of Metadata.Description"},
		{"end line in the description", func(r *record.Record) { r.Metadata.Description = "a\n//" }, `a field has a line that starts with "//"`},
		{"record in the description", func(r *record.Record) { r.Metadata.Description = "a\nLOCUS B" }, `LOCUS before the end line "//"`},
		{"sequence in the description", func(r *record.Record) { r.Metadata.Description = "a\nORIGIN\nacgt" }, "invalid symbol in the sequence: '.'"},
		{"space in the accession number", func(r *record.Record) { r.Metadata.Accession = "A B" }, "another value of Metadata.Accession"},
		{"secondary number without a primary one", func(r *record.Record) { r.Metadata.SecondaryAccessions = []string{"B"} }, "another value of Metadata.SecondaryAccessions"},
		{"space in the region", func(r *record.Record) { r.Metadata.Region = "1 .. 5" }, "another value of Metadata.Region"},
		{"space in the GI number", func(r *record.Record) { r.Metadata.GI = "1 2" }, "another value of Metadata.GI"},
		{"keyword with a semicolon", func(r *record.Record) { r.Metadata.Keywords = []string{"a;b"} }, "another value of Metadata.Keywords[0]"},
		{"empty keyword", func(r *record.Record) { r.Metadata.Keywords = []string{"a", ""} }, "another value of Metadata.Keywords"},
		{"link without a colon in the second line", func(r *record.Record) { r.Metadata.DBLinks = []string{"a: b\nc: d"} }, "another value of Metadata.DBLinks[0]"},
		{"empty link", func(r *record.Record) { r.Metadata.DBLinks = []string{""} }, "another value of Metadata.DBLinks"},
		{"line feed in the source", func(r *record.Record) { r.Metadata.Source = "a\nb" }, "another value of Metadata.Source"},
		{"line feed in the organism", func(r *record.Record) { r.Metadata.Organism = "a\nb" }, "another value of Metadata.Organism"},
		{"space before the taxonomy", func(r *record.Record) { r.Metadata.Taxonomy = " a" }, "another value of Metadata.Taxonomy"},
		{"space in the Contig", func(r *record.Record) { r.Metadata.Contig = "join(A:1, B:2)" }, "another value of Metadata.Contig"},
		{"line feed in the origin", func(r *record.Record) { r.Metadata.Origin = "a\nacgt" }, "another value of Metadata.Origin"},

		{"length without a unit", func(r *record.Record) { r.Metadata.Locus = record.Locus{Length: 5} }, "another value of Metadata.Locus.Length"},
		{"unknown unit", func(r *record.Record) { r.Metadata.Locus.Unit = "kb" }, "another value of Metadata.Locus.Length"},
		{"unknown topology", func(r *record.Record) { r.Metadata.Locus.Topology = "ring" }, "another value of Metadata.Locus.Topology"},
		{"strands without a molecule", func(r *record.Record) { r.Metadata.Locus.Strands = record.SingleStranded }, "another value of Metadata.Locus.Strands"},
		{"unknown molecule", func(r *record.Record) { r.Metadata.Locus.Molecule = "protein" }, "another value of Metadata.Locus.Molecule"},
		{"unknown division", func(r *record.Record) { r.Metadata.Locus.Division = "Inv" }, "another value of Metadata.Locus.Division"},
		{"unknown date", func(r *record.Record) { r.Metadata.Locus.Date = "2009-09-22" }, "another value of Metadata.Locus.Date"},

		{"line feed in a title", func(r *record.Record) {
			r.Metadata.References = []record.Reference{{Number: 1}, {Number: 2, Title: "a\nb"}}
		}, "another value of Metadata.References[1].Title"},
		{"author with a separator", func(r *record.Record) { r.Metadata.References = []record.Reference{{Authors: []string{"A, B"}}} }, "another value of Metadata.References[0].Authors[0]"},
		{"unknown subfield in lowercase", func(r *record.Record) {
			r.Metadata.References = []record.Reference{{Other: []record.Field{{Keyword: "status", Text: "a"}}}}
		}, "another value of Metadata.References[0].Range"},
		{"known subfield as another field", func(r *record.Record) {
			r.Metadata.References = []record.Reference{{Other: []record.Field{{Keyword: "TITLE", Text: "a"}}}}
		}, "another value of Metadata.References[0].Title"},
		{"line feed at the end of a comment", func(r *record.Record) { r.Metadata.Comments = []string{"a\n"} }, "another value of Metadata.Comments[0]"},
		{"space at the end of a comment line", func(r *record.Record) { r.Metadata.Comments = []string{"a \nb"} }, "another value of Metadata.Comments[0]"},
		{"known field as another field", func(r *record.Record) { r.Metadata.Other = []record.Field{{Keyword: "COMMENT", Text: "a"}} }, "another value of Metadata.Comments"},
		{"space in a keyword", func(r *record.Record) { r.Metadata.Other = []record.Field{{Keyword: "A B", Text: "a"}} }, "another value of Metadata.Other[0].Keyword"},
		{"text without a keyword after another field", func(r *record.Record) {
			r.Metadata.Other = []record.Field{{Keyword: "A", Text: "a"}, {Text: "b"}}
		}, "another value of Metadata.Other[0].Text"},

		{"feature without a key", func(r *record.Record) { r.Metadata.Features[0].Key = "" }, `invalid feature table: unexpected text "1..4"`},
		{"key that starts a record", func(r *record.Record) { r.Metadata.Features[0].Key = "LOCUS" }, `LOCUS before the end line "//"`},
		{"space in a key", func(r *record.Record) { r.Metadata.Features[0].Key = "a b" }, `invalid feature table: a: invalid location "b1..4": "b1" is not the number of a base`},
		{"location without parts", func(r *record.Record) { r.Metadata.Features[0].Location = record.Location{Kind: record.Join} }, `invalid feature table: gene: invalid location "join()": "" is not the number of a base`},
		{"negative position", func(r *record.Record) { r.Metadata.Features[0].Location.Start = -1 }, `invalid feature table: gene: invalid location "0..4": the base number 0 is out of range`},
		{"span across the origin of a linear molecule", func(r *record.Record) { r.Metadata.Features[0].Location = record.Location{Start: 5, End: 2} }, "invalid feature table: gene: 6..2 crosses the origin of a linear molecule"},
		{"unknown kind of a location", func(r *record.Record) { r.Metadata.Features[0].Location.Kind = 9 }, "another value of Metadata.Features[0].Location.Kind"},
		{"text in a span", func(r *record.Record) { r.Metadata.Features[0].Location.Text = "a" }, "another value of Metadata.Features[0].Location.Text"},
		{"qualifier name with an equals sign", func(r *record.Record) { r.Metadata.Features[0].Qualifiers[1].Name = "a=b" }, "another value of Metadata.Features[0].Qualifiers[1].Name"},
		{"qualifier without a name", func(r *record.Record) { r.Metadata.Features[0].Qualifiers[1].Name = "" }, `invalid feature table: "/=\"x\"" has no valid name`},
		{"line feed in a qualifier", func(r *record.Record) { r.Metadata.Features[0].Qualifiers[1].Value = "a\nb" }, "invalid feature table: /note has no closing quotation mark"},
		{"value of a qualifier without a value", func(r *record.Record) { r.Metadata.Features[0].Qualifiers[1].Form = record.NoValue }, "another value of Metadata.Features[0].Qualifiers[1].Value"},
		{"open parenthesis in an unquoted value", func(r *record.Record) {
			r.Metadata.Features[0].Qualifiers[0] = record.Qualifier{Name: "a", Value: "(", Form: record.Unquoted}
		}, "another value of Metadata.Features[0].Qualifiers[0].Value"},
		{"quotation mark in an unquoted value", func(r *record.Record) {
			r.Metadata.Features[0].Qualifiers[1] = record.Qualifier{Name: "a", Value: `"b"`, Form: record.Unquoted}
		}, "another value of Metadata.Features[0].Qualifiers[1].Value"},
	} {
		r := record.Record{ID: "A", Metadata: &record.Metadata{
			Locus:    record.Locus{Length: 4, Unit: record.BasePairs, Topology: record.Linear},
			Features: []record.Feature{{Key: "gene", Location: record.Location{End: 4}, Qualifiers: []record.Qualifier{{Name: "gene", Value: "x"}, {Name: "note", Value: "x"}}}},
		}, Sequence: record.NewSequence("ACGT")}
		if err := checkGenbankCycle(r); err != nil {
			t.Fatal(err)
		}
		tc.change(&r)
		var output bytes.Buffer
		writer := NewGenbankWriter(&output)
		err := writer.Write(r)
		if !errors.Is(err, ErrUnwritableRecord) || !strings.Contains(err.Error(), "genbank: record "+strconv.Quote(r.ID)+": record has no equal form in the file format: ") || !strings.HasSuffix(err.Error(), tc.want) {
			t.Errorf("%s: got error %v, want %s", tc.name, err, tc.want)
		}
		// The writer accepts other records after this error.
		next := record.Record{ID: "B", Sequence: record.NewSequence("AC")}
		if err := errors.Join(writer.Write(next), writer.Flush()); err != nil || !strings.HasPrefix(output.String(), "LOCUS       B\n") {
			t.Errorf("%s: the next record has the error %v and the text %q", tc.name, err, output.String())
		}
	}
}

// TestGenbankWriterEmptySlices writes a record with empty slices in place of nil.
func TestGenbankWriterEmptySlices(t *testing.T) {
	r := record.Record{ID: "A", Sequence: record.NewSequence("ACGT"), Metadata: &record.Metadata{
		Keywords: []string{}, SecondaryAccessions: []string{}, DBLinks: []string{}, References: []record.Reference{},
		Comments: []string{}, Other: []record.Field{}, Features: []record.Feature{{Key: "a", Location: record.Location{End: 1, Parts: []record.Location{}}, Qualifiers: []record.Qualifier{}}},
	}}
	if err := NewGenbankWriter(io.Discard).Write(r); err != nil {
		t.Error(err)
	}
}

// TestGenbankWriterOutputError checks that each call returns the first error.
func TestGenbankWriterOutputError(t *testing.T) {
	cause := errors.New("no space")
	writer := NewGenbankWriter(&failingFile{writeErr: cause})
	long := record.Record{ID: "A", Sequence: record.NewSequence(strings.Repeat("ACGT", 50_000))}
	if err := writer.Write(long); err != cause {
		t.Errorf("Write: got error %v", err)
	}
	if err := writer.Write(completeRecord()); err != cause {
		t.Errorf("second Write: got error %v", err)
	}
	if err := writer.Flush(); err != cause {
		t.Errorf("Flush: got error %v", err)
	}
}

// TestGenbankWriterLinearTime writes long values. A quadratic step needs minutes
// for them.
func TestGenbankWriterLinearTime(t *testing.T) {
	const count = 100_000
	words, long := strings.TrimSpace(strings.Repeat("word ", count)), strings.Repeat("x", 5*count)
	parts := make([]record.Location, count)
	features := make([]record.Feature, count)
	for i := range count {
		parts[i] = record.Location{Start: i, End: i + 1}
		features[i] = record.Feature{Key: "gene", Location: record.Location{Start: i, End: i + 5}, Qualifiers: []record.Qualifier{{Name: "gene", Value: "x"}}}
	}
	for name, change := range map[string]func(*record.Record){
		"many features": func(r *record.Record) { r.Metadata.Features = features },
		"long location": func(r *record.Record) {
			r.Metadata.Features = []record.Feature{{Key: "a", Location: record.Location{Kind: record.Join, Parts: parts}}}
		},
		"long values": func(r *record.Record) {
			r.Metadata.Features = []record.Feature{{Key: "a", Location: parts[0], Qualifiers: []record.Qualifier{
				{Name: "note", Value: words}, {Name: "note", Value: long}, {Name: "note", Value: strings.Repeat(`"`, count)}, {Name: "translation", Value: long},
				{Name: "a", Value: "(" + strings.Repeat("a,", count) + "a)", Form: record.Unquoted}, {Name: "a", Value: "(" + long + ")", Form: record.Unquoted}}}}
		},
		"long links": func(r *record.Record) {
			r.Metadata.DBLinks = []string{"a: " + words, strings.TrimSpace(strings.Repeat("a:b ", count)), "a: " + long}
		},
		"long fields": func(r *record.Record) {
			r.Metadata.Description, r.Metadata.Organism, r.Metadata.Taxonomy, r.Metadata.Contig = words, words, words, "join("+strings.Repeat("a,", count)+"a)"
			r.Metadata.Comments = []string{strings.TrimSpace(strings.Repeat("a\n", count))}
			r.Metadata.References = []record.Reference{{Range: words, Title: long, Authors: strings.Split(words, " ")}, {Range: long}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := record.Record{ID: "A", Metadata: &record.Metadata{}, Sequence: record.NewSequence("ACGT")}
			change(&r)
			begin := time.Now()
			if err := checkGenbankCycle(r); err != nil {
				t.Errorf("error of %d bytes", len(err.Error()))
			}
			if elapsed := time.Since(begin); elapsed > 20*time.Second {
				t.Errorf("%v", elapsed)
			}
		})
	}
}

// FuzzGenbankWriter writes a record with arbitrary text. If the writer accepts the
// record, the reader returns an equal one, and if not, the output is empty.
func FuzzGenbankWriter(f *testing.F) {
	f.Add("A", "text of a field", "BioProject: a", "TITLE", "note", `a "b" c`, 3, 9)
	f.Add("LOCUS", "a\n//\nLOCUS B", "a, b and c", "", "translation", "MK LV", 9, 3)
	f.Add("A.1", "(a, b)", "x;y.", "BASE COUNT", "a(b,c)", "(pos:1,aa:Met)", 0, 0)
	f.Fuzz(func(t *testing.T, id, text, other, keyword, name, value string, start, end int) {
		field := []record.Field{{Keyword: keyword, Text: text}}
		location := record.Location{Start: start, End: end, StartMark: record.Mark(start & 3)}
		complete := completeRecord()
		for _, r := range []record.Record{
			{ID: id},
			{ID: "A", Metadata: &record.Metadata{Accession: id, Version: start, GI: other, SecondaryAccessions: []string{id, other}, Region: value}},
			{ID: "A", Metadata: &record.Metadata{Accession: id, Version: start, Other: []record.Field{{Keyword: "VERSION", Text: text}}}},
			{ID: "A", Metadata: &record.Metadata{Description: text, Keywords: []string{text, other}, Source: other, DBLinks: []string{other, text}}},
			{ID: "A", Metadata: &record.Metadata{Organism: text, Taxonomy: other}},
			{ID: "A", Metadata: &record.Metadata{Organism: strings.Repeat(text+" ", 3) + text, Taxonomy: strings.Repeat(other+" ", 9) + other}},
			{ID: "A", Metadata: &record.Metadata{References: []record.Reference{{Number: start, Range: text, Authors: []string{text, other, value}, Remark: value, Other: field}}}},
			{ID: "A", Metadata: &record.Metadata{Other: field, Comments: []string{text, value}, Origin: other}},
			{ID: "A", Metadata: &record.Metadata{Locus: record.Locus{Length: start, Unit: record.Unit(other), Strands: record.Strands(id), Molecule: name, Topology: record.Topology(value), Division: keyword}}},
			{ID: "A", Metadata: &record.Metadata{Contig: text, Features: []record.Feature{{Key: id, Location: location, Qualifiers: []record.Qualifier{{Name: name, Value: value, Form: record.QualifierForm(end & 3)}, {Name: name, Value: text}}},
				{Key: keyword, Location: record.Location{Kind: record.LocationKind(end & 7), Parts: []record.Location{location}, Accession: id, Text: text}}}}},
		} {
			for _, r.Sequence = range []*record.Sequence{complete.Sequence, record.NewSequence(value)} {
				var output bytes.Buffer
				writer := NewGenbankWriter(&output)
				err := errors.Join(writer.Write(r), writer.Flush())
				if err != nil {
					if !errors.Is(err, ErrUnwritableRecord) || output.Len() > 0 {
						t.Fatalf("error %v and %d bytes", err, output.Len())
					}
					continue
				}
				again, err := readGenbank(&output)
				if err != nil || len(again) != 1 || !reflect.DeepEqual(again[0], readBack(r)) {
					t.Fatalf("got %+v and error %v, want %+v", again, err, r)
				}
			}
		}
	})
}
