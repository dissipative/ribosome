// Command ribo translates and measures the nucleotide sequences of FASTA and
// GenBank files.
package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/dissipative/ribosome/cmd/ribo/gc"
	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/cmd/ribo/orf"
	"github.com/dissipative/ribosome/cmd/ribo/tables"
	"github.com/dissipative/ribosome/cmd/ribo/translate"
)

const usage = `Usage: ribo <command> [options] [arguments]

Commands:
  translate  Translate DNA or RNA records to protein FASTA
  orf        Find open reading frames and write their proteins or positions
  gc         Write a table with the GC content of each record
  tables     List the genetic code tables

Options:
  -h, --help  Show this text
  --version   Show the version

Use "ribo <command> --help" for the options of a command.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run executes one command and returns the exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "ribo: a command is necessary\n\n%s", usage)
		return cli.ExitUsage
	}
	switch args[0] {
	case "translate":
		return translate.Run(args[1:], stdin, stdout, stderr)
	case "orf":
		return orf.Run(args[1:], stdin, stdout, stderr)
	case "gc":
		return gc.Run(args[1:], stdin, stdout, stderr)
	case "tables":
		return tables.Run(args[1:], stdout, stderr)
	case "-h", "--help":
		fmt.Fprint(stderr, usage)
		return cli.ExitOK
	case "--version":
		fmt.Fprintf(stdout, "ribo %s\n", version())
		return cli.ExitOK
	default:
		fmt.Fprintf(stderr, "ribo: unknown command %q\n\n%s", args[0], usage)
		return cli.ExitUsage
	}
}

// version returns the module version that the go command stored in the binary:
// the tag for a release and for "go install" of a version, a pseudo-version for
// a build in a Git checkout, and "(devel)" for a build without this data.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
