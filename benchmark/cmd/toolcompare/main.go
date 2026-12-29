//go:build unix

// Command toolcompare compares Ribosome with tools in other languages as
// complete processes. It generates the inputs, checks each output, and then
// measures the wall time, the CPU time, and the peak memory of each process.
//
// It runs in the image of benchmark/tools/Dockerfile. Use
// benchmark/compare-tools.sh, which builds this image and also records the
// environment.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/dissipative/ribosome/benchmark/internal/compare"
)

func main() {
	work := flag.String("work", "", "directory for inputs and outputs")
	out := flag.String("out", "", "directory for the results")
	count := flag.Int("count", 5, "samples for each case and command, at least 5")
	only := flag.String("only", "", "regular expression for a part of the cases, for example '^translate/short'")
	checkOnly := flag.Bool("check", false, "check the outputs and stop before the measurement")
	flag.Parse()
	selected, err := regexp.Compile(*only)
	if err != nil || *work == "" || *out == "" || *count < 5 || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*work, *out, *count, selected, *checkOnly); err != nil {
		fmt.Fprintln(os.Stderr, "toolcompare:", err)
		os.Exit(1)
	}
}

// testCase is one table row: the same work for each of its tools.
type testCase struct {
	table, input, work string
	environment        []string
	samples            int // multiplier for the sample count
	tools              []tool
	usage              map[string][]usage
}

func (c *testCase) name() string {
	return c.table + "/" + c.input + "/" + c.work
}

func run(work, out string, count int, selected *regexp.Regexp, checkOnly bool) error {
	cases, inputs := selectCases(selected)

	fmt.Println("== generate inputs")
	if err := compare.WriteInputs(work, out, inputs); err != nil {
		return err
	}

	fmt.Println("== small inputs with different outputs")
	if err := os.WriteFile(filepath.Join(out, "differences.txt"), []byte(differences(work)), 0o644); err != nil {
		return err
	}

	fmt.Println("== check the complete outputs")
	outputs := "case\ttool\toutput_bytes\toutput_sha256\tnormalized_sha256\n"
	expected := map[string]string{} // checksum of the checked output of each case and tool
	for _, c := range cases {
		rows, err := checkCase(work, c, expected)
		if err != nil {
			return err
		}
		outputs += rows
	}
	if err := os.WriteFile(filepath.Join(out, "outputs.tsv"), []byte(outputs), 0o644); err != nil || checkOnly {
		return err
	}

	raw, err := os.Create(filepath.Join(out, "raw.tsv"))
	if err != nil {
		return err
	}
	defer raw.Close()
	fmt.Fprintln(raw, "table\tinput\twork\tsample\tposition\ttool\twall_s\tuser_s\tsys_s\tpeak_rss_bytes")
	for _, c := range cases {
		fmt.Println("== measure:", c.name())
		if err := measureCase(work, c, count*c.samples, expected, raw); err != nil {
			return err
		}
	}
	return errors.Join(raw.Close(), os.WriteFile(filepath.Join(out, "summary.md"), []byte(summarize(cases)), 0o644))
}

// selectCases returns the cases whose name matches, and their inputs.
func selectCases(selected *regexp.Regexp) (cases []*testCase, inputs []compare.Input) {
	used := map[string]bool{}
	for _, c := range allCases() {
		if selected.MatchString(c.name()) {
			cases = append(cases, c)
			used[c.input] = true
		}
	}
	for _, spec := range append([]compare.Input{startInput}, compare.Inputs...) {
		if used[spec.Name] {
			inputs = append(inputs, spec)
		}
	}
	return cases, inputs
}

// checkCase runs each tool of a case one time and compares the contents of the
// outputs. It adds the checksum of each output to expected and returns the rows
// of the output table.
func checkCase(work string, c *testCase, expected map[string]string) (string, error) {
	records, err := readIndex(filepath.Join(work, c.input+".fas"))
	if err != nil {
		return "", err
	}
	rows := ""
	normalized := map[string]string{} // one checksum for each content form
	for _, t := range c.tools {
		row, err := checkTool(work, c, t, records, normalized, expected)
		if err != nil {
			return "", fmt.Errorf("%s/%s: %w", c.name(), t.name, err)
		}
		rows += row
	}
	return rows, nil
}

