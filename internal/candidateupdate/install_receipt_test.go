package candidateupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func makeValidInstallDir(t *testing.T) (string, InstallReceipt) {
	t.Helper()
	dir := t.TempDir()
	commit := strings.Repeat("a", 40)
	appBytes := []byte("synthetic-electron-app-payload")
	coreBytes := []byte("synthetic-go-sidecar-payload")

	if err := os.MkdirAll(filepath.Join(dir, "resources"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "LeaguePingoCandidate.exe"), appBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "resources", "leaguepingo-core.exe"), coreBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	marker := "[Candidate]\nAppId=" + CandidateAppID + "\nCommit=" + commit + "\n"
	if err := os.WriteFile(filepath.Join(dir, InstallMarkerName), []byte(marker), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Uninstall LeaguePingoCandidate.exe"), []byte("uninstaller"), 0o600); err != nil {
		t.Fatal(err)
	}

	receipt := InstallReceipt{
		SchemaVersion: InstallReceiptVersion,
		Kind:          InstallReceiptKind,
		AppID:         CandidateAppID,
		Version:       "0.2.0-dev",
		Commit:        commit,
		Files: []InstallFile{
			{Name: "LeaguePingoCandidate.exe", Bytes: int64(len(appBytes)), SHA256: sha256Hex(appBytes)},
			{Name: "resources/leaguepingo-core.exe", Bytes: int64(len(coreBytes)), SHA256: sha256Hex(coreBytes)},
		},
		Auxiliary: []string{InstallMarkerName, "Uninstall LeaguePingoCandidate.exe"},
	}
	if err := WriteInstallReceipt(dir, receipt); err != nil {
		t.Fatalf("WriteInstallReceipt: %v", err)
	}
	return dir, receipt
}

func TestVerifyInstallDirValid(t *testing.T) {
	dir, want := makeValidInstallDir(t)
	got, err := VerifyInstallDir(dir)
	if err != nil {
		t.Fatalf("expected valid install dir, got %v", err)
	}
	if got.Commit != want.Commit || len(got.Files) != 2 {
		t.Fatalf("unexpected receipt: %+v", got)
	}
}

func TestVerifyInstallDirRejectsLegacyInstallWithoutFullReceipt(t *testing.T) {
	dir := t.TempDir()
	marker := "[Candidate]\nAppId=" + CandidateAppID + "\nCommit=" + strings.Repeat("b", 40) + "\n"
	if err := os.WriteFile(filepath.Join(dir, InstallMarkerName), []byte(marker), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyInstallDir(dir); !errors.Is(err, ErrInstallReceipt) {
		t.Fatalf("expected ErrInstallReceipt for legacy install, got %v", err)
	}
}

func TestVerifyInstallDirRejectsUnknownExtraFileAndDir(t *testing.T) {
	dir, _ := makeValidInstallDir(t)
	if err := os.WriteFile(filepath.Join(dir, "user-note.txt"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyInstallDir(dir); !errors.Is(err, ErrInstallUnknownFile) {
		t.Fatalf("expected ErrInstallUnknownFile, got %v", err)
	}
	_ = os.Remove(filepath.Join(dir, "user-note.txt"))
	if err := os.MkdirAll(filepath.Join(dir, "unknown-dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyInstallDir(dir); !errors.Is(err, ErrInstallUnknownFile) {
		t.Fatalf("expected ErrInstallUnknownFile for extra dir, got %v", err)
	}
}

func TestVerifyInstallDirRejectsTamperedOrMissingManagedFile(t *testing.T) {
	dir, _ := makeValidInstallDir(t)
	target := filepath.Join(dir, "resources", "leaguepingo-core.exe")
	if err := os.WriteFile(target, []byte("tampered-go-sidecar-payload!"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyInstallDir(dir); !errors.Is(err, ErrIntegrity) {
		t.Fatalf("expected ErrIntegrity on tampered bytes, got %v", err)
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyInstallDir(dir); !errors.Is(err, ErrIntegrity) {
		t.Fatalf("expected ErrIntegrity on missing file, got %v", err)
	}
}

func TestVerifyInstallDirRejectsMarkerMismatch(t *testing.T) {
	dir, _ := makeValidInstallDir(t)
	badMarker := "[Candidate]\nAppId=" + CandidateAppID + "\nCommit=" + strings.Repeat("c", 40) + "\n"
	if err := os.WriteFile(filepath.Join(dir, InstallMarkerName), []byte(badMarker), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyInstallDir(dir); !errors.Is(err, ErrInstallReceipt) {
		t.Fatalf("expected ErrInstallReceipt on marker commit mismatch, got %v", err)
	}
}

func TestValidateInstallReceiptRejectsUnsafePaths(t *testing.T) {
	r := &InstallReceipt{
		SchemaVersion: InstallReceiptVersion,
		Kind:          InstallReceiptKind,
		AppID:         CandidateAppID,
		Version:       "0.2.0-dev",
		Commit:        strings.Repeat("a", 40),
		Files:         []InstallFile{{Name: "../escape.exe", Bytes: 1, SHA256: strings.Repeat("0", 64)}},
	}
	if err := ValidateInstallReceipt(r); !errors.Is(err, ErrInstallReceipt) {
		t.Fatalf("expected ErrInstallReceipt for traversal path, got %v", err)
	}
}
