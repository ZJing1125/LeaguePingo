package candidateupdate

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrUpgradeNotConfirmed = errors.New("upgrade requires explicit user confirmation")
	ErrUpgradeInGame       = errors.New("upgrade refused while game session is active")
	ErrUpgradeExitUncertain = errors.New("failed to confirm graceful assistant exit")
	ErrUpgradeLocked       = errors.New("another upgrade transaction is already in progress")
)

// ExitCoordinator requests graceful shutdown of the currently running assistant
// session before directory swap. It must never kill game processes or infer
// safety solely from process-name polling.
type ExitCoordinator func(ctx context.Context) error

// CoordinateRequest defines a full P4 step-4 upgrade coordination flow:
// explicit user gate + non-in-game check + exclusive lock + payload staging +
// graceful exit coordination + journaled directory swap + health check.
type CoordinateRequest struct {
	UserConfirmed bool
	InGame        bool
	CurrentDir    string
	PayloadDir    string
	WorkRoot      string
	LockPath      string
	JournalPath   string
	RequestExit   ExitCoordinator
	HealthCheck   HealthChecker
}

// CoordinateResult records the directories and journal produced by one run.
type CoordinateResult struct {
	Journal   *TxJournal
	StagedDir string
	BackupDir string
	FailedDir string
}

// StagePayloadDir verifies a source payload directory against its InstallReceipt
// and copies only the receipt-declared managed files plus receipt/INI metadata
// into an exclusively created same-volume staging directory, then re-verifies
// the staged directory.
func StagePayloadDir(payloadDir, stagedDir, referenceDir string) (*InstallReceipt, error) {
	if strings.TrimSpace(payloadDir) == "" || strings.TrimSpace(stagedDir) == "" || strings.TrimSpace(referenceDir) == "" {
		return nil, ErrTxInvalid
	}
	if !strings.EqualFold(filepath.VolumeName(referenceDir), filepath.VolumeName(stagedDir)) {
		return nil, ErrTxDifferentVol
	}
	if _, err := os.Lstat(stagedDir); err == nil {
		return nil, ErrTxTargetExists
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	srcReceipt, err := VerifyInstallDir(payloadDir)
	if err != nil {
		return nil, err
	}
	if err := os.Mkdir(stagedDir, 0o755); err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(stagedDir)
		}
	}()

	entries := make([]string, 0, len(srcReceipt.Files)+len(srcReceipt.Auxiliary)+2)
	for _, f := range srcReceipt.Files {
		entries = append(entries, f.Name)
	}
	entries = append(entries, InstallReceiptName)
	for _, aux := range srcReceipt.Auxiliary {
		if aux == InstallReceiptName {
			continue
		}
		if _, err := os.Lstat(filepath.Join(payloadDir, filepath.FromSlash(aux))); err == nil {
			entries = append(entries, aux)
		}
	}
	for _, rel := range entries {
		src := filepath.Join(payloadDir, filepath.FromSlash(rel))
		dst := filepath.Join(stagedDir, filepath.FromSlash(rel))
		if err := copyVerifiedFile(src, dst); err != nil {
			return nil, err
		}
	}
	stagedReceipt, err := VerifyInstallDir(stagedDir)
	if err != nil {
		return nil, err
	}
	ok = true
	return stagedReceipt, nil
}

// CoordinateUpgrade executes the conservative P4 upgrade orchestration without
// touching user Roaming config, shortcuts, or registry entries.
func CoordinateUpgrade(ctx context.Context, req CoordinateRequest) (*CoordinateResult, error) {
	if !req.UserConfirmed {
		return nil, ErrUpgradeNotConfirmed
	}
	if req.InGame {
		return nil, ErrUpgradeInGame
	}
	if req.RequestExit == nil || req.HealthCheck == nil ||
		strings.TrimSpace(req.CurrentDir) == "" ||
		strings.TrimSpace(req.PayloadDir) == "" ||
		strings.TrimSpace(req.WorkRoot) == "" ||
		strings.TrimSpace(req.LockPath) == "" ||
		strings.TrimSpace(req.JournalPath) == "" {
		return nil, ErrTxInvalid
	}
	releaseLock, err := acquireUpgradeLock(req.LockPath)
	if err != nil {
		return nil, err
	}
	defer releaseLock()

	// Verify current installation before creating any staging directory.
	if _, err := VerifyInstallDir(req.CurrentDir); err != nil {
		return nil, err
	}
	stagedDir := filepath.Join(req.WorkRoot, "staged")
	backupDir := filepath.Join(req.WorkRoot, "backup")
	failedDir := filepath.Join(req.WorkRoot, "failed")

	if _, err := StagePayloadDir(req.PayloadDir, stagedDir, req.CurrentDir); err != nil {
		return nil, err
	}
	if err := req.RequestExit(ctx); err != nil {
		_ = os.RemoveAll(stagedDir)
		return nil, errors.Join(ErrUpgradeExitUncertain, err)
	}
	journal, err := ExecuteUpgradeTransaction(ctx, TxRequest{
		CurrentDir:  req.CurrentDir,
		StagedDir:   stagedDir,
		BackupDir:   backupDir,
		FailedDir:   failedDir,
		JournalPath: req.JournalPath,
		HealthCheck: req.HealthCheck,
	})
	return &CoordinateResult{
		Journal:   journal,
		StagedDir: stagedDir,
		BackupDir: backupDir,
		FailedDir: failedDir,
	}, err
}

func acquireUpgradeLock(lockPath string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return nil, ErrUpgradeLocked
		}
		return nil, err
	}
	_ = f.Close()
	return func() { _ = os.Remove(lockPath) }, nil
}

func copyVerifiedFile(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return ErrInstallSymlink
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
