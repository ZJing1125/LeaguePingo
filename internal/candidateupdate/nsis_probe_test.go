package candidateupdate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Explicit CI/developer probe. The original installer is read-only, and none
// of the reconstructed/derived files is executed or installed by this test.
func TestNSISCandidateDownloadProbe(t *testing.T) {
	if os.Getenv("LP_TEST_CANDIDATE_DOWNLOAD") != "1" {
		t.Skip("explicit audited NSIS probe only")
	}
	manifestFile := os.Getenv("LP_TEST_CANDIDATE_MANIFEST")
	artifactFile, mapFile := os.Getenv("LP_TEST_CANDIDATE_ARTIFACT"), os.Getenv("LP_TEST_CANDIDATE_BLOCKMAP")
	raw, err := os.ReadFile(manifestFile)
	if err != nil {
		t.Fatal("missing audited manifest")
	}
	m, err := ParseManifest(raw)
	if err != nil {
		t.Fatal(err)
	}
	var proof []string
	if json.Unmarshal([]byte(os.Getenv("LP_TEST_CANDIDATE_PROOF")), &proof) != nil || len(proof) != 2 || proof[0] != m.Commit {
		t.Fatal("missing trusted commit-parent fixture proof")
	}
	root := t.TempDir()
	oldFile := filepath.Join(root, "derived-old.exe")
	source, err := os.Open(artifactFile)
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.OpenFile(oldFile, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		source.Close()
		t.Fatal(err)
	}
	if _, err := io.Copy(old, source); err != nil {
		source.Close()
		old.Close()
		t.Fatal(err)
	}
	source.Close()
	offset := m.Artifact.Bytes / 3
	var byteAt [1]byte
	if _, err := old.ReadAt(byteAt[:], offset); err != nil {
		old.Close()
		t.Fatal(err)
	}
	byteAt[0] ^= 0x5a
	if _, err := old.WriteAt(byteAt[:], offset); err != nil {
		old.Close()
		t.Fatal(err)
	}
	old.Close()
	oldMap := buildMap(t, oldFile)
	baseManifest := m
	baseManifest.Commit = proof[1]
	baseManifest.Artifact = descriptor(t, ArtifactName, oldFile)
	baseManifest.Blockmap = descriptor(t, MapName, oldMap)
	base := &Base{Manifest: baseManifest, ArtifactPath: oldFile, MapPath: oldMap}
	for _, mode := range []string{"full", "differential", "full-range-fallback"} {
		t.Run(mode, func(t *testing.T) {
			_, d := testSource(t, m, artifactFile, mapFile, func(w http.ResponseWriter, r *http.Request) bool {
				if mode == "full-range-fallback" && r.Header.Get("Range") != "" {
					w.Header().Set("Content-Length", fmt.Sprint(m.Artifact.Bytes))
					w.WriteHeader(200)
					return true
				}
				return false
			})
			p := Plan{Target: m, SourceCommits: proof}
			if mode != "full" {
				p.Base = base
			}
			result, err := d.Fetch(context.Background(), p, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			assertResult(t, result, m)
			if result.Mode != mode {
				t.Fatal("wrong probe mode", result.Mode)
			}
			if mode == "differential" && (result.ReusedBytes == 0 || result.TransferredBytes >= m.Artifact.Bytes) {
				t.Fatal("derived baseline did not exercise range/copy")
			}
			t.Logf("verified actual NSIS via loopback HTTPS: mode=%s total=%d reused=%d fetched=%d requests=%d", mode, m.Artifact.Bytes, result.ReusedBytes, result.TransferredBytes, result.Requests)
		})
	}
	f, err := os.Open(artifactFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if verifyReader(context.Background(), f, m.Artifact) != nil {
		t.Fatal("original installer changed")
	}
	if strings.Contains(string(raw), "https://") {
		t.Fatal("probe must not consume a public feed")
	}
}
