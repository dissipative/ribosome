// Package compare holds the inputs and the statistics that the comparisons of
// complete commands share.
package compare

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const baseSeed uint64 = 20261228

// GenerationRule describes the content of each generated file.
const GenerationRule = "splitmix64(seed); record length=shortest+next%(longest-shortest+1); byte=alphabet[next%len(alphabet)]; 60 bases in each line"

// Input describes one generated FASTA file. The files of a pair differ in
// the record count, and "one-record-large" has the bases of "long-large" in one record.
type Input struct {
	Name              string
	Alphabet          string
	Records           int
	Shortest, Longest int
	Stream            uint64
}

// Inputs are the FASTA files of all command comparisons.
var Inputs = []Input{
	{Name: "short-small", Alphabet: "ACGT", Records: 20_000, Shortest: 150, Longest: 450, Stream: 1},
	{Name: "short-large", Alphabet: "ACGT", Records: 100_000, Shortest: 150, Longest: 450, Stream: 2},
	{Name: "long-small", Alphabet: "ACGT", Records: 2, Shortest: 3_000_000, Longest: 3_000_000, Stream: 3},
	{Name: "long-large", Alphabet: "ACGT", Records: 10, Shortest: 3_000_000, Longest: 3_000_000, Stream: 4},
	{Name: "one-record-large", Alphabet: "ACGT", Records: 1, Shortest: 30_000_000, Longest: 30_000_000, Stream: 5},
	{Name: "very-short", Alphabet: "ACGT", Records: 300_000, Shortest: 9, Longest: 30, Stream: 6},
	{Name: "only-n", Alphabet: "N", Records: 2, Shortest: 3_000_000, Longest: 3_000_000, Stream: 7},
}

// Seed returns the generator seed of the file.
func (s Input) Seed() uint64 {
	return baseSeed + s.Stream
}

// Info is the measured content of a generated file.
type Info struct {
	Bases, Longest int
	Bytes          int64
	SHA256         string
}

// Generate writes the FASTA file of spec. The content depends only on spec.
func Generate(name string, spec Input) (Info, error) {
	f, err := os.Create(name)
	if err != nil {
		return Info{}, err
	}
	defer f.Close()
	h := sha256.New()
	w := bufio.NewWriterSize(io.MultiWriter(f, h), 1<<20)

	var info Info
	rng := splitMix64{state: spec.Seed()}
	for record := 1; record <= spec.Records; record++ {
		length := spec.Shortest + int(rng.next()%uint64(spec.Longest-spec.Shortest+1))
		info.Bases += length
		if length > info.Longest {
			info.Longest = length
		}
		fmt.Fprintf(w, ">%s_%d generated DNA, %d bases\n", spec.Name, record, length)
		for i := 0; i < length; i++ {
			if i > 0 && i%60 == 0 {
				w.WriteByte('\n')
			}
			w.WriteByte(spec.Alphabet[rng.next()%uint64(len(spec.Alphabet))])
		}
		w.WriteByte('\n')
	}
	// The writer keeps its first error.
	if err := w.Flush(); err != nil {
		return Info{}, err
	}
	stat, err := f.Stat()
	if err != nil {
		return Info{}, err
	}
	info.Bytes, info.SHA256 = stat.Size(), hex.EncodeToString(h.Sum(nil))
	return info, f.Close()
}

// WriteInputs generates the files of specs in the directory work. It writes the
// content and the checksum of each file to inputs.tsv in the directory out.
func WriteInputs(work, out string, specs []Input) error {
	manifest := "input\talphabet\trecords\tbases\tlongest_record\tbytes\tseed\tgeneration_rule\tsha256\n"
	for _, spec := range specs {
		info, err := Generate(filepath.Join(work, spec.Name+".fas"), spec)
		if err != nil {
			return err
		}
		manifest += fmt.Sprintf("%s\t%s\t%d\t%d\t%d\t%d\t%d\t%s\t%s\n",
			spec.Name, spec.Alphabet, spec.Records, info.Bases, info.Longest, info.Bytes, spec.Seed(), GenerationRule, info.SHA256)
	}
	return os.WriteFile(filepath.Join(out, "inputs.tsv"), []byte(manifest), 0o644)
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
