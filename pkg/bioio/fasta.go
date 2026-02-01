package bioio

import (
	"bufio"
	"fmt"
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"io"
	"strings"
)

func ReadFASTAStream(reader io.Reader) ([]record.Record, error) {
	var sequences []record.Record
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
				sequences = append(sequences, record.Record{ID: currentID, Sequence: record.NewSequence(currentSeq.String())})
				currentSeq.Reset()
			}
			currentID = line[1:]
		} else {
			currentSeq.WriteString(line)
		}
	}

	if currentID != "" {
		sequences = append(sequences, record.Record{ID: currentID, Sequence: record.NewSequence(currentSeq.String())})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return sequences, nil
}

func writeFASTA(writer io.Writer, sequences []record.Record) error {
	for _, seq := range sequences {
		_, err := fmt.Fprintf(writer, ">%s\n%s\n", seq.ID, seq.Sequence)
		if err != nil {
			return err
		}
	}

	return nil
}
