package bioio

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// Columns of a GenBank file before the text.
const (
	fieldIndent   = 12
	featureIndent = 5
)

// genbankText builds the lines of a record before its sequence.
type genbankText struct{ strings.Builder }

// genbankHead returns the text of a record from LOCUS to ORIGIN. It omits empty
// fields, except ACCESSION and KEYWORDS. It does not check the values.
// The metadata must not be nil.
func genbankHead(r record.Record) string {
	t, m := &genbankText{}, r.Metadata
	t.WriteString(locusLine(r.ID, m.Locus) + "\n")
	other := m.Other
	if len(other) > 0 && other[0].Keyword == "" {
		// Text without a keyword is possible only after LOCUS.
		t.addBlock("", other[0].Text)
		other = other[1:]
	}
	t.addWords("DEFINITION", m.Description)
	t.addWords("ACCESSION", accessionText(m))
	t.addWords("VERSION", versionText(r))
	t.addDBLinks(m.DBLinks)
	for _, f := range other {
		if f.Keyword == "VERSION" { // more words in that field
			t.addWords("VERSION", ". GI:"+m.GI+" "+f.Text)
			continue
		}
		t.addBlock(f.Keyword, f.Text)
	}
	t.addWords("KEYWORDS", strings.Join(m.Keywords, "; ")+".")
	t.addWords("SOURCE", m.Source)
	t.addOrganism(m.Organism, m.Taxonomy)
	for _, reference := range m.References {
		t.addReference(reference)
	}
	for _, comment := range m.Comments {
		t.addBlock("COMMENT", comment)
	}
	t.addFeatures(m.Features)
	if m.Contig != "" {
		t.add("CONTIG", fieldIndent, wrap(m.Contig, genbankWidth-fieldIndent, atCommas(m.Contig)))
	}
	if m.Origin != "" || r.Sequence.String() != "" {
		t.add("ORIGIN", fieldIndent, []string{m.Origin})
	}
	return t.String()
}

// add writes lines after the given number of columns. head is in these columns of
// the first line, and at least one space follows it.
func (t *genbankText) add(head string, indent int, lines []string) {
	for i, line := range lines {
		if i > 0 {
			head = ""
		}
		t.WriteString(head)
		t.WriteString(strings.Repeat(" ", max(indent-len(head), 1)))
		t.WriteString(line)
		t.WriteByte('\n')
	}
}

// addWords writes a field that has no line breaks of its own.
func (t *genbankText) addWords(head, text string) {
	if text != "" {
		t.add(head, fieldIndent, wrap(text, genbankWidth-fieldIndent, atSpaces(text)))
	}
}

// addBlock writes a field with the line breaks of its text. The reader ignores
// whitespace after a keyword, so a text with an indent starts on the next line. For
// the reader, BASE COUNT is one keyword, so the text COUNT of BASE also starts there.
func (t *genbankText) addBlock(head, text string) {
	lines := strings.Split(text, "\n")
	if head != "" && startsWithSpace(text) || strings.TrimSpace(head) == "BASE" {
		lines = append([]string{""}, lines...)
	}
	t.add(head, fieldIndent, lines)
}

// locusLine returns the line LOCUS. A long name or number uses the spaces between
// them first, so that the other columns do not move.
func locusLine(id string, l record.Locus) string {
	length, molecule := "", "   "+l.Molecule
	if l.Unit != "" {
		length = strconv.Itoa(l.Length)
	}
	if l.Strands != "" {
		molecule = string(l.Strands) + "-" + l.Molecule
	}
	gap := strings.Repeat(" ", max(28-len(id)-len(length), 1))
	line := fmt.Sprintf("LOCUS       %s%s%s %-2s %-9s  %-8s %-3s %s", id, gap, length, l.Unit, molecule, l.Topology, l.Division, l.Date)
	return strings.TrimRight(line, " ")
}

func accessionText(m *record.Metadata) string {
	words := []string{m.Accession}
	if m.Accession == "" {
		words[0] = "."
	}
	words = append(words, m.SecondaryAccessions...)
	if m.Region != "" {
		words = append(words, "REGION: "+m.Region)
	}
	return strings.Join(words, " ")
}

