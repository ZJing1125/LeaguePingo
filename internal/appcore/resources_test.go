package appcore

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/source"
)

func TestSidecarResourceActivationPhases(t *testing.T) {
	// Policy injection must not compete with Open's asynchronous initial
	// engine snapshot. Production has only the ordered engine callback writer.
	r := &Runtime{resources: diagnostics.NewHostResources()}
	for _, tc := range []struct {
		connected bool
		phase     string
		active    bool
	}{
		{true, "GameStart", false}, {true, "InProgress", true}, {false, "InProgress", false}, {true, "ChampSelect", false},
	} {
		r.observeResources(core.Snapshot{Connected: tc.connected, Phase: tc.phase})
		if r.resources.Snapshot().Active != tc.active {
			t.Fatalf("connected=%v phase=%s: active=%v, want %v", tc.connected, tc.phase, r.resources.Snapshot().Active, tc.active)
		}
	}
}

func TestSidecarResourceExportAndShutdownScope(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := Open(ctx, t.TempDir(), func() (source.Source, error) { return nil, source.ErrNotConnected }, nil)
	t.Cleanup(func() { _ = r.Close() })
	path, err := r.ExportDiagnostics()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Scope     string                     `json:"scope"`
		Resources diagnostics.ResourceMetric `json:"resources"`
		Host      HostDiagnostics            `json:"host"`
	}
	if json.Unmarshal(data, &report) != nil || report.Scope != "launch-parent-tree" || report.Resources.MemorySamples != 0 || report.Resources.LastPrivateBytes != nil || report.Resources.LastCPUPercentMachine != nil {
		t.Fatal("unobserved resources fabricated or wrong export scope")
	}
	if report.Host.State != "inactive" || report.Host.ClientAvailable || report.Host.GameAvailable || report.Host.Access.ElevationMismatch {
		t.Fatal("diagnostic export fabricated native observations")
	}
	cancel()
	done := make(chan struct{})
	go func() { r.Run(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("resource worker failed to stop")
	}
	if r.resources.Snapshot().Active {
		t.Fatal("shutdown kept resource sampler active")
	}
}
