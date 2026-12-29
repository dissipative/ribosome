package record

import (
	"errors"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func mustParse(t *testing.T, text string) Location {
	t.Helper()
	location, err := ParseLocation(text)
	if err != nil {
		t.Fatal(err)
	}
	return location
}

func TestExtract(t *testing.T) {
	for _, tc := range []struct{ location, bases, want string }{
		{"1..4", "AACCGGTTAC", "AACC"},
		{"1..10", "AACCGGTTAC", "AACCGGTTAC"},
		{"5", "AACCGGTTAC", "G"},
		{"<1..>4", "AACCGGTTAC", "AACC"},
		{"complement(1..4)", "AACCGGTTAC", "GGTT"},
		{"complement(10)", "AACCGGTTAC", "G"},
		{"join(1..2,9..10)", "AACCGGTTAC", "AAAC"},
		{"join(9..10,1..2)", "AACCGGTTAC", "ACAA"},
		{"complement(join(1..2,9..10))", "AACCGGTTAC", "GTTT"},
		{"join(complement(9..10),complement(1..2))", "AACCGGTTAC", "GTTT"},
		{"join(1..2,complement(9..10))", "AACCGGTTAC", "AAGT"},
		{"complement(join(1..2,complement(9..10)))", "AACCGGTTAC", "ACTT"},
		{"join(complement(join(2..3,5)),join(10,1))", "AACCGGTTAC", "CGTCA"},
		{"join(1..3,3..5)", "AACCGGTTAC", "AACCCG"},
		{"9..2", "AACCGGTTAC", "ACAA"},
		{"complement(9..2)", "AACCGGTTAC", "TTGT"},
		{"join(9..2,5)", "AACCGGTTAC", "ACAAG"},
		{"complement(1..15)", "ACGTRYSWKMBDHVN", "NBDHVKMWSRYACGT"},
		{"complement(1..4)", "A-U*", "---T"},
	} {
		r := Record{Metadata: &Metadata{}, Sequence: NewSequence(tc.bases)}
		for _, r.Metadata.Locus.Topology = range []Topology{Circular, ""} {
			if got, err := r.Extract(mustParse(t, tc.location)); err != nil || got != tc.want {
				t.Errorf("%s: got %s and error %v, want %s", tc.location, got, err, tc.want)
			}
		}
	}
}

func TestExtractErrors(t *testing.T) {
	const prefix = "location without bases of this record: "
	linear := Record{Metadata: &Metadata{Locus: Locus{Topology: Linear}}, Sequence: NewSequence("AACCGGTTAC")}
	for _, tc := range []struct {
		name     string
		record   Record
		location Location
		want     string
	}{
		{"order", linear, mustParse(t, "order(1..2,4..5)"), "order(1..2,4..5): only a span and a join of spans state the bases"},
		{"order in a join", linear, mustParse(t, "join(1..2,order(4..5,7))"), "order(4..5,7): only a span and a join of spans state the bases"},
		{"site", linear, mustParse(t, "4^5"), "4^5: only a span and a join of spans state the bases"},
		{"text", linear, mustParse(t, "(1.3)..5"), "(1.3)..5: only a span and a join of spans state the bases"},
		{"unknown kind", linear, Location{Kind: 9, Start: 1, End: 2}, "2: only a span and a join of spans state the bases"},
		{"join without parts", linear, Location{Kind: Join}, "join(): only a span and a join of spans state the bases"},
		{"another record", linear, mustParse(t, "J1.1:1..2"), "J1.1:1..2: the bases are in another record"},
		{"another record in a join", linear, mustParse(t, "complement(join(1..2,J1.1:1..2))"), "J1.1:1..2: the bases are in another record"},
		{"end after the sequence", linear, mustParse(t, "1..11"), "1..11: the sequence has 10 bases"},
		{"start after the sequence", linear, mustParse(t, "11..12"), "11..12: the sequence has 10 bases"},
		{"circular start after the sequence", Record{Sequence: linear.Sequence}, mustParse(t, "11..2"), "11..2: the sequence has 10 bases"},
		{"negative start", linear, Location{Start: -1, End: 2}, "0..2: the sequence has 10 bases"},
		{"negative end", Record{Sequence: linear.Sequence}, Location{Start: 2, End: -1}, "3..-1: the sequence has 10 bases"},
		{"end zero", Record{Sequence: linear.Sequence}, Location{Start: 2}, "3..0: the sequence has 10 bases"},
		{"no bases", linear, Location{Start: 2, End: 2}, "3..2: the span has no bases"},
		{"origin of a linear molecule", linear, mustParse(t, "9..2"), "9..2: the span crosses the origin of a linear molecule"},
		{"empty sequence", Record{Sequence: NewSequence("")}, mustParse(t, "1..2"), "1..2: the sequence has 0 bases"},
		{"nil sequence", Record{}, mustParse(t, "1..2"), "1..2: the sequence has 0 bases"},
		{"opposite strand of a protein", Record{Metadata: &Metadata{Locus: Locus{Unit: AminoAcids}}, Sequence: linear.Sequence}, mustParse(t, "complement(1..2)"), "complement(1..2): a protein has no opposite strand"},
	} {
		got, err := tc.record.Extract(tc.location)
		if got != "" || !errors.Is(err, ErrUnresolvedLocation) || err.Error() != prefix+tc.want {
			t.Errorf("%s: got %q and error %v, want %s", tc.name, got, err, prefix+tc.want)
		}
	}
	protein := Record{Metadata: &Metadata{Locus: Locus{Unit: AminoAcids}}, Sequence: NewSequence("MKLV")}
	if got, err := protein.Extract(mustParse(t, "2..3")); err != nil || got != "KL" {
		t.Errorf("protein: got %q and error %v", got, err)
	}
}

// strandBase is one base of the simple reference: a position, and the strand.
type strandBase struct {
	position int
	reverse  bool
}

// expand is a simple reference. It lists each base of a location of a circular
// record.
func expand(l Location, length int) []strandBase {
	var bases []strandBase
	for _, part := range l.Parts {
		bases = append(bases, expand(part, length)...)
	}
	if l.Kind == Span {
		for i := l.Start; i != l.End%length || len(bases) == 0; i = (i + 1) % length {
			bases = append(bases, strandBase{position: i})
		}
	}
	if !l.Complement {
		return bases
	}
	var opposite []strandBase
	for i := len(bases) - 1; i >= 0; i-- {
		opposite = append(opposite, strandBase{bases[i].position, !bases[i].reverse})
	}
	return opposite
}

func randomLocation(rng *rand.Rand, length, depth int) Location {
	l := Location{Complement: rng.Intn(2) == 0}
	if depth > 0 && rng.Intn(2) == 0 {
		l.Kind = Join
		for range 1 + rng.Intn(4) {
			l.Parts = append(l.Parts, randomLocation(rng, length, depth-1))
		}
		return l
	}
	for l.Start == l.End || l.End == 0 || l.Start == length {
		l.Start, l.End = rng.Intn(length), rng.Intn(length+1)
	}
	return l
}

func TestExtractMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pairs := map[byte]byte{'A': 'T', 'C': 'G', 'G': 'C', 'T': 'A'}
	for range 5_000 {
		text := make([]byte, 2+rng.Intn(40))
		for i := range text {
			text[i] = "ACGT"[rng.Intn(4)]
		}
		location := randomLocation(rng, len(text), 3)
		var want strings.Builder
		var order []int
		for _, base := range expand(location, len(text)) {
			symbol := text[base.position]
			if base.reverse {
				symbol = pairs[symbol]
			}
			want.WriteByte(symbol)
			order = append(order, base.position)
		}
		r := Record{Sequence: NewSequence(string(text))}
		if got, err := r.Extract(location); err != nil || got != want.String() {
			t.Fatalf("%s of %s: got %s and error %v, want %s", location, text, got, err, want.String())
		}
		segments, err := r.appendSegments(nil, location)
		var got []int
		for position := range positions(segments) {
			got = append(got, position)
		}
		if err != nil || !reflect.DeepEqual(got, order) {
			t.Fatalf("%s: got the positions %d and error %v, want %d", location, got, err, order)
		}
	}
}
