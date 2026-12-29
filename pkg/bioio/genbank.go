package bioio

import (
	"fmt"
	"io"

	"github.com/dissipative/ribosome/pkg/bioio/record"
)

// writeGenbank writes only the ID, the description, and the sequence.
func writeGenbank(writer io.Writer, sequences []record.Record) error {
	for _, seq := range sequences {
		_, err := fmt.Fprintf(writer, "LOCUS       %s\n", seq.ID)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(writer, "DEFINITION  %s\n", seq.Description)
		if err != nil {
			return err
		}

		_, err = fmt.Fprint(writer, "ORIGIN\n")
		if err != nil {
			return err
		}

		for i := 0; i < len(seq.Sequence.String()); i += 60 {
			end := i + 60
			if end > len(seq.Sequence.String()) {
				end = len(seq.Sequence.String())
			}
			_, err = fmt.Fprintf(writer, "%9d %s\n", i+1, seq.Sequence.String()[i:end])
			if err != nil {
				return err
			}
		}

		_, err = fmt.Fprint(writer, "//\n")
		if err != nil {
			return err
		}
	}

	return nil
}
