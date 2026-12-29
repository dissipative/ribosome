//go:build unix

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dissipative/ribosome/benchmark/internal/compare"
)

// tool is one command with fixed options.
type tool struct {
	name    string
	command func(input, output string) []string
	stdout  bool   // the command writes to its standard output
	status  bool   // the command writes status messages to its standard error
	mixed   bool   // the order of the output records can change between two runs
	forms   []form // the contents that the output must have
	// hash is a command that prints the checksum of all headers and sequences
	// that the tool reads. It is nil for a tool that writes the sequences.
	hash func(input string) []string
}

// startInput gives the time of the process start and of the table setup.
var startInput = compare.Input{Name: "start", Alphabet: "ACGT", Records: 1, Shortest: 9, Longest: 9, Stream: 8}

// Go programs and the BLAS library of numpy use one thread with these values.
// The other tools have no threads.
var oneThread = []string{"GOMAXPROCS=1", "OPENBLAS_NUM_THREADS=1"}

func allCases() []*testCase {
	var cases []*testCase
	add := func(table, input, work string, environment []string, tools ...tool) *testCase {
		c := &testCase{table: table, input: input, work: work, environment: environment, samples: 1, tools: tools}
		cases = append(cases, c)
		return c
	}

	start := add("start", startInput.Name, "1 frame", oneThread, translators("1", 1)...)
	start.tools = append(start.tools, tool{
		name:    "python3, empty script",
		command: func(_, _ string) []string { return []string{"python3", "/opt/programs/empty.py"} },
		stdout:  true,
	})
	start.samples = 4

	for _, input := range compare.Inputs {
		for _, frames := range []string{"1", "6"} {
			c := add("translate", input.Name, plural(frames, "frame"), oneThread, translators(frames, 1)...)
			if frames == "6" {
				c.tools = append(c.tools, transeq(frames, "-alternative"))
				addRegions(c, input)
			}
		}
	}
	for _, input := range compare.Inputs {
		add("revcomp", input.Name, "reverse complement", oneThread, reverseComplementers()...)
	}
	for _, input := range compare.Inputs {
		add("read", input.Name, "with validation", oneThread, readers("validate")...).samples = 4
		add("read", input.Name, "without validation", oneThread, readers("sequence", "count")...).samples = 4
	}
	for _, input := range []string{"short-large", "long-large"} {
		for _, frames := range []string{"1", "6"} {
			add("threads", input, plural(frames, "frame"), nil, translators(frames, 4)[:2]...)
		}
	}
	for _, input := range compare.Inputs {
		// A run of N has no start codon.
		if input.Alphabet != "N" {
			// 30 is the default of orfipy. No record of very-short holds such an ORF.
			minimum := "30"
			if input.Longest < 33 {
				minimum = "3"
			}
			add("orfs", input.Name, "minimum of "+minimum+" bases", oneThread, orfFinders(minimum, "--single-mode")...)
		}
	}
	for _, input := range []string{"short-large", "long-large"} {
		add("orfs-parallel", input, "minimum of 30 bases", nil, orfFinders("30")...)
	}
	return cases
}

// addRegions adds the tools that write each region between stop codons. The
// minimum lengths are one amino acid and the default of each tool.
func addRegions(c *testCase, input compare.Input) {
	add := func(shortest int, t tool) {
		// A record must be long enough for one region.
		if input.Longest < 3*shortest {
			return
		}
		c.tools = append(c.tools, t)
		for _, f := range c.tools[0].forms {
			if f.name == t.forms[0].name {
				return
			}
		}
		c.tools[0].forms = append(c.tools[0].forms, segments(shortest, nil))
	}
	// esl-translate gives no region for a run of N.
	if input.Alphabet != "N" {
		add(1, eslTranslate(1))
		add(20, eslTranslate(20))
	}
	add(1, orfm(1))
	add(32, orfm(32))
}

func plural(n, noun string) string {
	if n == "1" {
		return n + " " + noun
	}
	return n + " " + noun + "s"
}

// translators returns the tools that translate complete frames with table 1.
// Ribosome is first. A frame option is 1, 6, -1, -2, or -3.
func translators(frames string, threads int) []tool {
	shared := func(program, input, output string) []string {
		return []string{program, "translate", "--transl-table=1", "--frame=" + frames, "--append-frame", "--line-width=60", "--out-file=" + output, input}
	}
	return []tool{
		{
			name:    "ribosome",
			command: func(input, output string) []string { return shared("ribo", input, output) },
			forms:   []form{completeFrames},
		},
		{
			name: "seqkit",
			command: func(input, output string) []string {
				return append(shared("seqkit", input, output), "--allow-unknown-codon", fmt.Sprintf("--threads=%d", threads))
			},
			forms: []form{completeFrames},
		},
		transeq(frames),
		{
			name: "biopython",
			command: func(input, output string) []string {
				return []string{"python3", "/opt/programs/biopython_fasta.py", "translate", frames, input, output}
			},
			forms: []form{completeFrames},
		},
	}
}

