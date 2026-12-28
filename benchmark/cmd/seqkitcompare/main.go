//go:build unix

// Command seqkitcompare compares "ribosome translate" with "seqkit translate".
// It generates the inputs, compares the complete outputs, and then measures
// the wall time, the CPU time, and the peak memory of both processes.
//
// Use benchmark/compare-seqkit.sh, which builds the Ribosome command and also
// records the environment.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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
)

// setting is one thread setting for both commands. Ribosome has no thread option.
type setting struct {
	name    string
	single  bool   // GOMAXPROCS=1 for both processes
	threads int    // --threads of SeqKit
	inputs  string // names of the inputs, or "" for all inputs
}

func main() {
	ribosome := flag.String("ribosome", "", "path of the ribosome command")
	seqkit := flag.String("seqkit", "", "path of the seqkit command")
	work := flag.String("work", "", "directory for inputs and sequence outputs")
	out := flag.String("out", "", "directory for the results")
	count := flag.Int("count", 5, "samples for each case and command, at least 5")
	flag.Parse()
	if *ribosome == "" || *seqkit == "" || *work == "" || *out == "" || *count < 5 || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := compare(*ribosome, *seqkit, *work, *out, *count); err != nil {
		fmt.Fprintln(os.Stderr, "seqkitcompare:", err)
		os.Exit(1)
	}
}

func compare(ribosome, seqkit, work, out string, count int) error {
	settings := []setting{
		{name: "one thread", single: true, threads: 1},
		{name: "SeqKit default, 4 threads", threads: 4, inputs: "short-large long-large"},
	}

	fmt.Println("== generate inputs")
	manifest := "input\talphabet\trecords\tbases\tlongest_record\tbytes\tseed\tgeneration_rule\tsha256\n"
	for _, spec := range inputSpecs {
		info, err := generate(filepath.Join(work, spec.name+".fas"), spec)
		if err != nil {
			return err
		}
		manifest += fmt.Sprintf("%s\t%s\t%d\t%d\t%d\t%d\t%d\t%s\t%s\n",
			spec.name, spec.alphabet, spec.records, info.bases, info.longest, info.bytes, spec.seed(), generationRule, info.sha256)
	}
	if err := os.WriteFile(filepath.Join(out, "inputs.tsv"), []byte(manifest), 0o644); err != nil {
		return err
	}

	fmt.Println("== compare the complete outputs")
	commands := map[string]string{"ribosome": ribosome, "seqkit": seqkit}
	output := filepath.Join(work, "protein.fas")
	expected := map[string]string{} // output checksum for each input and frame option
	outputs := "input\tframes\tribosome_bytes\tribosome_sha256\tseqkit_bytes\tseqkit_sha256\n"
	for _, spec := range inputSpecs {
		for _, frames := range []string{"1", "6"} {
			var sums, sizes [2]string
			for i, name := range []string{"ribosome", "seqkit"} {
				args := arguments(name, frames, 1, filepath.Join(work, spec.name+".fas"), output)
				if _, err := run(commands[name], args, true); err != nil {
					return err
				}
				sum, size, err := checksum(output)
				if err != nil {
					return err
				}
				sums[i], sizes[i] = sum, strconv.FormatInt(size, 10)
			}
			outputs += strings.Join([]string{spec.name, frames, sizes[0], sums[0], sizes[1], sums[1]}, "\t") + "\n"
			if sums[0] != sums[1] {
				return fmt.Errorf("input %s, frames %s: the outputs are different", spec.name, frames)
			}
			expected[spec.name+frames] = sums[0]
		}
	}
	if err := os.WriteFile(filepath.Join(out, "outputs.tsv"), []byte(outputs), 0o644); err != nil {
		return err
	}

	raw, err := os.Create(filepath.Join(out, "raw.tsv"))
	if err != nil {
		return err
	}
	defer raw.Close()
	fmt.Fprintln(raw, "threads\tinput\tframes\tsample\tposition\tcommand\twall_s\tuser_s\tsys_s\tpeak_rss_bytes")
	var cases []*result
	for _, s := range settings {
		fmt.Println("== measure:", s.name)
		for _, spec := range inputSpecs {
			if s.inputs != "" && !strings.Contains(" "+s.inputs+" ", " "+spec.name+" ") {
				continue
			}
			for _, frames := range []string{"1", "6"} {
				c := &result{setting: s.name, input: spec.name, frames: frames, usage: map[string][]usage{}}
				cases = append(cases, c)
				for sample := 1; sample <= count; sample++ {
					order := []string{"ribosome", "seqkit"}
					if sample%2 == 0 {
						order[0], order[1] = order[1], order[0]
					}
					for position, name := range order {
						// Each run creates its output file. The check of the output is not timed.
						if err := os.Remove(output); err != nil {
							return err
						}
						args := arguments(name, frames, s.threads, filepath.Join(work, spec.name+".fas"), output)
						u, err := run(commands[name], args, s.single)
						if err != nil {
							return err
						}
						if sum, _, err := checksum(output); err != nil || sum != expected[spec.name+frames] {
							return fmt.Errorf("%s, input %s, frames %s: wrong output in a timed run (error %v)", name, spec.name, frames, err)
						}
						c.usage[name] = append(c.usage[name], u)
						fmt.Fprintf(raw, "%s\t%s\t%s\t%d\t%d\t%s\t%.6f\t%.6f\t%.6f\t%d\n", s.name, spec.name, frames,
							sample, position+1, name, u.wall.Seconds(), u.user.Seconds(), u.system.Seconds(), u.peak)
					}
				}
			}
		}
	}
	return errors.Join(raw.Close(), os.WriteFile(filepath.Join(out, "summary.md"), []byte(summarize(cases)), 0o644))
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

func checksum(name string) (sum string, size int64, err error) {
	f, err := os.Open(name)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	size, err = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), size, err
}
