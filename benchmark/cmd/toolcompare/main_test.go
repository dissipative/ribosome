//go:build unix

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, text string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// The outputs are from the tools in the image, for this input.
const (
	input = ">a d e\nACTGG\n>b x\nTAAATGTAA\n"

	ribosomeOutput = ">a_frame=1 d e\nT\n>a_frame=2 d e\nL\n>a_frame=3 d e\nW\n>a_frame=-1 d e\nP\n>a_frame=-2 d e\nQ\n>a_frame=-3 d e\nS\n" +
		">b_frame=1 x\n*M*\n>b_frame=2 x\nKC\n>b_frame=3 x\nNV\n>b_frame=-1 x\nLHL\n>b_frame=-2 x\nYI\n>b_frame=-3 x\nTF\n"
	transeqOutput = ">a_1 d e\nTG\n>a_2 d e\nLX\n>a_3 d e\nW\n>a_4 d e\nS\n>a_5 d e\nQX\n>a_6 d e\nPV\n" +
		">b_1 x\n*M*\n>b_2 x\nKCX\n>b_3 x\nNVX\n>b_4 x\nLHL\n>b_5 x\nTFX\n>b_6 x\nYIX\n"
	transeqAlternativeOutput = ">a_1 d e\nTG\n>a_2 d e\nLX\n>a_3 d e\nW\n>a_4 d e\nPV\n>a_5 d e\nQX\n>a_6 d e\nS\n" +
		">b_1 x\n*M*\n>b_2 x\nKCX\n>b_3 x\nNVX\n>b_4 x\nLHL\n>b_5 x\nYIX\n>b_6 x\nTFX\n"
	eslOutput = ">orf1 source=a coords=1..3 length=1 frame=1 desc=d e\nT\n>orf2 source=a coords=2..4 length=1 frame=2 desc=d e\nL\n" +
		">orf3 source=a coords=3..5 length=1 frame=3 desc=d e\nW\n>orf4 source=a coords=5..3 length=1 frame=4 desc=d e\nP\n" +
		">orf5 source=a coords=4..2 length=1 frame=5 desc=d e\nQ\n>orf6 source=a coords=3..1 length=1 frame=6 desc=d e\nS\n" +
		">orf7 source=b coords=4..6 length=1 frame=1 desc=x\nM\n>orf8 source=b coords=2..7 length=2 frame=2 desc=x\nKC\n" +
		">orf9 source=b coords=3..8 length=2 frame=3 desc=x\nNV\n>orf10 source=b coords=8..3 length=2 frame=5 desc=x\nYI\n" +
		">orf11 source=b coords=7..2 length=2 frame=6 desc=x\nTF\n>orf12 source=b coords=9..1 length=3 frame=4 desc=x\nLHL\n"
	orfmOutput = ">a_1_1_1 d e\nT\n>a_2_2_2 d e\nL\n>a_3_3_3 d e\nW\n>a_1_4_4 d e\nS\n>a_2_5_5 d e\nQ\n>a_3_6_6 d e\nP\n" +
		">b_4_1_1 x\nM\n>b_2_2_2 x\nKC\n>b_3_3_3 x\nNV\n>b_1_4_4 x\nLHL\n>b_2_5_5 x\nTF\n>b_3_6_6 x\nYI\n"
)

func TestForms(t *testing.T) {
	records, err := readIndex(write(t, input))
	if err != nil || len(records) != 2 || records[0] != (inputRecord{"a", "d e", 5}) {
		t.Fatalf("got %+v and error %v", records, err)
	}
	long := "a_frame=1 0 T\na_frame=2 0 L\na_frame=3 0 W\na_frame=-1 0 P\na_frame=-2 0 Q\na_frame=-3 0 S\n" +
		"b_frame=1 1 M\nb_frame=2 0 KC\nb_frame=3 0 NV\nb_frame=-1 0 LHL\nb_frame=-2 0 YI\nb_frame=-3 0 TF\n"
	for _, tc := range []struct {
		name, output string
		form         form
		want         string // "" for an error
	}{
		{"ribosome", ribosomeOutput, completeFrames, ribosomeOutput},
		{"line width", ">a\nAC\nGT\n>b\n\n", completeFrames, ">a\nACGT\n>b\n\n"},
		{"transeq", transeqOutput, transeqFrames("6", false), ribosomeOutput},
		{"transeq -alternative", transeqAlternativeOutput, transeqFrames("6", true), ribosomeOutput},
		{"transeq, wrong frame definition", transeqAlternativeOutput, transeqFrames("6", false), ""},
		{"transeq, missing protein", strings.TrimSuffix(transeqOutput, ">b_6 x\nYIX\n"), transeqFrames("6", false), ""},
		{"transeq, one more protein", transeqOutput + ">c_1 x\nM\n", transeqFrames("6", false), ""},
		{"transeq, wrong header", strings.Replace(transeqOutput, ">b_1 x", ">b_1 y", 1), transeqFrames("6", false), ""},
		{"ribosome segments", ribosomeOutput, segments(1, nil), long},
		{"esl-translate", eslOutput, segments(1, parseESL), long},
		{"ribosome, long segments", ribosomeOutput, segments(3, nil), "b_frame=-1 0 LHL\n"},
		{"esl-translate, long segments", eslOutput[strings.Index(eslOutput, ">orf12"):], segments(3, parseESL), "b_frame=-1 0 LHL\n"},
		{"esl-translate, wrong position", strings.Replace(eslOutput, "4..6", "5..7", 1), segments(1, parseESL), ""},
		{"esl-translate, wrong length", strings.Replace(eslOutput, "9..1 length=3", "9..1 length=2", 1), segments(1, parseESL), ""},
		{"esl-translate, unknown record", strings.Replace(eslOutput, "source=b", "source=c", 1), segments(1, parseESL), ""},
		{"orfm", orfmOutput, segments(1, parseOrfM), long},
		{"orfm, wrong frame", strings.Replace(orfmOutput, "a_1_1_1", "a_1_2_1", 1), segments(1, parseOrfM), ""},
		{"orfm, wrong position", strings.Replace(orfmOutput, "b_1_4_", "b_4_4_", 1), segments(1, parseOrfM), ""},
		{"orfm, wrong description", strings.Replace(orfmOutput, "d e", "d f", 1), segments(1, parseOrfM), ""},
		{"no line end", ">a\nAC", completeFrames, ""},
		{"totals", "2 14\n", totals, "2 14\n"},
		{"wrong totals", "2 15\n", totals, ""},
	} {
		var got strings.Builder
		err := tc.form.write(records, write(t, tc.output), &got)
		if (err != nil) != (tc.want == "") || err == nil && got.String() != tc.want {
			t.Errorf("%s: got %q and error %v, want %q", tc.name, got.String(), err, tc.want)
		}
	}
}

