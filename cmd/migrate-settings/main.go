// Explicit developer migration; no product startup hook and no arbitrary paths.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"leaguepingo/internal/settingsmigration"
)

func arguments(args []string) (string, error) {
	if len(args) == 1 && args[0] == "inspect" {
		return "", nil
	}
	if len(args) == 3 && args[0] == "apply" && args[1] == "--source-sha256" && regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(args[2]) {
		return args[2], nil
	}
	return "", errors.New("use inspect or apply --source-sha256 <inspected-sha256>")
}
func run(args []string, output io.Writer) error {
	hash, err := arguments(args)
	if err != nil {
		return err
	}
	root, err := profileRoot()
	if err != nil {
		return err
	}
	source := filepath.Join(root, "LeaguePingo")
	target := filepath.Join(root, "leaguepingo-desktop", "core")
	var result settingsmigration.Report
	if hash == "" {
		result, err = settingsmigration.Inspect(source, target)
	} else {
		result, err = settingsmigration.Apply(source, target, hash)
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(result)
}
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
