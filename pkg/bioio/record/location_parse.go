package record

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalidLocation is the cause of each error of ParseLocation.
var ErrInvalidLocation = errors.New("invalid location")

// maxLocationDepth limits the operators inside operators. Without a limit, a
// small file can use all memory of the stack.
const maxLocationDepth = 100

// ParseLocation reads a location in the form of the GenBank feature table, for
// example complement(join(<1..5,8..9)). It ignores ASCII whitespace.
//
// A location of a circular record can have a span such as 90..10. ParseLocation
// does not know the topology and accepts it. GenbankReader does not accept it in
// a linear record.
func ParseLocation(text string) (Location, error) {
	compact := strings.Join(strings.Fields(text), "")
	location, err := parseLocation(compact, 0)
	if err != nil {
		return Location{}, fmt.Errorf("%w %q: %w", ErrInvalidLocation, compact, err)
	}
	return location, nil
}

func parseLocation(text string, depth int) (Location, error) {
	if depth > maxLocationDepth {
		return Location{}, fmt.Errorf("more than %d operators inside operators", maxLocationDepth)
	}
	name, arguments, hasArguments := cutOperator(text)
	switch {
	case hasArguments && name == "complement":
		location, err := parseLocation(arguments, depth+1)
		if err == nil && location.Complement {
			err = errors.New("complement in complement")
		}
		location.Complement = true
		return location, err
	case hasArguments && name == "join":
		parts, err := parseParts(arguments, depth)
		return Location{Kind: Join, Parts: parts}, err
	case hasArguments && name == "order":
		parts, err := parseParts(arguments, depth)
		return Location{Kind: Order, Parts: parts}, err
	default:
		return parsePosition(text)
	}
}

// cutOperator divides a text such as join(1..2,4..5) into the name of the
// operator and the arguments. ok is false if the text has another form.
func cutOperator(text string) (name, arguments string, ok bool) {
	name, arguments, ok = strings.Cut(text, "(")
	if !ok || !strings.HasSuffix(arguments, ")") {
		return "", "", false
	}
	return name, arguments[:len(arguments)-1], true
}

// parseParts reads the locations between the commas that are not in parentheses.
func parseParts(arguments string, depth int) ([]Location, error) {
	var parts []Location
	first, level := 0, 0
	for i := 0; i <= len(arguments); i++ {
		switch {
		case i == len(arguments), arguments[i] == ',' && level == 0:
			part, err := parseLocation(arguments[first:i], depth+1)
			if err != nil {
				return nil, err
			}
			parts = append(parts, part)
			first = i + 1
		case arguments[i] == '(':
			level++
		case arguments[i] == ')':
			level--
		}
	}
	return parts, nil
}

// parsePosition reads a location without an operator, also in another record.
func parsePosition(text string) (Location, error) {
	accession, position, remote := strings.Cut(text, ":")
	if !remote {
		accession, position = "", text
	} else if !isAccession(accession) {
		return Location{}, fmt.Errorf("%q is not an accession number", accession)
	}
	location, err := parseBases(position)
	if err != nil && isOldForm(position) {
		location, err = Location{Kind: Text, Text: position}, nil
	}
	location.Accession = accession
	return location, err
}

// parseBases reads one base, a span, or a site.
func parseBases(text string) (Location, error) {
	if low, high, ok := strings.Cut(text, "^"); ok {
		return parseSite(low, high)
	}
	first, last, isSpan := strings.Cut(text, "..")
	start, startMark, err := parseBase(first)
	end, endMark := start, startMark
	if err == nil && isSpan {
		end, endMark, err = parseBase(last)
	}
	if err != nil {
		return Location{}, err
	}
	return Location{Start: start - 1, End: end, StartMark: startMark, EndMark: endMark}, nil
}

// parseSite reads the numbers of two adjacent bases. The second base is 1 for the
// site between the last and the first base of a circular record.
func parseSite(low, high string) (Location, error) {
	start, startMark, err := parseBase(low)
	if err != nil {
		return Location{}, err
	}
	end, endMark, err := parseBase(high)
	if err != nil {
		return Location{}, err
	}
	if startMark != Exact || endMark != Exact || end != start+1 && end != 1 {
		return Location{}, errors.New("the bases of a site are not adjacent")
	}
	return Location{Kind: Site, Start: start, End: end - 1}, nil
}

// parseBase reads the number of a base with an optional mark.
func parseBase(text string) (int, Mark, error) {
	digits, mark := text, Exact
	switch {
	case strings.HasPrefix(text, "<"):
		digits, mark = text[1:], Before
	case strings.HasPrefix(text, ">"):
		digits, mark = text[1:], After
	}
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return 0, Exact, fmt.Errorf("%q is not the number of a base", text)
	}
	number, err := strconv.Atoi(digits)
	if err != nil || number == 0 {
		return 0, Exact, fmt.Errorf("the base number %s is out of range", digits)
	}
	return number, mark, nil
}

func isAccession(text string) bool {
	if text == "" {
		return false
	}
	for _, c := range text {
		letter := 'a' <= c|0x20 && c|0x20 <= 'z'
		if !letter && (c < '0' || c > '9') && !strings.ContainsRune("._-|", c) {
			return false
		}
	}
	return true
}

// isOldForm reports whether text has a form of old records or of protein records:
// a base between two bases, such as (102.110) or 102.110, one-of(...), or bond(...).
func isOldForm(text string) bool {
	numbers := strings.NewReplacer("one-of(", "(", "bond(", "(").Replace(text)
	hasOldPart := numbers != text || strings.Contains(strings.ReplaceAll(text, "..", ""), ".")
	level := 0
	for _, c := range numbers {
		switch c {
		case '(':
			level++
		case ')':
			level--
		}
		if level < 0 {
			return false
		}
	}
	return hasOldPart && level == 0 && !strings.Contains(text, "...") && strings.ContainsAny(numbers, "123456789") && strings.Trim(numbers, "0123456789.,^<>()") == ""
}
