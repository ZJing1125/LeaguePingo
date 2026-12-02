package appcore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"leaguepingo/internal/apperrors"
)

// WriteDiagnostics only accepts reports assembled by trusted backend callers.
// RPC clients cannot provide report data or choose an output path.
func WriteDiagnostics(dir string, report any) (string, error) {
	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", apperrors.New(apperrors.DiagnosticWriteFailed)
	}
	dir = filepath.Join(dir, "diagnostics")
	if os.MkdirAll(dir, 0700) != nil {
		return "", apperrors.New(apperrors.DiagnosticWriteFailed)
	}
	f, err := os.CreateTemp(dir, "leaguepingo-*.json")
	if err != nil {
		return "", apperrors.New(apperrors.DiagnosticWriteFailed)
	}
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(f.Name())
		return "", apperrors.New(apperrors.DiagnosticWriteFailed)
	}
	return f.Name(), nil
}

func (r *Runtime) ExportDiagnostics() (string, error) {
	report := struct {
		Created time.Time `json:"created"`
		Info    AppInfo   `json:"info"`
		Scope   string    `json:"scope"`
	}{time.Now().UTC(), r.Service.Info(), "Go sidecar only"}
	return WriteDiagnostics(r.configDir, report)
}
