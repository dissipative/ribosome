//go:build unix

package ribosome

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// TestReadmeExamples runs the code of both examples in README.md and compares
// the output with the text that follows the code.
func TestReadmeExamples(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	bin, work := t.TempDir(), t.TempDir()
	if output, err := exec.Command("go", "build", "-o", bin, "./cmd/ribosome").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}

	for _, tc := range []struct {
		title, language string
		command         func(code string) *exec.Cmd
	}{
		{"Library example", "go", func(code string) *exec.Cmd {
			path := filepath.Join(work, "main.go")
			if err := os.WriteFile(path, []byte(code), 0o644); err != nil {
				t.Fatal(err)
			}
			return exec.Command("go", "run", path) // in this module
		}},
		{"Command example", "sh", func(code string) *exec.Cmd {
			cmd := exec.Command("sh", "-e", "-c", code)
			cmd.Dir = work
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			return cmd
		}},
	} {
		t.Run(tc.title, func(t *testing.T) {
			section := regexp.MustCompile("(?s)\n## " + tc.title + "\n.*?\n```" + tc.language + "\n(.*?)```\n\nOutput:\n\n```text\n(.*?)```\n")
			match := section.FindSubmatch(readme)
			if match == nil {
				t.Fatal("README.md has no such example")
			}
			output, err := tc.command(string(match[1])).CombinedOutput()
			if err != nil || string(output) != string(match[2]) {
				t.Errorf("error %v, output:\n%s\nREADME.md shows:\n%s", err, output, match[2])
			}
		})
	}
}
