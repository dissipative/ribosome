package bioio

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

func (t *genbankText) addFeatures(features []record.Feature) {
	if len(features) == 0 {
		return
	}
	t.WriteString("FEATURES             Location/Qualifiers\n")
	const width = genbankWidth - qualifierIndent
	for _, f := range features {
		location := f.Location.String()
		t.add(strings.Repeat(" ", featureIndent)+f.Key, qualifierIndent, wrap(location, width, atCommas(location)))
		for _, q := range f.Qualifiers {
			text, next := qualifierText(q)
			t.add("", qualifierIndent, wrap(text, width, next))
		}
	}
}

// qualifierText returns the text of a qualifier and the rule for its line breaks.
func qualifierText(q record.Qualifier) (string, breakRule) {
	switch q.Form {
	case record.NoValue:
		return "/" + q.Name, noBreaks
	case record.Unquoted:
		text := "/" + q.Name + "=" + q.Value
		return text, atCommas(text)
	}
	start := "/" + q.Name + "="
	text := start + `"` + strings.ReplaceAll(q.Value, `"`, `""`) + `"`
	if start == translationStart {
		return text, inProtein(text)
	}
	return text, atSpaces(text)
}

// breakRule returns the start of the next line if a line can end before the byte i
// of a text, and 0 if it cannot end there.
type breakRule func(i int) int

// wrap divides text into lines with at most width bytes. A line is longer if the
// rule permits no break in it.
func wrap(text string, width int, next breakRule) []string {
	var lines []string
	start := 0
	for len(text)-start > width {
		end := start + width
		for end > start && next(end) == 0 {
			end--
		}
		if end == start {
			for end = start + width + 1; end < len(text) && next(end) == 0; {
				end++
			}
			if end >= len(text) {
				break
			}
		}
		lines = append(lines, text[start:end])
		start = next(end)
	}
	return append(lines, text[start:])
}

func noBreaks(int) int { return 0 }

// atSpaces permits a break in place of each single space, because the reader gives
// one space for a line break and removes the whitespace at the end of a line.
func atSpaces(text string) breakRule {
	return func(i int) int {
		if text[i] != ' ' || endsWithSpace(text[:i]) || startsWithSpace(text[i+1:]) {
			return 0
		}
		return i + 1
	}
}

// atCommas permits a break after each comma in parentheses. The reader then adds
// no space, and the open parenthesis tells it that the text continues.
func atCommas(text string) breakRule {
	if strings.Contains(text, `"`) {
		return noBreaks
	}
	level := 0
	isBreak := make([]bool, len(text)+1)
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '(':
			level++
		case ')':
			level--
		case ',':
			isBreak[i+1] = level > 0 && !startsWithSpace(text[i+1:])
		}
	}
	return func(i int) int {
		if isBreak[i] {
			return i
		}
		return 0
	}
}

// inProtein permits a break at each position of a quoted protein, except after
// whitespace. The reader adds no space there.
func inProtein(text string) breakRule {
	return func(i int) int {
		if i <= len(translationStart)+1 || endsWithSpace(text[:i]) {
			return 0
		}
		return i
	}
}

func startsWithSpace(text string) bool {
	r, _ := utf8.DecodeRuneInString(text)
	return unicode.IsSpace(r)
}

func endsWithSpace(text string) bool {
	r, _ := utf8.DecodeLastRuneInString(text)
	return unicode.IsSpace(r)
}
