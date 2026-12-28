package bioio

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// readGenbank reads all records of a GenBank flat file. It reads the fields
// LOCUS, DEFINITION, ACCESSION, VERSION, KEYWORDS, SOURCE, ORGANISM, and
// ORIGIN, and it ignores all others.
// An error returns no records. The text of an error for malformed input gives
// the line number and the record ID.
func readGenbank(reader io.Reader) ([]record.Record, error) {
	input := bufio.NewReader(reader)
	var parser genbankParser
	for number := 0; ; {
		line, err := input.ReadString('\n') // has no limit for the line length
		if err != nil && err != io.EOF {
			return nil, err
		}

		var malformed error
		if line != "" {
			number++
			malformed = parser.parseLine(line)
		}
		if err == io.EOF && malformed == nil {
			malformed = parser.finish()
		}
		if malformed != nil {
			if parser.current != nil {
				malformed = fmt.Errorf("record %q: %w", parser.current.ID, malformed)
			}
			return nil, fmt.Errorf("genbank: line %d: %w", number, malformed)
		}
		if err == io.EOF {
			return parser.records, nil
		}
	}
}

// genbankParser holds the state between two lines of a GenBank file.
type genbankParser struct {
	records []record.Record
	hasText bool // the input has a line that is not blank

	current    *record.Record  // the record between LOCUS and "//", or nil
	inSequence bool            // the line is after ORIGIN
	sequence   strings.Builder // the symbols after ORIGIN

	field     string   // the keyword of the field that continuation lines extend, or ""
	fieldText []string // the words of field
}

func (p *genbankParser) parseLine(line string) error {
	words := strings.Fields(line)
	if len(words) == 0 {
		return nil
	}
	p.hasText = true
	if strings.HasPrefix(line, "//") {
		return p.endRecord()
	}

	// The first ten columns of a continuation line are blank. A keyword in the
	// text of such a line is not the start of a field.
	indent := strings.Index(line, words[0])
	keyword := words[0]
	if indent >= 10 {
		keyword = ""
	}

	if keyword == "LOCUS" {
		if p.current != nil {
			return errors.New(`LOCUS before the end line "//"`)
		}
		if len(words) == 1 {
			return errors.New("LOCUS without a name")
		}
		p.current = &record.Record{ID: words[1]}
		return nil
	}
	if p.inSequence {
		return p.appendSequence(line)
	}
	switch keyword {
	case "DEFINITION", "ACCESSION", "VERSION", "KEYWORDS", "SOURCE", "ORGANISM", "ORIGIN":
		if p.current == nil {
			return fmt.Errorf("%s outside a record", keyword)
		}
		return p.startField(keyword, words[1:])
	}

	if indent == 0 {
		p.endField() // an unsupported field
	} else if p.field != "" {
		p.fieldText = append(p.fieldText, words...)
	}
	return nil
}

func (p *genbankParser) startField(keyword string, words []string) (err error) {
	p.endField()
	switch keyword {
	case "VERSION":
		p.current.Version, err = parseGenbankVersion(words)
	case "ORIGIN":
		p.inSequence = true
	case "ORGANISM":
		p.current.Organism = strings.Join(words, " ")
		p.field = keyword // the lines after the name hold the taxonomy
	default:
		p.field = keyword
		p.fieldText = append(p.fieldText, words...)
	}
	return err
}

// endField stores the text of a field after its last line.
func (p *genbankParser) endField() {
	text := strings.Join(p.fieldText, " ")
	switch p.field {
	case "DEFINITION":
		p.current.Description = text
	case "ACCESSION":
		p.current.Accession = parseGenbankAccession(p.fieldText)
	case "KEYWORDS":
		p.current.Keywords = parseGenbankKeywords(text)
	case "SOURCE":
		p.current.Source = text
	case "ORGANISM":
		p.current.Taxonomy = text
	}
	p.field, p.fieldText = "", p.fieldText[:0]
}

// parseGenbankAccession returns the first accession number, which is the
// primary one. The result is "" for an empty field or the placeholder ".".
func parseGenbankAccession(words []string) string {
	if len(words) == 0 || words[0] == "." {
		return ""
	}
	return words[0]
}

// parseGenbankKeywords returns the keywords of a field such as "ND1; RefSeq.".
// Semicolons separate the keywords, and one period ends the field. The result
// is nil for a field without keywords.
func parseGenbankKeywords(text string) []string {
	var keywords []string
	for _, keyword := range strings.Split(strings.TrimSuffix(text, "."), ";") {
		if keyword = strings.TrimSpace(keyword); keyword != "" {
			keywords = append(keywords, keyword)
		}
	}
	return keywords
}

// parseGenbankVersion returns the number in the first word, for example 7 for
// "AB1.7". The result is 0 for a field without a number or with the
// placeholder ".".
func parseGenbankVersion(words []string) (int, error) {
	if len(words) == 0 || words[0] == "." {
		return 0, nil
	}
	parts := strings.Split(words[0], ".")
	if len(parts) == 1 {
		return 0, nil
	}
	version, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("invalid version number: %w", err)
	}
	return version, nil
}

// appendSequence appends the symbols of a line after ORIGIN. It ignores
// whitespace and position numbers.
func (p *genbankParser) appendSequence(line string) error {
	for i := 0; i < len(line); i++ {
		b := line[i]
		switch lower := b | 0x20; {
		case isNumbering(b):
		case 'a' <= lower && lower <= 'z', b == '-', b == '*':
			p.sequence.WriteByte(b)
		default:
			symbol, _ := utf8.DecodeRuneInString(line[i:])
			return fmt.Errorf("invalid symbol in the sequence: %+q", symbol)
		}
	}
	return nil
}

// endRecord completes the current record at the line "//". The field before
// ORIGIN is complete, because ORIGIN ended it.
func (p *genbankParser) endRecord() error {
	if p.current == nil {
		return nil
	}
	if p.sequence.Len() == 0 {
		return errors.New("no sequence")
	}
	p.current.Sequence = record.NewSequence(p.sequence.String())
	p.records = append(p.records, *p.current)
	p.current, p.inSequence = nil, false
	p.sequence.Reset()
	return nil
}

// finish checks the state at the end of the input.
func (p *genbankParser) finish() error {
	if p.current != nil {
		return errors.New(`no end line "//"`)
	}
	if p.hasText && len(p.records) == 0 {
		return errors.New("no LOCUS line in the input")
	}
	return nil
}

func writeGenbank(writer io.Writer, sequences []record.Record) error {
	for _, seq := range sequences {
		_, err := fmt.Fprintf(writer, "LOCUS       %s\n", seq.ID)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(writer, "DEFINITION  %s\n", seq.Description)
		if err != nil {
			return err
		}

		_, err = fmt.Fprint(writer, "ORIGIN\n")
		if err != nil {
			return err
		}

		for i := 0; i < len(seq.Sequence.String()); i += 60 {
			end := i + 60
			if end > len(seq.Sequence.String()) {
				end = len(seq.Sequence.String())
			}
			_, err = fmt.Fprintf(writer, "%9d %s\n", i+1, seq.Sequence.String()[i:end])
			if err != nil {
				return err
			}
		}

		_, err = fmt.Fprint(writer, "//\n")
		if err != nil {
			return err
		}
	}

	return nil
}
