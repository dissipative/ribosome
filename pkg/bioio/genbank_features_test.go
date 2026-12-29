package bioio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// readFeatures reads a feature table. A line that starts with "|" gets the indent
// of a qualifier, and each other line gets the indent of a feature.
func readFeatures(locus, table string) ([]record.Feature, error) {
	var text strings.Builder
	text.WriteString("LOCUS       A " + locus + "\nFEATURES             Location/Qualifiers\n")
	for _, line := range strings.Split(table, "\n") {
		if rest, ok := strings.CutPrefix(line, "|"); ok {
			text.WriteString(strings.Repeat(" ", 21) + rest + "\n")
		} else if rest, ok := strings.CutPrefix(line, "!"); ok {
			text.WriteString(rest + "\n") // without an indent
		} else {
			text.WriteString("     " + line + "\n")
		}
	}
	r, err := NewGenbankReader(strings.NewReader(text.String() + "ORIGIN\n        1 acgt\n//\n")).Read()
	if err != nil {
		return nil, err
	}
	return r.Metadata.Features, nil
}

func TestGenbankFeatures(t *testing.T) {
	gene := func(qualifiers ...record.Qualifier) []record.Feature {
		return []record.Feature{{Key: "gene", Location: record.Location{End: 4}, Qualifiers: qualifiers}}
	}
	for _, tc := range []struct {
		name, table string
		want        []record.Feature
	}{
		{"no qualifier", "gene            1..4", gene()},
		{"forms of a value", "gene            1..4\n|/pseudo\n|/codon_start=2\n|/gene=\"COI\"\n|/note=\"\"",
			gene(record.Qualifier{Name: "pseudo", Form: record.NoValue}, record.Qualifier{Name: "codon_start", Value: "2", Form: record.Unquoted}, record.Qualifier{Name: "gene", Value: "COI"}, record.Qualifier{Name: "note"})},
		{"repeated names keep their order", "gene            1..4\n|/db_xref=\"a:1\"\n|/gene=\"x\"\n|/db_xref=\"b:2\"",
			gene(record.Qualifier{Name: "db_xref", Value: "a:1"}, record.Qualifier{Name: "gene", Value: "x"}, record.Qualifier{Name: "db_xref", Value: "b:2"})},
		{"line break in a text", "gene            1..4\n|/note=\"one  two\n|three\n|  four\"", gene(record.Qualifier{Name: "note", Value: "one  two three   four"})},
		{"line break in a protein", "gene            1..4\n|/translation=\"MK\n|LV\"", gene(record.Qualifier{Name: "translation", Value: "MKLV"})},
		{"doubled marks", "gene            1..4\n|/note=\"a \"\"b\"\" c\"\n|/note=\"\"\"x\"\"\"", gene(record.Qualifier{Name: "note", Value: `a "b" c`}, record.Qualifier{Name: "note", Value: `"x"`})},
		{"doubled marks with a line break between them", "gene            1..4\n|/note=\"a \"\n|\"b\"\" c\"", gene(record.Qualifier{Name: "note", Value: `a "b" c`})},
		{"text like a qualifier in a text", "gene            1..4\n|/note=\"and\n|/or\n|/gene=x\"\n|/pseudo", gene(record.Qualifier{Name: "note", Value: "and /or /gene=x"}, record.Qualifier{Name: "pseudo", Form: record.NoValue})},
		{"text like a feature in a text", "gene            1..4\n|/note=\"and\nCDS             1..2\"", gene(record.Qualifier{Name: "note", Value: "and CDS             1..2"})},
		{"blank line in a text", "gene            1..4\n|/note=\"a\n!\n|b\"", gene(record.Qualifier{Name: "note", Value: "a b"})},
		{"value with an equals sign", "gene            1..4\n|/note=\"a=b\"\n|/x=a=b", gene(record.Qualifier{Name: "note", Value: "a=b"}, record.Qualifier{Name: "x", Value: "a=b", Form: record.Unquoted})},
		{"unquoted value with parentheses", "gene            1..4\n|/transl_except=(pos:join(5,\n|495..496),\n|aa:Leu)\n|/pseudo",
			gene(record.Qualifier{Name: "transl_except", Value: "(pos:join(5,495..496),aa:Leu)", Form: record.Unquoted}, record.Qualifier{Name: "pseudo", Form: record.NoValue})},
		{"location with several lines", "gene            join(1..2,\n|3..\n|4)\n|/pseudo", []record.Feature{{Key: "gene",
			Location: record.Location{Kind: record.Join, Parts: []record.Location{{End: 2}, {Start: 2, End: 4}}}, Qualifiers: []record.Qualifier{{Name: "pseudo", Form: record.NoValue}}}}},
		{"location on the next line", "gene\n|1..4", gene()},
		{"misplaced feature", "gene            1..4\n|/translation=\"MK\"\n|gap             2..3\n|/estimated_length=2", append(gene(record.Qualifier{Name: "translation", Value: "MK"}),
			record.Feature{Key: "gap", Location: record.Location{Start: 1, End: 3}, Qualifiers: []record.Qualifier{{Name: "estimated_length", Value: "2", Form: record.Unquoted}}})},
		{"feature in column 2", "gene            1..4\n! CDS 2", append(gene(), record.Feature{Key: "CDS", Location: record.Location{Start: 1, End: 2}})},
	} {
		if got, err := readFeatures("", tc.table); err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v and error %v, want %+v", tc.name, got, err, tc.want)
		}
	}
}

