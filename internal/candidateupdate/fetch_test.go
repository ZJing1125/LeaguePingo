package candidateupdate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFullAndDifferentialHTTPSRebuildExactTarget(t *testing.T) {
	f := makeFixtures(t)
	_, d := testSource(t, f.next, f.nextFile, f.nextMap, nil)
	for _, base := range []*Base{nil, f.base} {
		result, err := d.Fetch(context.Background(), Plan{Target: f.next, Base: base, SourceCommits: []string{f.next.Commit, f.old.Commit}}, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		assertResult(t, result, f.next)
		if base == nil {
			if result.Mode != "full" || result.ReusedBytes != 0 || result.TransferredBytes != f.next.Artifact.Bytes+f.next.Blockmap.Bytes {
				t.Fatal(result)
			}
		} else {
			if result.Mode != "differential" || result.ReusedBytes <= 0 || result.TransferredBytes >= f.next.Artifact.Bytes {
				t.Fatal("no differential savings", result)
			}
		}
	}
	original, err := os.ReadFile(f.base.ArtifactPath)
	if err != nil || len(original) != len(f.payload) {
		t.Fatal("base changed")
	}
}
func TestRangeUnsupportedFallsBackOnceToFull(t *testing.T) {
	f := makeFixtures(t)
	var ranges, full atomic.Int32
	_, d := testSource(t, f.next, f.nextFile, f.nextMap, func(w http.ResponseWriter, r *http.Request) bool {
		if strings.HasSuffix(r.URL.Path, ArtifactName) {
			if r.Header.Get("Range") != "" {
				ranges.Add(1)
				w.Header().Set("Content-Length", fmt.Sprint(f.next.Artifact.Bytes))
				w.WriteHeader(200)
				return true
			}
			full.Add(1)
		}
		return false
	})
	result, err := d.Fetch(context.Background(), Plan{f.next, f.base, []string{f.next.Commit, f.old.Commit}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	assertResult(t, result, f.next)
	if result.Mode != "full-range-fallback" || result.ReusedBytes != 0 || ranges.Load() != 1 || full.Load() != 1 || result.TransferredBytes != f.next.Artifact.Bytes+f.next.Blockmap.Bytes {
		t.Fatal(result, ranges.Load(), full.Load())
	}
}
func TestBadRangesCorruptBodiesEncodingAndMapNeverPublish(t *testing.T) {
	f := makeFixtures(t)
	scenarios := []struct {
		name   string
		change func(http.ResponseWriter, *http.Request) bool
		want   error
	}{
		{"wrong-range", func(w http.ResponseWriter, r *http.Request) bool {
			if r.Header.Get("Range") != "" {
				w.Header().Set("Content-Range", "bytes 1-2/3")
				w.WriteHeader(206)
				return true
			}
			return false
		}, ErrResponse},
		{"corrupt-body", func(w http.ResponseWriter, r *http.Request) bool {
			if strings.HasSuffix(r.URL.Path, ArtifactName) {
				w.Header().Set("Content-Length", fmt.Sprint(f.next.Artifact.Bytes))
				w.Write(bytes.Repeat([]byte{1}, int(f.next.Artifact.Bytes)))
				return true
			}
			return false
		}, ErrIntegrity},
		{"corrupt-map", func(w http.ResponseWriter, r *http.Request) bool {
			if strings.HasSuffix(r.URL.Path, MapName) {
				w.Header().Set("Content-Length", fmt.Sprint(f.next.Blockmap.Bytes))
				w.Write(bytes.Repeat([]byte{1}, int(f.next.Blockmap.Bytes)))
				return true
			}
			return false
		}, ErrIntegrity},
		{"encoding", func(w http.ResponseWriter, r *http.Request) bool {
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(200)
			return true
		}, ErrResponse},
		{"rate-limit", func(w http.ResponseWriter, r *http.Request) bool {
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(429)
			return true
		}, ErrRateLimited},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			_, d := testSource(t, f.next, f.nextFile, f.nextMap, scenario.change)
			parent := t.TempDir()
			_, err := d.Fetch(context.Background(), Plan{f.next, f.base, []string{f.next.Commit, f.old.Commit}}, parent)
			if !errors.Is(err, scenario.want) {
				t.Fatalf("expected %v, got %v", scenario.want, err)
			}
			assertNoPublished(t, parent)
		})
	}
}
func TestCorruptBaseFallsBackAndFinalHashFailureIsTerminal(t *testing.T) {
	f := makeFixtures(t)
	_, d := testSource(t, f.next, f.nextFile, f.nextMap, nil)
	if os.WriteFile(f.base.ArtifactPath, []byte("preserve modified base"), 0600) != nil {
		t.Fatal("write")
	}
	result, err := d.Fetch(context.Background(), Plan{f.next, f.base, []string{f.next.Commit, f.old.Commit}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if result.Mode != "full" {
		t.Fatal(result)
	}
	assertResult(t, result, f.next)
	raw, _ := os.ReadFile(f.base.ArtifactPath)
	if string(raw) != "preserve modified base" {
		t.Fatal("base overwritten")
	}
	bad := f.next
	bad.Artifact.SHA256 = strings.Repeat("0", 64)
	parent := t.TempDir()
	_, err = d.Fetch(context.Background(), Plan{Target: bad, SourceCommits: []string{bad.Commit}}, parent)
	if !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
	assertNoPublished(t, parent)
}
func TestCancelledTransferAndUnknownSiblingsRemainProtected(t *testing.T) {
	f := makeFixtures(t)
	started := make(chan struct{}, 1)
	_, d := testSource(t, f.next, f.nextFile, f.nextMap, func(w http.ResponseWriter, r *http.Request) bool {
		if strings.HasSuffix(r.URL.Path, ArtifactName) {
			w.Header().Set("Content-Length", fmt.Sprint(f.next.Artifact.Bytes))
			w.WriteHeader(200)
			w.Write([]byte{1})
			w.(http.Flusher).Flush()
			started <- struct{}{}
			<-r.Context().Done()
			return true
		}
		return false
	})
	parent := t.TempDir()
	sentinel := filepath.Join(parent, "user-note.txt")
	os.WriteFile(sentinel, []byte("preserve"), 0600)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := d.Fetch(ctx, Plan{Target: f.next, SourceCommits: []string{f.next.Commit}}, parent)
		done <- err
	}()
	select {
	case <-started:
		cancel()
	case <-time.After(3 * time.Second):
		t.Fatal("transfer did not start")
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancel stalled")
	}
	assertNoPublished(t, parent)
	data, err := os.ReadFile(sentinel)
	if err != nil || string(data) != "preserve" {
		t.Fatal("unknown sibling changed")
	}
}
