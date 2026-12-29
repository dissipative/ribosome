//go:build unix

// Command seqkitcompare compares "ribo translate" with "seqkit translate".
// It generates the inputs, compares the complete outputs, and then measures
// the wall time, the CPU time, and the peak memory of both processes.
//
// Use benchmark/compare-seqkit.sh, which builds the Ribosome command and also
// records the environment.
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
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dissipative/ribosome/benchmark/internal/compare"
)

// setting is one thread setting for both commands. Ribosome uses its default of
// one thread in both settings.
type setting struct {
	name    string
	single  bool   // GOMAXPROCS=1 for both processes
	threads int    // --threads of SeqKit
	inputs  string // names of the inputs, or "" for all inputs
}

func main() {
	ribosome := flag.String("ribosome", "", "path of the ribo command")
	seqkit := flag.String("seqkit", "", "path of the seqkit command")
	work := flag.String("work", "", "directory for inputs and sequence outputs")
	out := flag.String("out", "", "directory for the results")
	count := flag.Int("count", 5, "samples for each case and command, at least 5")
	flag.Parse()
	if *ribosome == "" || *seqkit == "" || *work == "" || *out == "" || *count < 5 || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := compareCommands(*ribosome, *seqkit, *work, *out, *count); err != nil {
		fmt.Fprintln(os.Stderr, "seqkitcompare:", err)
		os.Exit(1)
	}
}

// settings are the measured thread settings.
var settings = []setting{
	{name: "one thread", single: true, threads: 1},
	{name: "SeqKit default, 4 threads", threads: 4, inputs: "short-large long-large"},
}

func (s setting) measures(input string) bool {
	return s.inputs == "" || strings.Contains(" "+s.inputs+" ", " "+input+" ")
}

// comparison is one run of the program.
type comparison struct {
	commands map[string]string // the path of each command
	work     string            // directory for inputs and sequence outputs
	count    int
	expected map[string]string // output checksum for each input and frame option
	raw      io.Writer         // one line for each sample
}

func compareCommands(ribosome, seqkit, work, out string, count int) error {
	c := &comparison{commands: map[string]string{"ribosome": ribosome, "seqkit": seqkit}, work: work, count: count, expected: map[string]string{}}

	fmt.Println("== generate inputs")
	if err := compare.WriteInputs(work, out, compare.Inputs); err != nil {
		return err
	}

	fmt.Println("== compare the complete outputs")
	outputs, err := c.checkOutputs()
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "outputs.tsv"), []byte(outputs), 0o644); err != nil {
		return err
	}

	raw, err := os.Create(filepath.Join(out, "raw.tsv"))
	if err != nil {
		return err
	}
	defer raw.Close()
	c.raw = raw
	cases, err := c.measure()
	if err != nil {
		return err
	}
	return errors.Join(raw.Close(), os.WriteFile(filepath.Join(out, "summary.md"), []byte(summarize(cases)), 0o644))
}

func (c *comparison) input(name string) string { return filepath.Join(c.work, name+".fas") }

func (c *comparison) output() string { return filepath.Join(c.work, "protein.fas") }

// checkOutputs runs both commands one time for each case, compares the outputs,
// and returns a table with their checksums.
func (c *comparison) checkOutputs() (string, error) {
	table := "input\tframes\tribosome_bytes\tribosome_sha256\tseqkit_bytes\tseqkit_sha256\n"
	for _, spec := range compare.Inputs {
		for _, frames := range []string{"1", "6"} {
			var sums, sizes [2]string
			for i, name := range []string{"ribosome", "seqkit"} {
				if _, err := run(c.commands[name], arguments(name, frames, 1, c.input(spec.Name), c.output()), true); err != nil {
					return "", err
				}
				sum, size, err := compare.Checksum(c.output())
				if err != nil {
					return "", err
				}
				sums[i], sizes[i] = sum, strconv.FormatInt(size, 10)
			}
			table += strings.Join([]string{spec.Name, frames, sizes[0], sums[0], sizes[1], sums[1]}, "\t") + "\n"
			if sums[0] != sums[1] {
				return "", fmt.Errorf("input %s, frames %s: the outputs are different", spec.Name, frames)
			}
			c.expected[spec.Name+frames] = sums[0]
		}
	}
	return table, nil
}

