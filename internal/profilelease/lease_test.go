package profilelease

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLeaseExcludesSecondOwnerAndCanBeReacquired(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profile", "core")
	first, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := Acquire(dir); err == nil {
		second.Close()
		first.Close()
		t.Fatal("second profile owner accepted")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	again.Close()
	data, err := os.ReadFile(filepath.Join(dir, ".profile.lock"))
	if err != nil || len(data) != 0 {
		t.Fatal("lease is not empty/persistent")
	}
}
func TestUnknownLeaseContentIsPreserved(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".profile.lock")
	if err := os.WriteFile(file, []byte("preserve unknown evidence"), 0600); err != nil {
		t.Fatal(err)
	}
	if lease, err := Acquire(dir); err == nil {
		lease.Close()
		t.Fatal("unknown lock contents accepted")
	}
	data, err := os.ReadFile(file)
	if err != nil || string(data) != "preserve unknown evidence" {
		t.Fatal("unknown lease modified")
	}
}
func TestReadSettingsIsBounded(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(file, []byte("small"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSettings(dir, 4); err == nil {
		t.Fatal("oversized source accepted")
	}
	data, err := ReadSettings(dir, 5)
	if err != nil || string(data) != "small" {
		t.Fatal("bounded source read failed")
	}
}
