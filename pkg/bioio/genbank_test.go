package bioio

import (
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

var genbankFileDNA = `LOCUS       TEST123                20 bp    DNA     linear   UNA 01-JAN-1980
DEFINITION  Test sequence.
ACCESSION   TEST123
VERSION     TEST123.1  GI:123456
KEYWORDS    .
SOURCE      synthetic construct
  ORGANISM  synthetic construct
            other sequences; artificial sequences.
FEATURES             Location/Qualifiers
ORIGIN
        1 cacacttgac tccactgtgc gagcgcgtgt gtgtgtgtgt tattttttga gaaaagcaaa
       61 gagagcaagt gagaaccaac accgatgcaa atcattttgt tggctttacg gttagttttt
//

LOCUS       TEST456                20 bp    DNA     linear   UNA 01-JAN-1980
DEFINITION  Test sequence 2.
ACCESSION   TEST456
VERSION     TEST456.1  GI:123456
KEYWORDS    .
SOURCE      synthetic construct
  ORGANISM  synthetic construct
            other sequences; artificial sequences.
FEATURES             Location/Qualifiers
ORIGIN
        1 accagtatga ctgcgctgcg accgtgcagg gtctcgtatt gtcattagaa aatctcacat
       61 attcattttt catttacaaa taaaaatagc cagcacgcag cctacaaatt agcagcgcac
//`

var genbankFileProtein = `LOCUS       TESTPROT              10 aa            linear   UNA 01-JAN-1980
DEFINITION  Test protein sequence.
ACCESSION   TESTPROT
VERSION     TESTPROT.1  GI:123457
KEYWORDS    .
SOURCE      synthetic construct
  ORGANISM  synthetic construct
            other sequences; artificial sequences.
FEATURES             Location/Qualifiers
ORIGIN
        1 MVMGRTPRTR
//`

var genbankInvalid1 = `DEFINITION  Test protein sequence.
ACCESSION   TESTPROT
VERSION     TESTPROT.1  GI:123457
KEYWORDS    .
SOURCE      synthetic construct
  ORGANISM  synthetic construct
            other sequences; artificial sequences.
FEATURES             Location/Qualifiers
ORIGIN
//`

var genbankInvalid2 = `LOCUS       TESTPROT              10 aa            linear   UNA 01-JAN-1980
DEFINITION  Test protein sequence.
ACCESSION   TESTPROT
VERSION     TESTPROT.1  GI:123457
KEYWORDS    .
SOURCE      synthetic construct
  ORGANISM  synthetic construct
            other sequences; artificial sequences.
FEATURES             Location/Qualifiers
ORIGIN
//`

func TestReadGenbank(t *testing.T) {
	testCases := []struct {
		name          string
		input         string
		expectedSeq   []record.Record
		expectedError string
	}{
		{
			name:  "dna-sequences",
			input: genbankFileDNA,
			expectedSeq: []record.Record{
				{
					ID: "TEST123",
					Metadata: &record.Metadata{
						Locus:       record.Locus{Length: 20, Unit: record.BasePairs, Molecule: "DNA", Topology: record.Linear, Division: "UNA", Date: "01-JAN-1980"},
						GI:          "123456",
						Accession:   "TEST123",
						Source:      "synthetic construct",
						Version:     1,
						Organism:    "synthetic construct",
						Taxonomy:    "other sequences; artificial sequences.",
						Description: "Test sequence.",
					},
					Sequence: record.NewSequence("cacacttgactccactgtgcgagcgcgtgtgtgtgtgtgttattttttgagaaaagcaaagagagcaagtgagaaccaacaccgatgcaaatcattttgttggctttacggttagttttt"),
				},
				{
					ID: "TEST456",
					Metadata: &record.Metadata{
						Locus:       record.Locus{Length: 20, Unit: record.BasePairs, Molecule: "DNA", Topology: record.Linear, Division: "UNA", Date: "01-JAN-1980"},
						GI:          "123456",
						Accession:   "TEST456",
						Source:      "synthetic construct",
						Version:     1,
						Organism:    "synthetic construct",
						Taxonomy:    "other sequences; artificial sequences.",
						Description: "Test sequence 2.",
					},
					Sequence: record.NewSequence("accagtatgactgcgctgcgaccgtgcagggtctcgtattgtcattagaaaatctcacatattcatttttcatttacaaataaaaatagccagcacgcagcctacaaattagcagcgcac"),
				},
			},
		},
		{
			name:  "protein-sequence",
			input: genbankFileProtein,
			expectedSeq: []record.Record{
				{
					ID: "TESTPROT",
					Metadata: &record.Metadata{
						Locus:       record.Locus{Length: 10, Unit: record.AminoAcids, Topology: record.Linear, Division: "UNA", Date: "01-JAN-1980"},
						GI:          "123457",
						Accession:   "TESTPROT",
						Source:      "synthetic construct",
						Version:     1,
						Organism:    "synthetic construct",
						Taxonomy:    "other sequences; artificial sequences.",
						Description: "Test protein sequence.",
					},
					Sequence: record.NewSequence("MVMGRTPRTR"),
				},
			},
		},
		{
			name: "empty-file",
		},
		{
			name:          "invalid-genbank-file-1",
			input:         genbankInvalid1,
			expectedError: "genbank: line 1: DEFINITION outside a record",
		},
		{
			name:          "invalid-genbank-file-2",
			input:         genbankInvalid2,
			expectedError: `genbank: line 11: record "TESTPROT": no sequence`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			checkGenbank(t, tc.input, tc.expectedSeq, tc.expectedError)
		})
	}
}

