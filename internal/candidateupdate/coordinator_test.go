package candidateupdate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoordinateUpgradeRefusesUnconfirmedAndInGame(t *testing.T) {
	root := t.TempDir()
	cur := filepath.Join(root, "install")
	payload := filepath.Join(root, "payload")
	work := filepath.Join(root, "work")
	buildInstallFixture(t, cur, strings.Repeat("1", 40), "v1")
	buildInstallFixture(t, payload, strings.Repeat("2", 40), "v2")

	baseReq := CoordinateRequest{
		CurrentDir:  cur,
		PayloadDir:  payload,
		WorkRoot:    work,
		LockPath:    filepath.Join(work, "upgrade.lock"),
		JournalPath: filepath.Join(work, "tx.json"),
		RequestExit: func(context.Context) error { t.Fatal("exit should not run"); return nil },
		HealthCheck: func(context.Context, string, InstallReceipt) error { t.Fatal("health should not run"); return nil },
	}
	if _, err := CoordinateUpgrade(context.Background(), baseReq); !errors.Is(err, ErrUpgradeNotConfirmed) {
		t.Fatalf("expected ErrUpgradeNotConfirmed, got %v", err)
	}
	baseReq.UserConfirmed = true
	baseReq.InGame = true
	if _, err := CoordinateUpgrade(context.Background(), baseReq); !errors.Is(err, ErrUpgradeInGame) {
		t.Fatalf("expected ErrUpgradeInGame, got %v", err)
	}
}

