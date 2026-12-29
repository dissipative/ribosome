package record

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/dissipative/ribosome/pkg/sequence"
)

// ErrUnresolvedLocation is the cause of each error of Record.Extract.
var ErrUnresolvedLocation = errors.New("location without bases of this record")

// Extract returns the bases of a location in the reading order. It joins the
// parts of a Join, and it returns the reverse complement for each Complement. In
// a circular record, a span with Start greater than End continues at the first base.
// In the reverse complement, a symbol that is not a DNA symbol is a gap.
//
// Extract returns ErrUnresolvedLocation for an Order, a Text, a Site, a location
// with an accession number, a span without bases, and a position outside the
// sequence. It ignores the marks of an end that is not exact. The result has no length
// limit: with many overlapping parts, it is much longer than the sequence.
func (r Record) Extract(l Location) (string, error) {
	segments, err := r.appendSegments(nil, l)
	if err != nil {
		return "", err
	}
	return r.join(segments), nil
}

// segment is a run of adjacent bases. The segments of a location have its reading
// order.
type segment struct {
	start, end         int // positions in the record, with start less than end
	startMark, endMark Mark
	reverse            bool // the reading order is from end to start, on the other strand
}

// firstMark returns the mark of the first base in the reading order.
func (s segment) firstMark() Mark {
	if s.reverse {
		return s.endMark
	}
	return s.startMark
}

// join returns the bases of all segments.
func (r Record) join(segments []segment) string {
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = r.Sequence.String()[s.start:s.end]
		if s.reverse {
			parts[i] = string(sequence.DNASequence(parts[i]).ReverseComplement())
		}
	}
	return strings.Join(parts, "")
}

func (r Record) appendSegments(dst []segment, l Location) ([]segment, error) {
	first := len(dst)
	var err error
	switch {
	case l.Accession != "":
		return nil, unresolvedError(l, "the bases are in another record")
	case l.Complement && r.locus().Unit == AminoAcids:
		return nil, unresolvedError(l, "a protein has no opposite strand")
	case l.Kind == Join && len(l.Parts) > 0:
		for _, part := range l.Parts {
			if dst, err = r.appendSegments(dst, part); err != nil {
				return nil, err
			}
		}
	case l.Kind == Span:
		if dst, err = r.appendSpan(dst, l); err != nil {
			return nil, err
		}
	default:
		return nil, unresolvedError(l, "only a span and a join of spans state the bases")
	}
	if l.Complement {
		slices.Reverse(dst[first:])
		for i := first; i < len(dst); i++ {
			dst[i].reverse = !dst[i].reverse
		}
	}
	return dst, nil
}

func (r Record) appendSpan(dst []segment, l Location) ([]segment, error) {
	length := 0
	if r.Sequence != nil {
		length = len(r.Sequence.String())
	}
	switch {
	case l.Start == l.End:
		return nil, unresolvedError(l, "the span has no bases")
	case l.Start < 0 || l.Start >= length || l.End < 1 || l.End > length:
		return nil, unresolvedError(l, fmt.Sprintf("the sequence has %d bases", length))
	case l.Start < l.End:
		return append(dst, segment{start: l.Start, end: l.End, startMark: l.StartMark, endMark: l.EndMark}), nil
	case r.locus().Topology == Linear:
		return nil, unresolvedError(l, "the span crosses the origin of a linear molecule")
	default:
		return append(dst, segment{start: l.Start, end: length, startMark: l.StartMark}, segment{end: l.End, endMark: l.EndMark}), nil
	}
}

func unresolvedError(l Location, reason string) error {
	return fmt.Errorf("%w: %s: %s", ErrUnresolvedLocation, l, reason)
}
