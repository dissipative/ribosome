package cli

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio"
)

// Frames is the value of an option for reading frames.
type Frames []int

// UnmarshalFlag adds the frames of one option value to the list.
func (f *Frames) UnmarshalFlag(value string) error {
	for _, text := range strings.Split(value, ",") {
		frame, err := strconv.Atoi(text)
		switch {
		case err == nil && frame == 6:
			*f = append(*f, 1, 2, 3, -1, -2, -3)
		case err == nil && frame != 0 && -3 <= frame && frame <= 3:
			*f = append(*f, frame)
		default:
			return fmt.Errorf("%q is not a frame", text)
		}
	}
	return nil
}

// Check returns an error if a frame is in the list more than one time.
func (f Frames) Check() error {
	selected := map[int]bool{}
	for _, frame := range f {
		if selected[frame] {
			return fmt.Errorf("frame %d is selected more than one time", frame)
		}
		selected[frame] = true
	}
	return nil
}

// CheckLineWidth returns an error for an invalid maximum length of a line.
func CheckLineWidth(width int) error {
	if width < 0 {
		return fmt.Errorf("the line width %d is negative", width)
	}
	return nil
}

// IDEnd returns the position after the ID in the header of a record.
func IDEnd(record bioio.FASTARecord) int {
	id := record.ID()
	return bytes.Index(record.Header, id) + len(id)
}
