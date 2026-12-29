package bioio

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// genbankFields holds the function that stores each known field of a record.
// FEATURES and ORIGIN have their own lines, so the parser does not call theirs.
var genbankFields = map[string]func(*record.Metadata, genbankField) error{
	"DEFINITION": func(m *record.Metadata, f genbankField) error { m.Description = f.words(); return nil },
	"ACCESSION":  storeAccession,
	"VERSION":    storeVersion,
	"DBLINK":     storeDBLink,
	"KEYWORDS": func(m *record.Metadata, f genbankField) error {
		m.Keywords = parseGenbankKeywords(f.words())
		return nil
	},
	"SOURCE":    func(m *record.Metadata, f genbankField) error { m.Source = f.words(); return nil },
	"ORGANISM":  storeOrganism,
	"REFERENCE": storeReferenceStart,
	"COMMENT":   func(m *record.Metadata, f genbankField) error { m.Comments = append(m.Comments, f.block()); return nil },
	"CONTIG": func(m *record.Metadata, f genbankField) error {
		m.Contig = strings.ReplaceAll(f.words(), " ", "")
		return nil
	},
	"FEATURES": func(*record.Metadata, genbankField) error { return nil },
	"ORIGIN":   func(*record.Metadata, genbankField) error { return nil },
}

// referenceFields holds the function that stores each known field of a reference.
var referenceFields = map[string]func(*record.Reference, string){
	"AUTHORS": func(r *record.Reference, text string) { r.Authors = parseGenbankAuthors(text) },
	"CONSRTM": func(r *record.Reference, text string) { r.Consortium = text },
	"TITLE":   func(r *record.Reference, text string) { r.Title = text },
	"JOURNAL": func(r *record.Reference, text string) { r.Journal = text },
	"MEDLINE": func(r *record.Reference, text string) { r.Medline = text },
	"PUBMED":  func(r *record.Reference, text string) { r.PubMed = text },
	"REMARK":  func(r *record.Reference, text string) { r.Remark = text },
}

// words returns the text of all lines with one space between the words.
func (f genbankField) words() string {
	return joinWords(f.lines)
}

func joinWords(lines []fieldLine) string {
	var words []string
	for _, line := range lines {
		words = append(words, strings.Fields(line.text)...)
	}
	return strings.Join(words, " ")
}

// block returns the text with the line breaks of the source, without blank lines
// at its ends.
func (f genbankField) block() string {
	texts := make([]string, len(f.lines))
	for i, line := range f.lines {
		texts[i] = line.text
	}
	return strings.Trim(strings.Join(texts, "\n"), "\n")
}

// storeAccession reads "U1 U2 U3 REGION: 5..8". The first number is the primary
// one. The placeholder "." gives no number.
func storeAccession(m *record.Metadata, f genbankField) error {
	numbers, region, _ := strings.Cut(f.words(), "REGION:")
	m.Region = strings.ReplaceAll(region, " ", "")
	words := strings.Fields(numbers)
	if len(words) == 0 || words[0] == "." {
		return nil
	}
	m.Accession = words[0]
	if len(words) > 1 {
		m.SecondaryAccessions = words[1:]
	}
	return nil
}

// storeVersion reads "U1.7  GI:123". The number after the first period is the
// version. A field without a number, or with the placeholder ".", gives 0.
func storeVersion(m *record.Metadata, f genbankField) error {
	words := strings.Fields(f.words())
	if len(words) == 0 {
		return nil
	}
	if parts := strings.Split(words[0], "."); len(parts) > 1 && words[0] != "." {
		version, err := strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidVersion, err)
		}
		m.Version = version
	}
	words = words[1:]
	if len(words) > 0 && strings.HasPrefix(words[0], "GI:") {
		m.GI = words[0][len("GI:"):]
		words = words[1:]
	}
	if len(words) > 0 {
		m.Other = append(m.Other, record.Field{Keyword: "VERSION", Text: strings.Join(words, " ")})
	}
	return nil
}

