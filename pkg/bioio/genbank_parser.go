package bioio

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// genbankParser makes one record from its lines.
type genbankParser struct {
	hasText bool           // the parser received a line that is not blank
	current *record.Record // nil before LOCUS
	start   int            // the number of the LOCUS line

	field       genbankField // the field that the next lines can continue
	isOpen      bool         // field holds a field
	inReference bool         // subkeywords belong to the last reference
	inFeatures  bool
	features    featureTable

	inSequence bool
	sequence   strings.Builder
}

// genbankField is the text of one field.
type genbankField struct {
	keyword string // "" for text without a keyword
	number  int    // the number of its first line
	lines   []fieldLine
}

// fieldLine is one line of a field without the keyword and the indent.
type fieldLine struct {
	text  string
	width int // the length of the complete line without the whitespace at its end
}

func (p *genbankParser) addID(err *GenbankError) error {
	if p.current != nil {
		err.ID = p.current.ID
	}
	return err
}

// parseLine adds a line to the record. done is true after the end line.
func (p *genbankParser) parseLine(number int, line string) (done bool, err *GenbankError) {
	text := strings.TrimRightFunc(line, unicode.IsSpace)
	if text == "" {
		p.addBlankLine()
		return false, nil
	}
	p.hasText = true
	if strings.HasPrefix(text, "//") {
		return p.endRecord(number)
	}

	indent := len(text) - len(strings.TrimLeftFunc(text, unicode.IsSpace))
	keyword, rest := cutWord(text[indent:])
	switch {
	case keyword == "LOCUS" && indent < 10:
		return false, p.startRecord(number, text[indent:])
	case p.inSequence:
		return false, p.appendSequence(number, text)
	case p.inFeatures && indent > 0:
		return false, p.features.addLine(number, text, indent)
	}
	if p.startsField(keyword, indent) {
		return false, p.startField(number, keyword, rest, indent, len(text))
	}
	if p.current != nil {
		p.continueField(number, text, indent)
	}
	return false, nil
}

// cutWord divides a text after its first word.
func cutWord(text string) (word, rest string) {
	if end := strings.IndexFunc(text, unicode.IsSpace); end >= 0 {
		return text[:end], strings.TrimLeftFunc(text[end:], unicode.IsSpace)
	}
	return text, ""
}

func (p *genbankParser) startRecord(number int, text string) *GenbankError {
	if p.current != nil {
		if err := p.endField(); err != nil {
			return err // It is in an earlier line.
		}
		return &GenbankError{Line: number, Err: ErrUnexpectedLocus}
	}
	words := strings.Fields(text)
	if len(words) == 1 {
		return &GenbankError{Line: number, Err: ErrMissingLocusName}
	}
	metadata := &record.Metadata{Locus: parseLocus(words[2:])}
	p.current, p.start = &record.Record{ID: words[1], Metadata: metadata}, number
	p.features.linear = metadata.Locus.Topology == record.Linear
	return nil
}

// startsField reports whether a line starts a field. The first ten columns of a
// continuation line are blank, so a keyword in the text of a field is not a new
// field. Each text in the first column is a field.
func (p *genbankParser) startsField(keyword string, indent int) bool {
	if indent >= 10 {
		// Some files have CONSRTM in the text column directly after REFERENCE.
		return p.isOpen && p.field.keyword == "REFERENCE" && referenceFields[keyword] != nil
	}
	if _, known := genbankFields[keyword]; known {
		return true
	}
	if indent == 0 {
		return p.current != nil
	}
	return p.inReference && keyword == strings.ToUpper(keyword) && keyword != strings.ToLower(keyword)
}

func (p *genbankParser) startField(number int, keyword, rest string, indent, width int) *GenbankError {
	if p.current == nil {
		return &GenbankError{Line: number, Err: fmt.Errorf("%s %w", keyword, ErrOutsideRecord)}
	}
	if err := p.endField(); err != nil {
		return err
	}
	_, isKnown := genbankFields[keyword]
	_, isSubkeyword := referenceFields[keyword]
	if isKnown || indent == 0 && !isSubkeyword {
		p.inReference = keyword == "REFERENCE"
	}
	switch keyword {
	case "ORIGIN":
		p.inSequence = true
		p.current.Metadata.Origin = rest
		return nil
	case "FEATURES":
		p.inFeatures = true
		return nil
	}
	if keyword == "BASE" && strings.HasPrefix(rest, "COUNT") {
		keyword, rest = "BASE COUNT", strings.TrimLeft(rest[len("COUNT"):], " \t")
	}
	p.field = genbankField{keyword: keyword, number: number, lines: append(p.field.lines[:0], fieldLine{rest, width})}
	p.isOpen = true
	return nil
}

// continueField adds a line to the last field. The text of a field starts in
// column 13. More whitespace before the text belongs to it.
func (p *genbankParser) continueField(number int, text string, indent int) {
	if !p.isOpen {
		p.field = genbankField{number: number, lines: p.field.lines[:0]}
		p.isOpen = true
	}
	p.field.lines = append(p.field.lines, fieldLine{text[min(indent, 12):], len(text)})
}

// addBlankLine keeps a blank line, because it can be a part of a comment.
func (p *genbankParser) addBlankLine() {
	if p.isOpen {
		p.field.lines = append(p.field.lines, fieldLine{})
	}
}

// endField stores the last field in the record.
func (p *genbankParser) endField() *GenbankError {
	if p.inFeatures {
		p.inFeatures = false
		features, err := p.features.end()
		p.current.Metadata.Features = append(p.current.Metadata.Features, features...)
		return err
	}
	if !p.isOpen {
		return nil
	}
	p.isOpen = false
	metadata := p.current.Metadata
	if store := genbankFields[p.field.keyword]; store != nil {
		if err := store(metadata, p.field); err != nil {
			return &GenbankError{Line: p.field.number, Err: err}
		}
		return nil
	}
	other := record.Field{Keyword: p.field.keyword, Text: p.field.block()}
	if !p.inReference {
		metadata.Other = append(metadata.Other, other)
		return nil
	}
	reference := &metadata.References[len(metadata.References)-1]
	if store := referenceFields[p.field.keyword]; store != nil {
		store(reference, p.field.words())
	} else {
		reference.Other = append(reference.Other, other)
	}
	return nil
}

// appendSequence appends the symbols of a line after ORIGIN. It ignores
// whitespace and position numbers.
func (p *genbankParser) appendSequence(number int, line string) *GenbankError {
	for i := 0; i < len(line); i++ {
		b := line[i]
		switch lower := b | 0x20; {
		case isNumbering(b):
		case 'a' <= lower && lower <= 'z', b == '-', b == '*':
			p.sequence.WriteByte(b)
		default:
			symbol, _ := utf8.DecodeRuneInString(line[i:])
			return &GenbankError{Line: number, Err: fmt.Errorf("%w in the sequence: %+q", ErrInvalidSymbol, symbol)}
		}
	}
	return nil
}

// endRecord completes the record at the line "//". Only a record with CONTIG can
// have no sequence.
func (p *genbankParser) endRecord(number int) (done bool, err *GenbankError) {
	if p.current == nil {
		return false, nil
	}
	if err := p.endField(); err != nil {
		return false, err
	}
	if p.sequence.Len() == 0 && p.current.Metadata.Contig == "" {
		return false, &GenbankError{Line: number, Err: ErrMissingSequence}
	}
	p.current.Sequence = record.NewSequence(p.sequence.String())
	return true, nil
}
