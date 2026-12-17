package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoImplicitSamplingAndNoArgumentEcho(t *testing.T) {
	for _, args := range [][]string{nil, {"-duration", "PRIVATE"}, {"-out", "x", "-patch", "PRIVATE"}, {"-out", "x"}} {
		var b bytes.Buffer
		code := run(context.Background(), args, &b, &b, "linux", "amd64")
		if code != 2 || strings.Contains(b.String(), "PRIVATE") {
			t.Fatal("unsafe command entry")
		}
	}
	var b bytes.Buffer
	if run(context.Background(), []string{"-help"}, &b, &b, "linux", "amd64") != 0 {
		t.Fatal("help should work without game")
	}
}

func TestExclusiveFileAndReportBudget(t *testing.T) {
	t.Chdir(t.TempDir())
	path := filepath.Join("artifacts", "liveprobe", "probe", "new.jsonl")
	f, err := createOutput(path)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("keep")
	f.Close()
	if f, err = createOutput(path); err == nil {
		f.Close()
		t.Fatal("overwrote evidence")
	}
	got, _ := os.ReadFile(path)
	if string(got) != "keep" {
		t.Fatal("changed evidence")
	}
	var b bytes.Buffer
	w := limitedWriter{out: &b, remaining: 3}
	if n, err := w.Write([]byte("1234")); err == nil || n != 0 || b.Len() != 0 {
		t.Fatal("limit wrote partial line")
	}
	if _, err := w.Write([]byte("123")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("4")); err == nil {
		t.Fatal("exceeded report size")
	}
}

func TestReportCannotEscapeIgnoredDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, path := range []string{"report.jsonl", "../escape.jsonl", "artifacts/liveprobe/../escape.jsonl", "artifacts/liveprobe/bad.txt"} {
		if file, err := createOutput(path); err == nil {
			file.Close()
			t.Fatal("accepted report outside ignored directory")
		}
	}
}

func TestReportRejectsSymlinkEscape(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join("artifacts", "liveprobe"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join("artifacts", "liveprobe", "outside")); err != nil {
		t.Skip("symlink creation unavailable")
	}
	if f, err := createOutput(filepath.Join("artifacts", "liveprobe", "outside", "escape.jsonl")); err == nil {
		f.Close()
		t.Fatal("symlink escaped report root")
	}
}

func TestRatioRequiresEvidence(t *testing.T) {
	if ratio(0, 0) != "N/A" || ratio(2, 3) != "2/3 (66.7%)" || ratio(0, 2) != "0/2 (0.0%)" {
		t.Fatal("incorrect audit ratio")
	}
}

func TestReviewIsReadOnlyAndConfined(t *testing.T) {
	t.Chdir(t.TempDir())
	f, err := createOutput("artifacts/liveprobe/one.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString(`{"type":"header","schema":3,"evidence":"unverified-observation","durationMs":1000,"declaredPatch":"16.23","declaredQueue":440}
{"type":"sample","elapsedMs":50,"observation":{"mode":"CLASSIC","gameTime":{"status":"present","value":5},"mapNumber":{"status":"present","value":11}}}
{"type":"summary","reason":"duration","attempts":1,"successes":1,"participation":{"outcomes":{}}}
`)
	if f.Close() != nil || err != nil {
		t.Fatal("fixture write")
	}
	var b bytes.Buffer
	if run(context.Background(), []string{"-review", "artifacts/liveprobe/one.jsonl"}, &b, &b, "linux", "amd64") != 0 || strings.Count(b.String(), "N/A") != 3 {
		t.Fatal("offline review failed")
	}
	for _, args := range [][]string{{"-review", "../PRIVATE.jsonl"}, {"-review", "artifacts/liveprobe/one.jsonl", "-out", "PRIVATE"}} {
		if run(context.Background(), args, &b, &b, "linux", "amd64") == 0 || strings.Contains(b.String(), "PRIVATE") {
			t.Fatal("review path or flags")
		}
	}
}
