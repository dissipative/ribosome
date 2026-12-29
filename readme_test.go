//go:build unix

package ribosome

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// TestDocumentExamples runs the examples of README.md and docs/ribo.md, and
// compares their output with the text that follows the code.
func TestDocumentExamples(t *testing.T) {
	bin, work := t.TempDir(), t.TempDir()
	if output, err := exec.Command("go", "build", "-o", bin, "./cmd/ribo").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}

	shell := func(code string) *exec.Cmd {
		cmd := exec.Command("sh", "-e", "-c", code)
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		return cmd
	}

	for _, tc := range []struct {
		file, title, language string
		command               func(code string) *exec.Cmd
	}{
		{"README.md", "Library example", "go", func(code string) *exec.Cmd {
			path := filepath.Join(work, "main.go")
			if err := os.WriteFile(path, []byte(code), 0o644); err != nil {
				t.Fatal(err)
			}
			return exec.Command("go", "run", path) // in this module
		}},
		{"README.md", "Command example", "sh", shell},
		{"docs/ribo.md", "First translation", "sh", shell},
		{"docs/ribo.md", "Frames and genetic codes", "sh", shell},
		{"docs/ribo.md", "Open reading frames", "sh", shell},
		{"docs/ribo.md", "GC content", "sh", shell},
		{"docs/ribo.md", "GenBank input", "sh", shell},
		{"docs/ribo.md", "Start and stop codons", "sh", shell},
	} {
		t.Run(tc.title, func(t *testing.T) {
			document, err := os.ReadFile(tc.file)
			if err != nil {
				t.Fatal(err)
			}
			section := regexp.MustCompile("(?s)\n## " + tc.title + "\n.*?\n```" + tc.language + "\n(.*?)```\n\nOutput:\n\n```text\n(.*?)```\n")
			match := section.FindSubmatch(document)
			if match == nil {
				t.Fatalf("%s has no such example", tc.file)
			}
			output, err := tc.command(string(match[1])).CombinedOutput()
			if err != nil || string(output) != string(match[2]) {
				t.Errorf("error %v, output:\n%s\n%s shows:\n%s", err, output, tc.file, match[2])
			}
		})
	}
}
