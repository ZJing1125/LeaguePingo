// candidateclean is a developer helper. It only reads a sealed plan from stdin
// and operates under the current checkout's artifacts/electron-candidate.
package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"leaguepingo/internal/candidatefiles"
)

func run() int {
	var plan candidatefiles.Plan
	decoder := json.NewDecoder(io.LimitReader(os.Stdin, 4194305))
	decoder.DisallowUnknownFields()
	if len(os.Args) != 1 || runtime.GOOS != "windows" || runtime.GOARCH != "amd64" || decoder.Decode(&plan) != nil || candidatefiles.Validate(plan) != nil {
		_, _ = os.Stderr.WriteString("Candidate cleanup requires Windows amd64 and one sealed stdin plan.\n")
		return 1
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		_, _ = os.Stderr.WriteString("Unexpected cleanup input.\n")
		return 1
	}
	root, err := os.Getwd()
	if err != nil {
		return 1
	}
	module, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || strings.SplitN(strings.ReplaceAll(string(module), "\r\n", "\n"), "\n", 2)[0] != "module leaguepingo" {
		_, _ = os.Stderr.WriteString("Candidate cleanup requires the LeaguePingo checkout.\n")
		return 1
	}
	report := candidatefiles.Clean(root, plan)
	if json.NewEncoder(os.Stdout).Encode(report) != nil {
		return 1
	}
	if report.State != "removed" {
		return 2
	}
	return 0
}

func main() { os.Exit(run()) }
