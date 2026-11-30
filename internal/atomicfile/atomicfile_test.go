package atomicfile

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "data.json")
	if err := WriteFile(target, "data-*.tmp", []byte(`{"a":1}`), os.Rename); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(target)
	if err != nil || string(b) != `{"a":1}` {
		t.Fatalf("content = %q, %v", b, err)
	}
	// Windows has no Unix permission bits: Go reports 0666 for a normal
	// file regardless of the 0600 passed to the writer, so the mode
	// assertion only applies on Unix.
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(target); err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("mode = %v, %v", info.Mode(), err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("leftover temp files: %v, %v", entries, err)
	}
}

func TestWriteFileRetriesRename(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "data.json")
	attempts := 0
	rename := func(source, dest string) error {
		attempts++
		if attempts < 3 {
			return errors.New("synthetic rename failure")
		}
		return os.Rename(source, dest)
	}
	if err := WriteFile(target, "data-*.tmp", []byte("x"), rename); err != nil {
		t.Fatal(err)
	}
	if attempts != 3 {
		t.Fatalf("rename attempts = %d; want 3", attempts)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatal(err)
	}
}

func TestWriteFileRenameFailureLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "data.json")
	if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	rename := func(source, dest string) error { return errors.New("always fails") }
	if err := WriteFile(target, "data-*.tmp", []byte("new"), rename); err == nil {
		t.Fatal("expected a rename error")
	}
	b, err := os.ReadFile(target)
	if err != nil || string(b) != "old" {
		t.Fatalf("target after failed rename = %q, %v; want old content", b, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("leftover temp files: %v, %v", entries, err)
	}
}
