package main

import (
	_ "embed"
	"regexp"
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
	// Count the compilers in test.txt so the test does not change when one is added.
	compilers := map[string]bool{}
	for _, m := range regexp.MustCompile(`compiler="([^"]+)"`).FindAllStringSubmatch(input, -1) {
		compilers[m[1]] = true
	}
	if len(compilers) == 0 || len(l) != len(compilers) {
		t.Fatalf("got %d compilers, want %d", len(l), len(compilers))
	}
	for _, lang := range l {
		if !compilers[lang.Compiler] {
			t.Errorf("unexpected compiler %q", lang.Compiler)
		}
		if len(lang.Results) == 0 {
			t.Errorf("%s: no results", lang.Compiler)
		}
	}
}
