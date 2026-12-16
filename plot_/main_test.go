package main

import (
	_ "embed"
	"strings"
	"testing"

	"tinybench"
)

//go:embed test.txt
var input string

func TestParseBench(t *testing.T) {
	l, err := parsebench(strings.NewReader(input), "tinygo")
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != len(tinybench.Compilers()) {
		t.Fatalf("got %d compilers, want %d", len(l), len(tinybench.Compilers()))
	}
	for _, c := range tinybench.Compilers() {
		found := false
		for _, lang := range l {
			if lang.Compiler == c.Compiler && len(lang.Results) > 0 {
				found = true
			}
		}
		if !found {
			t.Errorf("no results for %s", c.Compiler)
		}
	}
}
