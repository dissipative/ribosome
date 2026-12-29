package record

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func span(start, end int) Location { return Location{Start: start, End: end} }

func TestParseLocation(t *testing.T) {
	for _, tc := range []struct {
		text string
		want Location
	}{
		{"467", span(466, 467)},
		{"340..565", span(339, 565)},
		{"<345..500", Location{Start: 344, End: 500, StartMark: Before}},
		{"<1..206", Location{Start: 0, End: 206, StartMark: Before}},
		{"1..>888", Location{Start: 0, End: 888, EndMark: After}},
		{"<1..>206", Location{Start: 0, End: 206, StartMark: Before, EndMark: After}},
		{">5..<9", Location{Start: 4, End: 9, StartMark: After, EndMark: Before}},
		{"<1", Location{Start: 0, End: 1, StartMark: Before, EndMark: Before}},
		{"<1..1", Location{Start: 0, End: 1, StartMark: Before}},
		{"16024..576", Location{Start: 16023, End: 576}},
		{"55^56", Location{Kind: Site, Start: 55, End: 55}},
		{"1000^1", Location{Kind: Site, Start: 1000, End: 0}},
		{"1^2", Location{Kind: Site, Start: 1, End: 1}},
		{"J00194.1:100..202", Location{Accession: "J00194.1", Start: 99, End: 202}},
		{"NC_000001.11:5^6", Location{Kind: Site, Accession: "NC_000001.11", Start: 5, End: 5}},
		{"complement(34..126)", Location{Complement: true, Start: 33, End: 126}},
		{"complement(J00194.1:1..5)", Location{Complement: true, Accession: "J00194.1", Start: 0, End: 5}},
		{"join(1..5,8..9)", Location{Kind: Join, Parts: []Location{span(0, 5), span(7, 9)}}},
		{"order(31,34..35)", Location{Kind: Order, Parts: []Location{span(30, 31), span(33, 35)}}},
		{"join(1..5)", Location{Kind: Join, Parts: []Location{span(0, 5)}}},
		{"complement(join(1..5,8..9))", Location{Kind: Join, Complement: true, Parts: []Location{span(0, 5), span(7, 9)}}},
		{"join(complement(8..9),1..5)", Location{Kind: Join, Parts: []Location{{Complement: true, Start: 7, End: 9}, span(0, 5)}}},
		{"join(1..2,order(4..5,complement(join(7,9))),X1.1:3)", Location{Kind: Join, Parts: []Location{
			span(0, 2),
			{Kind: Order, Parts: []Location{span(3, 5), {Kind: Join, Complement: true, Parts: []Location{span(6, 7), span(8, 9)}}}},
			{Accession: "X1.1", Start: 2, End: 3}}}},
		{"(102.110)", Location{Kind: Text, Text: "(102.110)"}},
		{"102.110", Location{Kind: Text, Text: "102.110"}},
		{"(23.45)..600", Location{Kind: Text, Text: "(23.45)..600"}},
		{"5..(23.45)", Location{Kind: Text, Text: "5..(23.45)"}},
		{"one-of(1,5)..20", Location{Kind: Text, Text: "one-of(1,5)..20"}},
		{"bond(55,110)", Location{Kind: Text, Text: "bond(55,110)"}},
		{"complement((1.5)..20)", Location{Kind: Text, Complement: true, Text: "(1.5)..20"}},
		{"join(1..2,bond(4,6))", Location{Kind: Join, Parts: []Location{span(0, 2), {Kind: Text, Text: "bond(4,6)"}}}},
		{"J00194:(1.5)..20", Location{Kind: Text, Accession: "J00194", Text: "(1.5)..20"}},
	} {
		got, err := ParseLocation(tc.text)
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v and error %v, want %+v", tc.text, got, err, tc.want)
		}
		if text := got.String(); text != tc.text {
			t.Errorf("String of %s is %s", tc.text, text)
		}
	}
}

