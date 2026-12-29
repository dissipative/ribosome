//go:build unix

package main

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

// segments is the form of all regions between stop codons in six frames, with
// at least shortest amino acids. The positions of all regions with one amino
// acid or more also give the positions of the stop codons. This form then holds
// the content of the complete frames.
//
// The function reads an output with the form completeFrames. If parse is not
// nil, it reads the output of a tool that writes one record for each region.
func segments(shortest int, parse func(header string, codons int) (region, error)) form {
	name := fmt.Sprintf("segments of %d or more", shortest)
	if parse != nil {
		return form{name, func(records []inputRecord, output string, w io.Writer) error {
			return writeRegions(records, output, w, parse)
		}}
	}
	return form{name, func(records []inputRecord, output string, w io.Writer) error {
		return readFASTA(output, func(header string, protein []byte) error {
			name, _, _ := strings.Cut(header, " ")
			for start := 0; start < len(protein); {
				end := bytes.IndexByte(protein[start:], '*')
				if end < 0 {
					end = len(protein) - start
				}
				if end >= shortest {
					if err := writeSegment(w, name, start, string(protein[start:start+end])); err != nil {
						return err
					}
				}
				start += end + 1
			}
			return nil
		})
	}}
}

func writeSegment(w io.Writer, name string, codon int, protein string) error {
	_, err := fmt.Fprintf(w, "%s %d %s\n", name, codon, protein)
	return err
}

// region is the header of a region between stop codons.
type region struct {
	id, description string
	left, right     int // first and last base in the forward strand, from 1
	reverse         bool
	frame           int // 1 to 6 for the frames of frameNumbers, or 0 if the tool uses other numbers
}

var eslHeader = regexp.MustCompile(`^orf\d+ source=(\S+) coords=(\d+)\.\.(\d+) length=(\d+) frame=([1-6]) desc=(.*)$`)

// parseESL reads a header of esl-translate. Its frames 4, 5, and 6 are the
// frames -1, -2, and -3.
func parseESL(header string, codons int) (region, error) {
	match := eslHeader.FindStringSubmatch(header)
	if match == nil {
		return region{}, fmt.Errorf("unknown header %q", header)
	}
	r := region{id: match[1], description: match[6]}
	var length int
	if _, err := fmt.Sscan(strings.Join(match[2:6], " "), &r.left, &r.right, &length, &r.frame); err != nil {
		return region{}, err
	}
	if length != codons {
		return region{}, fmt.Errorf("header %q: the protein has %d amino acids", header, codons)
	}
	if r.reverse = r.frame > 3; r.reverse {
		r.left, r.right = r.right, r.left
	}
	return r, nil
}

var orfmHeader = regexp.MustCompile(`^(\S+)_(\d+)_([1-6])_\d+(?: (.*))?$`)

// parseOrfM reads a header of OrfM. It gives the first base of the region in
// the forward strand. The frames 4, 5, and 6 also count from this base, so they
// are not the frames -1, -2, and -3.
func parseOrfM(header string, codons int) (region, error) {
	match := orfmHeader.FindStringSubmatch(header)
	if match == nil {
		return region{}, fmt.Errorf("unknown header %q", header)
	}
	r := region{id: match[1], description: match[4]}
	var frame int
	if _, err := fmt.Sscan(match[2]+" "+match[3], &r.left, &frame); err != nil {
		return region{}, err
	}
	r.right, r.reverse = r.left+3*codons-1, frame > 3
	if (r.left-1)%3 != (frame-1)%3 {
		return region{}, fmt.Errorf("header %q: the frame does not agree with the position", header)
	}
	return r, nil
}

// writeRegions writes the regions of an output in the order of the records, the
// frames, and the positions. The tools write them in the order of their search.
func writeRegions(records []inputRecord, output string, w io.Writer, parse func(string, int) (region, error)) error {
	sorter := regionSorter{records: records, w: w}
	err := readFASTA(output, func(header string, protein []byte) error {
		r, err := parse(header, len(protein))
		if err != nil {
			return err
		}
		if err := sorter.moveTo(r.id); err != nil {
			return err
		}
		frame, codon, ok := r.position(records[sorter.current], len(protein))
		if !ok {
			return fmt.Errorf("header %q does not agree with the region or with the input", header)
		}
		sorter.frames[frame] = append(sorter.frames[frame], segment{codon, string(protein)})
		return nil
	})
	if err != nil {
		return err
	}
	return sorter.flush()
}

// position returns the index of the frame in frameNumbers and the first codon.
// The last result is false if the header does not agree with the input record or
// with the number of codons.
func (r region) position(record inputRecord, codons int) (frame, codon int, ok bool) {
	first := r.left - 1 // position in the strand of the region
	if r.reverse {
		first, frame = record.length-r.right, 3
	}
	frame += first % 3
	inside := r.left >= 1 && r.right <= record.length && r.right-r.left+1 == 3*codons
	return frame, first / 3, inside && r.description == record.description && (r.frame == 0 || r.frame == frame+1)
}

// segment is one region in the order of its frame.
type segment struct {
	codon   int
	protein string
}

// regionSorter collects the regions of one record.
type regionSorter struct {
	records []inputRecord
	w       io.Writer
	current int // the index of the record
	frames  [6][]segment
}

// moveTo writes the regions of the current record if id is a later record.
func (s *regionSorter) moveTo(id string) error {
	if id == s.records[s.current].id {
		return nil
	}
	if err := s.flush(); err != nil {
		return err
	}
	for id != s.records[s.current].id {
		if s.current++; s.current == len(s.records) {
			return fmt.Errorf("record %q is not in the order of the input", id)
		}
	}
	return nil
}

func (s *regionSorter) flush() error {
	for i, regions := range s.frames {
		sort.Slice(regions, func(a, b int) bool { return regions[a].codon < regions[b].codon })
		for _, r := range regions {
			if err := writeSegment(s.w, fmt.Sprintf("%s_frame=%d", s.records[s.current].id, frameNumbers[i]), r.codon, r.protein); err != nil {
				return err
			}
		}
		s.frames[i] = regions[:0]
	}
	return nil
}
