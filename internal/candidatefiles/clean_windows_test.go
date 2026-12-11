//go:build windows

package candidatefiles

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestNativeCleanRemovesOnlyExactSealedWorkspace(t *testing.T) {
	project, root, p := makeFixture(t, nil)
	sibling := filepath.Join(filepath.Dir(root), "unknown-sibling.txt")
	if err := os.WriteFile(sibling, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	report := Clean(project, p)
	if report.State != "removed" || report.Removed != len(p.Files) {
		t.Fatalf("native cleanup: %+v", report)
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatal("native helper did not remove its workspace")
	}
	if data, err := os.ReadFile(sibling); err != nil || string(data) != "preserve" {
		t.Fatal("changed unknown sibling")
	}
}

func TestNativePreflightNeverDeletesChangedOrAdditionalFiles(t *testing.T) {
	for _, extra := range []bool{false, true} {
		project, root, p := makeFixture(t, nil)
		name := "CANDIDATE.json"
		if extra {
			name = "user-note.txt"
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte("preserve changed/user data"), 0600); err != nil {
			t.Fatal(err)
		}
		before := treeBytes(t, root)
		report := Clean(project, p)
		if report.State != "preserved" || report.Removed != 0 || !reflect.DeepEqual(before, treeBytes(t, root)) {
			t.Fatalf("preflight changed files: %+v", report)
		}
	}
}

func TestHeldWorkspacePreventsConcurrentRenameAndWrite(t *testing.T) {
	project, root, p := makeFixture(t, nil)
	w, err := openWork(project, p)
	if err != nil {
		t.Fatal(err)
	}
	defer w.close()
	for _, name := range []string{root, filepath.Join(root, "win-unpacked"), filepath.Join(root, "CANDIDATE.json")} {
		if err := os.Rename(name, name+"-moved"); err == nil {
			t.Fatal("verified path could be renamed while held")
		}
	}
	if err := os.WriteFile(filepath.Join(root, "CANDIDATE.json"), []byte("raced"), 0600); err == nil {
		t.Fatal("verified file could be changed while held")
	}
	if err := w.preflight(p); err != nil {
		t.Fatal("held inventory could not be checked:", err)
	}
}

func TestNativeReparseDirectoryCannotRedirectDeletion(t *testing.T) {
	project, root, p := makeFixture(t, nil)
	resources := filepath.Join(root, "win-unpacked", "resources")
	external := filepath.Join(project, "outside-resources")
	if err := os.Rename(resources, external); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", "-e", `require('node:fs').symlinkSync(process.env.LP_LINK_TARGET,process.env.LP_LINK_PATH,'junction')`)
	cmd.Env = append(os.Environ(), "LP_LINK_TARGET="+external, "LP_LINK_PATH="+resources)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create test-owned junction: %v (%s)", err, output)
	}
	before := treeBytes(t, external)
	report := Clean(project, p)
	if report.State != "preserved" || !reflect.DeepEqual(before, treeBytes(t, external)) {
		t.Fatalf("redirected cleanup: %+v", report)
	}
	// Go's test cleanup may remove the junction; all protection is asserted first.
}

func TestRunningNativeExecutablePreservesEveryWorkspaceFile(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	project, root, p := makeFixture(t, image)
	signalDir := t.TempDir()
	cmd := exec.Command(filepath.Join(root, "win-unpacked", "LeaguePingoCandidate.exe"), "-test.run=^TestCandidateChild$")
	cmd.Dir = project
	cmd.Env = append(os.Environ(), "LP_CANDIDATE_CHILD=1", "LP_CANDIDATE_SIGNAL_DIR="+signalDir)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() {
		_ = os.WriteFile(filepath.Join(signalDir, "release"), nil, 0600)
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("test-owned child: %v", err)
			}
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill() // Only the child this test started.
			<-done
			t.Error("test-owned child timed out")
		}
	})
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(signalDir, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("test-owned child readiness timed out")
		}
		time.Sleep(10 * time.Millisecond)
	}
	before := treeBytes(t, root)
	report := Clean(project, p)
	if report.State != "preserved" || report.Removed != 0 || !reflect.DeepEqual(before, treeBytes(t, root)) {
		t.Fatalf("running executable was modified: %+v", report)
	}
}

func TestCandidateChild(t *testing.T) {
	if os.Getenv("LP_CANDIDATE_CHILD") != "1" {
		return
	}
	dir := os.Getenv("LP_CANDIDATE_SIGNAL_DIR")
	if err := os.WriteFile(filepath.Join(dir, "ready"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(dir, "release")); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("test-owned child release timed out")
}
