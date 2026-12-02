package appcore

import (
	"context"
	"path/filepath"
	"testing"

	"leaguepingo/internal/settings"
	"leaguepingo/internal/source"
)

func TestSettingsAndAutomationUseSharedCore(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := t.TempDir()
	r := Open(ctx, dir, func() (source.Source, error) { return nil, source.ErrNotConnected }, nil)
	s := r.Service
	if s.Info().AutoAcceptEnabled {
		t.Fatal("automation enabled by default")
	}
	if _, err := s.ConfigureAutoAccept(true, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfigureAutoAccept(false, 999); err == nil {
		t.Fatal("invalid delay accepted")
	}
	if _, err := s.ConfigureGuides(false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfigureAnalysisBrief(true, "self", false); err != nil {
		t.Fatal(err)
	}
	store, err := settings.Open(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	c := store.Snapshot()
	if !c.AutoAcceptEnabled || c.AutoAcceptDelay != 3 || c.GuidesEnabled || !c.AutoAnalysisBrief || c.AnalysisAudience != "self" {
		t.Fatalf("settings mismatch: %+v", c)
	}
	if s.Info().AnalysisIncludeSelf {
		t.Fatal("wrong in-memory configuration")
	}
}
