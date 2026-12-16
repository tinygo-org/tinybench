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

func TestParseBenchExtraMetrics(t *testing.T) {
	const in = `    bench_test.go:145: name="n-body" compiler="go" binarysize=2421227 version=1.26.2
BenchmarkAll/n-body:args=50000/go/go-32         	     100	   5991823 ns/op	 6012000 user-ns/op	   41000 sys-ns/op
`
	b, err := parseBenchRaw(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 1 || len(b[0].Runs) != 1 || b[0].Runs[0].PerOp != 5991823 {
		t.Fatalf("unexpected parse result %+v", b)
	}
}
