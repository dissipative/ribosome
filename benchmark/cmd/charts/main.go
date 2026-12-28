// Command charts draws the charts in docs/charts from recorded results.
// It reads the raw samples and draws their medians.
//
// Usage:
//
//	go -C benchmark run ./cmd/charts
//
// Without flags, it reads the newest run of benchmark/reproduce.sh and the
// newest run of benchmark/compare-seqkit.sh. All paths are relative to the
// benchmark directory.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func main() {
	library := flag.String("library", "", "result directory of reproduce.sh (default: the newest in results)")
	command := flag.String("command", "", "result directory of compare-seqkit.sh (default: the newest in results)")
	out := flag.String("out", "../docs/charts", "output directory")
	flag.Parse()
	if err := run(*library, *command, *out); err != nil {
		fmt.Fprintln(os.Stderr, "charts:", err)
		os.Exit(1)
	}
}

func run(library, command, out string) error {
	for _, c := range []struct {
		name, dir, pattern string
		read               func(dir string) (chart, error)
	}{
		{"library.svg", library, "results/[0-9]*/raw.txt", libraryChart},
		{"command.svg", command, "results/seqkit-*/raw.tsv", commandChart},
	} {
		if c.dir == "" {
			runs, err := filepath.Glob(c.pattern)
			if err != nil || len(runs) == 0 {
				return fmt.Errorf("no recorded run matches %s", c.pattern)
			}
			c.dir = filepath.Dir(runs[len(runs)-1]) // the names hold the UTC time
		}
		drawing, err := c.read(c.dir)
		if err != nil {
			return fmt.Errorf("%s: %w", c.dir, err)
		}
		path := filepath.Join(out, c.name)
		if err := os.WriteFile(path, []byte(drawing.svg()), 0o644); err != nil {
			return err
		}
		fmt.Printf("%s: %s\n", path, c.dir)
	}
	return nil
}

// libraryChart shows all recorded cases of both translation operations.
func libraryChart(dir string) (chart, error) {
	samples := map[string][]float64{} // case name without the mode: MB/s
	err := readLines(filepath.Join(dir, "raw.txt"), func(line string) error {
		fields := strings.Fields(line)
		if len(fields) < 6 || !strings.HasPrefix(fields[0], "Benchmark") || fields[5] != "MB/s" {
			return nil
		}
		speed, err := strconv.ParseFloat(fields[4], 64)
		name, _, _ := strings.Cut(fields[0], "/mode=")
		samples[name] = append(samples[name], speed)
		return err
	})
	if err != nil {
		return chart{}, err
	}
	env, err := environment(dir)
	if err != nil {
		return chart{}, err
	}

	c := chart{
		title:  "Library: translation speed",
		series: [2]string{"Ribosome", "bio v0.18.3"},
		panels: []string{"Million input bases per second. Longer is better."},
	}
	for _, operation := range []struct{ benchmark, title string }{
		{"BenchmarkTranslate", "One frame of RNA. Ribosome compiles its table in each call."},
		{"BenchmarkTranslateSixFrames", "Six frames of DNA. Both libraries use a prepared table."},
	} {
		g := group{title: operation.title}
		for _, input := range []struct{ name, label string }{
			{"unamb-small", "100 bases"},
			{"unamb-medium", "10,000 bases"},
			{"unamb-large", "1,000,000 bases"},
			{"amb-small", "100 bases, ambiguous"},
			{"amb-medium", "10,000 bases, ambiguous"},
		} {
			var pair [2]float64
			for i, impl := range []string{"ribosome", "bio"} {
				name := operation.benchmark + "/impl=" + impl + "/input=" + input.name
				if len(samples[name]) == 0 {
					return chart{}, fmt.Errorf("no sample of %s", name)
				}
				pair[i] = median(samples[name])
			}
			g.rows = append(g.rows, row{input.label, [][2]float64{pair}})
		}
		c.groups = append(c.groups, g)
	}
	c.notes = []string{
		"Random sequences. The ambiguous input has 14 equally frequent symbols.",
		"Medians of " + env["count"] + " samples. " + origin(env, strings.TrimPrefix(env["go_version"], "go version ")),
	}
	return c, nil
}

