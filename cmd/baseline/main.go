// Command baseline processes local Match-V5 file pairs or a Kayle spell file.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"leaguepingo/internal/baseline"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	enc := json.NewEncoder(out)
	if len(args) == 2 && args[0] == "kayle" {
		f, err := os.Open(args[1])
		if err != nil {
			return errors.New("input_unavailable")
		}
		defer f.Close()
		levels, err := baseline.KayleLevels(f)
		if err != nil {
			return err
		}
		return enc.Encode(levels)
	}
	if len(args) < 3 || args[0] != "kr" || len(args)%2 != 1 {
		return errors.New("usage: baseline kr MATCH TIMELINE [MATCH TIMELINE ...] | baseline kayle SPELL_FILE")
	}
	var d baseline.Dataset
	for i := 1; i < len(args); i += 2 {
		if err := addPair(&d, args[i], args[i+1]); err != nil {
			return fmt.Errorf("pair %d: %w", (i+1)/2, err)
		}
	}
	return enc.Encode(d.Rows())
}

func addPair(d *baseline.Dataset, detail, history string) error {
	m, err := os.Open(detail)
	if err != nil {
		return errors.New("input_unavailable")
	}
	defer m.Close()
	t, err := os.Open(history)
	if err != nil {
		return errors.New("input_unavailable")
	}
	defer t.Close()
	return d.Add(m, t)
}
