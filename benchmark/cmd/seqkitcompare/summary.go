//go:build unix

package main

import (
	"fmt"
	"strings"

	"github.com/dissipative/ribosome/benchmark/internal/compare"
)

// result holds the samples of one case for both commands.
type result struct {
	setting, input, frames string
	usage                  map[string][]usage
}

// summarize returns one table for each thread setting, in measurement order.
func summarize(cases []*result) string {
	var b strings.Builder
	b.WriteString("# Comparison of ribo translate and seqkit translate\n\n")
	b.WriteString("Values are medians, with the minimum and the maximum in parentheses.\n")
	b.WriteString("The time ratio is SeqKit divided by Ribosome. Peak memory is the maximum resident set size of the process.\n")
	setting := ""
	for _, c := range cases {
		if c.setting != setting {
			setting = c.setting
			fmt.Fprintf(&b, "\n## Threads: %s\n\n", setting)
			b.WriteString("| Input | Frames | Samples | Ribosome s | SeqKit s | Time ratio | Ribosome CPU s | SeqKit CPU s | Ribosome peak MB | SeqKit peak MB |\n")
			b.WriteString("| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		}
		r, s := c.usage["ribosome"], c.usage["seqkit"]
		wall := func(u usage) float64 { return u.wall.Seconds() }
		cpu := func(u usage) float64 { return (u.user + u.system).Seconds() }
		peak := func(u usage) float64 { return float64(u.peak) / 1e6 }
		rWall, sWall := compare.Collect(r, wall), compare.Collect(s, wall)
		fmt.Fprintf(&b, "| `%s` | %s | %d | %s | %s | %.2f | %.3f | %.3f | %s | %s |\n",
			c.input, c.frames, len(r), rWall.Format("%.3f"), sWall.Format("%.3f"), sWall.Median/rWall.Median,
			compare.Collect(r, cpu).Median, compare.Collect(s, cpu).Median, compare.Collect(r, peak).Format("%.1f"), compare.Collect(s, peak).Format("%.1f"))
	}
	return b.String()
}