// commandChart shows all recorded cases of the commands with one thread.
func commandChart(dir string) (chart, error) {
	bases := map[string]float64{}
	err := readTSV(filepath.Join(dir, "inputs.tsv"), func(field map[string]string) (err error) {
		bases[field["input"]], err = strconv.ParseFloat(field["bases"], 64)
		return err
	})
	if err != nil {
		return chart{}, err
	}
	speeds, peaks := map[string][]float64{}, map[string][]float64{} // input, frames, and command
	var order []string                                              // input and frames
	err = readTSV(filepath.Join(dir, "raw.tsv"), func(field map[string]string) error {
		if field["threads"] != "one thread" {
			return nil
		}
		wall, err := strconv.ParseFloat(field["wall_s"], 64)
		if err != nil {
			return err
		}
		peak, err := strconv.ParseFloat(field["peak_rss_bytes"], 64)
		if err != nil {
			return err
		}
		name := field["input"] + "/" + field["frames"]
		if len(speeds[name+"/ribosome"])+len(speeds[name+"/seqkit"]) == 0 {
			order = append(order, name)
		}
		name += "/" + field["command"]
		speeds[name] = append(speeds[name], bases[field["input"]]/wall/1e6)
		peaks[name] = append(peaks[name], peak/1e6)
		return nil
	})
	if err != nil {
		return chart{}, err
	}
	env, err := environment(dir)
	if err != nil {
		return chart{}, err
	}

	labels := map[string]string{
		"short-small":      "20,000 short records",
		"short-large":      "100,000 short records",
		"long-small":       "2 long records",
		"long-large":       "10 long records",
		"one-record-large": "1 very long record",
		"very-short":       "300,000 very short records",
		"only-n":           "2 long records of N",
	}
	c := chart{
		title:  "Command: FASTA file to protein FASTA file, one thread",
		series: [2]string{"ribosome translate", env["seqkit_version"]},
		panels: []string{"Million input bases per second. Longer is better.", "Peak memory in MB. Shorter is better."},
		groups: []group{{title: "One frame"}, {title: "Six frames"}},
	}
	for _, name := range order {
		input, frames, _ := strings.Cut(name, "/")
		r := row{label: labels[input]}
		if r.label == "" {
			return chart{}, fmt.Errorf("no label for the input %q", input)
		}
		for _, samples := range []map[string][]float64{speeds, peaks} {
			ribosome, seqkit := samples[name+"/ribosome"], samples[name+"/seqkit"]
			if len(ribosome) == 0 || len(seqkit) == 0 {
				return chart{}, fmt.Errorf("the case %s has no sample of one command", name)
			}
			r.values = append(r.values, [2]float64{median(ribosome), median(seqkit)})
		}
		g := &c.groups[0]
		if frames == "6" {
			g = &c.groups[1]
		}
		g.rows = append(g.rows, r)
	}
	c.notes = []string{
		"Bases in each record: very short 9 to 30, short 150 to 450, long 3,000,000, very long 30,000,000. Random ACGT, except the last input.",
		"Medians of " + env["count"] + " samples of complete processes with equal output files. " + origin(env, env["ribosome_build"]),
	}
	return c, nil
}

// origin names the CPU, the Go version, and the run. Some systems report no CPU model.
func origin(env map[string]string, goVersion string) string {
	text := goVersion + ", run " + env["date_utc"] + "."
	if env["cpu_model"] != "" {
		text = env["cpu_model"] + ", " + text
	}
	return text
}

func median(values []float64) float64 {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	n := len(sorted)
	return (sorted[(n-1)/2] + sorted[n/2]) / 2
}

// environment returns the "name: value" lines of environment.txt.
func environment(dir string) (map[string]string, error) {
	env := map[string]string{}
	err := readLines(filepath.Join(dir, "environment.txt"), func(line string) error {
		if name, value, ok := strings.Cut(line, ": "); ok {
			env[name] = value
		}
		return nil
	})
	return env, err
}

// readTSV calls use for each line after the header line, with the column names of the header.
func readTSV(path string, use func(field map[string]string) error) error {
	var names []string
	return readLines(path, func(line string) error {
		values := strings.Split(line, "\t")
		if names == nil {
			names = values
			return nil
		}
		if len(values) != len(names) {
			return fmt.Errorf("a line has %d columns, want %d", len(values), len(names))
		}
		field := map[string]string{}
		for i, name := range names {
			field[name] = values[i]
		}
		return use(field)
	})
}

func readLines(path string, use func(line string) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for number := 1; scanner.Scan(); number++ {
		if err := use(scanner.Text()); err != nil {
			return fmt.Errorf("%s: line %d: %w", filepath.Base(path), number, err)
		}
	}
	return scanner.Err()
}
