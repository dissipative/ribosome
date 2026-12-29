// Package translate implements the command "ribo translate".
package translate

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/jessevdk/go-flags"
)

// Exit codes of the command.
const (
	ExitOK      = 0
	ExitFailure = 1 // input, translation, or output error
	ExitUsage   = 2 // invalid option or argument
)

const description = `Translate each DNA or RNA record of a FASTA file to protein FASTA.
Without a file argument, or with "-", the command reads stdin.

A codon with a gap, or an ambiguous codon with more than one possible amino acid, gives X. A stop codon gives *. A frame without a complete codon gives an empty sequence.
A record with both T and U, or with a symbol outside the IUPAC nucleotide alphabet, is an error.
After an error, the output holds the records before the invalid record.

Exit codes: 0 success, 1 input or output error, 2 usage error.`

var errMixedBases = errors.New("the sequence contains both T and U")

type options struct {
	Table       int         `short:"T" long:"transl-table" value-name:"ID" default:"1" description:"NCBI genetic code table"`
	Frames      frameList   `short:"f" long:"frame" value-name:"LIST" default:"1" description:"frames, separated by commas: 1, 2, 3, -1, -2, -3, or 6 for all six frames"`
	AppendFrame bool        `short:"F" long:"append-frame" description:"append the frame to each record ID, for example seq1_frame=-1"`
	OutFile     string      `short:"o" long:"out-file" value-name:"FILE" default:"-" description:"output file, or - for stdout"`
	LineWidth   int         `short:"w" long:"line-width" value-name:"N" default:"60" description:"maximum length of a sequence line, or 0 for one line"`
	Threads     threadCount `short:"j" long:"threads" value-name:"N" default:"1" description:"number of threads, or max for all CPUs"`

	limits limits // from Threads and Frames
}

// threadCount is the value of the thread option.
type threadCount int

// allCPUs is the value "max" of the thread option.
const allCPUs threadCount = -1

// UnmarshalFlag reads "max" or a positive number.
func (c *threadCount) UnmarshalFlag(value string) error {
	if value == "max" {
		*c = allCPUs
		return nil
	}
	count, err := strconv.Atoi(value)
	if err != nil || count < 1 {
		return fmt.Errorf("%q is not a positive number or max", value)
	}
	*c = threadCount(count)
	return nil
}

// limits are the limits of a parallel run.
type limits struct {
	cpus      int // GOMAXPROCS, or 0 for no change
	workers   int // goroutines that translate. Below 2, one goroutine does all work.
	startSize int // Less input uses one goroutine.
}

// limits returns the limits for a number of frames. available is the number of
// CPUs that the process can use. More CPUs or workers give no speed.
//
// One goroutine reads the input, so the number of frames limits the useful
// workers for allCPUs: 2 for one frame and 5 to 8 for six frames.
func (c threadCount) limits(available, frames int) limits {
	if c == allCPUs {
		return limits{cpus: available, workers: min(available, frames+2), startSize: minParallelSize}
	}
	count := min(int(c), available)
	return limits{cpus: count, workers: count, startSize: minParallelSize}
}

// frameList is the value of the frame option.
type frameList []int

// UnmarshalFlag adds the frames of one option value to the list.
func (l *frameList) UnmarshalFlag(value string) error {
	for _, text := range strings.Split(value, ",") {
		frame, err := strconv.Atoi(text)
		switch {
		case err == nil && frame == 6:
			*l = append(*l, 1, 2, 3, -1, -2, -3)
		case err == nil && frame != 0 && -3 <= frame && frame <= 3:
			*l = append(*l, frame)
		default:
			return fmt.Errorf("%q is not a frame", text)
		}
	}
	return nil
}

// Run executes the command with the arguments after its name and returns the
// exit code. It writes only protein FASTA to stdout. The help text and all
// diagnostics go to stderr.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, file, err := parse(args)
	var flagError *flags.Error
	if errors.As(err, &flagError) && flagError.Type == flags.ErrHelp {
		fmt.Fprintln(stderr, err)
		return ExitOK
	}
	if err != nil {
		fmt.Fprintf(stderr, "ribo translate: %v\nUse \"ribo translate --help\" for the options.\n", err)
		return ExitUsage
	}

	if err := execute(opts, file, stdin, stdout); err != nil {
		fmt.Fprintf(stderr, "ribo translate: %v\n", err)
		return ExitFailure
	}
	return ExitOK
}

