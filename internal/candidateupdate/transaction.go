package candidateupdate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	TxJournalSchema = 1
	maxJournalBytes = 256 << 10
)

type TxPhase string

const (
	TxPrepared     TxPhase = "prepared"
	TxMovedCurrent TxPhase = "moved-current"
	TxPromotedNew  TxPhase = "promoted-new"
	TxCommitted    TxPhase = "committed"
	TxRolledBack   TxPhase = "rolled-back"
)

var (
	ErrTxInvalid        = errors.New("invalid upgrade transaction request")
	ErrTxDifferentVol   = errors.New("upgrade directories must share the same volume")
	ErrTxTargetExists   = errors.New("transaction backup or quarantine target already exists")
	ErrTxHealthCheck    = errors.New("new candidate version failed health check")
	ErrTxCorruptJournal = errors.New("corrupt or unsupported upgrade transaction journal")
)

// HealthChecker verifies a newly promoted installation directory before commit.
// Callers must ensure health checks never trigger LCU write actions.
type HealthChecker func(ctx context.Context, installDir string, target InstallReceipt) error

// TxRequest defines one isolated directory-swap upgrade transaction.
type TxRequest struct {
	CurrentDir  string
	StagedDir   string
	BackupDir   string
	FailedDir   string
	JournalPath string
	HealthCheck HealthChecker
	// failAfterPhase is used by tests to simulate process interruption at a boundary.
	failAfterPhase TxPhase
}

// TxJournal records every directory-rename boundary for crash recovery.
type TxJournal struct {
	SchemaVersion int     `json:"schemaVersion"`
	Phase         TxPhase `json:"phase"`
	CurrentDir    string  `json:"currentDir"`
	StagedDir     string  `json:"stagedDir"`
	BackupDir     string  `json:"backupDir"`
	FailedDir     string  `json:"failedDir"`
	OldCommit     string  `json:"oldCommit"`
	NewCommit     string  `json:"newCommit"`
}

// ExecuteUpgradeTransaction validates current and staged directories, journals
// each rename boundary, runs the health check, and rolls back on failure.
// It never touches user profile/Roaming config directories.
func ExecuteUpgradeTransaction(ctx context.Context, req TxRequest) (*TxJournal, error) {
	curReceipt, newReceipt, err := validateTxPreconditions(req)
	if err != nil {
		return nil, err
	}
	j := &TxJournal{
		SchemaVersion: TxJournalSchema,
		Phase:         TxPrepared,
		CurrentDir:    req.CurrentDir,
		StagedDir:     req.StagedDir,
		BackupDir:     req.BackupDir,
		FailedDir:     req.FailedDir,
		OldCommit:     curReceipt.Commit,
		NewCommit:     newReceipt.Commit,
	}
	if err := syncJournal(req.JournalPath, j); err != nil {
		return nil, err
	}
	if req.failAfterPhase == TxPrepared {
		return j, ErrStage
	}
	if err := promoteDirectories(req, j); err != nil {
		return j, err
	}
	if err := req.HealthCheck(ctx, req.CurrentDir, *newReceipt); err != nil {
		if rerr := rollbackPromoted(req.JournalPath, j); rerr != nil {
			return j, errors.Join(ErrTxHealthCheck, err, rerr)
		}
		return j, errors.Join(ErrTxHealthCheck, err)
	}
	j.Phase = TxCommitted
	if err := syncJournal(req.JournalPath, j); err != nil {
		return j, err
	}
	return j, nil
}

func promoteDirectories(req TxRequest, j *TxJournal) error {
	if err := os.Rename(req.CurrentDir, req.BackupDir); err != nil {
		return err
	}
	j.Phase = TxMovedCurrent
	if err := syncJournal(req.JournalPath, j); err != nil {
		return err
	}
	if req.failAfterPhase == TxMovedCurrent {
		return ErrStage
	}
	if err := os.Rename(req.StagedDir, req.CurrentDir); err != nil {
		_ = os.Rename(req.BackupDir, req.CurrentDir)
		j.Phase = TxRolledBack
		_ = syncJournal(req.JournalPath, j)
		return err
	}
	j.Phase = TxPromotedNew
	if err := syncJournal(req.JournalPath, j); err != nil {
		return err
	}
	if req.failAfterPhase == TxPromotedNew {
		return ErrStage
	}
	return nil
}

