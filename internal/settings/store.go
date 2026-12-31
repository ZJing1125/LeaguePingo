package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/atomicfile"
)

type Rect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}
type VoiceRule struct {
	Enabled bool `json:"enabled"`
	Unknown bool `json:"unknown"`
	Combat  bool `json:"combat"`
}
type Voice struct {
	Enabled   bool      `json:"enabled"`
	Muted     bool      `json:"muted"`
	Volume    int       `json:"volume"`
	Resource  VoiceRule `json:"resource"`
	Personal  VoiceRule `json:"personal"`
	Item      VoiceRule `json:"item"`
	Situation VoiceRule `json:"situation"`
	Positive  VoiceRule `json:"positive"`
	Mayhem    VoiceRule `json:"mayhem"`
}

func (s *Store) SetVoice(v Voice) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.Voice = v
}

type Config struct {
	Voice               Voice  `json:"voice"`
	AutoAnalysisBrief   bool   `json:"autoAnalysisBrief"`
	AnalysisAudience    string `json:"analysisAudience"`
	AnalysisIncludeSelf bool   `json:"analysisIncludeSelf"`
	AutoSkipHonor       bool   `json:"autoSkipHonor"`
	AutoReturnEnabled   bool   `json:"autoReturnEnabled"`
	AutoQueueEnabled    bool   `json:"autoQueueEnabled"`
	AutoQueueDelay      int    `json:"autoQueueDelay"`
	AutoAcceptEnabled   bool   `json:"autoAcceptEnabled"`
	AutoAcceptDelay     int    `json:"autoAcceptDelay"`
	Schema              int    `json:"schema"`
	Shortcut            string `json:"shortcut"`
	Pinned              bool   `json:"pinned"`
	HoldEnabled         bool   `json:"holdEnabled"`
	HoldKey             string `json:"holdKey"`
	Main                Rect   `json:"main"`
	Overlay             Rect   `json:"overlay"`
	SidebarEnabled      bool   `json:"sidebarEnabled"`
	PreviewEnabled      bool   `json:"previewEnabled"`
	SidebarWidth        int    `json:"sidebarWidth"`
	GuidesEnabled       bool   `json:"guidesEnabled"`
}
type Store struct {
	mu     sync.Mutex
	path   string
	config Config
}

func Default() Config {
	return Config{Voice: Voice{Volume: 65, Resource: VoiceRule{Enabled: true, Unknown: true}}, AnalysisAudience: "team", AnalysisIncludeSelf: true, Schema: 1, AutoQueueDelay: 10, AutoAcceptDelay: 1, Shortcut: "Ctrl+Shift+P", Pinned: true, HoldEnabled: true, HoldKey: "Backquote", SidebarEnabled: true, PreviewEnabled: true, SidebarWidth: 320, GuidesEnabled: true, Main: Rect{Width: 1280, Height: 800}, Overlay: Rect{Width: 1100, Height: 640}}
}
func Open(path string) (*Store, error) {
	s := &Store{path: path, config: Default()}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, apperrors.New(apperrors.SettingsReadFailed)
	}
	c := Default()
	if json.Unmarshal(b, &c) != nil || c.Schema != 1 {
		return s, apperrors.New(apperrors.SettingsReadFailed)
	}
	c, err = Normalize(c)
	if err != nil {
		return s, err
	}

	s.config = c
	return s, nil
}

