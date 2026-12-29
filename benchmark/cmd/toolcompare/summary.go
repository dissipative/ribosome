//go:build unix

package main

import (
	"fmt"
	"strings"

	"github.com/dissipative/ribosome/benchmark/internal/compare"
)

var titles = map[string]string{
	"start":     "Process start: one record of nine bases",
	"translate": "FASTA to protein FASTA, one thread",
	"revcomp":   "Reverse complement of FASTA, one thread",
	"read":      "FASTA read, one thread",
	"threads":   "FASTA to protein FASTA, Ribosome with 1 or more threads and SeqKit with 4 threads",
	"orfs":      "ORF search in the forward strand, one thread",
	// The peak memory is the value of the largest process of orfipy.
	"orfs-parallel": "ORF search in the forward strand, without a limit for threads and processes",
}

// summarize returns one table for each group of cases, in measurement order.
func summarize(cases []*testCase) string {
	var b strings.Builder
	b.WriteString("# Comparison of Ribosome with tools in other languages\n\n")
	b.WriteString("Values are medians, with the minimum and the maximum in parentheses.\n")
	b.WriteString("The time ratio is the tool divided by the first tool of the case. A ratio below 1 shows a faster tool.\n")
	b.WriteString("Peak memory is the maximum resident set size of the process.\n")
	table := ""
	for _, c := range cases {
		if c.table != table {
			table = c.table
			fmt.Fprintf(&b, "\n## %s\n\n", titles[table])
			b.WriteString("| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |\n")
			b.WriteString("| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |\n")
		}
		wall := func(u usage) float64 { return u.wall.Seconds() * 1e3 }
		cpu := func(u usage) float64 { return (u.user + u.system).Seconds() * 1e3 }
		peak := func(u usage) float64 { return float64(u.peak) / 1e6 }
		first := compare.Collect(c.usage[c.tools[0].name], wall).Median
		for _, t := range c.tools {
			samples := c.usage[t.name]
			time := compare.Collect(samples, wall)
			fmt.Fprintf(&b, "| `%s` | %s | %s | %d | %s | %.2f | %.1f | %s |\n", c.input, c.work, t.name, len(samples),
				time.Format("%.1f"), time.Median/first, compare.Collect(samples, cpu).Median, compare.Collect(samples, peak).Format("%.1f"))
		}
	}
	return b.String()
}