// transeq has two definitions of the reverse frames. The option -alternative
// selects the definition of Ribosome.
func transeq(frames string, options ...string) tool {
	return tool{
		name: strings.Join(append([]string{"transeq"}, options...), " "),
		command: func(input, output string) []string {
			return append([]string{"transeq", "-auto", "-sformat", "fasta", "-sequence", input, "-outseq", output, "-table=1", "-frame=" + frames}, options...)
		},
		forms: []form{transeqFrames(frames, len(options) > 0)},
	}
}

func eslTranslate(shortest int) tool {
	return tool{
		name: fmt.Sprintf("esl-translate -l %d", shortest),
		command: func(input, _ string) []string {
			return []string{"esl-translate", "--informat", "fasta", "-c", "1", "-l", fmt.Sprint(shortest), input}
		},
		stdout: true,
		forms:  []form{segments(shortest, parseESL)},
	}
}

func reverseComplementers() []tool {
	return []tool{
		{
			name:    "ribosome",
			command: func(input, output string) []string { return []string{"revcomp", input, output} },
			forms:   []form{sameText},
		},
		{
			name: "seqkit",
			command: func(input, output string) []string {
				return []string{"seqkit", "seq", "--reverse", "--complement", "--seq-type=dna", "--quiet", "--line-width=60", "--threads=1", "--out-file=" + output, input}
			},
			forms: []form{sameText},
		},
		{
			name: "revseq",
			command: func(input, output string) []string {
				return []string{"revseq", "-auto", "-sformat", "fasta", "-sequence", input, "-outseq", output, "-notag"}
			},
			forms: []form{sameText},
		},
		{
			name: "biopython",
			command: func(input, output string) []string {
				return []string{"python3", "/opt/programs/biopython_fasta.py", "revcomp", input, output}
			},
			forms: []form{sameText},
		},
	}
}

// readers returns FASTAReader and both Rust crates for each mode of their
// programs. FASTAReader always copies the sequence lines, so it has no mode count.
func readers(modes ...string) []tool {
	var tools []tool
	for _, mode := range modes {
		for _, library := range []string{"ribosome", "needletail", "seq_io"} {
			program := []string{"fastaread-rust", library}
			name := library
			if library == "ribosome" {
				program = []string{"fastaread"}
			}
			if mode == "count" {
				name += ", no copy"
				if library == "ribosome" {
					continue
				}
			}
			tools = append(tools, tool{
				name:    name,
				command: func(input, _ string) []string { return append(program[:len(program):len(program)], mode, input) },
				stdout:  true,
				forms:   []form{totals},
				hash:    func(input string) []string { return append(program[:len(program):len(program)], "hash", input) },
			})
		}
	}
	return tools
}

// orfFinders returns the tools that find the longest ORF for each stop codon in
// the three forward frames, with the start codons of table 1.
func orfFinders(minimum string, options ...string) []tool {
	return []tool{
		{
			name:    "ribosome",
			command: func(input, output string) []string { return []string{"orfs", minimum, input, output} },
			forms:   []form{sortedRecords},
		},
		orfipy("orfipy", append([]string{"--strand", "f", "--start", "TTG,CTG,ATG", "--stop", "TAA,TAG,TGA", "--min", minimum}, options...)...),
	}
}

func orfipy(name string, options ...string) tool {
	return tool{
		name: name,
		command: func(input, output string) []string {
			args := append([]string{"orfipy"}, options...)
			return append(args, "--outdir", filepath.Dir(output), "--pep", filepath.Base(output), input)
		},
		status: true,
		mixed:  true,
		forms:  []form{sortedRecords},
	}
}

// orfm returns OrfM with a minimum number of amino acids.
func orfm(shortest int, options ...string) tool {
	options = append([]string{"-m", fmt.Sprint(3 * shortest)}, options...)
	return tool{
		name:    strings.Join(append([]string{"orfm"}, options...), " "),
		command: func(input, _ string) []string { return append(append([]string{"orfm"}, options...), input) },
		stdout:  true,
		forms:   []form{segments(shortest, parseOrfM)},
	}
}

// smallInput is an input that shows a rule of the tools.
type smallInput struct{ title, fasta, frames string }

