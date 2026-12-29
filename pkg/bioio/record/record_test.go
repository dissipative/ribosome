package record

import (
	"testing"
	"unsafe"
)

// TestRecordSize keeps Record small. A program can hold millions of records, and
// each field of Record needs memory in all of them. A new field belongs to Metadata.
func TestRecordSize(t *testing.T) {
	const words = 4 // two for ID, one for Sequence, and one for Metadata
	if got, want := unsafe.Sizeof(Record{}), words*unsafe.Sizeof(uintptr(0)); got != want {
		t.Errorf("a record has %d bytes, want %d", got, want)
	}
}
