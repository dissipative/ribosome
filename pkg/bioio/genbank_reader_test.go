package bioio

import (
	"bufio"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

const genbankData = "testdata/genbank/"

func readOneGenbank(t *testing.T, name string) record.Record {
	t.Helper()
	records, err := ReadFile(genbankData+name, Genbank)
	if err != nil || len(records) != 1 {
		t.Fatalf("%s: %d records and error %v", name, len(records), err)
	}
	return records[0]
}

// featureText gives a feature in the form of testdata/genbank/expected.py.
func featureText(f record.Feature) string {
	var b strings.Builder
	b.WriteString(f.Key + "\n")
	signs := map[record.Mark]string{record.Before: "<", record.After: ">"}
	var write func(l record.Location, complement bool)
	write = func(l record.Location, complement bool) {
		complement = complement != l.Complement
		if len(l.Parts) == 0 {
			sign := "+"
			if complement {
				sign = "-"
			}
			fmt.Fprintf(&b, "%s%d %s%d %s\n", signs[l.StartMark], l.Start, signs[l.EndMark], l.End, sign)
			return
		}
		for i := range l.Parts {
			if l.Complement { // the last part comes first in the reading order
				i = len(l.Parts) - 1 - i
			}
			write(l.Parts[i], complement)
		}
	}
	write(f.Location, false)
	names := map[string]bool{}
	for _, q := range f.Qualifiers {
		if names[q.Name] {
			continue
		}
		names[q.Name] = true
		values := f.Values(q.Name)
		for i, value := range values {
			values[i] = strings.Join(strings.Fields(value), " ")
		}
		b.WriteString(q.Name + "=" + strings.Join(values, "|") + "\n")
	}
	return b.String()
}

// TestGenbankFeaturesMatchBiopython compares all features of public records with
// the values that Biopython reads.
func TestGenbankFeaturesMatchBiopython(t *testing.T) {
	expected, err := os.Open(genbankData + "expected.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer expected.Close()
	count := 0
	for lines := bufio.NewScanner(expected); lines.Scan(); count++ {
		name, _, _ := strings.Cut(lines.Text(), " ")
		r := readOneGenbank(t, name)
		h, qualifiers := sha256.New(), 0
		for _, f := range r.Metadata.Features {
			io.WriteString(h, featureText(f))
			qualifiers += len(f.Qualifiers)
		}
		if got := fmt.Sprintf("%s %d %d %x", name, len(r.Metadata.Features), qualifiers, h.Sum(nil)); got != lines.Text() {
			t.Errorf("got  %s\nwant %s", got, lines.Text())
		}
	}
	if count != 5 {
		t.Errorf("%d records, want 5", count)
	}
}

// TestGenbankLocationsMatchSource compares the text of each location with the file.
func TestGenbankLocationsMatchSource(t *testing.T) {
	start, next := regexp.MustCompile(`^ {5}\S+ +(\S+)$`), regexp.MustCompile(`^ {21}([^/ ]\S*)$`)
	files, err := filepath.Glob(genbankData + "*.g[bp]")
	if err != nil || len(files) != 5 {
		t.Fatalf("%d files, error %v", len(files), err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		r := readOneGenbank(t, filepath.Base(file))
		var locations []string
		open := false // the next line can continue the location
		for _, line := range strings.Split(string(data), "\n") {
			if match := start.FindStringSubmatch(line); match != nil {
				locations, open = append(locations, match[1]), true
			} else if match := next.FindStringSubmatch(line); match != nil && open {
				locations[len(locations)-1] += match[1]
			} else {
				open = false
			}
		}
		if len(locations) != len(r.Metadata.Features) {
			t.Fatalf("%s: %d locations, want %d", file, len(locations), len(r.Metadata.Features))
		}
		for i, want := range locations {
			if got := r.Metadata.Features[i].Location.String(); got != want {
				t.Errorf("%s: got %s, want %s", file, got, want)
			}
		}
	}
}

func TestReadGenbankPublicRecords(t *testing.T) {
	yeast := readOneGenbank(t, "U49845.1.gb")
	if want := (record.Locus{Length: 5028, Unit: record.BasePairs, Molecule: "DNA", Topology: record.Linear, Division: "PLN", Date: "29-OCT-2018"}); yeast.Metadata.Locus != want {
		t.Errorf("yeast: got %+v, want %+v", yeast.Metadata.Locus, want)
	}
	if yeast.ID != "SCU49845" || yeast.Metadata.Accession != "U49845" || yeast.Metadata.Version != 1 || len(yeast.Sequence.String()) != 5028 || len(yeast.Metadata.References) != 2 {
		t.Errorf("yeast: %s %s %d, %d references", yeast.ID, yeast.Metadata.Accession, yeast.Metadata.Version, len(yeast.Metadata.References))
	}
	if want := (record.Reference{Number: 1, Range: "bases 1 to 5028", Authors: []string{"Roemer,T.", "Madden,K.", "Chang,J.", "Snyder,M."},
		Title: "Selection of axial growth sites in yeast requires Axl2p, a novel plasma membrane glycoprotein", Journal: "Genes Dev. 10 (7), 777-793 (1996)", PubMed: "8846915"}); !reflect.DeepEqual(yeast.Metadata.References[0], want) {
		t.Errorf("yeast: got %+v, want %+v", yeast.Metadata.References[0], want)
	}

	human := readOneGenbank(t, "NC_012920.1.gb")
	if human.Metadata.Locus.Topology != record.Circular || !reflect.DeepEqual(human.Metadata.DBLinks, []string{"BioProject: PRJNA927338"}) {
		t.Errorf("human: %+v, %q", human.Metadata.Locus, human.Metadata.DBLinks)
	}
	if got := human.Metadata.Features[1]; got.Key != "D-loop" || got.Location.String() != "complement(join(16024..16569,1..576))" {
		t.Errorf("human: got %s %s", got.Key, got.Location)
	}
	exceptions := 0
	for _, f := range human.Metadata.Features {
		if value, ok := f.Value("transl_except"); ok {
			exceptions++
			if !strings.HasPrefix(value, "(pos:") || !strings.HasSuffix(value, ",aa:TERM)") {
				t.Errorf("human: got %q", value)
			}
		}
	}
	if exceptions != 6 {
		t.Errorf("human: %d features with transl_except, want 6", exceptions)
	}

	contig := readOneGenbank(t, "KI270302.1.gb")
	if contig.Metadata.Contig != "join(ABBA01135914.1:1..2274)" || contig.Sequence == nil || contig.Sequence.String() != "" || contig.Metadata.Locus.Length != 2274 {
		t.Errorf("contig: %q, %v, %+v", contig.Metadata.Contig, contig.Sequence, contig.Metadata.Locus)
	}

	protein := readOneGenbank(t, "NP_000509.1.gp")
	if protein.Metadata.Locus.Unit != record.AminoAcids || protein.Metadata.Locus.Length != 147 || !strings.HasPrefix(protein.Sequence.String(), "MVHLTPEEK") || len(protein.Metadata.References) != 10 {
		t.Errorf("protein: %+v, %d references", protein.Metadata.Locus, len(protein.Metadata.References))
	}
	if want := []record.Field{{Keyword: "DBSOURCE", Text: "REFSEQ: accession NM_000518.5"}}; !reflect.DeepEqual(protein.Metadata.Other, want) {
		t.Errorf("protein: got %q, want %q", protein.Metadata.Other, want)
	}
}

func TestGenbankReaderRecords(t *testing.T) {
	const one, two = "LOCUS       A\nORIGIN\n        1 ac\n//\n", "LOCUS       B\nCOMMENT     x\nORIGIN\n        1 gt\n//\n"
	reader := NewGenbankReader(iotest.OneByteReader(strings.NewReader(one + "\n" + two)))
	first, err := reader.Read()
	if err != nil {
		t.Fatal(err)
	}
	second, err := reader.Read()
	if err != nil || first.ID != "A" || first.Sequence.String() != "AC" || first.Metadata.Comments != nil || second.ID != "B" || second.Sequence.String() != "GT" {
		t.Errorf("got %+v, %+v, and error %v", first, second, err)
	}
	for range 2 {
		if r, err := reader.Read(); err != io.EOF || !reflect.DeepEqual(r, record.Record{}) {
			t.Errorf("after the last record: got %+v and error %v", r, err)
		}
	}
}

func TestGenbankReaderLine(t *testing.T) {
	const input = "text\n\n  LOCUS A\nORIGIN\n1 a\n//\n\nLOCUS B\nORIGIN\n1 a\n//\nLOCUS C\nVERSION x.y\n"
	reader := NewGenbankReader(strings.NewReader(input))
	if got := reader.Line(); got != 0 {
		t.Errorf("before the first record: got %d", got)
	}
	// An error does not change the line of the last record.
	for _, want := range []int{3, 8, 8} {
		if _, err := reader.Read(); reader.Line() != want {
			t.Errorf("got line %d and error %v, want line %d", reader.Line(), err, want)
		}
	}
}

func TestGenbankReaderErrors(t *testing.T) {
	const valid = "LOCUS       A\nORIGIN\n        1 ac\n//\n"
	for _, tc := range []struct {
		input, id string
		line      int
		cause     error
	}{
		{"text\n", "", 1, ErrMissingLocus},
		{valid + "LOCUS\n", "", 5, ErrMissingLocusName},
		{valid + "LOCUS B\nLOCUS C\n", "B", 6, ErrUnexpectedLocus},
		{valid + "LOCUS B\n", "B", 5, ErrMissingEnd},
		{valid + "COMMENT x\n" + valid, "", 5, ErrOutsideRecord},
		{valid + "LOCUS B\nVERSION B.x\nCOMMENT x\n", "B", 6, ErrInvalidVersion},
		{valid + "LOCUS B\nVERSION B.x", "B", 6, ErrInvalidVersion},
		{valid + "LOCUS B\nORIGIN\n1 a?\n//\n", "B", 7, ErrInvalidSymbol},
		{valid + "LOCUS B\n//\n", "B", 6, ErrMissingSequence},
		{valid + "LOCUS B\nFEATURES\n     CDS   x\n                     /a\nORIGIN\n1 a\n//\n", "B", 7, ErrInvalidFeature},
		{valid + "LOCUS B\nFEATURES\n     CDS   x\n//\n", "B", 7, record.ErrInvalidLocation},
		{valid + "LOCUS B\nFEATURES\n     CDS   x", "B", 7, record.ErrInvalidLocation},
	} {
		reader := NewGenbankReader(strings.NewReader(tc.input + valid))
		if strings.HasSuffix(tc.input, "x") || strings.HasPrefix(tc.input, "text") || tc.cause == ErrMissingEnd {
			reader = NewGenbankReader(strings.NewReader(tc.input))
		}
		var err error
		count := 0
		for ; err == nil; count++ {
			_, err = reader.Read()
		}
		var malformed *GenbankError
		if !errors.As(err, &malformed) || malformed.Line != tc.line || malformed.ID != tc.id || !errors.Is(err, tc.cause) {
			t.Errorf("%q: got error %v", tc.input, err)
		}
		if _, again := reader.Read(); again != err {
			t.Errorf("%q: the next call gives %v", tc.input, again)
		}
		if want := min(1, strings.Count(tc.input, valid)) + 1; count != want {
			t.Errorf("%q: %d calls, want %d", tc.input, count, want)
		}
	}
}

// repeatedText gives a text count times.
type repeatedText struct {
	text  string
	count int
	rest  string
}

func (r *repeatedText) Read(p []byte) (int, error) {
	if r.rest == "" {
		if r.count == 0 {
			return 0, io.EOF
		}
		r.count--
		r.rest = r.text
	}
	n := copy(p, r.rest)
	r.rest = r.rest[n:]
	return n, nil
}

// TestGenbankReaderMemory checks that the reader keeps no earlier record.
func TestGenbankReaderMemory(t *testing.T) {
	text := "LOCUS       A\nFEATURES             Location/Qualifiers\n     CDS             1..4\n                     /note=\"" +
		strings.Repeat("x", 50_000) + "\"\nORIGIN\n        1 " + strings.Repeat("acgt", 10_000) + "\n//\n"
	reader := NewGenbankReader(&repeatedText{text: text, count: 1_000})
	var peak uint64
	for i := 0; ; i++ {
		_, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if i%100 == 0 {
			var stats runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&stats)
			peak = max(peak, stats.HeapAlloc)
			if i == 0 {
				peak = stats.HeapAlloc + 10_000_000 // the limit
			} else if stats.HeapAlloc > peak {
				t.Fatalf("%d bytes after %d records", stats.HeapAlloc, i)
			}
		}
	}
}

// TestGenbankReaderLinearTime reads 100,000 features and one value with 100,000
// lines. A quadratic step needs minutes for them.
func TestGenbankReaderLinearTime(t *testing.T) {
	indent := strings.Repeat(" ", 21)
	for name, table := range map[string]string{
		"many features": strings.Repeat("     gene            join(1..2,3..4)\n"+indent+"/gene=\"a\"\n"+indent+"/pseudo\n", 100_000),
		"long value":    "     gene            1\n" + indent + "/note=\"a\n" + strings.Repeat(indent+"word word word\n", 100_000) + indent + "b\"\n",
		"long location": "     gene            join(1\n" + strings.Repeat(indent+",2..3\n", 100_000) + indent + ")\n" + indent + "/pseudo\n",
		"many comments": "COMMENT     a\n" + strings.Repeat("            b\n", 100_000),
		"many authors":  "REFERENCE   1\n  AUTHORS   " + strings.Repeat("Name,A., ", 100_000) + "Name,B. and Name,C.\n",
		"many DB links": "DBLINK      BioProject: a\n" + strings.Repeat("            b\n", 100_000),
	} {
		t.Run(name, func(t *testing.T) {
			header := "LOCUS       A\n"
			if strings.HasPrefix(table, " ") {
				header += "FEATURES             Location/Qualifiers\n"
			}
			begin := time.Now()
			_, err := NewGenbankReader(strings.NewReader(header + table + "ORIGIN\n        1 acgt\n//\n")).Read()
			if elapsed := time.Since(begin); err != nil || elapsed > 20*time.Second {
				t.Errorf("error %v after %v", err, elapsed)
			}
		})
	}
}
