// Package tables implements the command "ribo tables".
package tables

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/sequence"
)

const description = `List the genetic code tables of NCBI, or show the start and stop codons of one table.
The ID is the value for the option --transl-table of the other commands.

Tabs separate the columns.

Exit codes: 0 success, 1 output error, 2 usage error.`

var command = cli.Command{Name: "ribo tables", Usage: "[options] [id]", Description: description}

// Run executes the command with the arguments after its name and returns the
// exit code. It writes only the tables to stdout. The help text and all
// diagnostics go to stderr.
func Run(args []string, stdout, stderr io.Writer) int {
	text, err := output(args)
	return command.Run(err, stderr, func() error {
		_, err := io.WriteString(stdout, text)
		return err
	})
}

// output returns the text for the arguments. An error is a usage error.
func output(args []string) (string, error) {
	arguments, err := command.Parse(args, &struct{}{})
	if err != nil {
		return "", err
	}
	switch len(arguments) {
	case 0:
		return list(sequence.CodonTables()), nil
	case 1:
		id, err := strconv.Atoi(arguments[0])
		if err != nil {
			return "", fmt.Errorf("%q is not the number of a table", arguments[0])
		}
		table, err := cli.CodonTable(id)
		return show(table), err
	default:
		return "", fmt.Errorf("got %d arguments, want one ID or none", len(arguments))
	}
}

func list(tables []sequence.CodonTable) string {
	slices.SortFunc(tables, func(a, b sequence.CodonTable) int { return cmp.Compare(a.ID, b.ID) })
	var text strings.Builder
	text.WriteString("id\tname\n")
	for _, table := range tables {
		fmt.Fprintf(&text, "%d\t%s\n", table.ID, table.Name)
	}
	return text.String()
}

func show(table sequence.CodonTable) string {
	return fmt.Sprintf("id\t%d\nname\t%s\nstart\t%s\nstop\t%s\n", table.ID, table.Name, codons(table.StartCodons), codons(table.StopCodons))
}

// codons returns the codons of a map in alphabetical order.
func codons(roles map[string]sequence.AminoAcid) string {
	return strings.Join(slices.Sorted(maps.Keys(roles)), " ")
}
