package updatecheck

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	primaryDownloadsURL  = "https://lolpingo.top/downloads.json"
	fallbackDownloadsURL = "https://zjing1125.github.io/LeaguePingo/downloads.json"
	githubReleasesAPIURL = "https://api.github.com/repos/ZJing1125/LeaguePingo/releases?per_page=10"
	cosDownloadHost      = "pingo-1538719098.cos.ap-shanghai.myqcloud.com"
	githubReleaseBase    = "https://github.com/ZJing1125/LeaguePingo/releases"
	maxReleasesBodyBytes = 512 << 10
)

var (
	sha256Pattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
	commitPattern = regexp.MustCompile(`^[a-f0-9]{7,40}$`)
	tagPattern    = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+[\w.+-]*$`)
)

type assetSpec struct {
	URL         string `json:"url"`
	FallbackURL string `json:"-"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
}

type releaseEntry struct {
	Version     string               `json:"version"`
	Tag         string               `json:"tag"`
	Commit      string               `json:"commit"`
	PublishedAt string               `json:"publishedAt"`
	Channel     string               `json:"channel"`
	URL         string               `json:"url"`
	Files       map[string]assetSpec `json:"files"`
}

type downloadsDocument struct {
	SchemaVersion int           `json:"schemaVersion"`
	Stable        *releaseEntry `json:"stable"`
	Preview       *releaseEntry `json:"preview"`
}