func TestSortedRecords(t *testing.T) {
	first, err := sortedRecords.normalize(nil, write(t, ">a\nAC\nGT\n>b\nC\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		output string
		equal  bool
	}{
		{">b\nC\n>a\nACGT\n", true},
		{">b\nC\n>a\nACGA\n", false},
		{">b\nC\n", false},
		{">b\nC\n>b\nC\n>a\nACGT\n", false},
	} {
		if got, err := sortedRecords.normalize(nil, write(t, tc.output)); err != nil || (got == first) != tc.equal {
			t.Errorf("%q: equal is %t and error %v, want %t", tc.output, got == first, err, tc.equal)
		}
	}
	if _, err := sortedRecords.normalize(nil, write(t, "")); err == nil {
		t.Error("no error for an empty output")
	}
}

func TestCases(t *testing.T) {
	names := map[string]bool{}
	for _, c := range allCases() {
		if names[c.name()] {
			t.Errorf("two cases have the name %s", c.name())
		}
		names[c.name()] = true
		if len(c.tools) < 2 || c.tools[0].name != "ribosome" || titles[c.table] == "" {
			t.Errorf("%s: %d tools, first tool %s, title %q", c.name(), len(c.tools), c.tools[0].name, titles[c.table])
		}
	}
	if len(names) != 58 {
		t.Errorf("got %d cases, want 58", len(names))
	}
}

// Without the option, the first tool uses one thread. All commands are equal
// except for the number of threads.
func TestParallelTranslators(t *testing.T) {
	const common = "ribo translate --transl-table=1 --frame=6 --append-frame --line-width=60 --out-file=out in"
	want := []struct{ name, command string }{
		{"ribosome", common},
		{"ribosome --threads=2", common + " --threads=2"},
		{"ribosome --threads=4", common + " --threads=4"},
		{"ribosome --threads=max", common + " --threads=max"},
		{"seqkit", strings.Replace(common, "ribo ", "seqkit ", 1) + " --allow-unknown-codon --threads=4"},
	}
	got := parallelTranslators("6")
	if len(got) != len(want) {
		t.Fatalf("got %d tools, want %d", len(got), len(want))
	}
	for i, w := range want {
		if command := strings.Join(got[i].command("in", "out"), " "); got[i].name != w.name || command != w.command {
			t.Errorf("got %q with the command %q, want %q with %q", got[i].name, command, w.name, w.command)
		}
	}
}

func TestSummarize(t *testing.T) {
	sample := func(ms int) usage {
		return usage{wall: time.Duration(ms) * time.Millisecond, user: time.Millisecond, peak: 2_000_000}
	}
	got := summarize([]*testCase{{table: "start", input: "x", work: "w", tools: []tool{{name: "a"}, {name: "b"}},
		usage: map[string][]usage{"a": {sample(4), sample(2), sample(3)}, "b": {sample(1), sample(2), sample(1)}}}})
	for _, want := range []string{
		"## Process start: one record of nine bases\n",
		"| `x` | w | a | 3 | 3.0 (2.0 to 4.0) | 1.00 | 1.0 | 2.0 (2.0 to 2.0) |\n",
		"| `x` | w | b | 3 | 1.0 (1.0 to 2.0) | 0.33 | 1.0 | 2.0 (2.0 to 2.0) |\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in %q", want, got)
		}
	}
}
