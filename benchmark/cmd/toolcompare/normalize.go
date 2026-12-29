//go:build unix

package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"sort"
	"strings"
)

// form is one normalized content of an output file. Tools with equal content
// have the same checksum for the same form name. The normalization is not timed.
type form struct {
	name  string
	write func(records []inputRecord, output string, w io.Writer) error
}

func (f form) normalize(records []inputRecord, output string) (string, error) {
	h := sha256.New()
	w := bufio.NewWriterSize(h, 1<<16)
	if err := f.write(records, output, w); err != nil {
		return "", err
	}
	if err := w.Flush(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// inputRecord describes one record of the input.
type inputRecord struct {
	id, description string
	length          int
}

func readIndex(name string) ([]inputRecord, error) {
	var records []inputRecord
	err := readFASTA(name, func(header string, sequence []byte) error {
		id, description, _ := strings.Cut(header, " ")
		records = append(records, inputRecord{id, description, len(sequence)})
		return nil
	})
	return records, err
}

// readFASTA calls each for every record. The sequence is valid until each
// returns. The function does not use the reader of Ribosome.
func readFASTA(name string, each func(header string, sequence []byte) error) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	header, found := "", false
	var sequence []byte
	for {
		line, err := r.ReadSlice('\n')
		if err != nil && (err != io.EOF || len(line) > 0) {
			return fmt.Errorf("%s: a line has no end: %v", name, err)
		}
		if err == io.EOF || line[0] == '>' {
			if found {
				if err := each(header, sequence); err != nil {
					return err
				}
			}
			if err == io.EOF {
				return nil
			}
			header, found, sequence = string(line[1:len(line)-1]), true, sequence[:0]
			continue
		}
		if !found {
			return fmt.Errorf("%s: text before the first header", name)
		}
		sequence = append(sequence, line[:len(line)-1]...)
	}
}

// sameText is the form of outputs that must be equal without a normalization.
var sameText = form{"text", func(_ []inputRecord, output string, w io.Writer) error {
	f, err := os.Open(output)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}}

// sortedRecords is the form of outputs with equal records in any order.
var sortedRecords = form{"sorted records", func(_ []inputRecord, output string, w io.Writer) error {
	var sums []string
	err := readFASTA(output, func(header string, sequence []byte) error {
		h := sha256.New()
		fmt.Fprintf(h, "%s\n%s\n", header, sequence)
		sums = append(sums, string(h.Sum(nil)))
		return nil
	})
	if err != nil {
		return err
	}
	if len(sums) == 0 {
		return fmt.Errorf("%s has no record", output)
	}
	sort.Strings(sums)
	for _, sum := range sums {
		if _, err := io.WriteString(w, sum); err != nil {
			return err
		}
	}
	return nil
}}

// totals is the form of an output with the number of records and bases. The
// output must be equal to the numbers of the input.
var totals = form{"totals", func(records []inputRecord, output string, w io.Writer) error {
	bases := 0
	for _, record := range records {
		bases += record.length
	}
	text, err := os.ReadFile(output)
	if want := fmt.Sprintf("%d %d\n", len(records), bases); err == nil && string(text) != want {
		err = fmt.Errorf("got %q, want %q", text, want)
	}
	if err == nil {
		_, err = w.Write(text)
	}
	return err
}}

// contentHash returns the FNV-1a checksum of all headers and sequences.
func contentHash(input string) (string, error) {
	h := fnv.New64a()
	err := readFASTA(input, func(header string, sequence []byte) error {
		_, err := fmt.Fprintf(h, "%s\n%s\n", header, sequence)
		return err
	})
	return fmt.Sprintf("%016x\n", h.Sum64()), err
}

// completeFrames is the form of outputs with the headers of "ribo translate
// --append-frame". It ignores only the line width.
var completeFrames = form{"frames", func(_ []inputRecord, output string, w io.Writer) error {
	return readFASTA(output, func(header string, protein []byte) error {
		return writeFrame(w, header, protein)
	})
}}

func writeFrame(w io.Writer, header string, protein []byte) error {
	_, err := fmt.Fprintf(w, ">%s\n%s\n", header, protein)
	return err
}

// frameNumbers are the frames of an output with all six frames, in order.
var frameNumbers = []int{1, 2, 3, -1, -2, -3}

// codons returns the number of complete codons in a frame of a sequence, and
// the number of bases after the last one.
func codons(length, frame int) (complete, partial int) {
	bases := max(length-max(frame, -frame)+1, 0)
	return bases / 3, bases % 3
}

// transeqFrames converts the output of transeq to the form completeFrames.
// transeq names the frames _1 to _6. It writes one more symbol for a partial
// codon at the end, which the conversion removes.
//
// With -alternative, the reverse frame -k starts at base k of the reverse
// complement, as in Ribosome. Without it, frame -k has the codons of frame k,
// so the three reverse proteins have a different order.
func transeqFrames(option string, alternative bool) form {
	count := 1
	if option == "6" {
		count = len(frameNumbers)
	}
	return form{completeFrames.name, func(records []inputRecord, output string, w io.Writer) error {
		n := 0
		var proteins [6]bytes.Buffer // proteins of one record in the order of frameNumbers
		err := readFASTA(output, func(header string, protein []byte) error {
			if n == len(records)*count {
				return fmt.Errorf("the output has more than %d proteins", n)
			}
			record, number := records[n/count], n%count
			n++
			if want := strings.TrimSpace(fmt.Sprintf("%s_%d %s", record.id, number+1, record.description)); header != want {
				return fmt.Errorf("header %q, want %q", header, want)
			}
			target := number
			complete, partial := codons(record.length, frameNumbers[number])
			if number >= 3 && !alternative {
				// The bases after the last codon of frame k come before the first
				// codon of frame -k. The bases before frame k come after it.
				target, partial = 3+partial, number-3
			}
			if want := complete + min(partial, 1); len(protein) != want {
				return fmt.Errorf("%s: %d symbols, want %d", header, len(protein), want)
			}
			proteins[target].Write(protein[:complete])
			if number < count-1 {
				return nil
			}
			for i, frame := range frameNumbers[:count] {
				if err := writeFrame(w, fmt.Sprintf("%s_frame=%d %s", record.id, frame, record.description), proteins[i].Bytes()); err != nil {
					return err
				}
				proteins[i].Reset()
			}
			return nil
		})
		if err == nil && n != len(records)*count {
			err = fmt.Errorf("the output has %d proteins, want %d", n, len(records)*count)
		}
		return err
	}}
}
