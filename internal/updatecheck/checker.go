// Package updatecheck tracks official releases through downloads.json and the
// GitHub Releases API without downloading or installing software until the
// user explicitly starts an update.
package updatecheck

import (
	"context"
	"errors"
	"leaguepingo/internal/releaseversion"
	"net/http"
	"strings"
	"sync"
	"time"
)

type State struct {
	Status          string    `json:"status"`
	CurrentVersion  string    `json:"currentVersion"`
	CurrentCommit   string    `json:"currentCommit,omitempty"`
	LatestVersion   string    `json:"latestVersion,omitempty"`
	LatestTag       string    `json:"latestTag,omitempty"`
	LatestCommit    string    `json:"latestCommit,omitempty"`
	Channel         string    `json:"channel,omitempty"`
	PublishedAt     string    `json:"publishedAt,omitempty"`
	URL             string    `json:"url,omitempty"`
	AssetName       string    `json:"assetName,omitempty"`
	AssetSize       int64     `json:"assetSize,omitempty"`
	DownloadedBytes int64     `json:"downloadedBytes,omitempty"`
	TotalBytes      int64     `json:"totalBytes,omitempty"`
	Progress        int       `json:"progress,omitempty"`
	ErrorMessage    string    `json:"errorMessage,omitempty"`
	CanSelfUpdate   bool      `json:"canSelfUpdate"`
	CheckedAt       time.Time `json:"checkedAt,omitempty"`
}

type Checker struct {
	mu            sync.RWMutex
	current       string
	currentCommit string
	client        *http.Client
	now           func() time.Time
	onChange      func(State)
	state         State
	latest        *releaseEntry
	checking      bool
	installing    bool
	cancelInstall context.CancelFunc
}

// NewUpdater creates a release checker/updater tracking official downloads.json
// (Shanghai COS mirror) and GitHub Releases (including dev prereleases).
func NewUpdater(currentVersion, currentCommit string, client *http.Client, onChange func(State)) *Checker {
	if client == nil {
		client = &http.Client{Timeout: updaterHTTPTimeout, CheckRedirect: safeUpdaterRedirect}
	}
	return &Checker{
		current:       currentVersion,
		currentCommit: strings.TrimSpace(currentCommit),
		client:        client,
		now:           time.Now,
		onChange:      onChange,
		state: State{
			Status:         "idle",
			CurrentVersion: currentVersion,
			CurrentCommit:  strings.TrimSpace(currentCommit),
			CanSelfUpdate:  canSelfUpdate(),
		},
	}
}

func safeUpdaterRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 3 || req.URL.Scheme != "https" {
		return errors.New("update redirect refused")
	}
	switch strings.ToLower(req.URL.Hostname()) {
	case "lolpingo.top", "zjing1125.github.io", "api.github.com":
		return nil
	default:
		return errors.New("update redirect refused")
	}
}

func (c *Checker) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

func (c *Checker) Cancel() State {
	c.mu.Lock()
	cancel := c.cancelInstall
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return c.Snapshot()
}

func (c *Checker) setCancel(fn context.CancelFunc) {
	c.mu.Lock()
	c.cancelInstall = fn
	c.mu.Unlock()
}

func (c *Checker) emit(state State) {
	if c.onChange != nil {
		go c.onChange(state)
	}
}

func (c *Checker) updateState(mutate func(*State)) State {
	c.mu.Lock()
	mutate(&c.state)
	state := c.state
	c.mu.Unlock()
	c.emit(state)
	return state
}

func (c *Checker) failInstall(msg string) State {
	c.mu.Lock()
	c.installing = false
	c.state.Status = "error"
	c.state.ErrorMessage = msg
	c.state.Progress = 0
	state := c.state
	c.mu.Unlock()
	c.emit(state)
	return state
}

func (c *Checker) restoreAvailable() State {
	c.mu.Lock()
	c.installing = false
	c.state.Status = "available"
	c.state.DownloadedBytes = 0
	c.state.Progress = 0
	c.state.ErrorMessage = ""
	state := c.state
	c.mu.Unlock()
	c.emit(state)
	return state
}

// Check coalesces concurrent callers. A failed check stays silent to users and
// is represented only by the fixed unavailable status; raw network errors are
// not retained.
func (c *Checker) Check(ctx context.Context) State {
	c.mu.Lock()
	if c.checking || c.installing {
		state := c.state
		c.mu.Unlock()
		return state
	}
	c.checking = true
	c.state = State{
		Status:         "checking",
		CurrentVersion: c.current,
		CurrentCommit:  c.currentCommit,
		CanSelfUpdate:  canSelfUpdate(),
	}
	checkingState := c.state
	c.mu.Unlock()
	c.emit(checkingState)

	return c.checkMultiSource(ctx)
}

func (c *Checker) checkMultiSource(ctx context.Context) State {
	docs := make([]downloadsDocument, 0, 2)
	if doc, err := fetchDownloadsDocument(ctx, c.client, primaryDownloadsURL); err == nil {
		docs = append(docs, doc)
	} else if doc, err := fetchDownloadsDocument(ctx, c.client, fallbackDownloadsURL); err == nil {
		docs = append(docs, doc)
	}
	if ghDoc, err := fetchGitHubReleases(ctx, c.client, githubReleasesAPIURL); err == nil {
		docs = append(docs, ghDoc)
	}
	order := newCommitOrder(ctx, c.client)
	defer order.cancel()
	for _, doc := range docs {
		order.observe(doc.Stable)
		order.observe(doc.Preview)
	}
	best := pickBestRelease(order.compare, docs...)
	state := State{
		Status:         "unavailable",
		CurrentVersion: c.current,
		CurrentCommit:  c.currentCommit,
		CanSelfUpdate:  canSelfUpdate(),
		CheckedAt:      c.now().UTC(),
	}
	if best != nil {
		state.LatestVersion = best.Version
		state.LatestTag = best.Tag
		state.LatestCommit = best.Commit
		state.Channel = best.Channel
		state.PublishedAt = best.PublishedAt
		state.URL = best.URL
		if name, spec, _, _, ok := c.selectInstallAsset(best); ok {
			state.AssetName = name
			state.AssetSize = spec.Size
		}
		state.Status = releaseStatus(best, c.current, c.currentCommit, order.compare)
	}
	c.mu.Lock()
	c.latest = best
	c.state, c.checking = state, false
	c.mu.Unlock()
	c.emit(state)
	return state
}

func newer(candidate, current string) bool { return releaseversion.Newer(candidate, current) }
