//go:build unix

package main

import (
	"testing"
	"time"
)

func TestRunRejectsFailuresAndMessages(t *testing.T) {
	for _, script := range []string{"exit 3", "echo warning >&2", "echo sequence"} {
		if _, err := run("/bin/sh", []string{"-c", script}, true); err == nil {
			t.Errorf("no error for %q", script)
		}
	}
	u, err := run("/bin/sh", []string{"-c", `test "$GOMAXPROCS" = 1 && sleep 0.05`}, true)
	if err != nil || u.wall < 50*time.Millisecond || u.peak < 100_000 || u.peak > 1e9 {
		t.Errorf("got %+v and error %v", u, err)
	}
}
