// Package cli holds the common code of the ribo commands: the exit codes, the
// arguments, the input and output files, and the record reader.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/jessevdk/go-flags"
)

// Exit codes of all commands.
const (
	ExitOK      = 0
	ExitFailure = 1 // input, calculation, or output error
	ExitUsage   = 2 // invalid option or argument
)

// Stdio is the file name that selects stdin or stdout.
const Stdio = "-"

// Command describes a command for its help text and its messages.
type Command struct {
	Name        string // for example "ribo translate"
	Usage       string // the arguments after the name
	Description string
}

// Parse reads the options of args into the struct that options points to, and
// returns the other arguments.
func (c Command) Parse(args []string, options any) ([]string, error) {
	parser := flags.NewParser(options, flags.HelpFlag|flags.PassDoubleDash)
	parser.Name = c.Name
	parser.Usage = c.Usage
	parser.LongDescription = c.Description
	return parser.ParseArgs(args)
}

// Run calls execute if the arguments are valid, and returns the exit code.
// usageErr is the error of the arguments, or nil. Run writes the help text and
// all diagnostics to stderr.
func (c Command) Run(usageErr error, stderr io.Writer, execute func() error) int {
	var flagError *flags.Error
	if errors.As(usageErr, &flagError) && flagError.Type == flags.ErrHelp {
		fmt.Fprintln(stderr, usageErr)
		return ExitOK
	}
	if usageErr != nil {
		fmt.Fprintf(stderr, "%s: %v\nUse \"%s --help\" for the options.\n", c.Name, usageErr, c.Name)
		return ExitUsage
	}
	if err := execute(); err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", c.Name, err)
		return ExitFailure
	}
	return ExitOK
}

// InputFile returns the only file argument, or Stdio if there is none.
func InputFile(arguments []string) (string, error) {
	switch len(arguments) {
	case 0:
		return Stdio, nil
	case 1:
		return arguments[0], nil
	default:
		return "", fmt.Errorf("got %d file arguments, want one or none", len(arguments))
	}
}

// CodonTable returns the table with an ID from the command line.
func CodonTable(id int) (sequence.CodonTable, error) {
	table, err := sequence.GetCodonTable(sequence.TableID(id))
	if err != nil {
		return table, fmt.Errorf("%w, and \"ribo tables\" lists all tables", err)
	}
	return table, nil
}

// Transform opens the files with the given names and calls process with them.
// It does not close stdin and stdout.
func Transform(inFile, outFile string, stdin io.Reader, stdout io.Writer, process func(io.Reader, io.Writer) error) error {
	input := stdin
	if inFile != Stdio {
		f, err := os.Open(inFile)
		if err != nil {
			return err
		}
		defer f.Close()
		input = f
	}
	if outFile == Stdio {
		return process(input, stdout)
	}

	if isSameFile(input, outFile) {
		return fmt.Errorf("%s is the input and the output", outFile)
	}
	// os.Create also needs read access, and /dev/stdout or a shell substitution
	// such as >(gzip) can refuse it.
	output, err := os.OpenFile(outFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	err = process(input, output)
	if closeErr := output.Close(); err == nil {
		err = closeErr
	}
	return err
}

// isSameFile reports whether input is the regular file with the given name.
// The creation of such an output file deletes the input.
func isSameFile(input io.Reader, name string) bool {
	in, ok := input.(*os.File)
	if !ok {
		return false
	}
	inInfo, inErr := in.Stat()
	outInfo, outErr := os.Stat(name)
	return inErr == nil && outErr == nil && inInfo.Mode().IsRegular() && os.SameFile(inInfo, outInfo)
}
