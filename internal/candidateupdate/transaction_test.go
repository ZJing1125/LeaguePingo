package candidateupdate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildInstallFixture(t *testing.T, dir, commit, payload string) InstallReceipt {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "resources"), 0o755); err != nil {
		t.Fatal(err)
	}
	appBytes := []byte("app-" + payload)
	coreBytes := []byte("core-" + payload)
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
	r := InstallReceipt{
		SchemaVersion: InstallReceiptVersion,
		Kind:          InstallReceiptKind,
		AppID:         CandidateAppID,
		Version:       "0.2.0-dev",
		Commit:        commit,
		Files: []InstallFile{
			{Name: "LeaguePingoCandidate.exe", Bytes: int64(len(appBytes)), SHA256: sha256Hex(appBytes)},
			{Name: "resources/leaguepingo-core.exe", Bytes: int64(len(coreBytes)), SHA256: sha256Hex(coreBytes)},
		},
		Auxiliary: []string{InstallMarkerName},
	}
	if err := WriteInstallReceipt(dir, r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestExecuteUpgradeTransactionCommitAndConfigIsolation(t *testing.T) {
	root := t.TempDir()
	curDir := filepath.Join(root, "current")
	stagedDir := filepath.Join(root, "staged")
	backupDir := filepath.Join(root, "backup")
	failedDir := filepath.Join(root, "failed")
	journal := filepath.Join(root, ".leaguepingo-upgrade-tx.json")
	configFile := filepath.Join(root, "roaming-config.json")

	oldCommit := strings.Repeat("1", 40)
	newCommit := strings.Repeat("2", 40)
	buildInstallFixture(t, curDir, oldCommit, "v1")
	buildInstallFixture(t, stagedDir, newCommit, "v2")
	configBytes := []byte(`{"theme":"dark","keep":true}`)
	if err := os.WriteFile(configFile, configBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	j, err := ExecuteUpgradeTransaction(context.Background(), TxRequest{
		CurrentDir:  curDir,
		StagedDir:   stagedDir,
		BackupDir:   backupDir,
		FailedDir:   failedDir,
		JournalPath: journal,
		HealthCheck: func(_ context.Context, dir string, target InstallReceipt) error {
			got, verr := VerifyInstallDir(dir)
			if verr != nil || got.Commit != target.Commit {
				return errors.New("health verify mismatch")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatalf("ExecuteUpgradeTransaction failed: %v", err)
	}
	if j.Phase != TxCommitted {
		t.Fatalf("expected committed phase, got %s", j.Phase)
	}
	gotCur, err := VerifyInstallDir(curDir)
	if err != nil || gotCur.Commit != newCommit {
		t.Fatalf("expected new commit at current dir, got %+v err=%v", gotCur, err)
	}
	gotBackup, err := VerifyInstallDir(backupDir)
	if err != nil || gotBackup.Commit != oldCommit {
		t.Fatalf("expected old commit retained at backup dir, got %+v err=%v", gotBackup, err)
	}
	gotConfig, err := os.ReadFile(configFile)
	if err != nil || string(gotConfig) != string(configBytes) {
		t.Fatalf("user config must remain byte-identical")
	}
	// Idempotent recovery on already-committed journal is a safe no-op.
	recovered, err := RecoverTransaction(journal)
	if err != nil || recovered.Phase != TxCommitted {
		t.Fatalf("expected idempotent committed recovery, got %+v err=%v", recovered, err)
	}
}

func TestExecuteUpgradeTransactionHealthFailureRollsBackCleanly(t *testing.T) {
	root := t.TempDir()
	curDir := filepath.Join(root, "current")
	stagedDir := filepath.Join(root, "staged")
	backupDir := filepath.Join(root, "backup")
	failedDir := filepath.Join(root, "failed")
	journal := filepath.Join(root, ".leaguepingo-upgrade-tx.json")

	oldCommit := strings.Repeat("3", 40)
	newCommit := strings.Repeat("4", 40)
	buildInstallFixture(t, curDir, oldCommit, "v1")
	buildInstallFixture(t, stagedDir, newCommit, "v2")

	j, err := ExecuteUpgradeTransaction(context.Background(), TxRequest{
		CurrentDir:  curDir,
		StagedDir:   stagedDir,
		BackupDir:   backupDir,
		FailedDir:   failedDir,
		JournalPath: journal,
		HealthCheck: func(context.Context, string, InstallReceipt) error {
			return errors.New("simulated startup crash")
		},
	})
	if !errors.Is(err, ErrTxHealthCheck) {
		t.Fatalf("expected ErrTxHealthCheck, got %v", err)
	}
	if j.Phase != TxRolledBack {
		t.Fatalf("expected rolled-back phase, got %s", j.Phase)
	}
	gotCur, err := VerifyInstallDir(curDir)
	if err != nil || gotCur.Commit != oldCommit {
		t.Fatalf("expected old commit restored to currentDir, got %+v err=%v", gotCur, err)
	}
	gotFailed, err := VerifyInstallDir(failedDir)
	if err != nil || gotFailed.Commit != newCommit {
		t.Fatalf("expected failed new version quarantined at failedDir, got %+v err=%v", gotFailed, err)
	}
}

func TestRecoverTransactionFromEveryInterruptedBoundaryIsIdempotent(t *testing.T) {
	for _, stopPhase := range []TxPhase{TxPrepared, TxMovedCurrent, TxPromotedNew} {
		t.Run(string(stopPhase), func(t *testing.T) {
			root := t.TempDir()
			curDir := filepath.Join(root, "current")
			stagedDir := filepath.Join(root, "staged")
			backupDir := filepath.Join(root, "backup")
			failedDir := filepath.Join(root, "failed")
			journal := filepath.Join(root, ".leaguepingo-upgrade-tx.json")

			oldCommit := strings.Repeat("5", 40)
			newCommit := strings.Repeat("6", 40)
			buildInstallFixture(t, curDir, oldCommit, "v1")
			buildInstallFixture(t, stagedDir, newCommit, "v2")

			_, err := ExecuteUpgradeTransaction(context.Background(), TxRequest{
				CurrentDir:     curDir,
				StagedDir:      stagedDir,
				BackupDir:      backupDir,
				FailedDir:      failedDir,
				JournalPath:    journal,
				failAfterPhase: stopPhase,
				HealthCheck:    func(context.Context, string, InstallReceipt) error { return nil },
			})
			if !errors.Is(err, ErrStage) {
				t.Fatalf("expected simulated interruption ErrStage, got %v", err)
			}

			r1, err := RecoverTransaction(journal)
			if err != nil || r1.Phase != TxRolledBack {
				t.Fatalf("first recovery failed: %+v err=%v", r1, err)
			}
			// Second recovery call must be idempotent.
			r2, err := RecoverTransaction(journal)
			if err != nil || r2.Phase != TxRolledBack {
				t.Fatalf("second recovery must be idempotent: %+v err=%v", r2, err)
			}
			gotCur, err := VerifyInstallDir(curDir)
			if err != nil || gotCur.Commit != oldCommit {
				t.Fatalf("expected original version intact after recovery, got %+v err=%v", gotCur, err)
			}
		})
	}
}

func TestRecoverTransactionRejectsCorruptJournal(t *testing.T) {
	journal := filepath.Join(t.TempDir(), ".leaguepingo-upgrade-tx.json")
	if err := os.WriteFile(journal, []byte(`{"schemaVersion":99,"phase":"unknown"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := RecoverTransaction(journal); !errors.Is(err, ErrTxCorruptJournal) {
		t.Fatalf("expected ErrTxCorruptJournal, got %v", err)
	}
}
