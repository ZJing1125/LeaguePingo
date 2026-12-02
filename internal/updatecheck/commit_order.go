package updatecheck

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// One check has a shared timeout and at most three ancestry lookups: two
// channel conflicts and the candidate versus the running build. No game I/O.
type commitOrder struct {
	ctx       context.Context
	cancel    context.CancelFunc
	client    *http.Client
	remaining int
	cache     map[string]string
	proofs    [][]string
}

func newCommitOrder(ctx context.Context, client *http.Client) *commitOrder {
	bounded, cancel := context.WithTimeout(ctx, updaterHTTPTimeout)
	return &commitOrder{ctx: bounded, cancel: cancel, client: client, remaining: 3, cache: map[string]string{}}
}

func (o *commitOrder) compare(base, head string) string {
	if !commitPattern.MatchString(base) || !commitPattern.MatchString(head) {
		return ""
	}
	if commitsMatch(base, head) {
		return "identical"
	}
	if relation := o.fromProof(base, head); relation != "" {
		return relation
	}
	key := base + "..." + head
	if cached, ok := o.cache[key]; ok {
		return cached
	}
	if o.remaining == 0 || o.ctx.Err() != nil {
		return ""
	}
	o.remaining--
	result := o.fetch(base, head)
	o.cache[key] = result
	if result == "ahead" {
		o.cache[head+"..."+base] = "behind"
	}
	if result == "behind" {
		o.cache[head+"..."+base] = "ahead"
	}
	return result
}

func (o *commitOrder) fetch(base, head string) string {
	url := "https://api.github.com/repos/ZJing1125/LeaguePingo/compare/" + base + "..." + head + "?per_page=1"
	req, err := http.NewRequestWithContext(o.ctx, http.MethodGet, url, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "LeaguePingo-UpdateCheck/3")
	resp, err := o.client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReleasesBodyBytes+1))
	if err != nil || len(body) > maxReleasesBodyBytes {
		return ""
	}
	var data struct {
		Status string `json:"status"`
		Ahead  *int   `json:"ahead_by"`
		Behind *int   `json:"behind_by"`
		Base   struct {
			SHA string `json:"sha"`
		} `json:"base_commit"`
		MergeBase struct {
			SHA string `json:"sha"`
		} `json:"merge_base_commit"`
	}
	if json.Unmarshal(body, &data) != nil || data.Ahead == nil || data.Behind == nil || len(data.Base.SHA) != 40 || !commitPattern.MatchString(data.Base.SHA) || !commitsMatch(base, data.Base.SHA) {
		return ""
	}
	switch data.Status {
	case "ahead":
		if *data.Ahead > 0 && *data.Behind == 0 && data.MergeBase.SHA == data.Base.SHA {
			return "ahead"
		}
	case "behind":
		if *data.Ahead == 0 && *data.Behind > 0 && len(data.MergeBase.SHA) == 40 && commitPattern.MatchString(data.MergeBase.SHA) && commitsMatch(head, data.MergeBase.SHA) {
			return "behind"
		}
	case "identical":
		if *data.Ahead == 0 && *data.Behind == 0 && commitsMatch(head, data.Base.SHA) {
			return "identical"
		}
	}
	return ""
}

func releaseStatus(candidate *releaseEntry, currentVersion, currentCommit string, compare func(string, string) string) string {
	if candidate == nil {
		return "unavailable"
	}
	currentCommit = strings.ToLower(strings.TrimSpace(currentCommit))
	if newer(candidate.Version, currentVersion) {
		return "available"
	}
	if newer(currentVersion, candidate.Version) {
		return "current"
	}
	if !commitPattern.MatchString(currentCommit) || !commitPattern.MatchString(candidate.Commit) {
		return "unavailable"
	}
	switch compare(currentCommit, candidate.Commit) {
	case "ahead":
		return "available"
	case "behind", "identical":
		return "current"
	default:
		return "unavailable"
	}
}
