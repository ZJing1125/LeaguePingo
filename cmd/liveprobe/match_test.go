package main

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
)

func TestMatchExplicitModeAndPreflight(t *testing.T) {
	t.Chdir(t.TempDir())
	var b bytes.Buffer
	for _, args := range [][]string{{"-match"}, {"-match", "-out", "x"}, {"-match", "-queue", "440"}, {"-match", "-replay", "test.jsonl.gz"}, {"-replay", "../private.jsonl.gz"}} {
		if run(t.Context(), args, &b, &b, "linux", "amd64") == 0 {
			t.Fatal("must not record")
		}
	}
	if _, err := os.Stat("artifacts"); !os.IsNotExist(err) {
		t.Fatal("unexpected file")
	}
	patch, queue := settings(strings.NewReader("bad\n16.24\n2400\n440\n"), &b)
	if patch != "16.24" || queue != 440 {
		t.Fatal("input validation")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if oneMatch(ctx, strings.NewReader("16.24\n420\n"), &b, &b) == 0 || !strings.Contains(b.String(), "Offline self-check passed.") {
		t.Fatal(b.String())
	}
	if _, err := createReport("artifacts/liveprobe/../../outside.jsonl.gz", ".jsonl.gz"); err == nil {
		t.Fatal("outside")
	}
	f, err := createReport("artifacts/liveprobe/sample.jsonl.gz", ".jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, err = createReport("artifacts/liveprobe/sample.jsonl.gz", ".jsonl.gz"); err == nil {
		t.Fatal("overwritten")
	}
}
