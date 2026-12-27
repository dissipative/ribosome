// Command benchsummary summarizes repeated Go benchmark samples.
// For each case, it reports the sample count, the median, the minimum,
// the maximum, and the relative spread. It makes no comparison claim.
//
// Usage:
//
//	go -C benchmark run ./cmd/benchsummary /path/to/raw.txt > summary.md
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// summary holds the samples of one benchmark case in input order.
type summary struct {
	name    string
	metrics map[string][]float64
}

// parseLine parses one benchmark result line. The line format is
// "BenchmarkName-N iterations value unit [value unit]...".
func parseLine(line string) (name string, metrics map[string]float64, ok bool) {
	fields := strings.Fields(line)
	if len(fields) < 4 || len(fields)%2 != 0 || !strings.HasPrefix(fields[0], "Benchmark") {
		return "", nil, false
	}
	if _, err := strconv.ParseInt(fields[1], 10, 64); err != nil {
		return "", nil, false
	}
	metrics = make(map[string]float64, (len(fields)-2)/2)
	for i := 2; i < len(fields); i += 2 {
		v, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return "", nil, false
		}
		metrics[fields[i+1]] = v
	}
	return fields[0], metrics, true
}

// parse returns the cases in first-appearance order and the header lines
// that describe the environment.
func parse(r io.Reader) ([]*summary, []string, error) {
	var cases []*summary
	var header []string
	index := map[string]*summary{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		for _, prefix := range []string{"goos:", "goarch:", "pkg:", "cpu:"} {
			if strings.HasPrefix(line, prefix) && !contains(header, line) {
				header = append(header, line)
			}
		}
		name, metrics, ok := parseLine(line)
		if !ok {
			continue
		}
		s := index[name]
		if s == nil {
			s = &summary{name: name, metrics: map[string][]float64{}}
			index[name] = s
			cases = append(cases, s)
		}
		for unit, v := range metrics {
			s.metrics[unit] = append(s.metrics[unit], v)
		}
	}
	return cases, header, scanner.Err()
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// stats returns the median, the minimum, and the maximum of the values.
func stats(values []float64) (median, min, max float64) {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	n := len(sorted)
	if n == 0 {
		return 0, 0, 0
	}
	if n%2 == 1 {
		median = sorted[n/2]
	} else {
		median = (sorted[n/2-1] + sorted[n/2]) / 2
	}
	return median, sorted[0], sorted[n-1]
}

// spread returns (max - min) / median as a percentage.
func spread(values []float64) float64 {
	median, min, max := stats(values)
	if median == 0 {
		return 0
	}
	return (max - min) / median * 100
}

func cell(values []float64, format string) string {
	if len(values) == 0 {
		return "n/a"
	}
	median, min, max := stats(values)
	return fmt.Sprintf(format+" ("+format+" to "+format+")", median, min, max)
}

func write(w io.Writer, cases []*summary, header []string) {
	fmt.Fprintln(w, "# Benchmark sample summary")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Each cell shows the median, with the minimum and maximum in parentheses.")
	fmt.Fprintln(w, "Spread is (maximum - minimum) / median for ns/op.")
	fmt.Fprintln(w)
	for _, line := range header {
		fmt.Fprintf(w, "- `%s`\n", line)
	}
	if len(header) > 0 {
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |")
	fmt.Fprintln(w, "| --- | --- | --- | --- | --- | --- | --- |")
	for _, s := range cases {
		ns := s.metrics["ns/op"]
		fmt.Fprintf(w, "| `%s` | %d | %s | %.1f%% | %s | %s | %s |\n",
			s.name, len(ns), cell(ns, "%.1f"), spread(ns),
			cell(s.metrics["MB/s"], "%.2f"), cell(s.metrics["B/op"], "%.0f"), cell(s.metrics["allocs/op"], "%.0f"))
	}
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: benchsummary raw.txt")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	cases, header, err := parse(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(cases) == 0 {
		fmt.Fprintln(os.Stderr, "no benchmark result lines")
		os.Exit(1)
	}
	write(os.Stdout, cases, header)
}