// measure runs all timed cases.
func (c *comparison) measure() ([]*result, error) {
	fmt.Fprintln(c.raw, "threads\tinput\tframes\tsample\tposition\tcommand\twall_s\tuser_s\tsys_s\tpeak_rss_bytes")
	var cases []*result
	for _, s := range settings {
		fmt.Println("== measure:", s.name)
		for _, spec := range compare.Inputs {
			if !s.measures(spec.Name) {
				continue
			}
			for _, frames := range []string{"1", "6"} {
				r := &result{setting: s.name, input: spec.Name, frames: frames, usage: map[string][]usage{}}
				cases = append(cases, r)
				if err := c.measureCase(s, r); err != nil {
					return nil, err
				}
			}
		}
	}
	return cases, nil
}

// measureCase adds all samples of one case to r. The order of the commands
// alternates.
func (c *comparison) measureCase(s setting, r *result) error {
	for sample := 1; sample <= c.count; sample++ {
		order := []string{"ribosome", "seqkit"}
		if sample%2 == 0 {
			order[0], order[1] = order[1], order[0]
		}
		for position, name := range order {
			// Each run creates its output file. The check of the output is not timed.
			if err := os.Remove(c.output()); err != nil {
				return err
			}
			u, err := run(c.commands[name], arguments(name, r.frames, s.threads, c.input(r.input), c.output()), s.single)
			if err != nil {
				return err
			}
			if sum, _, err := compare.Checksum(c.output()); err != nil || sum != c.expected[r.input+r.frames] {
				return fmt.Errorf("%s, input %s, frames %s: wrong output in a timed run (error %v)", name, r.input, r.frames, err)
			}
			r.usage[name] = append(r.usage[name], u)
			fmt.Fprintf(c.raw, "%s\t%s\t%s\t%d\t%d\t%s\t%.6f\t%.6f\t%.6f\t%d\n", s.name, r.input, r.frames,
				sample, position+1, name, u.wall.Seconds(), u.user.Seconds(), u.system.Seconds(), u.peak)
		}
	}
	return nil
}

// arguments returns equal settings for both commands. Ribosome always gives X
// for an unknown codon. SeqKit needs --allow-unknown-codon for this rule.
func arguments(name, frames string, threads int, input, output string) []string {
	args := []string{"translate", "--transl-table=1", "--frame=" + frames, "--append-frame", "--line-width=60", "--out-file=" + output}
	if name == "seqkit" {
		args = append(args, "--allow-unknown-codon", "--threads="+strconv.Itoa(threads))
	}
	return append(args, input)
}

// usage is the cost of one process.
type usage struct {
	wall, user, system time.Duration
	peak               int64 // peak resident memory in bytes
}

// run executes a command to its end. The wall time includes the process start.
func run(path string, args []string, single bool) (usage, error) {
	cmd := exec.Command(path, args...)
	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "GOMAXPROCS=") && !strings.HasPrefix(variable, "SEQKIT_THREADS=") {
			cmd.Env = append(cmd.Env, variable)
		}
	}
	if single {
		cmd.Env = append(cmd.Env, "GOMAXPROCS=1")
	}
	var messages bytes.Buffer
	cmd.Stdout, cmd.Stderr = &messages, &messages

	start := time.Now()
	err := cmd.Run()
	wall := time.Since(start)
	if err != nil || messages.Len() > 0 {
		return usage{}, fmt.Errorf("%s %s: error %v, messages %q", path, strings.Join(args, " "), err, messages.String())
	}
	peak := int64(cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss)
	if runtime.GOOS != "darwin" && runtime.GOOS != "ios" {
		peak *= 1024 // Other systems report kilobytes.
	}
	return usage{wall: wall, user: cmd.ProcessState.UserTime(), system: cmd.ProcessState.SystemTime(), peak: peak}, nil
}
