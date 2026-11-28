package main

import (
	"context"
	"encoding/json"
	"os"
	"strings"

	"leaguepingo/internal/source"
)

func sampleQuantilesFlag(args []string) (string, bool) {
	for i, arg := range args {
		if arg == "--sample-quantiles" {
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				return args[i+1], true
			}
			return "horse-quantiles.json", true
		}
		if path, ok := strings.CutPrefix(arg, "--sample-quantiles="); ok {
			if strings.TrimSpace(path) == "" {
				return "horse-quantiles.json", true
			}
			return path, true
		}
	}
	return "", false
}

func runSampleQuantiles(outPath string) {
	raw, err := source.SampleHorseScoreQuantiles(context.Background(), 60)
	if err != nil {
		raw, _ = json.Marshal(map[string]any{"ok": false, "error": err.Error()})
		_ = os.WriteFile(outPath, append(raw, '\n'), 0644)
		os.Exit(1)
	}
	_ = os.WriteFile(outPath, append(raw, '\n'), 0644)
}
