package updatecheck

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdaterDiscoversDevPrereleaseAndMergesCOSMirror(t *testing.T) {
	payload := []byte("fake-leaguepingo-binary")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	downloadsJSON := fmt.Sprintf(`{
		"schemaVersion": 1,
		"stable": null,
		"preview": {
			"version": "0.2.0-dev",
			"tag": "v0.2.0-dev.g11112222",
			"commit": "1111222233334444555566667777888899990000",
			"publishedAt": "2026-11-28T10:00:00Z",
			"channel": "preview",
			"url": "https://github.com/ZJing1125/LeaguePingo/releases/tag/v0.2.0-dev.g11112222",
			"files": {
				"leaguepingo.exe": {
					"url": "https://pingo-1538719098.cos.ap-shanghai.myqcloud.com/dev/v0.2.0-dev.g11112222/leaguepingo.exe",
					"size": %d,
					"sha256": %q
				}
			}
		}
	}`, len(payload), hexSum)

	ghJSON := fmt.Sprintf(`[{
		"tag_name": "v0.2.0-dev.g11112222",
		"target_commitish": "1111222233334444555566667777888899990000",
		"draft": false,
		"prerelease": true,
		"published_at": "2026-11-28T10:00:00Z",
		"html_url": "https://github.com/ZJing1125/LeaguePingo/releases/tag/v0.2.0-dev.g11112222",
		"assets": [{
			"name": "leaguepingo.exe",
			"state": "uploaded",
			"size": %d,
			"digest": "sha256:%s",
			"browser_download_url": "https://github.com/ZJing1125/LeaguePingo/releases/download/v0.2.0-dev.g11112222/leaguepingo.exe"
		}]
	}]`, len(payload), hexSum)

	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.String() {
		case primaryDownloadsURL:
			return response(http.StatusOK, downloadsJSON), nil
		case githubReleasesAPIURL:
			return response(http.StatusOK, ghJSON), nil
		case "https://api.github.com/repos/ZJing1125/LeaguePingo/compare/4aa42d7000000000000000000000000000000000...1111222233334444555566667777888899990000?per_page=1":
			return response(http.StatusOK, `{"status":"ahead","ahead_by":1,"behind_by":0,"base_commit":{"sha":"4aa42d7000000000000000000000000000000000"},"merge_base_commit":{"sha":"4aa42d7000000000000000000000000000000000"}}`), nil
		default:
			return response(http.StatusNotFound, ""), nil
		}
	})}

	// Running an older commit on the same 0.2.0-dev version should detect an update.
	u := NewUpdater("0.2.0-dev", "4aa42d7000000000000000000000000000000000", client, nil)
	state := u.Check(context.Background())
	if state.Status != "available" || state.LatestTag != "v0.2.0-dev.g11112222" || state.Channel != "preview" {
		t.Fatalf("expected available dev update, got %+v", state)
	}
	spec := u.latest.Files["leaguepingo.exe"]
	if spec.URL != "https://pingo-1538719098.cos.ap-shanghai.myqcloud.com/dev/v0.2.0-dev.g11112222/leaguepingo.exe" ||
		spec.FallbackURL != "https://github.com/ZJing1125/LeaguePingo/releases/download/v0.2.0-dev.g11112222/leaguepingo.exe" {
		t.Fatalf("expected COS primary + GitHub fallback, got %+v", spec)
	}

	// Running the exact same commit (short or full prefix) should report current.
	same := NewUpdater("0.2.0-dev", "11112222", client, nil)
	sameState := same.Check(context.Background())
	if sameState.Status != "current" {
		t.Fatalf("expected current for matching commit, got %+v", sameState)
	}
}

func TestDownloadFallbackAndChecksumVerification(t *testing.T) {
	payload := []byte("verified-release-bytes-for-leaguepingo")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	cosURL := "https://pingo-1538719098.cos.ap-shanghai.myqcloud.com/dev/v0.2.0-dev.g11112222/leaguepingo.exe"
	ghURL := "https://github.com/ZJing1125/LeaguePingo/releases/download/v0.2.0-dev.g11112222/leaguepingo.exe"
	var hits []string

	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		hits = append(hits, req.URL.String())
		if req.URL.String() == cosURL {
			return response(http.StatusServiceUnavailable, "cos down"), nil
		}
		if req.URL.String() == ghURL {
			return response(http.StatusOK, string(payload)), nil
		}
		return response(http.StatusNotFound, ""), nil
	})}

	u := NewUpdater("0.2.0-dev", "aaaa1111", client, nil)
	dest := filepath.Join(t.TempDir(), "leaguepingo.exe.new")
	spec := assetSpec{URL: cosURL, FallbackURL: ghURL, Size: int64(len(payload)), SHA256: hexSum}
	if err := u.downloadWithFallback(context.Background(), dest, spec); err != nil {
		t.Fatalf("expected fallback download to succeed, got %v", err)
	}
	if len(hits) != 2 || hits[0] != cosURL || hits[1] != ghURL {
		t.Fatalf("unexpected download sequence: %v", hits)
	}
	got, err := os.ReadFile(dest)
	if err != nil || string(got) != string(payload) {
		t.Fatalf("downloaded content mismatch: err=%v", err)
	}

	// Tampered payload must fail checksum and remove staged file.
	badDest := filepath.Join(t.TempDir(), "bad.exe.new")
	badSpec := assetSpec{URL: ghURL, Size: int64(len(payload)), SHA256: "0000000000000000000000000000000000000000000000000000000000000000"}
	if err := u.downloadWithFallback(context.Background(), badDest, badSpec); err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	if _, err := os.Stat(badDest); !os.IsNotExist(err) {
		t.Fatalf("corrupt staged file was not cleaned up: %v", err)
	}
}

func TestDownloadRedirectWhitelist(t *testing.T) {
	okReq, _ := http.NewRequest(http.MethodGet, "https://objects.githubusercontent.com/release-asset", nil)
	if err := safeDownloadRedirect(okReq, []*http.Request{{URL: okReq.URL}}); err != nil {
		t.Fatalf("expected GitHub asset CDN redirect to pass, got %v", err)
	}
	badReq, _ := http.NewRequest(http.MethodGet, "https://evil.example/malware.exe", nil)
	if err := safeDownloadRedirect(badReq, []*http.Request{{URL: badReq.URL}}); err == nil {
		t.Fatal("expected untrusted redirect host to be rejected")
	}
}
