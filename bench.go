package tinybench

import (
	"fmt"
	"os/exec"
)

type Compiler struct {
	Language       string
	VersionCommand *exec.Cmd
	Compiler       string
	OutputBinary   string
	MakeArgs       func(testname string) []string

	Version [3]int // 0:Major, 1:Minor, 2:Patch
}

func (c Compiler) CanRun() bool {
	return c.Version != [3]int{}
}

func (c Compiler) VersionString() string {
	return fmt.Sprintf("%d.%d.%d", c.Version[0], c.Version[1], c.Version[2])
}

// Compilers returns a new list of the compilers the benchmarks run.
func Compilers() []Compiler {
	return []Compiler{
		{
			Language:       "zig",
			VersionCommand: exec.Command("zig", "version"),
			Compiler:       "zig",
			OutputBinary:   "./zig.bin",
			MakeArgs: func(testname string) []string {
				return append(zigBaseFlags, "./"+testname+"/zig/main.zig")
			},
		},
		{
			Language:       "rust",
			VersionCommand: exec.Command("rustc", "-V"),
			Compiler:       "rustc",
			OutputBinary:   "./rust.bin",
			MakeArgs: func(testname string) []string {
				return append(rustBaseFlags, "./"+testname+"/rust/main.rs")
			},
		},
		{
			Language:       "go",
			VersionCommand: exec.Command("go", "version"),
			Compiler:       "go",
			OutputBinary:   "./go.bin",
			MakeArgs: func(testname string) []string {
				return append(goBaseFlags, "./"+testname+"/go/main.go")
			},
		},
		{
			Language:       "go",
			VersionCommand: exec.Command("tinygo", "version"),
			Compiler:       "tinygo",
			OutputBinary:   "./tinybin",
			MakeArgs: func(testname string) []string {
				return append(tinygoBaseFlags, "./"+testname+"/go/main.go")
			},
		},
		{
			Language:       "c",
			VersionCommand: exec.Command("gcc", "--version"),
			Compiler:       "gcc",
			OutputBinary:   "./c.bin",
			MakeArgs:       cFlags,
		},
		{
			Language:       "c",
			VersionCommand: exec.Command("clang", "--version"),
			Compiler:       "clang",
			OutputBinary:   "./c.bin",
			MakeArgs:       cFlags,
		},
	}
}

func cFlags(testname string) []string {
	linkFlags := gccLinkFlags[testname]
	cFilepath := "./" + testname + "/c/main.c"
	ccFlags := append(gccBaseFlags, cFilepath)
	return append(ccFlags, linkFlags...)
}
