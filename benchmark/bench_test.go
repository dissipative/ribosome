package benchmark

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
)

var manifestPath = flag.String("manifest", "", "write the input and fixture manifest to this path after the run")

func TestMain(m *testing.M) {
	flag.Parse()
	code := m.Run()
	if *manifestPath != "" {
		if err := writeManifest(*manifestPath); err != nil {
			fmt.Fprintln(os.Stderr, "manifest:", err)
			if code == 0 {
				code = 1
			}
		}
	}
	os.Exit(code)
}

// used records the inputs and fixtures that the selected tests and benchmarks used.
var used = struct {
	sync.Mutex
	names map[string]bool
}{names: map[string]bool{}}

func markUsed(name string) {
	used.Lock()
	used.names[name] = true
	used.Unlock()
}

func isUsed(name string) string {
	used.Lock()
	defer used.Unlock()
	if used.names[name] {
		return "yes"
	}
	return "no"
}

// writeManifest writes one tab-separated line for each input and fixture.
// The first eight columns identify the content. The ninth column states
// whether the current selection used the item.
//
//	input   name alphabet length seed generator dna_sha256 rna_sha256 used
//	fixture name path     bytes  sha256 records bases     source     used
func writeManifest(path string) error {
	var b strings.Builder
	for _, in := range seqInputs {
		fmt.Fprintf(&b, "input\t%s\t%s\t%d\t%d\t%s\t%s\t%s\t%s\n",
			in.Name, in.Alphabet, len(in.DNA), in.Seed(), inputGenerator,
			sha256Hex([]byte(in.DNA)), sha256Hex([]byte(in.RNA)), isUsed(in.Name))
	}
	for _, f := range fastaFixtures {
		fixture, err := loadFixture(f)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "fixture\t%s\t%s\t%d\t%s\t%d\t%d\t%s\t%s\n",
			f.Name, "benchmark/"+f.Path, len(fixture.Data), sha256Hex(fixture.Data),
			len(fixture.Records), fixture.Bases, f.Source, isUsed(f.Name))
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// runCase runs one case. Preparation and the complete output check run
// before the timer starts. The final state check runs after the timer stops.
func runCase(b *testing.B, c opCase) {
	markUsed(c.Input)
	m, err := c.prepare()
	if err != nil {
		b.Fatalf("%s: prepare: %v", c.Name(), err)
	}
	if err := m.check(); err != nil {
		b.Fatalf("%s: preflight: %v", c.Name(), err)
	}
	b.ReportAllocs()
	if m.bytes > 0 {
		b.SetBytes(m.bytes)
	}
	b.ResetTimer()
	err = m.run(b.N)
	b.StopTimer()
	if err != nil {
		b.Fatalf("%s: run: %v", c.Name(), err)
	}
	if m.after != nil {
		if err := m.after(b.N); err != nil {
			b.Fatalf("%s: final state: %v", c.Name(), err)
		}
	}
}

func runCases(b *testing.B, cases []opCase) {
	for _, c := range cases {
		c := c
		b.Run(c.Sub(), func(b *testing.B) { runCase(b, c) })
	}
}

// TestCasePreflight runs the preflight of every benchmark case and a short
// unmeasured run. The race build skips cases where bio validation starts one
// goroutine per byte. The inline adapter tests cover those adapters under race.
func TestCasePreflight(t *testing.T) {
	for _, c := range allCases() {
		c := c
		t.Run(c.Name(), func(t *testing.T) {
			if raceEnabled && c.raceHeavy {
				t.Skip("bio validation starts one goroutine per sequence byte")
			}
			markUsed(c.Input)
			m, err := c.prepare()
			if err != nil {
				t.Fatalf("prepare: %v", err)
			}
			if err := m.check(); err != nil {
				t.Fatalf("preflight: %v", err)
			}
			n := 1
			if m.after != nil {
				n = 3
			}
			if err := m.run(n); err != nil {
				t.Fatalf("run: %v", err)
			}
			if m.after != nil {
				if err := m.after(n); err != nil {
					t.Fatalf("final state: %v", err)
				}
			}
		})
	}
}

func TestCaseNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range allCases() {
		if seen[c.Name()] {
			t.Errorf("duplicate case %s", c.Name())
		}
		seen[c.Name()] = true
		for _, part := range []string{c.Op, c.Impl, c.Input, c.Mode} {
			if part == "" || strings.ContainsAny(part, "/ \t") {
				t.Errorf("case %s: invalid name part %q", c.Name(), part)
			}
		}
	}
}
