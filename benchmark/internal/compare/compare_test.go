package compare

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitMix64KnownAnswer(t *testing.T) {
	rng := splitMix64{}
	for i, want := range []uint64{0xE220A8397B1DCDAF, 0x6E789E6AA1B965F4, 0x06C45D188009454F} {
		if got := rng.next(); got != want {
			t.Errorf("output %d: got %#x, want %#x", i, got, want)
		}
	}
}

func TestGenerate(t *testing.T) {
	spec := Input{Name: "x", Alphabet: "ACGT", Records: 20, Shortest: 59, Longest: 121, Stream: 9}
	name := filepath.Join(t.TempDir(), "x.fas")
	info, err := Generate(name, spec)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := Generate(name, spec); err != nil || again != info {
		t.Errorf("second call: got %+v and error %v, want %+v", again, err, info)
	}

	records := strings.Split(strings.TrimSuffix(string(data), "\n"), ">")[1:]
	bases, longest := 0, 0
	for _, record := range records {
		lines := strings.Split(strings.TrimSuffix(record, "\n"), "\n")[1:]
		for i, line := range lines {
			if len(line) != 60 && (i != len(lines)-1 || len(line) == 0 || len(line) > 60) {
				t.Errorf("a line has %d bases", len(line))
			}
		}
		sequence := strings.Join(lines, "")
		if strings.Trim(sequence, "ACGT") != "" || len(sequence) < spec.Shortest || len(sequence) > spec.Longest {
			t.Errorf("invalid sequence %q", sequence)
		}
		bases += len(sequence)
		if len(sequence) > longest {
			longest = len(sequence)
		}
	}
	if len(records) != spec.Records || bases != info.Bases || longest != info.Longest || int64(len(data)) != info.Bytes {
		t.Errorf("got %d records, %d bases, longest %d, %d bytes, want %d records and %+v", len(records), bases, longest, len(data), spec.Records, info)
	}
}

func TestCollect(t *testing.T) {
	for _, tc := range []struct {
		samples []int
		want    Statistic
	}{
		{[]int{3, 1, 2}, Statistic{Median: 2, Min: 1, Max: 3}},
		{[]int{4, 1, 3, 2}, Statistic{Median: 2.5, Min: 1, Max: 4}},
	} {
		if got := Collect(tc.samples, func(s int) float64 { return float64(s) }); got != tc.want {
			t.Errorf("%v: got %+v, want %+v", tc.samples, got, tc.want)
		}
	}
}
