package main

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed test.txt
var input string

func TestParseBench(t *testing.T) {
	l, err := parsebench(strings.NewReader(input), "tinygo")
	if err != nil {
		t.Fatal(err)
	}
	// test.txt has gcc, clang, go, tinygo, zig and rustc, each with 9 runs.
	if len(l) != 6 {
		t.Fatalf("got %d compilers, want 6", len(l))
	}
	for _, lang := range l {
		if len(lang.Results) != 9 {
			t.Errorf("%s: got %d results, want 9", lang.Compiler, len(lang.Results))
		}
	}
}
