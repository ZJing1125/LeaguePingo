// Package settingsmigration imports only explicit, bounded v1 preferences.
// It never merges existing profiles or copies caches, identities or credentials.
package settingsmigration

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"

	"leaguepingo/internal/profilelease"
	"leaguepingo/internal/settings"
)

const MaxSourceBytes = 65536

var ErrSource = errors.New("unsupported or unavailable source settings")
var ErrTarget = errors.New("target settings already exist or path is unsafe")
var ErrChanged = errors.New("source changed; inspect again before importing")
var ErrPublish = errors.New("settings could not be published; source preserved")
var hashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

type Report struct {
	SourceSHA256 string   `json:"sourceSHA256"`
	SourceSchema int      `json:"sourceSchema"`
	TargetState  string   `json:"targetState"`
	Imported     []string `json:"imported"`
	Disabled     []string `json:"disabled"`
	Reset        []string `json:"reset"`
}

func uniqueValue(d *json.Decoder, depth int) error {
	if depth > 4 {
		return ErrSource
	}
	token, err := d.Token()
	if err != nil {
		return ErrSource
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		if token == nil {
			return ErrSource
		}
		return nil
	}
	if delimiter != '{' {
		return ErrSource
	}
	seen := map[string]bool{}
	for d.More() {
		name, err := d.Token()
		if err != nil {
			return ErrSource
		}
		key, ok := name.(string)
		if !ok || seen[key] {
			return ErrSource
		}
		seen[key] = true
		if uniqueValue(d, depth+1) != nil {
			return ErrSource
		}
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') {
		return ErrSource
	}
	return nil
}
func knownFields(fields map[string]json.RawMessage, typ reflect.Type) bool {
	allowed := map[string]reflect.Type{}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		allowed[f.Tag.Get("json")] = f.Type
	}
	for name, value := range fields {
		fieldType, ok := allowed[name]
		if !ok {
			return false
		}
		if fieldType.Kind() == reflect.Struct {
			var nested map[string]json.RawMessage
			if json.Unmarshal(value, &nested) != nil || !knownFields(nested, fieldType) {
				return false
			}
		}
	}
	return true
}
func prepare(data []byte) (settings.Config, Report, error) {
	c := settings.Default()
	out := Report{}
	if len(data) > MaxSourceBytes {
		return c, out, ErrSource
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if uniqueValue(d, 0) != nil {
		return c, out, ErrSource
	}
	if _, err := d.Token(); err != io.EOF {
		return c, out, ErrSource
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil || string(fields["schema"]) != "1" || !knownFields(fields, reflect.TypeFor[settings.Config]()) {
		return c, out, ErrSource
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil {
		return c, out, ErrSource
	}
	c, err := settings.Normalize(c)
	if err != nil {
		return c, out, ErrSource
	}
	c.AutoAnalysisBrief = false
	c.AutoSkipHonor = false
	c.AutoReturnEnabled = false
	c.AutoQueueEnabled = false
	c.AutoAcceptEnabled = false
	c.HoldEnabled = false
	c.Main = settings.Default().Main
	c.Overlay = settings.Default().Overlay
	hash := sha256.Sum256(data)
	out = Report{SourceSHA256: hex.EncodeToString(hash[:]), SourceSchema: 1,
		Imported: []string{"analysisAudience", "analysisIncludeSelf", "autoQueueDelay", "autoAcceptDelay", "shortcut", "pinned", "holdKey", "sidebarEnabled", "previewEnabled", "sidebarWidth", "guidesEnabled"},
		Disabled: []string{"autoAnalysisBrief", "autoSkipHonor", "autoReturnEnabled", "autoQueueEnabled", "autoAcceptEnabled", "holdEnabled"}, Reset: []string{"main", "overlay"}}
	kept := make([]string, 0, len(out.Imported))
	for _, name := range out.Imported {
		if _, ok := fields[name]; ok {
			kept = append(kept, name)
		}
	}
	out.Imported = kept
	return c, out, nil
}
func targetState(dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", ErrTarget
	}
	for at := dir; ; at = filepath.Dir(at) {
		stat, err := os.Lstat(at)
		if err == nil && (!stat.IsDir() || stat.Mode()&os.ModeSymlink != 0) {
			return "", ErrTarget
		}
		if err != nil && !os.IsNotExist(err) {
			return "", ErrTarget
		}
		if filepath.Dir(at) == at {
			break
		}
	}
	stat, err := os.Lstat(filepath.Join(dir, "settings.json"))
	if os.IsNotExist(err) {
		return "missing", nil
	}
	if err != nil || !stat.Mode().IsRegular() || stat.Mode()&os.ModeSymlink != 0 {
		return "", ErrTarget
	}
	return "exists", nil
}
func Inspect(sourceDir, targetDir string) (Report, error) {
	data, err := profilelease.ReadSettings(sourceDir, MaxSourceBytes)
	if err != nil {
		return Report{}, ErrSource
	}
	_, out, err := prepare(data)
	if err != nil {
		return Report{}, err
	}
	out.TargetState, err = targetState(targetDir)
	return out, err
}
func Apply(sourceDir, targetDir, expectedHash string) (Report, error) {
	data, err := profilelease.ReadSettings(sourceDir, MaxSourceBytes)
	if err != nil {
		return Report{}, ErrSource
	}
	config, out, err := prepare(data)
	if err != nil {
		return Report{}, err
	}
	if !hashPattern.MatchString(expectedHash) || expectedHash != out.SourceSHA256 {
		return Report{}, ErrChanged
	}
	state, err := targetState(targetDir)
	if err != nil || state != "missing" {
		return Report{}, ErrTarget
	}
	lease, err := profilelease.Acquire(targetDir)
	if err != nil {
		return Report{}, err
	}
	defer lease.Close()
	state, err = targetState(targetDir)
	if err != nil || state != "missing" {
		return Report{}, ErrTarget
	}
	encoded, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return Report{}, ErrPublish
	}
	if err := publish(targetDir, append(encoded, '\n')); err != nil {
		return Report{}, err
	}
	out.TargetState = "imported"
	return out, nil
}
func publish(dir string, data []byte) error {
	temp, err := os.CreateTemp(dir, "migration-*.tmp")
	if err != nil {
		return ErrPublish
	}
	name := temp.Name()
	defer os.Remove(name)
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return ErrPublish
	}
	if temp.Sync() != nil {
		temp.Close()
		return ErrPublish
	}
	if temp.Close() != nil {
		return ErrPublish
	}
	// Hard-link creation is new-only on Windows/NTFS and Unix. Never fall back
	// to rename, which could replace settings created concurrently.
	if err := os.Link(name, filepath.Join(dir, "settings.json")); err != nil {
		return ErrPublish
	}
	return nil
}