// versionText returns a text such as "U49845.1  GI:1293613", or "" without a
// version and a GI number. The reader takes the number after the first period, so
// the name before it has no period.
func versionText(r record.Record) string {
	m := r.Metadata
	name := m.Accession
	if name == "" {
		name = r.ID
	}
	name, _, _ = strings.Cut(name, ".")
	if m.Version != 0 {
		name += "." + strconv.Itoa(m.Version)
	}
	switch {
	case m.GI != "" && name == "":
		return ".  GI:" + m.GI
	case m.GI != "":
		return name + "  GI:" + m.GI
	case m.Version != 0:
		return name
	default:
		return ""
	}
}

// addDBLinks writes each item on its own lines. A line with a colon starts a new
// item, so an item has no line break before its last colon.
func (t *genbankText) addDBLinks(items []string) {
	for i, item := range items {
		head := ""
		if i == 0 || !strings.Contains(item, ":") {
			head = "DBLINK"
		}
		colon, next := strings.LastIndex(item, ":"), atSpaces(item)
		t.add(head, fieldIndent, wrap(item, genbankWidth-fieldIndent, func(i int) int {
			if i < colon {
				return 0
			}
			return next(i)
		}))
	}
}

// addOrganism writes the name and the taxonomy. The reader has no certain rule for
// a name with more than one line. If it does not find the end of the name, each of
// the two texts gets one line, which is always clear.
func (t *genbankText) addOrganism(name, taxonomy string) {
	if name == "" && taxonomy == "" {
		return
	}
	const width = genbankWidth - fieldIndent
	lines := wrap(name, width, atSpaces(name))
	if taxonomy != "" {
		lines = append(lines, wrap(taxonomy, width, atSpaces(taxonomy))...)
	}
	var field genbankField
	for _, line := range lines {
		field.lines = append(field.lines, fieldLine{line, fieldIndent + len(line)})
	}
	var again record.Metadata
	if storeOrganism(&again, field); again.Organism != name || again.Taxonomy != taxonomy {
		lines = []string{name, taxonomy}
		if taxonomy == "" {
			lines = lines[:1] // A blank line has no meaning for the reader.
		}
	}
	t.add("  ORGANISM", fieldIndent, lines)
}

func (t *genbankText) addReference(r record.Reference) {
	text := "(" + r.Range + ")"
	switch {
	case r.Number != 0 && r.Range == "":
		text = strconv.Itoa(r.Number)
	case r.Number != 0:
		text = fmt.Sprintf("%-2d %s", r.Number, text)
	}
	next := atSpaces(text)
	t.add("REFERENCE", fieldIndent, wrap(text, genbankWidth-fieldIndent, func(i int) int {
		start := next(i)
		if start == 0 {
			return 0
		}
		// The reader accepts a keyword such as CONSRTM at the start of the next line.
		if word, _ := cutWord(text[start:]); referenceFields[word] != nil {
			return 0
		}
		return start
	}))
	t.addWords("  AUTHORS", authorsText(r.Authors))
	t.addWords("  CONSRTM", r.Consortium)
	t.addWords("  TITLE", r.Title)
	t.addWords("  JOURNAL", r.Journal)
	t.addWords("  MEDLINE", r.Medline)
	t.addWords("   PUBMED", r.PubMed)
	t.addWords("  REMARK", r.Remark)
	for _, f := range r.Other {
		t.addBlock("  "+f.Keyword, f.Text)
	}
}

// authorsText returns the names in the form "Roemer,T., Madden,K. and Snyder,M.".
func authorsText(names []string) string {
	last := len(names) - 1
	if last < 1 {
		return strings.Join(names, "")
	}
	text := strings.Join(names[:last], ", ") + " and " + names[last]
	// An empty name, or a space at the end of a name, needs the other separator.
	if words := strings.Join(strings.Fields(text), " "); !slices.Equal(parseGenbankAuthors(words), names) {
		return strings.Join(names, ", ")
	}
	return text
}