// Normalize applies the same validation to loaded and explicitly migrated v1 settings.
func Normalize(c Config) (Config, error) {
	c.Voice.Volume = max(0, min(c.Voice.Volume, 100))
	if c.Schema != 1 {
		return Config{}, apperrors.New(apperrors.SettingsReadFailed)
	}
	key, err := NormalizeShortcut(c.Shortcut)
	if err != nil {
		return Config{}, apperrors.New(apperrors.SettingsReadFailed)
	}
	if !ValidAutoAcceptDelay(c.AutoAcceptDelay) {
		c.AutoAcceptDelay = 1
		c.AutoAcceptEnabled = false
	}
	if c.AnalysisAudience != "team" && c.AnalysisAudience != "self" {
		c.AutoAnalysisBrief, c.AnalysisAudience = false, "team"
	}
	if !ValidAutoQueueDelay(c.AutoQueueDelay) {
		c.AutoQueueDelay = 10
		c.AutoReturnEnabled = false
		c.AutoQueueEnabled = false
	}
	c.Shortcut = key
	c.SidebarWidth = max(280, min(c.SidebarWidth, 420))
	if !ValidHoldKey(c.HoldKey) {
		c.HoldKey = "Backquote"
		c.HoldEnabled = false
	}
	return c, nil
}
func (s *Store) Snapshot() Config { s.mu.Lock(); defer s.mu.Unlock(); return s.config }
func (s *Store) SetBounds(main bool, r Rect) {
	if r.Width < 100 || r.Height < 100 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if main {
		s.config.Main = r
	} else {
		s.config.Overlay = r
	}
}
func (s *Store) SetPinned(p bool)       { s.mu.Lock(); s.config.Pinned = p; s.mu.Unlock() }
func (s *Store) SetShortcut(key string) { s.mu.Lock(); s.config.Shortcut = key; s.mu.Unlock() }
func ValidHoldKey(key string) bool {
	return key == "Backquote" || key == "F8" || key == "F9" || key == "F10"
}
func (s *Store) SetHold(enabled bool, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.HoldEnabled, s.config.HoldKey = enabled, key
}
func (s *Store) SetCompanion(sidebar, preview bool, width int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.SidebarEnabled, s.config.PreviewEnabled, s.config.SidebarWidth = sidebar, preview, max(280, min(width, 420))
}
func (s *Store) SetGuides(enabled bool) { s.mu.Lock(); s.config.GuidesEnabled = enabled; s.mu.Unlock() }
func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return apperrors.New(apperrors.SettingsWriteFailed)
	}
	if os.MkdirAll(filepath.Dir(s.path), 0700) != nil {
		return apperrors.New(apperrors.SettingsWriteFailed)
	}
	// Atomic write (random temp name, fsync, 3 rename attempts, 0600) is
	// shared with the history cache and the guide cache via atomicfile.
	if atomicfile.WriteFile(s.path, "settings-*.tmp", b, os.Rename) != nil {
		return apperrors.New(apperrors.SettingsWriteFailed)
	}
	return nil
}

var shortcutPattern = regexp.MustCompile(`^CTRL\+SHIFT\+[A-Z]$`)

func NormalizeShortcut(key string) (string, error) {
	key = strings.ToUpper(strings.TrimSpace(key))
	if !shortcutPattern.MatchString(key) {
		return "", apperrors.New(apperrors.InvalidShortcut)
	}
	return "Ctrl+Shift+" + key[len(key)-1:], nil
}

// Keep the entire window inside a connected monitor work area. Negative monitor
// coordinates are valid; disconnected-screen positions fall back to the first.
func Clamp(r Rect, areas []Rect, minWidth, minHeight int) Rect {
	if len(areas) == 0 {
		return Rect{X: 80, Y: 80, Width: max(minWidth, min(r.Width, 1600)), Height: max(minHeight, min(r.Height, 1000))}
	}
	area := areas[0]
	for _, a := range areas {
		if r.X >= a.X && r.X < a.X+a.Width && r.Y >= a.Y && r.Y < a.Y+a.Height {
			area = a
			break
		}
	}
	r.Width = min(area.Width, max(minWidth, min(r.Width, 3000)))
	r.Height = min(area.Height, max(minHeight, min(r.Height, 2000)))
	r.X = max(area.X, min(r.X, area.X+area.Width-r.Width))
	r.Y = max(area.Y, min(r.Y, area.Y+area.Height-r.Height))
	return r
}

func (s *Store) SetAutoAccept(enabled bool, delay int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.AutoAcceptEnabled, s.config.AutoAcceptDelay = enabled, delay
}

func (s *Store) SetPostGame(ret, queue bool, delay int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.AutoReturnEnabled, s.config.AutoQueueEnabled, s.config.AutoQueueDelay = ret, queue, delay
}

func (s *Store) SetSkipHonor(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.AutoSkipHonor = enabled
}

func (s *Store) SetAnalysisBrief(enabled bool, audience string, self bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.AutoAnalysisBrief, s.config.AnalysisAudience, s.config.AnalysisIncludeSelf = enabled, audience, self
}
