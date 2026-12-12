package candidateupdate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type fixtures struct {
	old, next         Manifest
	base              *Base
	nextFile, nextMap string
	payload           []byte
}

func descriptor(t *testing.T, name, file string) Artifact {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s256, s512 := sha256.New(), sha512.New()
	count, err := io.Copy(io.MultiWriter(s256, s512), f)
	if err != nil {
		t.Fatal(err)
	}
	return Artifact{Name: name, Bytes: count, SHA256: hex.EncodeToString(s256.Sum(nil)), SHA512: base64.StdEncoding.EncodeToString(s512.Sum(nil))}
}
func fixtureManifest(t *testing.T, id, file, mapFile string) Manifest {
	return Manifest{SchemaVersion: 1, Kind: "electron-internal-update-candidate", Channel: "internal", Platform: "windows-amd64", Commit: strings.Repeat(id, 40), Version: "0.2.0-dev", SourceReceiptSHA256: strings.Repeat("a", 64), InstallerReceiptSHA256: strings.Repeat("b", 64), RealClientAcceptance: "pending", Artifact: descriptor(t, ArtifactName, file), Blockmap: descriptor(t, MapName, mapFile)}
}
func buildMap(t *testing.T, file string) string {
	t.Helper()
	_, source, _, _ := runtime.Caller(0)
	project := filepath.Clean(filepath.Join(filepath.Dir(source), "../.."))
	module := filepath.Join(project, "electron/node_modules/app-builder-lib/out/targets/blockmap/blockmap.js")
	cmd := exec.Command("node", "-e", `require(process.argv[1]).buildBlockMap(process.argv[2],'gzip',process.argv[3]).catch(()=>{process.exitCode=1})`, module, file, file+".blockmap")
	if raw, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("locked builder fixture failed: %v (%s)", err, raw)
	}
	return file + ".blockmap"
}
func makeFixtures(t *testing.T) fixtures {
	t.Helper()
	root := t.TempDir()
	oldFile, nextFile := filepath.Join(root, "old.exe"), filepath.Join(root, "next.exe")
	random := rand.New(rand.NewPCG(71, 98))
	oldBytes := make([]byte, 512<<10)
	for i := range oldBytes {
		oldBytes[i] = byte(random.Uint64())
	}
	nextBytes := bytes.Clone(oldBytes)
	copy(nextBytes[170000:], bytes.Repeat([]byte{3}, 200))
	if os.WriteFile(oldFile, oldBytes, 0600) != nil || os.WriteFile(nextFile, nextBytes, 0600) != nil {
		t.Fatal("fixture write")
	}
	oldMap, nextMap := buildMap(t, oldFile), buildMap(t, nextFile)
	old, next := fixtureManifest(t, "1", oldFile, oldMap), fixtureManifest(t, "2", nextFile, nextMap)
	return fixtures{old: old, next: next, base: &Base{Manifest: old, ArtifactPath: oldFile, MapPath: oldMap}, nextFile: nextFile, nextMap: nextMap, payload: nextBytes}
}
func testSource(t *testing.T, m Manifest, file, mapFile string, modify func(http.ResponseWriter, *http.Request) bool) (*httptest.Server, *Downloader) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Accept-Encoding") != "identity" {
			t.Error("unexpected download headers")
		}
		if modify != nil && modify(w, r) {
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/feed/"+m.Commit+"/")
		var source string
		switch name {
		case ArtifactName:
			source = file
		case MapName:
			source = mapFile
		default:
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(source)
		if err != nil {
			http.Error(w, "unavailable", 500)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			t.Error(err)
			return
		}
		http.ServeContent(w, r, name, info.ModTime(), f)
	}))
	t.Cleanup(server.Close)
	d, err := New([]string{server.URL + "/feed/"})
	if err != nil {
		t.Fatal(err)
	}
	d.client.Transport = server.Client().Transport
	t.Cleanup(d.Close)
	return server, d
}
func assertNoPublished(t *testing.T, parent string) {
	t.Helper()
	_ = filepath.WalkDir(parent, func(name string, entry os.DirEntry, err error) error {
		if err != nil {
			t.Error(err)
			return nil
		}
		if entry.Name() == ArtifactName || entry.Name() == "download.part" || entry.Name() == "VERIFIED.json" {
			t.Error("unverified bytes were published/retained")
		}
		return nil
	})
}
func assertResult(t *testing.T, result Result, m Manifest) {
	t.Helper()
	f, err := os.Open(result.File)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := verifyReader(context.Background(), f, m.Artifact); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(result.File), "VERIFIED.json")); err != nil {
		t.Fatal("missing verified receipt")
	}
}
func cloneManifest(t *testing.T, m Manifest, mutate func(map[string]any)) []byte {
	t.Helper()
	data, _ := json.Marshal(m)
	var fields map[string]any
	_ = json.Unmarshal(data, &fields)
	mutate(fields)
	data, _ = json.Marshal(fields)
	return data
}
