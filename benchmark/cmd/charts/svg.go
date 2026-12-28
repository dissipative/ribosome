package main

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
)

// chart is a set of horizontal bar pairs. Each panel has its own axis, which
// starts at zero, and all panels share the rows.
type chart struct {
	title  string
	series [2]string
	panels []string // the measure of each panel
	groups []group
	notes  []string
}

type group struct {
	title string
	rows  []row
}

type row struct {
	label  string
	values [][2]float64 // one pair for each panel
}

// Sizes in pixels.
const (
	width      = 860
	margin     = 24
	labelWidth = 180 // the row labels at the left
	valueWidth = 48  // the number after the longest bar
	panelGap   = 24
	barHeight  = 9
	rowHeight  = 30
	headHeight = 28 // the title of a group
)

// The drawing has its own background, so the text is readable on each page.
const style = `<style>
.surface{fill:#ffffff}.grid{stroke:#e4e4e4}.axis{stroke:#9c9c9c}
.first{fill:#257de0}.second{fill:#f47230}
text{font:12px -apple-system,"Segoe UI",Helvetica,Arial,sans-serif;fill:#191919}
.title{font-size:16px;font-weight:600}.head{font-weight:600}.muted{fill:#666666}.small{font-size:11px}
@media (prefers-color-scheme:dark){
.surface{fill:#191919}.grid{stroke:#383838}.axis{stroke:#757575}
.first{fill:#338ced}.second{fill:#e76624}
text{fill:#efefef}.muted{fill:#9c9c9c}
}
</style>
`

func (c chart) svg() string {
	var b strings.Builder
	text := func(x, y float64, class, anchor, s string) {
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" class="%s" text-anchor="%s">%s</text>`+"\n", x, y, class, anchor, html.EscapeString(s))
	}

	const top = 118.0 // the first group
	bottom := top
	for _, g := range c.groups {
		bottom += headHeight + rowHeight*float64(len(g.rows))
	}
	height := bottom + 40 + 16*float64(len(c.notes))

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%.0f" viewBox="0 0 %d %.0f" role="img" aria-labelledby="title">`+"\n", width, height, width, height)
	fmt.Fprintf(&b, "<title id=\"title\">%s</title>\n", html.EscapeString(c.title))
	b.WriteString(style)
	fmt.Fprintf(&b, `<rect class="surface" width="%d" height="%.0f" rx="6"/>`+"\n", width, height)
	text(margin, 36, "title", "start", c.title)

	// The legend is above the first panel.
	x := float64(margin + labelWidth)
	for i, name := range c.series {
		fmt.Fprintf(&b, `<rect class="%s" x="%.1f" y="54" width="12" height="12" rx="2"/>`+"\n", class(i), x)
		text(x+18, 64, "", "start", name)
		x += 18 + 7*float64(len(name)) + 24
	}

	count := float64(len(c.panels))
	panelWidth := (width - 2*margin - labelWidth - panelGap*(count-1)) / count
	for p, measure := range c.panels {
		left := margin + labelWidth + float64(p)*(panelWidth+panelGap)
		highest := 0.0
		for _, g := range c.groups {
			for _, r := range g.rows {
				highest = math.Max(highest, math.Max(r.values[p][0], r.values[p][1]))
			}
		}
		step := tickStep(highest)
		end := step * math.Ceil(highest/step)
		scale := (panelWidth - valueWidth) / end

		text(left, 98, "head", "start", measure)
		for tick := 0.0; tick <= end; tick += step {
			line := "grid"
			if tick == 0 {
				line = "axis"
			}
			// The lines stop at the group titles.
			y := top
			for _, g := range c.groups {
				y += headHeight
				fmt.Fprintf(&b, `<path class="%s" d="M%.1f %.1fv%d"/>`+"\n", line, left+tick*scale, y-4, rowHeight*len(g.rows))
				y += rowHeight * float64(len(g.rows))
			}
			text(left+tick*scale, bottom+12, "muted small", "middle", number(tick))
		}
		y := top
		for _, g := range c.groups {
			y += headHeight
			for _, r := range g.rows {
				for i, value := range r.values[p] {
					barTop := y + float64(i*(barHeight+2)) // a gap of 2 pixels between the bars
					fmt.Fprintf(&b, `<path class="%s" d="%s"/>`+"\n", class(i), bar(left, barTop, value*scale))
					text(left+value*scale+5, barTop+barHeight-0.5, "small", "start", number(value))
				}
				y += rowHeight
			}
		}
	}

	y := top
	for _, g := range c.groups {
		text(margin, y+18, "muted", "start", g.title)
		y += headHeight
		for _, r := range g.rows {
			text(margin, y+14, "", "start", r.label)
			y += rowHeight
		}
	}
	for i, note := range c.notes {
		text(margin, bottom+40+16*float64(i), "muted small", "start", note)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func class(series int) string {
	return [2]string{"first", "second"}[series]
}

// bar returns the path of a bar that starts at the axis and has a round end.
func bar(x, y, length float64) string {
	radius := math.Min(3, length)
	return fmt.Sprintf("M%.1f %.1fh%.1fa%.1f %.1f 0 0 1 %.1f %.1fv%.1fa%.1f %.1f 0 0 1 %.1f %.1fh%.1fz",
		x, y, length-radius, radius, radius, radius, radius, barHeight-2*radius, radius, radius, -radius, radius, radius-length)
}

// tickStep returns a step of 1, 2, or 5 times a power of ten with at most five steps up to max.
func tickStep(max float64) float64 {
	step := math.Pow(10, math.Floor(math.Log10(max))-1)
	for _, factor := range []float64{1, 2, 5, 10, 20, 50} {
		if max <= 5*factor*step {
			return factor * step
		}
	}
	return 100 * step
}

// number formats a value with one decimal place below 10 and with thousands separators.
func number(value float64) string {
	if value != math.Trunc(value) && value < 10 {
		return strconv.FormatFloat(value, 'f', 1, 64)
	}
	s := strconv.FormatFloat(value, 'f', 0, 64)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