func checkTool(work string, c *testCase, t tool, records []inputRecord, normalized, expected map[string]string) (string, error) {
	output := filepath.Join(work, "output")
	if _, err := measure(work, c, t, output); err != nil {
		return "", err
	}
	sum, size, err := compare.Checksum(output)
	if err != nil {
		return "", err
	}
	rows := ""
	for _, form := range t.forms {
		content, err := form.normalize(records, output)
		if err != nil {
			return "", err
		}
		rows += fmt.Sprintf("%s\t%s\t%d\t%s\t%s:%s\n", c.name(), t.name, size, sum, form.name, content)
		if want, ok := normalized[form.name]; ok && content != want {
			return "", fmt.Errorf("the content differs from the content of %s", c.tools[0].name)
		}
		normalized[form.name] = content
	}
	key := c.name() + "/" + t.name
	if expected[key] = sum; t.mixed {
		expected[key] = normalized[t.forms[0].name]
	}
	if t.hash == nil {
		return rows, nil
	}
	want, err := checkHash(t, filepath.Join(work, c.input+".fas"))
	return rows + fmt.Sprintf("%s\t%s\t-\t-\tcontent of all records:%s", c.name(), t.name, want), err
}

// checkHash compares the checksum that the tool gives for the records of a file
// with the checksum of a separate reader.
func checkHash(t tool, file string) (string, error) {
	want, err := contentHash(file)
	if err != nil {
		return "", err
	}
	args := t.hash(file)
	if got, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil || string(got) != want {
		return "", fmt.Errorf("the checksum of the content is %q, want %q, error %v", got, want, err)
	}
	return want, nil
}

// measureCase adds the samples of all tools to c and writes them to raw.
func measureCase(work string, c *testCase, samples int, expected map[string]string, raw io.Writer) error {
	output := filepath.Join(work, "output")
	c.usage = map[string][]usage{}
	for sample := range samples {
		// Each sample starts with the next tool, so the position changes.
		for position := range c.tools {
			t := c.tools[(sample+position)%len(c.tools)]
			if err := os.Remove(output); err != nil {
				return err
			}
			u, err := measure(work, c, t, output)
			if err != nil {
				return err
			}
			if sum, err := outputSum(t, output); err != nil || sum != expected[c.name()+"/"+t.name] {
				return fmt.Errorf("%s/%s: wrong output in a timed run (error %v)", c.name(), t.name, err)
			}
			c.usage[t.name] = append(c.usage[t.name], u)
			fmt.Fprintf(raw, "%s\t%s\t%s\t%d\t%d\t%s\t%.6f\t%.6f\t%.6f\t%d\n", c.table, c.input, c.work,
				sample+1, position+1, t.name, u.wall.Seconds(), u.user.Seconds(), u.system.Seconds(), u.peak)
		}
	}
	return nil
}

// outputSum returns the checksum of an output. If the order of its records can
// change, it is the checksum of the normalized content.
func outputSum(t tool, output string) (string, error) {
	if t.mixed {
		return t.forms[0].normalize(nil, output)
	}
	sum, _, err := compare.Checksum(output)
	return sum, err
}

// usage is the cost of one process.
type usage struct {
	wall, user, system time.Duration
	peak               int64 // peak resident memory in bytes
}

// measure runs one tool with the program benchmark/tools/measure.c. An error
// status is an error, and also a message of a tool without status messages.
func measure(work string, c *testCase, t tool, output string) (usage, error) {
	input := filepath.Join(work, c.input+".fas")
	report := filepath.Join(work, "report")
	stdout := "-"
	if t.stdout {
		stdout = output
	}
	cmd := exec.Command("measure", append([]string{report, stdout}, t.command(input, output)...)...)
	cmd.Env = append(os.Environ(), c.environment...)
	var messages bytes.Buffer
	cmd.Stdout, cmd.Stderr = &messages, &messages
	if err := cmd.Run(); err != nil || messages.Len() > 0 && !t.status {
		return usage{}, fmt.Errorf("%s: error %v, messages %q", strings.Join(cmd.Args, " "), err, messages.String())
	}
	text, err := os.ReadFile(report)
	if err != nil {
		return usage{}, err
	}
	var wall, user, system, peak, status int64
	if _, err := fmt.Sscan(string(text), &wall, &user, &system, &peak, &status); err != nil || status != 0 {
		return usage{}, fmt.Errorf("%s: report %q, error %v", strings.Join(cmd.Args, " "), text, err)
	}
	return usage{
		wall:   time.Duration(wall) * time.Microsecond,
		user:   time.Duration(user) * time.Microsecond,
		system: time.Duration(system) * time.Microsecond,
		peak:   peak * 1024,
	}, nil
}
