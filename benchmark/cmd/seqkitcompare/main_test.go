//go:build unix

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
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
	spec := inputSpec{name: "x", alphabet: "ACGT", records: 20, shortest: 59, longest: 121, stream: 9}
	name := filepath.Join(t.TempDir(), "x.fas")
	info, err := generate(name, spec)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := generate(name, spec); err != nil || again != info {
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
		if strings.Trim(sequence, "ACGT") != "" || len(sequence) < spec.shortest || len(sequence) > spec.longest {
			t.Errorf("invalid sequence %q", sequence)
		}
		bases += len(sequence)
		if len(sequence) > longest {
			longest = len(sequence)
		}
	}
	if len(records) != spec.records || bases != info.bases || longest != info.longest || int64(len(data)) != info.bytes {
		t.Errorf("got %d records, %d bases, longest %d, %d bytes, want %d records and %+v", len(records), bases, longest, len(data), spec.records, info)
	}
}

func TestCollect(t *testing.T) {
	value := func(u usage) float64 { return u.wall.Seconds() }
	for _, tc := range []struct {
		seconds []int
		want    statistic
	}{
		{[]int{3, 1, 2}, statistic{median: 2, min: 1, max: 3}},
		{[]int{4, 1, 3, 2}, statistic{median: 2.5, min: 1, max: 4}},
	} {
		var samples []usage
		for _, s := range tc.seconds {
			samples = append(samples, usage{wall: time.Duration(s) * time.Second})
		}
		if got := collect(samples, value); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%v: got %+v, want %+v", tc.seconds, got, tc.want)
		}
	}
}

func TestRunRejectsFailuresAndMessages(t *testing.T) {
	for _, script := range []string{"exit 3", "echo warning >&2", "echo sequence"} {
		if _, err := run("/bin/sh", []string{"-c", script}, true); err == nil {
			t.Errorf("no error for %q", script)
		}
	}
	u, err := run("/bin/sh", []string{"-c", `test "$GOMAXPROCS" = 1 && sleep 0.05`}, true)
	if err != nil || u.wall < 50*time.Millisecond || u.peak < 100_000 || u.peak > 1e9 {
		t.Errorf("got %+v and error %v", u, err)
	}
}
