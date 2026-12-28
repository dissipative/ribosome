//go:build unix

package main

import (
	"fmt"
	"sort"
	"strings"
)

// result holds the samples of one case for both commands.
type result struct {
	setting, input, frames string
	usage                  map[string][]usage
}

// summarize returns one table for each thread setting, in measurement order.
func summarize(cases []*result) string {
	var b strings.Builder
	b.WriteString("# Comparison of ribosome translate and seqkit translate\n\n")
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
		rWall, sWall := collect(r, wall), collect(s, wall)
		fmt.Fprintf(&b, "| `%s` | %s | %d | %s | %s | %.2f | %.3f | %.3f | %s | %s |\n",
			c.input, c.frames, len(r), rWall.format("%.3f"), sWall.format("%.3f"), sWall.median/rWall.median,
			collect(r, cpu).median, collect(s, cpu).median, collect(r, peak).format("%.1f"), collect(s, peak).format("%.1f"))
	}
	return b.String()
}

type statistic struct {
	median, min, max float64
}

func (s statistic) format(verb string) string {
	return fmt.Sprintf(verb+" ("+verb+" to "+verb+")", s.median, s.min, s.max)
}

func collect(samples []usage, value func(usage) float64) statistic {
	values := make([]float64, len(samples))
	for i, u := range samples {
		values[i] = value(u)
	}
	sort.Float64s(values)
	n := len(values)
	return statistic{median: (values[(n-1)/2] + values[n/2]) / 2, min: values[0], max: values[n-1]}
}