// RecoverTransaction idempotently recovers an interrupted upgrade transaction
// from its journal file. Unknown or corrupt journals fail closed.
func RecoverTransaction(journalPath string) (*TxJournal, error) {
	j, err := readJournal(journalPath)
	if err != nil {
		return nil, err
	}
	switch j.Phase {
	case TxCommitted, TxRolledBack:
		return j, nil
	case TxPrepared:
		j.Phase = TxRolledBack
		return j, syncJournal(journalPath, j)
	case TxMovedCurrent:
		if err := restoreBackupOnly(j); err != nil {
			return j, err
		}
		j.Phase = TxRolledBack
		return j, syncJournal(journalPath, j)
	case TxPromotedNew:
		if err := rollbackPromoted(journalPath, j); err != nil {
			return j, err
		}
		return j, nil
	default:
		return nil, ErrTxCorruptJournal
	}
}

func restoreBackupOnly(j *TxJournal) error {
	if pathExists(j.CurrentDir) {
		return ErrTxTargetExists
	}
	if !pathExists(j.BackupDir) {
		return ErrTxCorruptJournal
	}
	return os.Rename(j.BackupDir, j.CurrentDir)
}

func rollbackPromoted(journalPath string, j *TxJournal) error {
	if pathExists(j.CurrentDir) {
		if pathExists(j.FailedDir) {
			return ErrTxTargetExists
		}
		if err := os.Rename(j.CurrentDir, j.FailedDir); err != nil {
			return err
		}
	}
	if !pathExists(j.BackupDir) {
		return ErrTxCorruptJournal
	}
	if err := os.Rename(j.BackupDir, j.CurrentDir); err != nil {
		return err
	}
	j.Phase = TxRolledBack
	return syncJournal(journalPath, j)
}

func validateTxPreconditions(req TxRequest) (*InstallReceipt, *InstallReceipt, error) {
	if req.CurrentDir == "" || req.StagedDir == "" || req.BackupDir == "" ||
		req.FailedDir == "" || req.JournalPath == "" || req.HealthCheck == nil {
		return nil, nil, ErrTxInvalid
	}
	paths := []string{req.CurrentDir, req.StagedDir, req.BackupDir, req.FailedDir}
	vol := strings.ToUpper(filepath.VolumeName(req.CurrentDir))
	for _, p := range paths[1:] {
		if strings.ToUpper(filepath.VolumeName(p)) != vol {
			return nil, nil, ErrTxDifferentVol
		}
	}
	if pathExists(req.BackupDir) || pathExists(req.FailedDir) || pathExists(req.JournalPath) {
		return nil, nil, ErrTxTargetExists
	}
	curReceipt, err := VerifyInstallDir(req.CurrentDir)
	if err != nil {
		return nil, nil, err
	}
	newReceipt, err := VerifyInstallDir(req.StagedDir)
	if err != nil {
		return nil, nil, err
	}
	return curReceipt, newReceipt, nil
}

func syncJournal(journalPath string, j *TxJournal) error {
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := journalPath + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, journalPath)
}

func readJournal(journalPath string) (*TxJournal, error) {
	info, err := os.Lstat(journalPath)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() > maxJournalBytes {
		return nil, ErrTxCorruptJournal
	}
	raw, err := os.ReadFile(journalPath)
	if err != nil {
		return nil, ErrTxCorruptJournal
	}
	var j TxJournal
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&j); err != nil {
		return nil, ErrTxCorruptJournal
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, ErrTxCorruptJournal
	}
	if j.SchemaVersion != TxJournalSchema || j.CurrentDir == "" || j.BackupDir == "" || j.FailedDir == "" {
		return nil, ErrTxCorruptJournal
	}
	return &j, nil
}

func pathExists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}