var translationInputs = []smallInput{
	{"Partial codon of two bases, GG", ">a d\nATGGG\n", "1"},
	{"Partial codon of one base", ">a d\nATGG\n", "1"},
	{"Six frames of a sequence with a partial codon", ">a d\nACTGG\n", "6"},
	{"Start codon TTG", ">a d\nTTGTTG\n", "1"},
	{"Ambiguity symbols: RAY is N or D, TAN is Y or a stop codon", ">a d\nATGRAYTANNNN\n", "1"},
	{"Ambiguity symbol in a reverse frame: the reverse complement of RAA is TTY, which is F", ">a d\nRAA\n", "-1"},
	{"RNA in a reverse frame: the reverse complement of UUU is AAA, which is K", ">a d\nUUU\n", "-1"},
	{"Run of N", ">a d\nATGNNNNNNATG\n", "6"},
	{"Codon of three gaps", ">a d\nATG---ATG\n", "1"},
	{"Lowercase letters", ">a d\natgaaa\n", "1"},
	{"Record without a complete codon", ">a d\nATG\n>b d\nAT\n", "1"},
	{"T and U in one record after the first record", ">a d\nATG\n>b d\nATU\n", "1"},
	{"Invalid symbol after the first record", ">a d\nATG\n>b d\nA!GATG\n", "1"},
	{"Numbered sequence line after the first record", ">a d\nATG\n>b d\n1 ATG ATG 6\n", "1"},
}

var readerInputs = []smallInput{
	{"Invalid symbol", ">a\nACGT\n>b\nAC!T\n", ""},
	{"Numbered sequence line", ">a\n1 ACGT ACGT 8\n", ""},
	{"CRLF line ends", ">a\r\nAC\r\nGT\r\n", ""},
	{"Blank line in a sequence", ">a\nAC\n\nGT\n", ""},
	{"Record without a sequence", ">a\n>b\nACGT\n", ""},
	{"Text before the first header", "ACGT\n>a\nACGT\n", ""},
	{"Empty input", "", ""},
}

var orfInputs = []smallInput{
	{"Nested start codons", ">a d\nATGGTGATGGTGTGA\n", ""},
	{"Start codons of table 1, and GTG", ">a d\nTTGAAATAACTGAAATAAGTGAAATAA\n", ""},
	{"No stop codon", ">a d\nATGAAACCC\n", ""},
	{"No start codon", ">a d\nAAACCCTAA\n", ""},
	{"ORF on the reverse strand", ">a d\nTTAGGGTTTCAT\n", ""},
	{"N in an ORF", ">a d\nATGNNNAAATAA\n", ""},
	{"Lowercase letters", ">a d\natgaaataa\n", ""},
}

// differences runs the tools on small inputs and records each complete output.
func differences(work string) string {
	var b strings.Builder
	b.WriteString("# Translation\n")
	for _, d := range translationInputs {
		tools := translators(d.frames, 1)
		if d.frames != "1" {
			tools = append(tools, transeq(d.frames, "-alternative"))
		}
		if d.frames == "6" {
			tools = append(tools, eslTranslate(1))
		}
		b.WriteString(showOutputs(work, d, tools))
	}
	b.WriteString("\n# FASTA read: the number of records and bases\n")
	for _, d := range readerInputs {
		for i, mode := range []string{"validate", "sequence"} {
			d := d
			d.title += [2]string{", with validation", ", without validation"}[i]
			b.WriteString(showOutputs(work, d, readers(mode)))
		}
	}
	b.WriteString("\n# ORF search with a minimum of 3 bases\n")
	for _, d := range orfInputs {
		tools := append(orfFinders("3", "--single-mode"),
			orfipy("orfipy --between-stops", "--between-stops", "--min", "3", "--single-mode"), orfm(1), orfm(1, "-s", "-p"))
		b.WriteString(showOutputs(work, d, tools))
	}
	return b.String()
}

func showOutputs(work string, d smallInput, tools []tool) string {
	var b strings.Builder
	input, output := filepath.Join(work, "small.fas"), filepath.Join(work, "small.out")
	fmt.Fprintf(&b, "## %s\n%s", d.title, indent("input", d.fasta))
	if d.frames != "" {
		b.WriteString(indent("frames", d.frames))
	}
	for _, t := range tools {
		os.Remove(output)
		text := ""
		if err := os.WriteFile(input, []byte(d.fasta), 0o644); err != nil {
			text = err.Error()
		}
		args := t.command(input, output)
		messages, err := exec.Command(args[0], args[1:]...).CombinedOutput()
		if result, readErr := os.ReadFile(output); readErr == nil {
			text += string(result)
		}
		if !t.status || err != nil {
			text += colors.ReplaceAllString(string(messages), "")
		}
		if err != nil {
			lines := strings.Split(strings.TrimSpace(text), "\n")
			text = lines[len(lines)-1] + "\n[" + err.Error() + "]"
		}
		b.WriteString(indent(t.name, strings.ReplaceAll(text, work, "")))
	}
	return b.String()
}

func indent(name, text string) string {
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		fmt.Fprintf(&b, "  %s: %s\n", name, strings.ReplaceAll(line, "\r", "\\r"))
	}
	return b.String()
}
