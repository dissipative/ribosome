package bioio

import (
	"fmt"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// qualifierIndent is the number of columns before a location or a qualifier.
const qualifierIndent = 21

// featureTable reads the lines of FEATURES.
type featureTable struct {
	linear   bool // the record is a linear molecule
	features []record.Feature
	state    featureState
	line     int             // the number of the first line of the location or the qualifier
	text     strings.Builder // the text of the location or the qualifier
	quotes   int             // the number of quotation marks in text
	level    int             // the number of open parentheses in text
}

// featureState tells what the last line belongs to.
type featureState int

const (
	noFeature featureState = iota
	inLocation
	inQualifier
)

func featureError(line int, format string, arguments ...any) *GenbankError {
	return &GenbankError{Line: line, Err: fmt.Errorf("%w: %w", ErrInvalidFeature, fmt.Errorf(format, arguments...))}
}

// addLine reads a line with blank first columns. text has no whitespace at its end.
func (t *featureTable) addLine(number int, text string, indent int) *GenbankError {
	body := text[indent:]
	switch {
	case t.isQuoteOpen():
		t.append(text[min(indent, qualifierIndent):], t.separator())
	case indent < qualifierIndent:
		return t.startFeature(number, body)
	case t.isIncomplete(), t.isHalfQuote(body):
		t.append(body, "")
	case body[0] == '/':
		return t.startQualifier(number, body)
	case isMisplacedFeature(body):
		return t.startFeature(number, body)
	default:
		return featureError(number, "unexpected text %q", body)
	}
	return nil
}

func (t *featureTable) isQuoteOpen() bool {
	return t.state == inQualifier && t.quotes%2 == 1
}

// isIncomplete reports whether the location or the value without quotation marks
// continues on the next line.
func (t *featureTable) isIncomplete() bool {
	if t.state == inLocation {
		text := t.text.String()
		return t.level > 0 || text == "" || strings.HasSuffix(text, ",") || strings.HasSuffix(text, ".")
	}
	return t.state == inQualifier && t.quotes == 0 && t.level > 0
}

// isHalfQuote reports whether a line starts with the second mark of a pair of
// quotation marks. The first mark is then at the end of the line before it.
func (t *featureTable) isHalfQuote(body string) bool {
	return t.state == inQualifier && t.quotes > 0 && body[0] == '"'
}

// isMisplacedFeature reports whether a text in the column of the qualifiers is a
// feature, for example "gap             306..325". Some programs write this form.
func isMisplacedFeature(body string) bool {
	key, location, ok := strings.Cut(body, "  ")
	if !ok || strings.ContainsAny(key, " \t") {
		return false
	}
	_, err := record.ParseLocation(location)
	return err == nil
}

// translationStart is the start of a protein, which has no spaces.
const translationStart = "/translation="

// separator returns the text for a line break in a quoted value.
func (t *featureTable) separator() string {
	if strings.HasPrefix(t.text.String(), translationStart) {
		return ""
	}
	return " "
}

func (t *featureTable) append(text, separator string) {
	t.text.WriteString(separator)
	t.text.WriteString(text)
	t.quotes += strings.Count(text, `"`)
	t.level += strings.Count(text, "(") - strings.Count(text, ")")
}

func (t *featureTable) start(state featureState, number int, text string) {
	t.state, t.line, t.quotes, t.level = state, number, 0, 0
	t.text.Reset()
	t.append(text, "")
}

func (t *featureTable) startFeature(number int, body string) *GenbankError {
	if err := t.endPart(); err != nil {
		return err
	}
	key, location := cutWord(body)
	t.features = append(t.features, record.Feature{Key: key})
	t.start(inLocation, number, location)
	return nil
}

func (t *featureTable) startQualifier(number int, body string) *GenbankError {
	if t.state == noFeature {
		return featureError(number, "qualifier %q before the first feature", body)
	}
	if err := t.endPart(); err != nil {
		return err
	}
	t.start(inQualifier, number, body)
	return nil
}

// endPart stores the last location or qualifier in the last feature.
func (t *featureTable) endPart() *GenbankError {
	if t.state == noFeature {
		return nil
	}
	feature := &t.features[len(t.features)-1]
	if t.state == inLocation {
		location, err := record.ParseLocation(t.text.String())
		if err != nil {
			return featureError(t.line, "%s: %w", feature.Key, err)
		}
		if t.linear && crossesOrigin(location) {
			return featureError(t.line, "%s: %s crosses the origin of a linear molecule", feature.Key, location)
		}
		feature.Location = location
		return nil
	}
	qualifier, err := parseQualifier(t.text.String())
	if err != nil {
		return featureError(t.line, "%w", err)
	}
	feature.Qualifiers = append(feature.Qualifiers, qualifier)
	return nil
}

// end returns all features after the last line of the table.
func (t *featureTable) end() ([]record.Feature, *GenbankError) {
	if err := t.endPart(); err != nil {
		return nil, err
	}
	features := t.features
	*t = featureTable{linear: t.linear}
	return features, nil
}

// crossesOrigin reports whether a span or a site of the same record goes from the
// last base to the first base.
func crossesOrigin(l record.Location) bool {
	for _, part := range l.Parts {
		if crossesOrigin(part) {
			return true
		}
	}
	return (l.Kind == record.Span || l.Kind == record.Site) && l.Accession == "" && l.Start > l.End
}

// parseQualifier reads /name, /name=value, or /name="value".
func parseQualifier(text string) (record.Qualifier, error) {
	name, value, hasValue := strings.Cut(text[1:], "=")
	if name == "" || strings.ContainsAny(name, " \t\"") {
		return record.Qualifier{}, fmt.Errorf("%q has no valid name", text)
	}
	switch {
	case !hasValue:
		return record.Qualifier{Name: name, Form: record.NoValue}, nil
	case !strings.HasPrefix(value, `"`):
		return record.Qualifier{Name: name, Value: value, Form: record.Unquoted}, nil
	case strings.Count(value, `"`)%2 == 1:
		return record.Qualifier{}, fmt.Errorf("/%s has no closing quotation mark", name)
	case !strings.HasSuffix(value, `"`):
		return record.Qualifier{}, fmt.Errorf("/%s has text after the closing quotation mark", name)
	}
	return record.Qualifier{Name: name, Value: strings.ReplaceAll(value[1:len(value)-1], `""`, `"`)}, nil
}