func TestGenbankFeatureErrors(t *testing.T) {
	for _, tc := range []struct{ name, locus, table, want string }{
		{"location", "", "gene            1..x", `line 3: record "A": invalid feature table: gene: invalid location "1..x": "x" is not the number of a base`},
		{"location without an end", "", "gene            1..4\ngene            join(1..2,\n|3..4\n|/pseudo", `line 4: record "A": invalid feature table: gene: invalid location "join(1..2,3..4/pseudo"`},
		{"no location", "", "gene\ngene            1..4", `line 3: record "A": invalid feature table: gene: invalid location ""`},
		{"text after a location", "", "gene            1..4\n|text", `line 4: record "A": invalid feature table: unexpected text "text"`},
		{"text after a value", "", "gene            1..4\n|/gene=\"a\"\n|text  1..x", `line 5: record "A": invalid feature table: unexpected text "text  1..x"`},
		{"text after the closing mark", "", "gene            1..4\n|/gene=\"a\" b", `line 4: record "A": invalid feature table: /gene has text after the closing quotation mark`},
		{"open text at the end", "", "gene            1..4\n|/gene=\"a\n|b", `line 4: record "A": invalid feature table: /gene has no closing quotation mark`},
		{"open text before the first column", "", "gene            1..4\n|/gene=\"a\n!COMMENT     b\"", `line 4: record "A": invalid feature table: /gene has no closing quotation mark`},
		{"qualifier before a feature", "", "|/gene=\"a\"", `line 3: record "A": invalid feature table: qualifier "/gene=\"a\"" before the first feature`},
		{"qualifier without a name", "", "gene            1..4\n|/=x", `line 4: record "A": invalid feature table: "/=x" has no valid name`},
		{"qualifier with a space in its name", "", "gene            1..4\n|/a b", `line 4: record "A": invalid feature table: "/a b" has no valid name`},
		{"origin of a linear molecule", "9 bp DNA linear", "gene            join(1,8..2)", `line 3: record "A": invalid feature table: gene: join(1,8..2) crosses the origin of a linear molecule`},
		{"site at the origin of a linear molecule", "9 bp DNA linear", "gene            9^1", `line 3: record "A": invalid feature table: gene: 9^1 crosses the origin of a linear molecule`},
	} {
		if got, err := readFeatures(tc.locus, tc.table); got != nil || err == nil || !strings.HasPrefix(err.Error(), "genbank: "+tc.want) {
			t.Errorf("%s: got %+v and error %v, want %s", tc.name, got, err, tc.want)
		}
	}
	for _, locus := range []string{"", "9 bp DNA circular"} {
		if got, err := readFeatures(locus, "gene            join(8..2,9^1,X.1:8..2)"); err != nil || len(got) != 1 {
			t.Errorf("%q: got %+v and error %v", locus, got, err)
		}
	}
	if _, err := readFeatures("9 bp DNA linear", "gene            join(1,X.1:8..2)"); err != nil {
		t.Errorf("span in another record: error %v", err)
	}
}