func TestCoordinateUpgradeStopsWhenExitUncertainAndProtectsConfig(t *testing.T) {
	root := t.TempDir()
	cur := filepath.Join(root, "install")
	payload := filepath.Join(root, "payload")
	work := filepath.Join(root, "work")
	roaming := filepath.Join(root, "roaming-config.json")
	if err := os.WriteFile(roaming, []byte(`{"theme":"dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	oldCommit := strings.Repeat("1", 40)
	newCommit := strings.Repeat("2", 40)
	buildInstallFixture(t, cur, oldCommit, "v1")
	buildInstallFixture(t, payload, newCommit, "v2")

	_, err := CoordinateUpgrade(context.Background(), CoordinateRequest{
		UserConfirmed: true,
		CurrentDir:    cur,
		PayloadDir:    payload,
		WorkRoot:      work,
		LockPath:      filepath.Join(work, "upgrade.lock"),
		JournalPath:   filepath.Join(work, "tx.json"),
		RequestExit:   func(context.Context) error { return errors.New("session busy") },
		HealthCheck:   func(context.Context, string, InstallReceipt) error { t.Fatal("health must not run"); return nil },
	})
	if !errors.Is(err, ErrUpgradeExitUncertain) {
		t.Fatalf("expected ErrUpgradeExitUncertain, got %v", err)
	}
	rec, err := VerifyInstallDir(cur)
	if err != nil || rec.Commit != oldCommit {
		t.Fatalf("current install altered after uncertain exit: rec=%+v err=%v", rec, err)
	}
	if _, err := os.Stat(filepath.Join(work, "staged")); !os.IsNotExist(err) {
		t.Fatalf("staged dir should be cleaned after exit failure, err=%v", err)
	}
	cfg, err := os.ReadFile(roaming)
	if err != nil || string(cfg) != `{"theme":"dark"}` {
		t.Fatalf("roaming config altered: %q err=%v", string(cfg), err)
	}
}

func TestCoordinateUpgradeEndToEndCommitAndRollback(t *testing.T) {
	oldCommit := strings.Repeat("1", 40)
	newCommit := strings.Repeat("2", 40)

	t.Run("commit", func(t *testing.T) {
		root := t.TempDir()
		cur := filepath.Join(root, "install")
		payload := filepath.Join(root, "payload")
		work := filepath.Join(root, "work")
		sibling := filepath.Join(root, "unrelated.txt")
		if err := os.WriteFile(sibling, []byte("keep-me"), 0o644); err != nil {
			t.Fatal(err)
		}
		buildInstallFixture(t, cur, oldCommit, "v1")
		buildInstallFixture(t, payload, newCommit, "v2")

		exitCalled := false
		res, err := CoordinateUpgrade(context.Background(), CoordinateRequest{
			UserConfirmed: true,
			CurrentDir:    cur,
			PayloadDir:    payload,
			WorkRoot:      work,
			LockPath:      filepath.Join(work, "upgrade.lock"),
			JournalPath:   filepath.Join(work, "tx.json"),
			RequestExit:   func(context.Context) error { exitCalled = true; return nil },
			HealthCheck: func(_ context.Context, dir string, target InstallReceipt) error {
				if target.Commit != newCommit {
					return errors.New("unexpected target commit")
				}
				_, err := VerifyInstallDir(dir)
				return err
			},
		})
		if err != nil || !exitCalled || res.Journal.Phase != TxCommitted {
			t.Fatalf("expected committed upgrade, exit=%v res=%+v err=%v", exitCalled, res, err)
		}
		rec, err := VerifyInstallDir(cur)
		if err != nil || rec.Commit != newCommit {
			t.Fatalf("expected new commit active, rec=%+v err=%v", rec, err)
		}
		bak, err := VerifyInstallDir(res.BackupDir)
		if err != nil || bak.Commit != oldCommit {
			t.Fatalf("expected old backup preserved, bak=%+v err=%v", bak, err)
		}
		got, _ := os.ReadFile(sibling)
		if string(got) != "keep-me" {
			t.Fatalf("unrelated sibling file altered: %q", string(got))
		}
	})

	t.Run("rollback-on-health-failure", func(t *testing.T) {
		root := t.TempDir()
		cur := filepath.Join(root, "install")
		payload := filepath.Join(root, "payload")
		work := filepath.Join(root, "work")
		buildInstallFixture(t, cur, oldCommit, "v1")
		buildInstallFixture(t, payload, newCommit, "v2")

		res, err := CoordinateUpgrade(context.Background(), CoordinateRequest{
			UserConfirmed: true,
			CurrentDir:    cur,
			PayloadDir:    payload,
			WorkRoot:      work,
			LockPath:      filepath.Join(work, "upgrade.lock"),
			JournalPath:   filepath.Join(work, "tx.json"),
			RequestExit:   func(context.Context) error { return nil },
			HealthCheck:   func(context.Context, string, InstallReceipt) error { return errors.New("ipc timeout") },
		})
		if !errors.Is(err, ErrTxHealthCheck) || res.Journal.Phase != TxRolledBack {
			t.Fatalf("expected rollback on health failure, res=%+v err=%v", res, err)
		}
		rec, err := VerifyInstallDir(cur)
		if err != nil || rec.Commit != oldCommit {
			t.Fatalf("expected old commit restored, rec=%+v err=%v", rec, err)
		}
		quarantined, err := VerifyInstallDir(res.FailedDir)
		if err != nil || quarantined.Commit != newCommit {
			t.Fatalf("expected failed new version quarantined, q=%+v err=%v", quarantined, err)
		}
	})

	t.Run("rejects-lock-contention-and-tampered-payload", func(t *testing.T) {
		root := t.TempDir()
		cur := filepath.Join(root, "install")
		payload := filepath.Join(root, "payload")
		work := filepath.Join(root, "work")
		buildInstallFixture(t, cur, oldCommit, "v1")
		buildInstallFixture(t, payload, newCommit, "v2")
		if err := os.MkdirAll(work, 0o755); err != nil {
			t.Fatal(err)
		}
		lockPath := filepath.Join(work, "upgrade.lock")
		if err := os.WriteFile(lockPath, []byte("busy"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := CoordinateUpgrade(context.Background(), CoordinateRequest{
			UserConfirmed: true,
			CurrentDir:    cur,
			PayloadDir:    payload,
			WorkRoot:      work,
			LockPath:      lockPath,
			JournalPath:   filepath.Join(work, "tx.json"),
			RequestExit:   func(context.Context) error { return nil },
			HealthCheck:   func(context.Context, string, InstallReceipt) error { return nil },
		})
		if !errors.Is(err, ErrUpgradeLocked) {
			t.Fatalf("expected ErrUpgradeLocked, got %v", err)
		}
		_ = os.Remove(lockPath)
		if err := os.WriteFile(filepath.Join(payload, "extra.bin"), []byte("rogue"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err = CoordinateUpgrade(context.Background(), CoordinateRequest{
			UserConfirmed: true,
			CurrentDir:    cur,
			PayloadDir:    payload,
			WorkRoot:      work,
			LockPath:      lockPath,
			JournalPath:   filepath.Join(work, "tx.json"),
			RequestExit:   func(context.Context) error { t.Fatal("exit must not run on bad payload"); return nil },
			HealthCheck:   func(context.Context, string, InstallReceipt) error { return nil },
		})
		if !errors.Is(err, ErrInstallUnknownFile) {
			t.Fatalf("expected ErrInstallUnknownFile on tampered payload, got %v", err)
		}
	})
}
