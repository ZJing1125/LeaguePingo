package appcore

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"leaguepingo/internal/settings"
	"leaguepingo/internal/source"
)

func TestHostSettingsPersistAndValidate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := t.TempDir()
	r := Open(ctx, dir, func() (source.Source, error) { return nil, source.ErrNotConnected }, nil)
	t.Cleanup(func() { _ = r.Close() })
	s := r.Service
	for _, invalid := range []func() error{
		func() error { _, err := s.ConfigureCompanion(true, true, 279); return err },
		func() error { _, err := s.ConfigureCompanion(true, true, 421); return err },
		func() error { _, err := s.ConfigureHold(true, "F1"); return err },
		func() error { _, err := s.ConfigureShortcut("Alt+F4"); return err },
	} {
		if invalid() == nil {
			t.Fatal("invalid setting accepted")
		}
	}
	if _, err := s.ConfigureCompanion(false, false, 360); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfigureHold(false, "F8"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfigureShortcut("ctrl+shift+q"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetOverlayPinned(false); err != nil {
		t.Fatal(err)
	}
	rect := settings.Rect{X: -1200, Y: 200, Width: 1000, Height: 700}
	if err := r.SaveWindowBounds(true, rect); err != nil {
		t.Fatal(err)
	}
	saved, err := settings.Open(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := saved.Snapshot()
	if cfg.Main != rect {
		t.Fatal("window geometry was not persisted")
	}
	if cfg.SidebarEnabled || cfg.PreviewEnabled || cfg.SidebarWidth != 360 || cfg.HoldEnabled || cfg.HoldKey != "F8" || cfg.Shortcut != "Ctrl+Shift+Q" || cfg.Pinned {
		t.Fatalf("configuration mismatch: %+v", cfg)
	}
}

func TestHostSettingsRollbackOnWriteFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := t.TempDir()
	r := Open(ctx, dir, func() (source.Source, error) { return nil, source.ErrNotConnected }, nil)
	t.Cleanup(func() { _ = r.Close() })
	// A directory at the target file deterministically rejects atomic replacement
	// on both Windows and Linux, without relying on current user privileges.
	if err := os.Mkdir(filepath.Join(dir, "settings.json"), 0700); err != nil {
		t.Fatal(err)
	}
	before := r.Settings.Snapshot()
	s := r.Service
	for _, change := range []func() error{
		func() error { _, err := s.ConfigureCompanion(false, false, 360); return err },
		func() error { _, err := s.ConfigureHold(false, "F8"); return err },
		func() error { _, err := s.ConfigureShortcut("Ctrl+Shift+Q"); return err },
		func() error { _, err := s.SetOverlayPinned(false); return err },
		func() error { return r.SaveWindowBounds(false, settings.Rect{X: -1000, Width: 1000, Height: 700}) },
	} {
		if change() == nil {
			t.Fatal("write failure was hidden")
		}
		if r.Settings.Snapshot() != before {
			t.Fatal("failed mutation retained in memory")
		}
	}
}