// storeDBLink makes one item for each line with a colon. Other lines continue the
// item before them.
func storeDBLink(m *record.Metadata, f genbankField) error {
	first := 0
	for i := range f.lines {
		isEnd := i+1 == len(f.lines) || strings.Contains(f.lines[i+1].text, ":")
		if !isEnd {
			continue
		}
		if text := joinWords(f.lines[first : i+1]); text != "" {
			m.DBLinks = append(m.DBLinks, text)
		}
		first = i + 1
	}
	return nil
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

// genbankWidth is the maximum length of a line in a GenBank file.
const genbankWidth = 79

// storeOrganism divides the lines into the name and the taxonomy. NCBI gives no
// certain rule for a name with more than one line. A line continues the name if it
// has no semicolon, if another line follows, and if its first word did not fit in
// the line before it.
func storeOrganism(m *record.Metadata, f genbankField) error {
	lines := f.lines
	for len(lines) > 0 && lines[len(lines)-1].text == "" {
		lines = lines[:len(lines)-1]
	}
	names := 1
	for ; names < len(lines)-1; names++ {
		word, _ := cutWord(lines[names].text)
		if strings.Contains(lines[names].text, ";") || lines[names-1].width+1+len(word) <= genbankWidth {
			break
		}
	}
	names = min(names, len(lines))
	m.Organism, m.Taxonomy = joinWords(lines[:names]), joinWords(lines[names:])
	return nil
}

// storeReferenceStart reads "1  (bases 1 to 649)". A text without a number stays
// complete in Range.
func storeReferenceStart(m *record.Metadata, f genbankField) error {
	text := f.words()
	word, rest := cutWord(text)
	number, err := strconv.Atoi(word)
	if err != nil {
		number, rest = 0, text
	}
	if strings.HasPrefix(rest, "(") && strings.HasSuffix(rest, ")") {
		rest = rest[1 : len(rest)-1]
	}
	m.References = append(m.References, record.Reference{Number: number, Range: rest})
	return nil
}

// parseGenbankAuthors divides "Torpey,L.E., Gibbs,P.E. and Lawrence,C.W." into
// names. A name has no space after its comma.
func parseGenbankAuthors(text string) []string {
	if text == "" {
		return nil
	}
	authors := strings.Split(text, ", ")
	last := len(authors) - 1
	if i := strings.LastIndex(authors[last], " and "); i >= 0 {
		authors = append(authors[:last], authors[last][:i], authors[last][i+len(" and "):])
	}
	return authors
}

// parseLocus reads the words after the name. NCBI advises to use words and not
// columns, because long names and lengths move the columns. It ignores a word
// that has no known form.
func parseLocus(words []string) record.Locus {
	var locus record.Locus
	for i, word := range words {
		unit := record.Unit(word)
		if i == 0 || unit != record.BasePairs && unit != record.AminoAcids {
			continue
		}
		if length, err := strconv.Atoi(words[i-1]); err == nil {
			locus.Length, locus.Unit = length, unit
			words = words[i+1:]
			break
		}
	}
	for _, word := range words {
		strands, molecule, hasStrands := strings.Cut(word, "-")
		switch topology := record.Topology(word); {
		case topology == record.Linear || topology == record.Circular:
			locus.Topology = topology
		case hasStrands && isMolecule(molecule):
			locus.Strands, locus.Molecule = record.Strands(strands), molecule
		case isMolecule(word):
			locus.Molecule = word
		case isGenbankDate(word):
			locus.Date = word
		case len(word) == 3 && strings.Trim(word, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") == "":
			locus.Division = word
		}
	}
	return locus
}

// isMolecule reports whether a word is a type of nucleic acid, such as DNA or mRNA.
// The division UNA has the same end.
func isMolecule(word string) bool {
	return strings.HasSuffix(word, "NA") && word != "UNA"
}

// isGenbankDate reports whether a word has the form 22-SEP-2009.
func isGenbankDate(word string) bool {
	parts := strings.Split(word, "-")
	return len(parts) == 3 && len(parts[0]) == 2 && len(parts[1]) == 3 && len(parts[2]) == 4 &&
		strings.Trim(parts[0]+parts[2], "0123456789") == "" && strings.Trim(parts[1], "ABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
}
