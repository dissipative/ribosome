package bioio

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
)

// referenceFASTA parses FASTA text line by line from the rules in
// docs/v0.1-contract.md. It shares no code with FASTAReader. It returns the
// records before the first malformed line, and that line with its cause.
func referenceFASTA(data []byte) (records []FASTARecord, line int, cause error) {
	lines := strings.Split(string(data), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i, text := range lines {
		text = strings.TrimSpace(text)
		switch {
		case text == "":
		case text == ">":
			return records, i + 1, ErrEmptyHeader
		case strings.HasPrefix(text, ">"):
			records = append(records, FASTARecord{Header: []byte(text[1:]), Line: i + 1})
		case len(records) == 0:
			return nil, i + 1, ErrMissingHeader
		default:
			last := &records[len(records)-1]
			last.Sequence = append(last.Sequence, withoutNumbering(text)...)
		}
	}
	return records, 0, nil
}

// withoutNumbering removes ASCII whitespace and digits from text.
func withoutNumbering(text string) string {
	var kept strings.Builder
	for i := 0; i < len(text); i++ {
		if strings.IndexByte(" \t\n\v\f\r0123456789", text[i]) < 0 {
			kept.WriteByte(text[i])
		}
	}
	return kept.String()
}

// legacyRecord is a record of legacyReadFASTA.
type legacyRecord struct{ id, sequence string }

// legacyReadFASTA is the implementation of ReadFASTAStream before FASTAReader.
// The sequence text has its source case.
func legacyReadFASTA(reader io.Reader) ([]legacyRecord, error) {
	var records []legacyRecord
	scanner := bufio.NewScanner(reader)
	var currentID string
	var currentSeq strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if len(line) == 0 {
			continue
		}
		if line[0] == '>' {
			if currentID != "" {
				records = append(records, legacyRecord{currentID, currentSeq.String()})
				currentSeq.Reset()
			}
			currentID = line[1:]
		} else {
			currentSeq.WriteString(line)
		}
	}
	if currentID != "" {
		records = append(records, legacyRecord{currentID, currentSeq.String()})
	}
	return records, scanner.Err()
}

// readAll returns copies of all records and the first error other than io.EOF.
func readAll(reader *FASTAReader) ([]FASTARecord, error) {
	var records []FASTARecord
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return records, nil
		}
		if err != nil {
			return records, err
		}
		records = append(records, record.Copy())
	}
}

func checkRecords(t *testing.T, got, want []FASTARecord) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d records, want %d", len(got), len(want))
	}
	for i := range want {
		if !bytes.Equal(got[i].Header, want[i].Header) || !bytes.Equal(got[i].Sequence, want[i].Sequence) {
			t.Fatalf("record %d is %q %q, want %q %q", i, got[i].Header, got[i].Sequence, want[i].Header, want[i].Sequence)
		}
		if got[i].Line != want[i].Line {
			t.Fatalf("record %d has line %d, want %d", i, got[i].Line, want[i].Line)
		}
	}
}
