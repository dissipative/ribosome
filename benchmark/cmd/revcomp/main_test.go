package main

import (
	"strings"
	"testing"
)

func TestReverseComplement(t *testing.T) {
	var out strings.Builder
	in := ">a first\nAACG\nTN\n>b\n" + strings.Repeat("A", 61) + "\n"
	want := ">a first\nNACGTT\n>b\n" + strings.Repeat("T", 60) + "\nT\n"
	if err := reverseComplement(strings.NewReader(in), &out); err != nil || out.String() != want {
		t.Errorf("got %q and error %v, want %q", out.String(), err, want)
	}
	if err := reverseComplement(strings.NewReader(">a\nAC!\n"), &out); err == nil {
		t.Error("no error for an invalid symbol")
	}
}
