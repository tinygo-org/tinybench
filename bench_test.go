package tinybench

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func BenchmarkAll(b *testing.B) {
	benchnames := setup()
	compilers := Compilers()
	for i, c := range compilers {
		version, err := c.VersionCommand.Output()
		if err != nil {
			b.Logf("skipping all benchmarks for compiler %q", c.Compiler)
			continue
		}
		var ok bool
		vMajor, vMinor, vPatch, ok := parseNextSemanticVersion(string(version))
		if !ok {
			b.Fatalf("unable to parse version for %s compiler from version output:\n%s", c.Compiler, version)
		}
		compilers[i].Version = [3]int{vMajor, vMinor, vPatch}
		b.Logf("found compiler %s %d.%d.%d", c.Compiler, vMajor, vMinor, vPatch)
	}
	b.Logf("looking for benchmarks in %v", benchnames)
	for _, testname := range benchnames {
		argdata, err := os.ReadFile(testname + "/args.txt")
		casesJoined := strings.TrimSpace(string(argdata))
		if err != nil {
			b.Fatalf("benchmark %q: failed open arguments file 'args.txt': %s", testname, err)
		} else if len(argdata) == 0 {
			b.Fatalf("benchmark %q: has empty 'args.txt' file", testname)
		}

		cases := strings.Split(casesJoined, "\n")
		for _, compiler := range compilers {
			if !compiler.CanRun() {
				continue // skip compiler benchmark.
			}
			testDir := testname + "/" + compiler.Language
			_, err := os.Stat(testDir)
			if os.IsNotExist(err) {
				b.Logf("%s skipped for %s", testname, compiler.Compiler)
				continue // Benchmark not implemented for this language.
			} else if err != nil {
				b.Fatal(err)
			}

			var onceCompile sync.Once
			ensureCompile := func(b *testing.B) {
				onceCompile.Do(func() {
					compArgs := compiler.MakeArgs(testname)
					out, err := exec.Command(compiler.Compiler, compArgs...).CombinedOutput()
					if err != nil {
						b.Fatalf("%s: building with %s flags=%v:\n%s", testname, compiler.Compiler, compArgs, out)
					}
					finfo, err := os.Stat(compiler.OutputBinary)
					if err != nil {
						b.Fatalf("%s: os.Stat(%q): %s", testname, compiler.OutputBinary, err.Error())
					}
					b.Logf("name=%q compiler=%q binarysize=%d version=%s\n", testname, compiler.Compiler, finfo.Size(), compiler.VersionString())
				})
			}
			for i := range cases {
				argInput := strings.Split(cases[i], " ")
				runBench(b, testname+":args="+cases[i]+"/"+compiler.Language+"/"+compiler.Compiler, compiler.OutputBinary, argInput, ensureCompile)
				if b.Failed() {
					b.FailNow()
				}
			}
		}
	}
}

func runBench(b *testing.B, name, binary string, benchFlags []string, ensureCompile func(b *testing.B)) {
	b.Helper()
	b.Run(name, func(b *testing.B) {
		b.StopTimer()
		ensureCompile(b)
		b.StartTimer()
		var user, sys time.Duration
		for i := 0; i < b.N; i++ {
			cmd := exec.Command(binary, benchFlags...)
			err := cmd.Run()
			if err != nil {
				out, err2 := exec.Command(binary, benchFlags...).CombinedOutput()
				if err2 != nil {
					if err.Error() != err2.Error() {
						err2 = errors.Join(err, err2)
					}
					b.Fatalf("running program %s: %s\n%s", name, err2, out)
				}
				b.Fatalf("running program %s: %s", name, err)
			}
			user += cmd.ProcessState.UserTime()
			sys += cmd.ProcessState.SystemTime()
		}
		b.ReportMetric(float64(user.Nanoseconds())/float64(b.N), "user-ns/op")
		b.ReportMetric(float64(sys.Nanoseconds())/float64(b.N), "sys-ns/op")
	})
}

func setup() (benchnames []string) {
	fatal := func(msg string) {
		os.Stderr.WriteString(msg)
		os.Exit(1)
	}
	data, _ := os.ReadFile("go.mod")
	if !bytes.HasPrefix(data, []byte("module tinybench")) {
		fatal("run `go test` from root directory")

	}
	dirs, err := os.ReadDir(".")
	if err != nil {
		fatal(err.Error())
	}
	for _, dir := range dirs {
		if dir.IsDir() {
			name := dir.Name()
			if strings.ContainsAny(name, "._") {
				continue // skip
			}
			if _, err := os.Stat(name + "/args.txt"); err != nil {
				continue // skip directories without args.txt
			}
			benchnames = append(benchnames, name)
		}
	}
	return benchnames
}

// parseNExtSemanticVersion parses the first instance of anything that looks remotely close to a semantic version in the argument string
// and returns the major, minor and patch version as integers.
func parseNextSemanticVersion(s string) (int, int, int, bool) {
	firstDotIdx := strings.IndexByte(s, '.')
	if firstDotIdx <= 0 {
		return -1, -1, -1, false
	}
	i := firstDotIdx - 1
	for i >= 0 && isDigit(s[i]) {
		i--
	}
	start := i + 1
	vMajor, err := strconv.Atoi(s[start:firstDotIdx])
	if err != nil {
		return -1, -1, -1, false
	}
	i = firstDotIdx + 1
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	secondDotIdx := i
	if s[secondDotIdx] != '.' {
		return -1, -1, -1, false
	}
	vMinor, err := strconv.Atoi(s[firstDotIdx+1 : secondDotIdx])
	if err != nil {
		return -1, -1, -1, false
	}
	i = secondDotIdx + 1
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	vPatch, err := strconv.Atoi(s[secondDotIdx+1 : i])
	if err != nil {
		return -1, -1, -1, false
	}
	return vMajor, vMinor, vPatch, true
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
