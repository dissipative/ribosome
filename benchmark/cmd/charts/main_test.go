package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// writeRuns writes one small run of each script and returns both directories.
func writeRuns(t *testing.T) (library, command string) {
	t.Helper()
	var raw strings.Builder
	for _, operation := range []string{"Translate", "TranslateSixFrames"} {
		for i, input := range []string{"unamb-small", "unamb-medium", "unamb-large", "amb-small", "amb-medium"} {
			// The medians are 100, 200, ... for Ribosome and 20 for bio.
			for _, offset := range []int{-7, 7, 1, -1} {
				fmt.Fprintf(&raw, "Benchmark%s/impl=ribosome/input=%s/mode=new-8 \t 10\t 5 ns/op\t %d MB/s\t 0 B/op\t 0 allocs/op\n", operation, input, 100*(i+1)+offset)
				fmt.Fprintf(&raw, "Benchmark%s/impl=bio/input=%s/mode=new-8 \t 10\t 5 ns/op\t %d MB/s\t 0 B/op\t 0 allocs/op\n", operation, input, 20+offset)
			}
		}
	}
	library, command = t.TempDir(), t.TempDir()
	for path, text := range map[string]string{
		filepath.Join(library, "raw.txt"):         "goos: linux\n" + raw.String() + "PASS\n",
		filepath.Join(library, "environment.txt"): "date_utc: LIBRUN\ncpu_model: A & B\ngo_version: go version go1.2\ncount: 4\n",
		filepath.Join(command, "environment.txt"): "date_utc: CMDRUN\ncpu_model: \nribosome_build: go1.3\nseqkit_version: seqkit v9\ncount: 1\n",
		filepath.Join(command, "inputs.tsv"):      "input\tbases\nlong-small\t6000000\nonly-n\t3000000\n",
		filepath.Join(command, "raw.tsv"): "threads\tinput\tframes\tcommand\twall_s\tpeak_rss_bytes\n" +
			"one thread\tlong-small\t1\tribosome\t0.01\t12000000\n" +
			"one thread\tlong-small\t1\tseqkit\t0.1\t48000000\n" +
			"one thread\tonly-n\t6\tseqkit\t0.03\t24000000\n" +
			"one thread\tonly-n\t6\tribosome\t0.02\t6000000\n" +
			"four threads\tonly-n\t6\tribosome\t9\t9\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return library, command
}

func TestChartValues(t *testing.T) {
	library, command := writeRuns(t)
	for _, tc := range []struct {
		name string
		dir  string
		read func(string) (chart, error)
		want []string // group, label, and values of each row
	}{
		{"library", library, libraryChart, []string{
			"0 100 bases [[100 20]]", "0 10,000 bases [[200 20]]", "0 1,000,000 bases [[300 20]]",
			"0 100 bases, ambiguous [[400 20]]", "0 10,000 bases, ambiguous [[500 20]]",
			"1 100 bases [[100 20]]", "1 10,000 bases [[200 20]]", "1 1,000,000 bases [[300 20]]",
			"1 100 bases, ambiguous [[400 20]]", "1 10,000 bases, ambiguous [[500 20]]",
		}},
		{"command", command, commandChart, []string{
			"0 2 long records [[600 60] [12 48]]", "1 2 long records of N [[150 100] [6 24]]",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := tc.read(tc.dir)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for i, g := range c.groups {
				for _, r := range g.rows {
					got = append(got, fmt.Sprintf("%d %s %v", i, r.label, r.values))
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

func TestRunWritesWellFormedCharts(t *testing.T) {
	library, command := writeRuns(t)
	out := t.TempDir()
	if err := run(library, command, out); err != nil {
		t.Fatal(err)
	}
	for name, wanted := range map[string][]string{
		"library.svg": {"Medians of 4 samples. A &amp; B, go1.2, run LIBRUN.", "prefers-color-scheme:dark"},
		"command.svg": {"seqkit v9", "output files. go1.3, run CMDRUN.", "prefers-color-scheme:dark"},
	} {
		b, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		decoder := xml.NewDecoder(strings.NewReader(string(b)))
		for err = nil; err == nil; {
			_, err = decoder.Token()
		}
		if err != io.EOF {
			t.Errorf("%s: %v", name, err)
		}
		for _, text := range wanted {
			if !strings.Contains(string(b), text) {
				t.Errorf("%s does not contain %q", name, text)
			}
		}
	}
}

// TestBarsStartAtZero checks that the bar lengths are proportional to the values.
func TestBarsStartAtZero(t *testing.T) {
	c := chart{panels: []string{"x"}, groups: []group{{rows: []row{{"a", [][2]float64{{400, 100}}}, {"b", [][2]float64{{50, 500}}}}}}}
	var ends []string
	for _, m := range regexp.MustCompile(`class="(?:first|second)" d="M204\.0 [0-9.]+h([0-9.]+)a3`).FindAllStringSubmatch(c.svg(), -1) {
		ends = append(ends, m[1])
	}
	// The axis ends at 500 and has 584 pixels. The round end of a bar has 3 pixels.
	if want := []string{"464.2", "113.8", "55.4", "581.0"}; !slices.Equal(ends, want) {
		t.Errorf("bar lengths %v, want %v", ends, want)
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		name, file, old, new, want string
	}{
		{"missing library case", "raw.txt", "impl=bio/input=amb-small", "impl=bio/input=other", "no sample of BenchmarkTranslate/impl=bio/input=amb-small"},
		{"invalid speed", "raw.txt", "101 MB/s", "fast MB/s", "raw.txt: line 6"},
		{"missing command", "raw.tsv", "0.1\t48000000", "0.1\t48000000\textra", "line 3: a line has 7 columns, want 6"},
		{"missing samples", "raw.tsv", "\tseqkit\t0.03", "\tribosome\t0.03", "the case only-n/6 has no sample of one command"},
		{"unknown input", "raw.tsv", "only-n", "new-input", `no label for the input "new-input"`},
		{"missing environment", "environment.txt", "", "", "environment.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			library, command := writeRuns(t)
			for _, dir := range []string{library, command} {
				path := filepath.Join(dir, tc.file)
				b, err := os.ReadFile(path)
				if err != nil {
					continue
				}
				if tc.old == "" {
					err = os.Remove(path)
				} else {
					err = os.WriteFile(path, []byte(strings.ReplaceAll(string(b), tc.old, tc.new)), 0o644)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := run(library, command, t.TempDir()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q", err, tc.want)
			}
		})
	}
}

func TestNumberAndTickStep(t *testing.T) {
	for _, tc := range []struct {
		max, step float64
		text      string
	}{
		{0.7, 0.2, "0.7"}, {4.4, 1, "4.4"}, {9, 2, "9"}, {99.6, 20, "100"}, {143.3, 50, "143"}, {573, 200, "573"}, {2188.4, 500, "2,188"}, {1234567, 500000, "1,234,567"},
	} {
		if step := tickStep(tc.max); step < tc.step*0.999 || step > tc.step*1.001 {
			t.Errorf("step for %v: got %v, want %v", tc.max, step, tc.step)
		}
		if text := number(tc.max); text != tc.text {
			t.Errorf("text for %v: got %q, want %q", tc.max, text, tc.text)
		}
	}
}