// checkGenbank reads the input with different sizes of the Read calls.
func checkGenbank(t *testing.T, input string, want []record.Record, wantError string) {
	t.Helper()
	for name, reader := range map[string]io.Reader{
		"complete input":   strings.NewReader(input),
		"half reads":       iotest.HalfReader(strings.NewReader(input)),
		"data with io.EOF": iotest.DataErrReader(strings.NewReader(input)),
	} {
		got, err := readGenbank(reader)
		if text := errorText(err); text != wantError {
			t.Errorf("%s: error %q, want %q", name, text, wantError)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: records %+v, want %+v", name, got, want)
		}
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// TestReadGenbankFields holds one short record for each rule of the fields.
func TestReadGenbankFields(t *testing.T) {
	const origin = "ORIGIN\n        1 acgt\n//\n"
	acgt := record.NewSequence("ACGT")
	long := strings.Repeat("x", 100_000)

	for _, tc := range []struct {
		name  string
		input string
		want  record.Record
	}{
		{"VERSION after the taxonomy",
			"LOCUS       AB1\n  ORGANISM  Homo sapiens\n            Eukaryota; Metazoa.\nVERSION     AB1.7\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Version: 7, Organism: "Homo sapiens", Taxonomy: "Eukaryota; Metazoa."}, Sequence: acgt}},
		{"ORIGIN after the taxonomy",
			"LOCUS       AB1\n  ORGANISM  Homo sapiens\n            Eukaryota; Metazoa.\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Organism: "Homo sapiens", Taxonomy: "Eukaryota; Metazoa."}, Sequence: acgt}},
		{"DEFINITION after an organism without a taxonomy",
			"LOCUS       AB1\n  ORGANISM  Homo sapiens\nDEFINITION  text\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Organism: "Homo sapiens", Description: "text"}, Sequence: acgt}},
		{"supported fields without a field between them",
			"LOCUS       AB1\nDEFINITION  text\n  ORGANISM  Homo sapiens\n            Eukaryota.\nVERSION     AB1.7\n            not a taxonomy\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Version: 7, Organism: "Homo sapiens", Taxonomy: "Eukaryota.", Description: "text", Other: []record.Field{{Keyword: "VERSION", Text: "not a taxonomy"}}}, Sequence: acgt}},
		{"DEFINITION with three lines",
			"LOCUS       AB1\nDEFINITION  Saccharomyces cerevisiae TCP1-beta gene, partial cds, and Axl2p\n" +
				"            (AXL2) and Rev7p (REV7) genes,\n            complete cds.\nACCESSION   AB1\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Description: "Saccharomyces cerevisiae TCP1-beta gene, partial cds, and Axl2p (AXL2) and Rev7p (REV7) genes, complete cds.", Accession: "AB1"}, Sequence: acgt}},
		{"DEFINITION that starts on the second line",
			"LOCUS       AB1\nDEFINITION\n            text\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Description: "text"}, Sequence: acgt}},
		{"taxonomy with two lines",
			"LOCUS       AB1\n  ORGANISM  Homo sapiens\n            Eukaryota; Metazoa;\n            Chordata.\nREFERENCE   1\n  AUTHORS   A,B.\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Organism: "Homo sapiens", Taxonomy: "Eukaryota; Metazoa; Chordata.", References: []record.Reference{{Number: 1, Authors: []string{"A,B."}}}}, Sequence: acgt}},
		{"keywords in the text of other fields",
			"LOCUS       AB1\nDEFINITION  text\n            VERSION X.9\nCOMMENT     text\n            ORIGIN of the text\n            DEFINITION\n            LOCUS\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Description: "text VERSION X.9", Comments: []string{"text\nORIGIN of the text\nDEFINITION\nLOCUS"}}, Sequence: acgt}},
		{"ACCESSION with secondary numbers",
			"LOCUS       AB1\nACCESSION   AB2 AB3\n            AB4\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Accession: "AB2", SecondaryAccessions: []string{"AB3", "AB4"}}, Sequence: acgt}},
		{"ACCESSION with a region", "LOCUS       AB1\nACCESSION   AB2 REGION: 5..8\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{Accession: "AB2", Region: "5..8"}, Sequence: acgt}},
		{"ACCESSION on the second line", "LOCUS       AB1\nACCESSION\n            AB2\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{Accession: "AB2"}, Sequence: acgt}},
		{"KEYWORDS with two lines",
			"LOCUS       AB1\nKEYWORDS    NADH dehydrogenase; nad1 gene; NADH\n            dehydrogenase subunit 1.\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Keywords: []string{"NADH dehydrogenase", "nad1 gene", "NADH dehydrogenase subunit 1"}}, Sequence: acgt}},
		{"KEYWORDS with periods inside", "LOCUS       AB1\nKEYWORDS    v1.2; E. coli; Homo sp..\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{Keywords: []string{"v1.2", "E. coli", "Homo sp."}}, Sequence: acgt}},
		{"KEYWORDS without a final period", "LOCUS       AB1\nKEYWORDS    a;; b;\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{Keywords: []string{"a", "b"}}, Sequence: acgt}},
		{"placeholders", "LOCUS       AB1\nACCESSION   .\nKEYWORDS    .\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{}, Sequence: acgt}},
		{"fields without a value", "LOCUS       AB1\nACCESSION\nKEYWORDS\nSOURCE\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{}, Sequence: acgt}},
		{"SOURCE with two lines before ORGANISM",
			"LOCUS       AB1\nSOURCE      mitochondrion Parnassius mnemosyne\n            (clouded apollo)\n  ORGANISM  Parnassius mnemosyne\n            Eukaryota.\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Source: "mitochondrion Parnassius mnemosyne (clouded apollo)", Organism: "Parnassius mnemosyne", Taxonomy: "Eukaryota."}, Sequence: acgt}},
		{"last field before the end of the fields", "LOCUS       AB1\nKEYWORDS    a.\nSOURCE      yeast\nACCESSION   AB2\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{Accession: "AB2", Keywords: []string{"a"}, Source: "yeast"}, Sequence: acgt}},
		{"DBLINK, COMMENT, and FEATURES",
			"LOCUS       AB1\nDEFINITION  text\nDBLINK      a; b;\n            c.\nCOMMENT     yeast\n            bread\nFEATURES             Location/Qualifiers\n     CDS             1..4\n                     /gene=\"x\"\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{
				Description: "text",
				DBLinks:     []string{"a; b; c."},
				Comments:    []string{"yeast\nbread"},
				Features:    []record.Feature{{Key: "CDS", Location: record.Location{End: 4}, Qualifiers: []record.Qualifier{{Name: "gene", Value: "x"}}}},
			}, Sequence: acgt}},
		{"VERSION without a number", "LOCUS       AB1\nVERSION     AB1\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{}, Sequence: acgt}},
		{"VERSION without a value", "LOCUS       AB1\nVERSION\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{}, Sequence: acgt}},
		{"VERSION on the second line", "LOCUS       AB1\nVERSION\n            AB1.7\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{Version: 7}, Sequence: acgt}},
		{"other whitespace", "LOCUS\fAB1\r\nDEFINITION\va\u00a0b\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{Description: "a b"}, Sequence: acgt}},
		{"VERSION with a placeholder", "LOCUS       AB1\nVERSION     .\n" + origin, record.Record{ID: "AB1", Metadata: &record.Metadata{}, Sequence: acgt}},
		{"CRLF and blank lines",
			"\r\nLOCUS       AB1\r\nDEFINITION  first\r\n            second\r\n\r\nORIGIN\r\n        1 ac gt\r\n//\r\n\r\n",
			record.Record{ID: "AB1", Metadata: &record.Metadata{Description: "first second"}, Sequence: acgt}},
		{"text before the first record",
			"GBBCT1.SEQ          Genetic Sequence Data Bank\n                         October 15 2026\n\nLOCUS       AB1\n" + origin,
			record.Record{ID: "AB1", Metadata: &record.Metadata{}, Sequence: acgt}},
		{"end line without a line break",
			"LOCUS       AB1\nORIGIN      1 bp upstream of EcoRI site\n        1 acgt\n//",
			record.Record{ID: "AB1", Metadata: &record.Metadata{Origin: "1 bp upstream of EcoRI site"}, Sequence: acgt}},
		{"gap and stop symbols", "LOCUS       AB1\nORIGIN\n        1 mf-*\n//\n", record.Record{ID: "AB1", Metadata: &record.Metadata{}, Sequence: record.NewSequence("MF-*")}},
		{"long lines",
			"LOCUS       AB1\nCOMMENT     " + long + "\nDEFINITION  " + long + "\n            " + long + "\nORIGIN\n        1 " + long + "\n//\n",
			record.Record{ID: "AB1", Metadata: &record.Metadata{Description: long + " " + long, Comments: []string{long}}, Sequence: record.NewSequence(long)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkGenbank(t, tc.input, []record.Record{tc.want}, "")
		})
	}
}

func TestReadGenbankMalformed(t *testing.T) {
	const valid = "LOCUS       AB1\nORIGIN\n        1 acgt\n//\n" // four lines
	for _, tc := range []struct{ name, input, want string }{
		{"only LOCUS", "LOCUS", "genbank: line 1: LOCUS without a name"},
		{"only LOCUS in the second record", valid + "\nLOCUS       \nORIGIN\n", "genbank: line 6: LOCUS without a name"},
		{"no LOCUS", ">a\nACGT\n", "genbank: line 2: no LOCUS line in the input"},
		{"VERSION before LOCUS", "\nVERSION     AB1.1\n" + valid, "genbank: line 2: VERSION outside a record"},
		{"ACCESSION before LOCUS", "ACCESSION   AB1\n" + valid, "genbank: line 1: ACCESSION outside a record"},
		{"KEYWORDS after the end line", valid + "KEYWORDS    .\n", "genbank: line 5: KEYWORDS outside a record"},
		{"SOURCE after the end line", valid + "SOURCE      yeast\n", "genbank: line 5: SOURCE outside a record"},
		{"ORGANISM after the end line", valid + "  ORGANISM  Homo sapiens\n", "genbank: line 5: ORGANISM outside a record"},
		{"ORIGIN after the end line", valid + "ORIGIN\n        1 acgt\n//\n", "genbank: line 5: ORIGIN outside a record"},
		{"version that is not a number", "LOCUS       AB1\nVERSION     AB1.x\n",
			`genbank: line 2: record "AB1": invalid version number: strconv.Atoi: parsing "x": invalid syntax`},
		{"error of a field before a second LOCUS", "LOCUS       AB1\nVERSION     AB1.x\nLOCUS       AB2\n",
			`genbank: line 2: record "AB1": invalid version number: strconv.Atoi: parsing "x": invalid syntax`},
		{"no ORIGIN in the first record", "LOCUS       AB1\n//\n" + valid, `genbank: line 2: record "AB1": no sequence`},
		{"empty ORIGIN in the first record", "LOCUS       AB1\nORIGIN\n        1\n//\n" + valid, `genbank: line 4: record "AB1": no sequence`},
		{"LOCUS after the sequence", "LOCUS       AB1\nORIGIN\n        1 acgt\n" + valid, `genbank: line 4: record "AB1": LOCUS before the end line "//"`},
		{"LOCUS after LOCUS", "LOCUS       AB1\n" + valid, `genbank: line 2: record "AB1": LOCUS before the end line "//"`},
		{"end of the input in the sequence", "LOCUS       AB1\nORIGIN\n        1 acgt\n", `genbank: line 3: record "AB1": no end line "//"`},
		{"end of the input in the fields", valid + "LOCUS       AB2\nDEFINITION  te", `genbank: line 6: record "AB2": no end line "//"`},
		{"symbol in the sequence", "LOCUS       AB1\nORIGIN\n        1 acgt\n        5 ac?t\n//\n", `genbank: line 4: record "AB1": invalid symbol in the sequence: '?'`},
		{"character in the sequence", "LOCUS       AB1\nORIGIN\n        1 ac\u017fgt\n//\n", `genbank: line 3: record "AB1": invalid symbol in the sequence: '\u017f'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkGenbank(t, tc.input, nil, tc.want)
		})
	}
}

func TestReadGenbankSourceError(t *testing.T) {
	cause := errors.New("source failure")
	source := io.MultiReader(strings.NewReader(genbankFileDNA+"\nLOCUS       AB1"), iotest.ErrReader(cause))
	if records, err := readGenbank(source); records != nil || err != cause {
		t.Fatalf("%d records, error %v", len(records), err)
	}
}

// FuzzReadGenbank checks that malformed input gives an error with a line
// number, and that a write and read cycle does not change a record.
func FuzzReadGenbank(f *testing.F) {
	for _, s := range []string{
		genbankFileDNA, genbankFileProtein, genbankInvalid1, genbankInvalid2, "", "LOCUS", "LOCUS A\nVERSION\n",
		"LOCUS A\nDEFINITION  a\n            b  c\nACCESSION A\nKEYWORDS a;b.\nSOURCE s\n  ORGANISM  x\n  y\nORIGIN\n1 ac-*\n//", "//\nLOCUS A\nORIGIN\nLOCUS B",
		"LOCUS A 5 bp ss-RNA circular INV 22-SEP-2009\nREFERENCE 1 (bases 1 to 5)\n  AUTHORS A,B. and C,D.\n  X y\nFEATURES\n     CDS join(4..2,\n                     5)\n                     /a=\"b\"\"\n                     c\"\nCONTIG join(X:1..5)\n//",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		records, err := readGenbank(strings.NewReader(input))
		if err != nil {
			if records != nil || !strings.HasPrefix(err.Error(), "genbank: line ") {
				t.Fatalf("%d records, error %v", len(records), err)
			}
			return
		}

		for _, r := range records {
			if r.ID == "" || r.Sequence == nil || r.Sequence.String() == "" && r.Metadata.Contig == "" {
				t.Fatalf("incomplete record: %+v", r)
			}
			if slices.ContainsFunc(r.Metadata.Features, func(f record.Feature) bool { return f.Key == "LOCUS" }) {
				continue // In the standard column, this key starts a new record.
			}
			if err := checkGenbankCycle(r); err != nil {
				t.Fatal(err)
			}
		}
	})
}
