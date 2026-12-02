package updatecheck

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func syntheticDownloads(commit string) string {
	tag := "v0.2.0-dev.g" + commit[:8]
	return fmt.Sprintf(`{"schemaVersion":1,"preview":{"version":"0.2.0-dev","tag":%q,"commit":%q,"publishedAt":"2026-12-03T01:00:00Z","channel":"preview","url":%q,"files":{"leaguepingo.exe":{"url":%q,"size":2,"sha256":%q}}}}`, tag, commit, githubReleaseBase+"/tag/"+tag, "https://"+cosDownloadHost+"/dev/"+tag+"/leaguepingo.exe", strings.Repeat("1", 64))
}

func syntheticComparison(status, base, head string) string {
	ahead, behind, merge := 1, 0, base
	if status == "behind" {
		ahead, behind, merge = 0, 1, head
	}
	return fmt.Sprintf(`{"status":%q,"ahead_by":%d,"behind_by":%d,"base_commit":{"sha":%q},"merge_base_commit":{"sha":%q}}`, status, ahead, behind, base, merge)
}

func TestRepublishedAncestorCannotOfferOrBeginAnUpdate(t *testing.T) {
	current, old := strings.Repeat("a", 40), strings.Repeat("b", 40)
	requests := 0
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.String() {
		case primaryDownloadsURL:
			return response(200, syntheticDownloads(old)), nil
		case githubReleasesAPIURL:
			return response(200, "[]"), nil
		}
		requests++
		if req.URL.String() != "https://api.github.com/repos/ZJing1125/LeaguePingo/compare/"+current+"..."+old+"?per_page=1" {
			t.Fatal("unbounded comparison URL")
		}
		return response(200, syntheticComparison("behind", current, old)), nil
	})}
	u := NewUpdater("0.2.0-dev", current, client, nil)
	if state := u.Check(context.Background()); state.Status != "current" || requests != 1 {
		t.Fatalf("offered an ancestor: %+v", state)
	}
	if _, err := u.beginInstall(); err == nil {
		t.Fatal("ancestor installation was permitted")
	}
}

func TestMissingOrConflictingAncestryCannotOfferAnUpdate(t *testing.T) {
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	for _, body := range []string{
		`{}`, `{"status":"ahead","ahead_by":2,"behind_by":0}`,
		syntheticComparison("ahead", strings.Repeat("c", 40), head),
		strings.Replace(syntheticComparison("ahead", base, head), `"behind_by":0`, `"behind_by":1`, 1),
		syntheticComparison("diverged", base, head), strings.Repeat(" ", maxReleasesBodyBytes+1),
	} {
		client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.String() == primaryDownloadsURL {
				return response(200, syntheticDownloads(head)), nil
			}
			if req.URL.String() == githubReleasesAPIURL {
				return response(200, "[]"), nil
			}
			return response(200, body), nil
		})}
		u := NewUpdater("0.2.0-dev", base, client, nil)
		if state := u.Check(context.Background()); state.Status != "unavailable" {
			t.Fatalf("unknown direction became %s", state.Status)
		}
		if _, err := u.beginInstall(); err == nil {
			t.Fatal("unverified direction permitted installation")
		}
	}
}

func TestSameVersionSourcesUseAncestryInsteadOfPublicationTime(t *testing.T) {
	newer, old := strings.Repeat("a", 40), strings.Repeat("b", 40)
	a := &releaseEntry{Version: "0.2.0-dev", Tag: "newer", Commit: newer, PublishedAt: "2026-12-02T00:00:00Z"}
	b := &releaseEntry{Version: "0.2.0-dev", Tag: "late-old", Commit: old, PublishedAt: "2026-12-03T00:00:00Z"}
	for _, relation := range []string{"behind", "", "diverged"} {
		if got := pickBestRelease(func(string, string) string { return relation }, downloadsDocument{Preview: a}, downloadsDocument{Preview: b}); got != a {
			t.Fatal("publication date overrode curated/newer source")
		}
	}
	if got := pickBestRelease(func(string, string) string { return "ahead" }, downloadsDocument{Preview: b}, downloadsDocument{Preview: a}); got != a {
		t.Fatal("proved newer source was ignored")
	}
}

func TestOfficialSourceChainAllowsCOSUpdateWithoutGitHub(t *testing.T) {
	head, base := strings.Repeat("a", 40), strings.Repeat("b", 40)
	body := strings.Replace(syntheticDownloads(head), `"files":`, fmt.Sprintf(`"sourceCommits":[%q,%q],"files":`, head, base), 1)
	comparisons := 0
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() == primaryDownloadsURL {
			return response(200, body), nil
		}
		if strings.Contains(req.URL.Path, "/compare/") {
			comparisons++
		}
		return response(403, ""), nil
	})}
	u := NewUpdater("0.2.0-dev", base[:8], client, nil)
	if state := u.Check(context.Background()); state.Status != "available" || comparisons != 0 {
		t.Fatalf("valid mirror proof depended on GitHub: %+v", state)
	}
	var document downloadsDocument
	if err := json.Unmarshal([]byte(syntheticDownloads(head)), &document); err != nil {
		t.Fatal(err)
	}
	for _, history := range [][]string{{base, head}, {head, head}, {head, "invalid"}, append([]string{head}, make([]string, 512)...)} {
		document.Preview.SourceCommits = history
		if validateReleaseEntry(document.Preview) != nil {
			t.Fatal("accepted invalid source chain")
		}
	}
}

func TestComparisonBudgetCancellationAndReverseCache(t *testing.T) {
	hits := 0
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		hits++
		return response(200, syntheticComparison("ahead", base, head)), nil
	})}
	order := newCommitOrder(context.Background(), client)
	defer order.cancel()
	if order.compare(base, head) != "ahead" || order.compare(head, base) != "behind" || hits != 1 {
		t.Fatal("reverse ancestry cache lost direction")
	}
	order.compare("../bad", head)
	if hits != 1 {
		t.Fatal("invalid reference triggered network")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stopped := newCommitOrder(ctx, client)
	defer stopped.cancel()
	stopped.compare(base, head)
	if hits != 1 {
		t.Fatal("canceled comparison triggered network")
	}
	boundedHits := 0
	unknown := newCommitOrder(context.Background(), &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) { boundedHits++; return response(403, ""), nil })})
	defer unknown.cancel()
	for i := 2; i < 12; i++ {
		other := fmt.Sprintf("%040x", i)
		unknown.compare(base, other)
		unknown.compare(base, other)
	}
	if boundedHits != 3 {
		t.Fatalf("comparison budget escaped: %d", boundedHits)
	}
}
