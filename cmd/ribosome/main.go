// Command ribosome transforms nucleotide sequence files.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/dissipative/ribosome/cmd/ribosome/translate"
)

const usage = `Usage: ribosome <command> [options] [arguments]

Commands:
  translate  Translate DNA or RNA FASTA to protein FASTA

Use "ribosome translate --help" for the options of the command.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run executes one command and returns the exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "ribosome: a command is necessary\n\n%s", usage)
		return translate.ExitUsage
	}
	switch args[0] {
	case "translate":
		return translate.Run(args[1:], stdin, stdout, stderr)
	case "-h", "--help":
		fmt.Fprint(stderr, usage)
		return translate.ExitOK
	default:
		fmt.Fprintf(stderr, "ribosome: unknown command %q\n\n%s", args[0], usage)
		return translate.ExitUsage
	}
}