// parse returns the valid options and the input file name.
func parse(args []string) (opts options, file string, err error) {
	parser := flags.NewParser(&opts, flags.HelpFlag|flags.PassDoubleDash)
	parser.Name = "ribo translate"
	parser.Usage = "[options] [file]"
	parser.LongDescription = description

	files, err := parser.ParseArgs(args)
	if err != nil {
		return opts, "", err
	}
	if len(files) > 1 {
		return opts, "", fmt.Errorf("got %d file arguments, want one or none", len(files))
	}
	if opts.LineWidth < 0 {
		return opts, "", fmt.Errorf("the line width %d is negative", opts.LineWidth)
	}
	opts.limits = opts.Threads.limits(runtime.GOMAXPROCS(0), len(opts.Frames))
	selected := map[int]bool{}
	for _, frame := range opts.Frames {
		if selected[frame] {
			return opts, "", fmt.Errorf("frame %d is selected more than one time", frame)
		}
		selected[frame] = true
	}
	if _, err := sequence.GetCodonTable(sequence.TableID(opts.Table)); err != nil {
		return opts, "", err
	}
	if len(files) == 0 {
		return opts, "-", nil
	}
	return opts, files[0], nil
}

// execute opens the files that the arguments name and translates the input.
func execute(opts options, file string, stdin io.Reader, stdout io.Writer) error {
	input := stdin
	if file != "-" {
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		defer f.Close()
		input = f
	}
	if opts.OutFile == "-" {
		return translate(opts, input, stdout)
	}

	if isSameFile(input, opts.OutFile) {
		return fmt.Errorf("%s is the input and the output", opts.OutFile)
	}
	// os.Create also needs read access, and /dev/stdout or a shell substitution
	// such as >(gzip) can refuse it.
	output, err := os.OpenFile(opts.OutFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	err = translate(opts, input, output)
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

// translate writes the selected frames of each record of r to w. Its memory
// depends on the longest record. After an error, it still writes the complete
// records before the error.
func translate(opts options, r io.Reader, w io.Writer) error {
	table, err := sequence.GetCodonTable(sequence.TableID(opts.Table))
	if err != nil {
		return err
	}
	translator, err := sequence.NewTranslator(&table)
	if err != nil {
		return err
	}
	parallel := false
	if opts.limits.workers > 1 {
		r, parallel = checkSize(r, opts.limits.startSize)
	}
	reader := bioio.NewFASTAReader(r)
	reader.SetAlphabet(bioio.DNAAlphabet + "U")
	if parallel {
		// The reader and the writer also need CPU time.
		defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(opts.limits.cpus))
		return translateParallel(opts, translator, reader, w)
	}
	writer := bioio.NewFASTAWriter(w)
	writer.SetLineWidth(opts.LineWidth)

	err = translateRecords(opts, translator, reader, writer)
	if flushErr := writer.Flush(); err == nil {
		err = flushErr
	}
	return err
}

func translateRecords(opts options, translator *sequence.Translator, reader *bioio.FASTAReader, writer *bioio.FASTAWriter) error {
	var header, protein []byte // buffers for all records
	var previousID []byte
	previousLine := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return readError(err, previousLine, previousID)
		}
		previousID, previousLine = append(previousID[:0], record.ID()...), record.Line

		molecule, err := detectMolecule(record)
		if err != nil {
			return err
		}
		for _, frame := range opts.Frames {
			protein, err = translator.AppendTranslateFrame(protein[:0], record.Sequence, molecule, frame)
			if err != nil {
				return err
			}
			result := bioio.FASTARecord{Header: record.Header, Sequence: protein}
			if opts.AppendFrame {
				header = appendFrameHeader(header[:0], record, frame)
				result.Header = header
			}
			if err := writer.Write(result); err != nil {
				return err
			}
		}
	}
}

// readError adds the position of the previous record to an error of the source.
// An error for malformed input holds its own position.
func readError(err error, previousLine int, previousID []byte) error {
	var malformed *bioio.FASTAError
	if previousLine > 0 && !errors.As(err, &malformed) {
		return fmt.Errorf("read after line %d, record %q: %w", previousLine, previousID, err)
	}
	return err
}

// detectMolecule returns RNA for a record with U. A record without T and
// U gives the same protein as DNA and as RNA.
func detectMolecule(record bioio.FASTARecord) (sequence.Molecule, error) {
	if !contains(record.Sequence, 'U', 'u') {
		return sequence.DNA, nil
	}
	if contains(record.Sequence, 'T', 't') {
		return 0, &bioio.FASTAError{Line: record.Line, ID: string(record.ID()), Err: errMixedBases}
	}
	return sequence.RNA, nil
}

func contains(symbols []byte, upper, lower byte) bool {
	return bytes.IndexByte(symbols, upper) >= 0 || bytes.IndexByte(symbols, lower) >= 0
}

// appendFrameHeader appends the header of a record to dst, with the frame
// after the record ID. For frame -1, "a b" gives "a_frame=-1 b".
func appendFrameHeader(dst []byte, record bioio.FASTARecord, frame int) []byte {
	id := record.ID()
	end := bytes.Index(record.Header, id) + len(id)
	dst = append(dst, record.Header[:end]...)
	dst = append(dst, "_frame="...)
	dst = strconv.AppendInt(dst, int64(frame), 10)
	return append(dst, record.Header[end:]...)
}
