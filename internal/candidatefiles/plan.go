// Package candidatefiles operates only on sealed developer candidate outputs.
// It never discovers games, reads profiles, elevates or terminates processes.
package candidatefiles

import (
	"errors"
	"path"
	"regexp"
	"strings"
)

const OwnerName = "WORKSPACE-OWNER.json"
const StateName = "WORKSPACE.json"

type File struct {
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}
type Plan struct {
	Commit string   `json:"commit"`
	Files  []File   `json:"files"`
	Dirs   []string `json:"dirs"`
}
type Report struct {
	Commit  string `json:"commit"`
	State   string `json:"state"`
	Reason  string `json:"reason"`
	Removed int    `json:"removed"`
}
type workspaceState struct {
	SchemaVersion        int      `json:"schemaVersion"`
	Kind                 string   `json:"kind"`
	Commit               string   `json:"commit"`
	Sequence             int64    `json:"sequence"`
	Validation           string   `json:"validation"`
	DefaultDelivery      bool     `json:"defaultDelivery"`
	RealClientAcceptance string   `json:"realClientAcceptance"`
	Files                []File   `json:"files"`
	Dirs                 []string `json:"dirs"`
}

var commitPattern = regexp.MustCompile(`^[a-f0-9]{40}$`)
var hashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

func safeName(name string) bool {
	if name == "" || strings.ContainsAny(name, `\:<>"|?*`) || strings.HasPrefix(name, "/") {
		return false
	}
	for _, c := range name {
		if c < 32 {
			return false
		}
	}
	for _, part := range strings.Split(strings.ToLower(name), "/") {
		if part == "" || part == "." || part == ".." || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return false
		}
		switch part {
		case "settings.json", "collab", ".git", ".tools", ".leaguepingo", "agents.local.md", "artifacts", "test", "tests":
			return false
		}
		device := strings.SplitN(part, ".", 2)[0]
		if device == "con" || device == "prn" || device == "aux" || device == "nul" || len(device) == 4 && (strings.HasPrefix(device, "com") || strings.HasPrefix(device, "lpt")) && device[3] >= '1' && device[3] <= '9' {
			return false
		}
	}
	for _, suffix := range []string{".go", ".ts", ".vue", ".pem", ".pfx", ".key", ".map", ".test.js", ".test.cjs", ".test.mjs"} {
		if strings.HasSuffix(strings.ToLower(name), suffix) {
			return false
		}
	}
	return true
}

func Validate(p Plan) error {
	if !commitPattern.MatchString(p.Commit) || len(p.Files)+len(p.Dirs) > 10001 || len(p.Files) == 0 {
		return errors.New("invalid-plan")
	}
	seen := map[string]bool{}
	var total int64
	for _, f := range p.Files {
		key := strings.ToLower(f.Name)
		if !safeName(f.Name) || seen[key] || f.Bytes < 0 || f.Bytes > 2<<30 || !hashPattern.MatchString(f.SHA256) {
			return errors.New("invalid-plan")
		}
		seen[key], total = true, total+f.Bytes
	}
	if total > 4<<30 {
		return errors.New("invalid-plan")
	}
	for _, name := range []string{OwnerName, StateName, "CANDIDATE.json", "installer/INSTALLER.json", "win-unpacked/LeaguePingoCandidate.exe", "win-unpacked/resources/leaguepingo-core.exe"} {
		if !seen[strings.ToLower(name)] {
			return errors.New("invalid-plan")
		}
	}
	dirs := map[string]bool{}
	for _, d := range p.Dirs {
		key := strings.ToLower(d)
		if !safeName(d) || dirs[key] || seen[key] {
			return errors.New("invalid-plan")
		}
		dirs[key] = true
	}
	for name := range seen {
		for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
			if !dirs[dir] {
				return errors.New("invalid-plan")
			}
		}
	}
	return nil
}

func stateMatches(s workspaceState, p Plan) bool {
	if s.SchemaVersion != 1 || s.Kind != "electron-candidate-workspace" || s.Commit != p.Commit || s.Sequence < 1 || s.Validation != "native-install-uninstall-offline" || s.DefaultDelivery || s.RealClientAcceptance != "pending" || len(s.Files)+1 != len(p.Files) || len(s.Dirs) != len(p.Dirs) {
		return false
	}
	files := map[string]File{}
	for _, f := range p.Files {
		files[f.Name] = f
	}
	for _, f := range s.Files {
		if f.Name == StateName || files[f.Name] != f {
			return false
		}
		delete(files, f.Name)
	}
	if len(files) != 1 {
		return false
	}
	dirs := map[string]bool{}
	for _, d := range p.Dirs {
		dirs[d] = true
	}
	for _, d := range s.Dirs {
		if !dirs[d] {
			return false
		}
		delete(dirs, d)
	}
	return len(dirs) == 0
}