func TestParseLocationWhitespace(t *testing.T) {
	got, err := ParseLocation(" join(1 .. 5,\n\t 8..9 ) ")
	if err != nil || got.String() != "join(1..5,8..9)" {
		t.Errorf("got %s and error %v", got, err)
	}
	if got, err := ParseLocation("7..7"); err != nil || got.String() != "7" {
		t.Errorf("7..7: got %s and error %v", got, err)
	}
}

func TestParseLocationErrors(t *testing.T) {
	for _, text := range []string{
		"", " ", "x", "1..", "..5", "1..x", "1...5", "0", "0..5", "1..0", "-1..5", "1,2", "1..5,8..9", "+5", "<", "<<1",
		"99999999999999999999", "1..99999999999999999999",
		"join", "join(", "join()", "join(1..5", "join(1..5))", "join(1..5,)", "join(,1)", "join(1..5)x", "joint(1..5)", "Join(1..5)",
		"complement()", "complement(1..5),complement(8..9)", "complement(complement(1..5))", "join(1..2),(3..4)",
		"5^7", "5^", "^5", "<5^6", "5^>6", ":1..5", "a/b:1..5", "J1:", "J(1):5", "(1..5", "1..5)", "(a.b)", "one-of()", "bond(x)", "(.)",
	} {
		got, err := ParseLocation(text)
		if !errors.Is(err, ErrInvalidLocation) || !reflect.DeepEqual(got, Location{}) {
			t.Errorf("%q: got %+v and error %v", text, got, err)
		}
	}
	_, err := ParseLocation("join(1..5,8..x)")
	if want := `invalid location "join(1..5,8..x)": "x" is not the number of a base`; err == nil || err.Error() != want {
		t.Errorf("got error %v, want %s", err, want)
	}
}

func TestParseLocationDepth(t *testing.T) {
	nested := func(depth int) string {
		return strings.Repeat("join(", depth) + "1..5" + strings.Repeat(")", depth)
	}
	if got, err := ParseLocation(nested(maxLocationDepth)); err != nil || got.String() != nested(maxLocationDepth) {
		t.Errorf("depth %d: error %v", maxLocationDepth, err)
	}
	for _, depth := range []int{maxLocationDepth + 1, 1_000_000} {
		if _, err := ParseLocation(nested(depth)); !errors.Is(err, ErrInvalidLocation) {
			t.Errorf("depth %d: error %v", depth, err)
		}
	}
}

// FuzzParseLocation checks that the text of a location gives an equal location.
func FuzzParseLocation(f *testing.F) {
	for _, text := range []string{"467", "<1..>206", "55^56", "complement(join(1..5,J1.1:8..9))", "order(1,(2.3)..4)", "one-of(1,2)..5", "join(1..2),(3"} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		location, err := ParseLocation(text)
		if err != nil {
			return
		}
		again, err := ParseLocation(location.String())
		if err != nil || !reflect.DeepEqual(again, location) {
			t.Fatalf("%q gives %+v, and its text %q gives %+v and error %v", text, location, location, again, err)
		}
	})
}

func TestFeatureValues(t *testing.T) {
	f := Feature{Qualifiers: []Qualifier{{Name: "db_xref", Value: "a:1"}, {Name: "pseudo", Form: NoValue}, {Name: "db_xref", Value: "b:2"}}}
	if value, ok := f.Value("db_xref"); value != "a:1" || !ok {
		t.Errorf("got %q and %v", value, ok)
	}
	if value, ok := f.Value("pseudo"); value != "" || !ok {
		t.Errorf("pseudo: got %q and %v", value, ok)
	}
	if value, ok := f.Value("gene"); value != "" || ok {
		t.Errorf("gene: got %q and %v", value, ok)
	}
	if got := f.Values("db_xref"); !reflect.DeepEqual(got, []string{"a:1", "b:2"}) || f.Values("gene") != nil {
		t.Errorf("got %q", got)
	}
}
