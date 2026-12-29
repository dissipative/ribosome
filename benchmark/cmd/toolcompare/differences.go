//go:build unix

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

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

// colors matches the color codes in the messages of SeqKit.
var colors = regexp.MustCompile("\x1b\\[[0-9;]*m")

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
