package candidatefiles

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func record(name string, data []byte) File {
	digest := sha256.Sum256(data)
	return File{Name: name, Bytes: int64(len(data)), SHA256: hex.EncodeToString(digest[:])}
}

func makeFixture(t *testing.T, executable []byte) (string, string, Plan) {
	t.Helper()
	project := t.TempDir()
	p := Plan{Commit: "1111111111111111111111111111111111111111", Dirs: []string{"installer", "win-unpacked", "win-unpacked/resources"}}
	root := filepath.Join(project, "artifacts", "electron-candidate", p.Commit)
	if err := os.MkdirAll(filepath.Join(filepath.Dir(root), ".package-lock"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range p.Dirs {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if executable == nil {
		executable = []byte("Synthetic executable; never run")
	}
	owner, _ := json.Marshal(map[string]any{"schemaVersion": 1, "kind": "electron-candidate-workspace", "commit": p.Commit, "defaultDelivery": false})
	data := map[string][]byte{OwnerName: owner, "CANDIDATE.json": []byte("synthetic source receipt"), "installer/INSTALLER.json": []byte("synthetic installer receipt"), "win-unpacked/LeaguePingoCandidate.exe": executable, "win-unpacked/resources/leaguepingo-core.exe": []byte("synthetic core")}
	for name, value := range data {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), value, 0600); err != nil {
			t.Fatal(err)
		}
		p.Files = append(p.Files, record(name, value))
	}
	sort.Slice(p.Files, func(i, j int) bool { return p.Files[i].Name < p.Files[j].Name })
	state := workspaceState{SchemaVersion: 1, Kind: "electron-candidate-workspace", Commit: p.Commit, Sequence: 1, Validation: "native-install-uninstall-offline", RealClientAcceptance: "pending", Files: p.Files, Dirs: p.Dirs}
	content, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(root, StateName), content, 0600); err != nil {
		t.Fatal(err)
	}
	p.Files = append(p.Files, record(StateName, content))
	return project, root, p
}

func treeBytes(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	if err := filepath.WalkDir(root, func(name string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			data, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			relative, _ := filepath.Rel(root, name)
			out[relative] = record(relative, data).SHA256
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestValidateScopesAndBudgets(t *testing.T) {
	_, _, p := makeFixture(t, nil)
	if err := Validate(p); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../outside", "/absolute", `C:\outside`, "a/../b", "a:stream", "settings.json", "CON", "CON.txt", "x/COM1.exe", "x/LPT9", "x/secret.pem", "collab/note.txt", "bad. ", "x//y"} {
		other := p
		other.Files = append(append([]File{}, p.Files...), record(name, []byte("private")))
		if Validate(other) == nil {
			t.Fatalf("accepted unsafe path %q", name)
		}
	}
	other := p
	other.Files = append(append([]File{}, p.Files...), p.Files[0])
	if Validate(other) == nil {
		t.Fatal("accepted duplicate file")
	}
	other = p
	other.Dirs = nil
	if Validate(other) == nil {
		t.Fatal("accepted missing parent directories")
	}
}

func TestStateCannotOmitOrReplaceManagedEntries(t *testing.T) {
	_, root, p := makeFixture(t, nil)
	data, _ := os.ReadFile(filepath.Join(root, StateName))
	var state workspaceState
	if json.Unmarshal(data, &state) != nil || !stateMatches(state, p) {
		t.Fatal("valid source receipt rejected")
	}
	state.Files = state.Files[:len(state.Files)-1]
	if stateMatches(state, p) {
		t.Fatal("accepted omitted source file")
	}
}
