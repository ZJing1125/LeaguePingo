//go:build windows

package profilelease

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNativeLeasePinsDirectoryAndRejectsJunction(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "profile")
	lease, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dir, dir+"-moved"); err == nil {
		lease.Close()
		t.Fatal("profile renamed while in use")
	}
	lease.Close()
	outside := t.TempDir()
	link := filepath.Join(root, "linked")
	cmd := exec.Command("node", "-e", `require('node:fs').symlinkSync(process.env.LP_LINK_TARGET,process.env.LP_LINK_PATH,'junction')`)
	cmd.Env = append(os.Environ(), "LP_LINK_TARGET="+outside, "LP_LINK_PATH="+link)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("test-owned junction: %v (%s)", err, out)
	}
	if lease, err := Acquire(link); err == nil {
		lease.Close()
		t.Fatal("linked profile accepted")
	}
	if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
		t.Fatal("linked target changed")
	}
}
