package main

import (
	"strings"
	"testing"
)

func TestParseLine(t *testing.T) {
	for _, tc := range []struct {
		name, line, wantName string
		want                 map[string]float64
		ok                   bool
	}{
		{
			name:     "all metrics",
			line:     "BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8   \t 1000\t  95.5 ns/op\t1047.12 MB/s\t   0 B/op\t   0 allocs/op",
			wantName: "BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8",
			want:     map[string]float64{"ns/op": 95.5, "MB/s": 1047.12, "B/op": 0, "allocs/op": 0},
			ok:       true,
		},
		{
			name:     "time only",
			line:     "BenchmarkX-4 10 12 ns/op",
			wantName: "BenchmarkX-4",
			want:     map[string]float64{"ns/op": 12},
			ok:       true,
		},
		{name: "header line", line: "goos: darwin"},
		{name: "status line", line: "ok  \tgithub.com/dissipative/ribosome/benchmark\t12.3s"},
		{name: "failure line", line: "--- FAIL: BenchmarkX"},
		{name: "missing unit", line: "BenchmarkX-4 10 12 ns/op 5"},
		{name: "bad iteration count", line: "BenchmarkX-4 ten 12 ns/op"},
		{name: "bad value", line: "BenchmarkX-4 10 fast ns/op"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name, metrics, ok := parseLine(tc.line)
			if ok != tc.ok || name != tc.wantName || len(metrics) != len(tc.want) {
				t.Fatalf("got %q, %v, %v", name, metrics, ok)
			}
			for unit, v := range tc.want {
				if metrics[unit] != v {
					t.Errorf("%s: got %v, want %v", unit, metrics[unit], v)
				}
			}
		})
	}
}

func TestStatsAndSpread(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		values                []float64
		median, min, max, pct float64
	}{
		{name: "odd count", values: []float64{30, 10, 20}, median: 20, min: 10, max: 30, pct: 100},
		{name: "even count", values: []float64{4, 1, 3, 2}, median: 2.5, min: 1, max: 4, pct: 120},
		{name: "equal samples", values: []float64{5, 5, 5, 5, 5}, median: 5, min: 5, max: 5, pct: 0},
		{name: "no samples", values: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			median, min, max := stats(tc.values)
			if median != tc.median || min != tc.min || max != tc.max {
				t.Fatalf("got %v, %v, %v", median, min, max)
			}
			if got := spread(tc.values); got != tc.pct {
				t.Fatalf("spread: got %v, want %v", got, tc.pct)
			}
		})
	}
}

func TestParseGroupsSamples(t *testing.T) {
	raw := strings.Join([]string{
		"goos: darwin",
		"goarch: arm64",
		"BenchmarkA-8 10 30 ns/op 8 B/op 1 allocs/op",
		"BenchmarkB-8 10 5 ns/op",
		"BenchmarkA-8 10 10 ns/op 8 B/op 1 allocs/op",
		"goos: darwin",
		"BenchmarkA-8 10 20 ns/op 8 B/op 1 allocs/op",
		"PASS",
	}, "\n")
	cases, header, err := parse(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(header) != 2 || len(cases) != 2 || cases[0].name != "BenchmarkA-8" || cases[1].name != "BenchmarkB-8" {
		t.Fatalf("header %v, %d cases", header, len(cases))
	}
	if got := cases[0].metrics["ns/op"]; len(got) != 3 || got[0] != 30 || got[1] != 10 || got[2] != 20 {
		t.Fatalf("samples: %v", got)
	}
	var out strings.Builder
	write(&out, cases, header)
	for _, want := range []string{
		"| `BenchmarkA-8` | 3 | 20.0 (10.0 to 30.0) | 100.0% | n/a | 8 (8 to 8) | 1 (1 to 1) |",
		"| `BenchmarkB-8` | 1 | 5.0 (5.0 to 5.0) | 0.0% | n/a | n/a | n/a |",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("summary lacks %q:\n%s", want, out.String())
		}
	}
}
