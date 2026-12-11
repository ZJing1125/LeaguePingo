package settingsmigration

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"leaguepingo/internal/profilelease"
	"leaguepingo/internal/settings"
)

func source(t *testing.T) (string, string, []byte) {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join(root, "old")
	dst := filepath.Join(root, "candidate", "core")
	c := settings.Default()
	c.AutoAnalysisBrief = true
	c.AutoSkipHonor = true
	c.AutoReturnEnabled = true
	c.AutoQueueEnabled = true
	c.AutoAcceptEnabled = true
	c.Shortcut = " ctrl+shift+k "
	c.SidebarWidth = 900
	c.AutoQueueDelay = -10
	c.AutoAcceptDelay = 999
	c.AnalysisAudience = "unknown"
	c.HoldKey = "unknown"
	c.Main = settings.Rect{X: -9000, Y: 5000, Width: 8000, Height: 9000}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(src, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "settings.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	return src, dst, raw
}
func TestInspectHasNoWritesThenImportPreservesSourceAndDisablesActions(t *testing.T) {
	src, dst, raw := source(t)
	report, err := Inspect(src, dst)
	if err != nil {
		t.Fatal(err)
	}
	if report.TargetState != "missing" || len(report.SourceSHA256) != 64 {
		t.Fatal(report)
	}
	if _, err := os.Lstat(filepath.Dir(dst)); !os.IsNotExist(err) {
		t.Fatal("inspect created candidate directories")
	}
	report, err = Apply(src, dst, report.SourceSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if report.TargetState != "imported" {
		t.Fatal(report)
	}
	store, err := settings.Open(filepath.Join(dst, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	c := store.Snapshot()
	if c.AutoAnalysisBrief || c.AutoSkipHonor || c.AutoReturnEnabled || c.AutoQueueEnabled || c.AutoAcceptEnabled || c.HoldEnabled {
		t.Fatal("automatic action restored")
	}
	if c.Shortcut != "Ctrl+Shift+K" || c.SidebarWidth != 420 || c.AutoQueueDelay != 10 || c.AutoAcceptDelay != 1 || c.AnalysisAudience != "team" || c.HoldKey != "Backquote" {
		t.Fatal("normalization drift")
	}
	if c.Main != settings.Default().Main || c.Overlay != settings.Default().Overlay {
		t.Fatal("old DPI coordinates copied")
	}
	after, err := os.ReadFile(filepath.Join(src, "settings.json"))
	if err != nil || !bytes.Equal(raw, after) {
		t.Fatal("source changed")
	}
	existing, err := os.ReadFile(filepath.Join(dst, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(src, dst, report.SourceSHA256); !errors.Is(err, ErrTarget) {
		t.Fatal("existing target accepted", err)
	}
	after, err = os.ReadFile(filepath.Join(dst, "settings.json"))
	if err != nil || !bytes.Equal(existing, after) {
		t.Fatal("existing target changed")
	}
}
func TestChangedSourceBusyTargetAndConcurrentPublishArePreserved(t *testing.T) {
	src, dst, _ := source(t)
	report, err := Inspect(src, dst)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "settings.json"), []byte(`{"schema":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(src, dst, report.SourceSHA256); !errors.Is(err, ErrChanged) {
		t.Fatal(err)
	}
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		t.Fatal("hash mismatch created target")
	}
	report, err = Inspect(src, dst)
	if err != nil {
		t.Fatal(err)
	}
	lease, err := profilelease.Acquire(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(src, dst, report.SourceSHA256); err == nil {
		lease.Close()
		t.Fatal("live profile accepted")
	}
	lease.Close()
	name := filepath.Join(dst, "settings.json")
	keep := []byte("concurrent writer's bytes")
	if err := os.WriteFile(name, keep, 0600); err != nil {
		t.Fatal(err)
	}
	if err := publish(dst, []byte("replacement")); !errors.Is(err, ErrPublish) {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(name)
	if err != nil || !bytes.Equal(actual, keep) {
		t.Fatal("concurrent target overwritten")
	}
	entries, err := os.ReadDir(dst)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "migration-") {
			t.Fatal("temporary source left behind")
		}
	}
}
func TestUnknownSchemasKeysDuplicatesTypesAndBudgetsFailWithoutTargetWrites(t *testing.T) {
	cases := []string{`{}`, `null`, `{"schema":2}`, `{"schema":1,"token":"never log me"}`, `{"schema":1,"schema":1}`, `{"schema":1,"Schema":1}`, `{"schema":1,"main":{"x":1,"x":2}}`, `{"schema":1,"main":{"X":1}}`, `{"schema":1,"holdEnabled":"true"}`, `{"schema":1,"pinned":null}`, `{"schema":1,"shortcut":"Alt+F4"}`, `{"schema":1} {}`, `[]`, strings.Repeat(" ", MaxSourceBytes+1)}
	for _, raw := range cases {
		src, dst, _ := source(t)
		if err := os.WriteFile(filepath.Join(src, "settings.json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Inspect(src, dst); !errors.Is(err, ErrSource) {
			t.Fatalf("unsafe source not rejected: %v", err)
		}
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			t.Fatal("invalid source created target")
		}
	}
}
func TestReportContainsOnlyDigestsAndFieldNames(t *testing.T) {
	src, dst, _ := source(t)
	report, err := Inspect(src, dst)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, sensitive := range []string{src, dst, "Ctrl+Shift+K", "9000", "unknown"} {
		if bytes.Contains(encoded, []byte(sensitive)) {
			t.Fatal("raw preferences/path leaked")
		}
	}
	if !reflect.DeepEqual(report.Reset, []string{"main", "overlay"}) {
		t.Fatal(report)
	}
}

func TestAbsentPreferenceFieldsAreNotReportedAsCopied(t *testing.T) {
	_, report, err := prepare([]byte(`{"schema":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Imported) != 0 {
		t.Fatal("absent defaults reported as copied")
	}
}
