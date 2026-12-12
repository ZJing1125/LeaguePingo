package candidateupdate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestManifestAndSourcePoliciesFailBeforeCreatingStage(t *testing.T) {
	f := makeFixtures(t)
	raw, _ := json.Marshal(f.next)
	if _, err := ParseManifest(raw); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(map[string]any){
		func(m map[string]any) { delete(m, "signed") }, func(m map[string]any) { m["Signed"] = m["signed"]; delete(m, "signed") }, func(m map[string]any) { m["kind"] = "wails-update" },
		func(m map[string]any) { m["url"] = "https://example.invalid/" }, func(m map[string]any) { m["signed"] = true }, func(m map[string]any) { m["artifact"] = nil }, func(m map[string]any) { m["version"] = "65536.0.0" },
		func(m map[string]any) { a := m["artifact"].(map[string]any); a["name"] = "../other.exe" }, func(m map[string]any) { a := m["blockmap"].(map[string]any); a["bytes"] = float64(MaxMapBytes + 1) },
	} {
		if _, err := ParseManifest(cloneManifest(t, f.next, change)); !errors.Is(err, ErrManifest) {
			t.Fatal("manifest not refused", err)
		}
	}
	duplicate := strings.Replace(string(raw), `"schemaVersion":1`, `"schemaVersion":1,"schemaVersion":1`, 1)
	if _, err := ParseManifest([]byte(duplicate)); !errors.Is(err, ErrManifest) {
		t.Fatal("duplicate accepted")
	}
	for _, origins := range [][]string{nil, {"http://example.com/feed/"}, {"https://user:pass@example.com/feed/"}, {"https://example.com/feed/?"}, {"https://example.com/feed/#"}, {"https://example.com/feed/../"}, {"https://example.com/%66eed/"}, {"https://example.com/feed//"}, {"https://example.com/feed/", "https://example.com/feed/"}} {
		if d, err := New(origins); err == nil {
			d.Close()
			t.Fatal("unsafe sources accepted")
		}
	}
	_, d := testSource(t, f.next, f.nextFile, f.nextMap, nil)
	parent := t.TempDir()
	for _, proof := range [][]string{nil, {f.old.Commit, f.next.Commit}, {f.next.Commit, f.next.Commit}, {f.next.Commit}} {
		_, err := d.Fetch(context.Background(), Plan{f.next, f.base, proof}, parent)
		if !errors.Is(err, ErrDirection) {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 {
		t.Fatal("invalid selection created files")
	}
	downgrade := f.next
	downgrade.Version = "0.1.0"
	if _, err := d.Fetch(context.Background(), Plan{downgrade, f.base, []string{f.next.Commit, f.old.Commit}}, parent); !errors.Is(err, ErrDirection) {
		t.Fatal("downgrade accepted")
	}
}
func TestRedirectAndUntrustedTLSCannotReachArtifactOrFallback(t *testing.T) {
	f := makeFixtures(t)
	var leaked atomic.Int32
	other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked.Add(1) }))
	defer other.Close()
	_, d := testSource(t, f.next, f.nextFile, f.nextMap, func(w http.ResponseWriter, r *http.Request) bool {
		w.Header().Set("Location", other.URL+"/unexpected")
		w.WriteHeader(302)
		return true
	})
	parent := t.TempDir()
	_, err := d.Fetch(context.Background(), Plan{Target: f.next, SourceCommits: []string{f.next.Commit}}, parent)
	if !errors.Is(err, ErrSource) || leaked.Load() != 0 {
		t.Fatal("redirect escaped source policy", err)
	}
	assertNoPublished(t, parent)
	server, _ := testSource(t, f.next, f.nextFile, f.nextMap, nil)
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	untrusted, err := New([]string{server.URL + "/feed/"})
	if err != nil {
		t.Fatal(err)
	}
	defer untrusted.Close()
	parent = t.TempDir()
	_, err = untrusted.Fetch(context.Background(), Plan{Target: f.next, SourceCommits: []string{f.next.Commit}}, parent)
	if !errors.Is(err, ErrNetwork) {
		t.Fatal("untrusted certificate accepted", err)
	}
	assertNoPublished(t, parent)
}
func TestOneAllowedMirrorRecoversNetworkFailureWithinSharedBudget(t *testing.T) {
	f := makeFixtures(t)
	var failures atomic.Int32
	first, _ := testSource(t, f.next, f.nextFile, f.nextMap, func(w http.ResponseWriter, r *http.Request) bool { failures.Add(1); w.WriteHeader(503); return true })
	second, _ := testSource(t, f.next, f.nextFile, f.nextMap, nil)
	d, err := New([]string{first.URL + "/feed/", second.URL + "/feed/"})
	if err != nil {
		t.Fatal(err)
	}
	d.client.Transport = second.Client().Transport
	defer d.Close()
	result, err := d.Fetch(context.Background(), Plan{Target: f.next, SourceCommits: []string{f.next.Commit}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	assertResult(t, result, f.next)
	if failures.Load() != 1 || result.Requests != 3 || result.TransferredBytes != f.next.Artifact.Bytes+f.next.Blockmap.Bytes {
		t.Fatal(result)
	}
}
func TestBodyAndRequestBudgetsAndNoOverwritePublication(t *testing.T) {
	f := makeFixtures(t)
	b := &budget{remaining: 2}
	reader := chargedReader{context.Background(), strings.NewReader("oversized"), b}
	if data, err := io.ReadAll(reader); !errors.Is(err, ErrBudget) || len(data) != 2 || b.read != 2 {
		t.Fatal("response-body budget bypass")
	}
	server, d := testSource(t, f.next, f.nextFile, f.nextMap, nil)
	if _, err := d.request(context.Background(), server.URL+"/feed/"+f.next.Commit+"/"+MapName, f.next.Blockmap, nil, &budget{requests: maxRequests}); !errors.Is(err, ErrBudget) {
		t.Fatal("request budget bypass")
	}
	s, err := newStage(t.TempDir(), f.next)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	sentinel := filepath.Join(s.dir, ArtifactName)
	if err := os.WriteFile(sentinel, []byte("unknown file"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.publish(Result{}); !errors.Is(err, ErrStage) {
		t.Fatal("existing staged target replaced")
	}
	data, err := os.ReadFile(sentinel)
	if err != nil || string(data) != "unknown file" {
		t.Fatal("unknown staged file changed")
	}
}

func TestInterruptedRangeRestartsOnlyAtNextAllowedSource(t *testing.T) {
	f := makeFixtures(t)
	var interrupted atomic.Int32
	first, _ := testSource(t, f.next, f.nextFile, f.nextMap, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Range") == "" {
			return false
		}
		var start, end int64
		if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &start, &end); err != nil {
			t.Error(err)
			return true
		}
		conn, writer, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return true
		}
		defer conn.Close()
		interrupted.Add(1)
		fmt.Fprintf(writer, "HTTP/1.1 206 Partial Content\r\nContent-Length: %d\r\nContent-Range: bytes %d-%d/%d\r\n\r\n", end-start+1, start, end, f.next.Artifact.Bytes)
		writer.WriteByte(0)
		writer.Flush()
		return true
	})
	second, _ := testSource(t, f.next, f.nextFile, f.nextMap, nil)
	d, err := New([]string{first.URL + "/feed/", second.URL + "/feed/"})
	if err != nil {
		t.Fatal(err)
	}
	d.client.Transport = second.Client().Transport
	defer d.Close()
	result, err := d.Fetch(context.Background(), Plan{f.next, f.base, []string{f.next.Commit, f.old.Commit}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	assertResult(t, result, f.next)
	if interrupted.Load() != 1 || result.Mode != "differential" || result.TransferredBytes >= 2*f.next.Artifact.Bytes {
		t.Fatal(result)
	}
}

func TestWholeFlowDoesNotRepeatRangeFallbackAtMirror(t *testing.T) {
	f := makeFixtures(t)
	var ranges atomic.Int32
	first, _ := testSource(t, f.next, f.nextFile, f.nextMap, func(w http.ResponseWriter, r *http.Request) bool {
		if !strings.HasSuffix(r.URL.Path, ArtifactName) {
			return false
		}
		if r.Header.Get("Range") != "" {
			ranges.Add(1)
			w.Header().Set("Content-Length", fmt.Sprint(f.next.Artifact.Bytes))
			w.WriteHeader(200)
			return true
		}
		conn, writer, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return true
		}
		defer conn.Close()
		fmt.Fprintf(writer, "HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n", f.next.Artifact.Bytes)
		writer.WriteByte(0)
		writer.Flush()
		return true
	})
	second, _ := testSource(t, f.next, f.nextFile, f.nextMap, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Range") != "" {
			t.Error("Range fallback repeated at mirror")
		}
		return false
	})
	d, err := New([]string{first.URL + "/feed/", second.URL + "/feed/"})
	if err != nil {
		t.Fatal(err)
	}
	d.client.Transport = second.Client().Transport
	defer d.Close()
	result, err := d.Fetch(context.Background(), Plan{f.next, f.base, []string{f.next.Commit, f.old.Commit}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	assertResult(t, result, f.next)
	if ranges.Load() != 1 || result.Mode != "full" || result.Requests != 5 {
		t.Fatal(result, ranges.Load())
	}
}
