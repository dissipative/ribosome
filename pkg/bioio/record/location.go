package record

import (
	"strconv"
	"strings"
)

// LocationKind tells which fields of a Location have a meaning.
type LocationKind int

const (
	Span  LocationKind = iota // The bases from Start to End, for example 340..565 or 467.
	Site                      // The position between two bases, for example 55^56.
	Join                      // Parts that make one sequence.
	Order                     // Parts in this order, without a statement about a join.
	Text                      // A form that current GenBank rules do not permit. Only Text holds it.
)

// Mark tells that an end of a span is not exact.
type Mark int

const (
	Exact  Mark = iota
	Before      // The mark '<': the real end is at this base or before it.
	After       // The mark '>': the real end is at this base or after it.
)

// Location is the position of a feature. Positions start at zero, and each end
// is exclusive, so that sequence[Start:End] holds the bases of a Span.
//
// In a circular record, a Span with Start greater than End crosses the origin.
// For a Site, both positions are the number of bases before it: 55^56 has Start
// and End 55, and 1000^1 in a circular record of 1000 bases has End 0.
type Location struct {
	Kind       LocationKind
	Complement bool   // The operator complement is around this location.
	Accession  string // The record that holds the bases, for example J00194.1, or "" for the same record.
	Start, End int
	StartMark  Mark
	EndMark    Mark       // A single base with a mark, such as <1, has equal marks.
	Parts      []Location // For Join and Order, in the order of the source.
	Text       string     // For Text, without whitespace.
}

// String returns the location in GenBank form, without whitespace. ParseLocation
// reads the result as an equal location. A single base has one number, so 5..5
// becomes 5.
func (l Location) String() string {
	var b strings.Builder
	l.write(&b)
	return b.String()
}

func (l Location) write(b *strings.Builder) {
	if l.Complement {
		b.WriteString("complement(")
		defer b.WriteByte(')')
	}
	if l.Accession != "" {
		b.WriteString(l.Accession)
		b.WriteByte(':')
	}
	switch l.Kind {
	case Join:
		writeParts(b, "join(", l.Parts)
	case Order:
		writeParts(b, "order(", l.Parts)
	case Site:
		b.WriteString(strconv.Itoa(l.Start))
		b.WriteByte('^')
		b.WriteString(strconv.Itoa(l.End + 1))
	case Text:
		b.WriteString(l.Text)
	default:
		b.WriteString(l.StartMark.sign())
		b.WriteString(strconv.Itoa(l.Start + 1))
		if l.End != l.Start+1 || l.StartMark != l.EndMark {
			b.WriteString("..")
			b.WriteString(l.EndMark.sign())
			b.WriteString(strconv.Itoa(l.End))
		}
	}
}

func writeParts(b *strings.Builder, operator string, parts []Location) {
	b.WriteString(operator)
	for i, part := range parts {
		if i > 0 {
			b.WriteByte(',')
		}
		part.write(b)
	}
	b.WriteByte(')')
}

func (m Mark) sign() string {
	switch m {
	case Before:
		return "<"
	case After:
		return ">"
	default:
		return ""
	}
}
