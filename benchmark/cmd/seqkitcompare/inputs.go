//go:build unix

package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

const baseSeed uint64 = 20261228

const generationRule = "splitmix64(seed); record length=shortest+next%(longest-shortest+1); byte=alphabet[next%len(alphabet)]; 60 bases in each line"

// inputSpec describes one generated FASTA file. The files of a pair differ in
// the record count, and "one-record-large" has the bases of "long-large" in one record.
type inputSpec struct {
	name              string
	alphabet          string
	records           int
	shortest, longest int
	stream            uint64
}

var inputSpecs = []inputSpec{
	{name: "short-small", alphabet: "ACGT", records: 20_000, shortest: 150, longest: 450, stream: 1},
	{name: "short-large", alphabet: "ACGT", records: 100_000, shortest: 150, longest: 450, stream: 2},
	{name: "long-small", alphabet: "ACGT", records: 2, shortest: 3_000_000, longest: 3_000_000, stream: 3},
	{name: "long-large", alphabet: "ACGT", records: 10, shortest: 3_000_000, longest: 3_000_000, stream: 4},
	{name: "one-record-large", alphabet: "ACGT", records: 1, shortest: 30_000_000, longest: 30_000_000, stream: 5},
	{name: "very-short", alphabet: "ACGT", records: 300_000, shortest: 9, longest: 30, stream: 6},
	{name: "only-n", alphabet: "N", records: 2, shortest: 3_000_000, longest: 3_000_000, stream: 7},
}

func (s inputSpec) seed() uint64 {
	return baseSeed + s.stream
}

// inputInfo is the measured content of a generated file.
type inputInfo struct {
	bases, longest int
	bytes          int64
	sha256         string
}

// generate writes the FASTA file of spec. The content depends only on spec.
func generate(name string, spec inputSpec) (inputInfo, error) {
	f, err := os.Create(name)
	if err != nil {
		return inputInfo{}, err
	}
	defer f.Close()
	h := sha256.New()
	w := bufio.NewWriterSize(io.MultiWriter(f, h), 1<<20)

	var info inputInfo
	rng := splitMix64{state: spec.seed()}
	for record := 1; record <= spec.records; record++ {
		length := spec.shortest + int(rng.next()%uint64(spec.longest-spec.shortest+1))
		info.bases += length
		if length > info.longest {
			info.longest = length
		}
		fmt.Fprintf(w, ">%s_%d generated DNA, %d bases\n", spec.name, record, length)
		for i := 0; i < length; i++ {
			if i > 0 && i%60 == 0 {
				w.WriteByte('\n')
			}
			w.WriteByte(spec.alphabet[rng.next()%uint64(len(spec.alphabet))])
		}
		w.WriteByte('\n')
	}
	// The writer keeps its first error.
	if err := w.Flush(); err != nil {
		return inputInfo{}, err
	}
	stat, err := f.Stat()
	if err != nil {
		return inputInfo{}, err
	}
	info.bytes, info.sha256 = stat.Size(), hex.EncodeToString(h.Sum(nil))
	return info, f.Close()
}

// splitMix64 is the generator of benchmark/sequences.go. Its output does not
// depend on the Go version.
type splitMix64 struct {
	state uint64
}

func (s *splitMix64) next() uint64 {
	s.state += 0x9E3779B97F4A7C15
	z := s.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}
