package appcore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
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
		Created   time.Time                  `json:"created"`
		Info      AppInfo                    `json:"info"`
		Scope     string                     `json:"scope"`
		Resources diagnostics.ResourceMetric `json:"resources"`
		Host      HostDiagnostics            `json:"host"`
	}{time.Now().UTC(), r.Service.Info(), "launch-parent-tree", r.resources.Snapshot(), r.HostDiagnostics()}
	return WriteDiagnostics(r.configDir, report)
}

func (r *Runtime) observeResources(s core.Snapshot) {
	r.resources.SetActive(s.Connected && s.Phase == "InProgress")
}