type githubReleaseItem struct {
	TagName         string `json:"tag_name"`
	TargetCommitish string `json:"target_commitish"`
	Draft           bool   `json:"draft"`
	Prerelease      bool   `json:"prerelease"`
	PublishedAt     string `json:"published_at"`
	HTMLURL         string `json:"html_url"`
	Assets          []struct {
		Name               string `json:"name"`
		State              string `json:"state"`
		Size               int64  `json:"size"`
		Digest             string `json:"digest"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func validateDownloadURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	host := strings.ToLower(u.Host)
	if host == cosDownloadHost && strings.HasPrefix(u.EscapedPath(), "/dev/") {
		return true
	}
	return host == "github.com" && strings.HasPrefix(u.EscapedPath(), "/ZJing1125/LeaguePingo/releases/download/")
}

func validateReleasePageURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	return strings.HasPrefix(u.EscapedPath(), "/ZJing1125/LeaguePingo/releases/")
}

func validateReleaseEntry(entry *releaseEntry) *releaseEntry {
	if entry == nil || !tagPattern.MatchString(entry.Tag) || parseVersion(entry.Version) == nil ||
		!validateReleasePageURL(entry.URL) {
		return nil
	}
	out := *entry
	out.Commit = strings.ToLower(strings.TrimSpace(entry.Commit))
	out.Files = make(map[string]assetSpec, 2)
	for _, name := range []string{"leaguepingo.exe", "leaguepingo-setup.exe"} {
		spec, ok := entry.Files[name]
		if !ok || spec.Size <= 0 || !sha256Pattern.MatchString(strings.ToLower(spec.SHA256)) || !validateDownloadURL(spec.URL) {
			continue
		}
		spec.SHA256 = strings.ToLower(spec.SHA256)
		ghFallback := fmt.Sprintf("%s/download/%s/%s", githubReleaseBase, entry.Tag, name)
		if spec.URL != ghFallback {
			spec.FallbackURL = ghFallback
		}
		out.Files[name] = spec
	}
	if len(out.Files) == 0 {
		return nil
	}
	return &out
}

func fetchDownloadsDocument(ctx context.Context, client *http.Client, rawURL string) (downloadsDocument, error) {
	if rawURL != primaryDownloadsURL && rawURL != fallbackDownloadsURL {
		return downloadsDocument{}, errors.New("untrusted downloads source")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return downloadsDocument{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "LeaguePingo-UpdateCheck/2")
	resp, err := client.Do(req)
	if err != nil {
		return downloadsDocument{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return downloadsDocument{}, fmt.Errorf("downloads status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReleasesBodyBytes+1))
	if err != nil || len(body) > maxReleasesBodyBytes {
		return downloadsDocument{}, errors.New("downloads manifest too large")
	}
	var doc downloadsDocument
	if err := json.Unmarshal(body, &doc); err != nil || doc.SchemaVersion != 1 {
		return downloadsDocument{}, errors.New("invalid downloads manifest")
	}
	doc.Stable = validateReleaseEntry(doc.Stable)
	doc.Preview = validateReleaseEntry(doc.Preview)
	if doc.Stable == nil && doc.Preview == nil {
		return downloadsDocument{}, errors.New("no valid release in downloads manifest")
	}
	return doc, nil
}

func fetchGitHubReleases(ctx context.Context, client *http.Client, rawURL string) (downloadsDocument, error) {
	if rawURL != githubReleasesAPIURL {
		return downloadsDocument{}, errors.New("untrusted github api source")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return downloadsDocument{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "LeaguePingo-UpdateCheck/2")
	resp, err := client.Do(req)
	if err != nil {
		return downloadsDocument{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return downloadsDocument{}, fmt.Errorf("github releases status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReleasesBodyBytes+1))
	if err != nil || len(body) > maxReleasesBodyBytes {
		return downloadsDocument{}, errors.New("github releases too large")
	}
	var items []githubReleaseItem
	if err := json.Unmarshal(body, &items); err != nil {
		return downloadsDocument{}, err
	}
	return parseGitHubReleases(items)
}

func parseGitHubReleases(items []githubReleaseItem) (downloadsDocument, error) {
	var doc downloadsDocument
	doc.SchemaVersion = 1
	for _, item := range items {
		if item.Draft || !tagPattern.MatchString(item.TagName) {
			continue
		}
		entry := releaseFromGitHubItem(item)
		if entry == nil {
			continue
		}
		if entry.Channel == "stable" && (doc.Stable == nil || publishedAfter(entry.PublishedAt, doc.Stable.PublishedAt)) {
			doc.Stable = entry
		}
		if entry.Channel == "preview" && (doc.Preview == nil || publishedAfter(entry.PublishedAt, doc.Preview.PublishedAt)) {
			doc.Preview = entry
		}
	}
	if doc.Stable == nil && doc.Preview == nil {
		return downloadsDocument{}, errors.New("no valid github release")
	}
	return doc, nil
}

func releaseFromGitHubItem(item githubReleaseItem) *releaseEntry {
	ver, commit := versionAndCommitFromTag(item.TagName, item.TargetCommitish)
	if parseVersion(ver) == nil {
		return nil
	}
	files := make(map[string]assetSpec, 2)
	for _, a := range item.Assets {
		if a.Name != "leaguepingo.exe" && a.Name != "leaguepingo-setup.exe" {
			continue
		}
		if a.State != "uploaded" || a.Size <= 0 || !strings.HasPrefix(a.Digest, "sha256:") {
			continue
		}
		files[a.Name] = assetSpec{
			URL:    a.BrowserDownloadURL,
			Size:   a.Size,
			SHA256: strings.TrimPrefix(a.Digest, "sha256:"),
		}
	}
	ch := "stable"
	if item.Prerelease {
		ch = "preview"
	}
	return validateReleaseEntry(&releaseEntry{
		Version:     ver,
		Tag:         item.TagName,
		Commit:      commit,
		PublishedAt: item.PublishedAt,
		Channel:     ch,
		URL:         item.HTMLURL,
		Files:       files,
	})
}

func versionAndCommitFromTag(tag, targetCommitish string) (string, string) {
	raw := strings.TrimPrefix(tag, "v")
	commit := strings.ToLower(strings.TrimSpace(targetCommitish))
	if !commitPattern.MatchString(commit) {
		commit = ""
	}
	if idx := strings.LastIndex(raw, ".g"); idx > 0 {
		suffix := strings.ToLower(raw[idx+2:])
		if commitPattern.MatchString(suffix) {
			if commit == "" {
				commit = suffix
			}
			raw = raw[:idx]
		}
	}
	return raw, commit
}

func publishedAfter(a, b string) bool {
	ta, ea := time.Parse(time.RFC3339, a)
	tb, eb := time.Parse(time.RFC3339, b)
	if ea != nil || eb != nil {
		return a > b
	}
	return ta.After(tb)
}

func pickBestRelease(docs ...downloadsDocument) *releaseEntry {
	var bestStable, bestPreview *releaseEntry
	for _, doc := range docs {
		bestStable = preferNewerEntry(bestStable, doc.Stable)
		bestPreview = preferNewerEntry(bestPreview, doc.Preview)
	}
	if bestStable != nil && (bestPreview == nil || newer(bestStable.Version, bestPreview.Version)) {
		return bestStable
	}
	if bestPreview != nil {
		return bestPreview
	}
	return bestStable
}

func preferNewerEntry(a, b *releaseEntry) *releaseEntry {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if a.Tag == b.Tag {
		return mergeMirrors(a, b)
	}
	if newer(b.Version, a.Version) {
		return b
	}
	if newer(a.Version, b.Version) {
		return a
	}
	if publishedAfter(b.PublishedAt, a.PublishedAt) {
		return b
	}
	return a
}

func mergeMirrors(a, b *releaseEntry) *releaseEntry {
	out := *a
	out.Files = make(map[string]assetSpec, len(a.Files))
	for k, spec := range a.Files {
		out.Files[k] = spec
	}
	for name, bSpec := range b.Files {
		aSpec, ok := out.Files[name]
		if !ok {
			out.Files[name] = bSpec
			continue
		}
		if aSpec.SHA256 != bSpec.SHA256 || aSpec.Size != bSpec.Size {
			continue
		}
		// Prefer COS mirror as primary URL and retain GitHub release as fallback.
		if strings.Contains(bSpec.URL, cosDownloadHost) && !strings.Contains(aSpec.URL, cosDownloadHost) {
			aSpec.FallbackURL = aSpec.URL
			aSpec.URL = bSpec.URL
			out.Files[name] = aSpec
		}
	}
	return &out
}

func isReleaseNewer(candidate *releaseEntry, currentVersion, currentCommit string) bool {
	if candidate == nil {
		return false
	}
	if newer(candidate.Version, currentVersion) {
		return true
	}
	if newer(currentVersion, candidate.Version) {
		return false
	}
	cur := strings.ToLower(strings.TrimSpace(currentCommit))
	cand := strings.ToLower(strings.TrimSpace(candidate.Commit))
	if !commitPattern.MatchString(cur) || !commitPattern.MatchString(cand) {
		return false
	}
	return !commitsMatch(cur, cand)
}

func commitsMatch(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	return len(a) >= 7 && strings.HasPrefix(b, a)
}
