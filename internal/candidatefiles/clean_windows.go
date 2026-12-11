//go:build windows

package candidatefiles

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type work struct {
	root    string
	parents []*held
	dirs    map[string]*held
	files   map[string]*held
}

func (w *work) close() {
	for _, h := range w.files {
		h.close()
	}
	for _, h := range w.dirs {
		h.close()
	}
	closeHeld(w.parents)
}

func openWork(project string, p Plan) (*work, error) {
	if !filepath.IsAbs(project) || strings.HasPrefix(project, `\\`) {
		return nil, errors.New("unsafe-root")
	}
	root := filepath.Join(project, "artifacts", "electron-candidate", p.Commit)
	w := &work{root: root, dirs: map[string]*held{}, files: map[string]*held{}}
	success := false
	defer func() {
		if !success {
			w.close()
		}
	}()
	var parents []string
	for dir := filepath.Dir(root); ; dir = filepath.Dir(dir) {
		parents = append(parents, dir)
		if filepath.Dir(dir) == dir {
			break
		}
	}
	for i := len(parents) - 1; i >= 0; i-- {
		h, err := openHeld(parents[i], true, false)
		if err != nil {
			return nil, err
		}
		w.parents = append(w.parents, h)
	}
	lock, err := openHeld(filepath.Join(filepath.Dir(root), ".package-lock"), true, false)
	if err != nil {
		return nil, errors.New("workspace-lock-required")
	}
	w.parents = append(w.parents, lock)
	dirs := append([]string{""}, p.Dirs...)
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) < len(dirs[j]) })
	for _, name := range dirs {
		h, err := openHeld(filepath.Join(root, filepath.FromSlash(name)), true, true)
		if err != nil {
			return nil, err
		}
		w.dirs[name] = h
	}
	for _, f := range p.Files {
		h, err := openHeld(filepath.Join(root, filepath.FromSlash(f.Name)), false, true)
		if err != nil {
			return nil, err
		}
		w.files[f.Name] = h
	}
	success = true
	return w, nil
}

func (w *work) exactTree() error {
	var walk func(string) error
	seenFiles, seenDirs := 0, 1
	walk = func(relative string) error {
		entries, err := readDirectory(filepath.Join(w.root, filepath.FromSlash(relative)))
		if err != nil {
			return errors.New("changed-or-extra-contents")
		}
		for _, entry := range entries {
			name := entry.Name()
			if relative != "" {
				name = relative + "/" + name
			}
			if entry.IsDir() && w.dirs[name] != nil {
				seenDirs++
				if err := walk(name); err != nil {
					return err
				}
			} else if !entry.IsDir() && w.files[name] != nil {
				seenFiles++
			} else {
				return errors.New("changed-or-extra-contents")
			}
		}
		return nil
	}
	if err := walk(""); err != nil || seenFiles != len(w.files) || seenDirs != len(w.dirs) {
		return errors.New("changed-or-extra-contents")
	}
	return nil
}

func (w *work) preflight(p Plan) error {
	if err := w.exactTree(); err != nil {
		return err
	}
	for _, f := range p.Files {
		stream := w.files[f.Name].file
		info, err := stream.Stat()
		if err != nil || info.Size() != f.Bytes {
			return errors.New("changed-bytes")
		}
		hash := sha256.New()
		bytes, err := io.Copy(hash, stream)
		if err != nil || bytes != f.Bytes || hex.EncodeToString(hash.Sum(nil)) != f.SHA256 {
			return errors.New("changed-bytes")
		}
	}
	stateFile := w.files[StateName].file
	if _, err := stateFile.Seek(0, io.SeekStart); err != nil {
		return errors.New("invalid-state")
	}
	var state workspaceState
	decoder := json.NewDecoder(io.LimitReader(stateFile, 4194305))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&state) != nil || !stateMatches(state, p) {
		return errors.New("invalid-state")
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return errors.New("invalid-state")
	}
	if err := w.checkOwner(p.Commit); err != nil {
		return err
	}
	return w.exactTree()
}

func (w *work) checkOwner(commit string) error {
	stream := w.files[OwnerName].file
	if _, err := stream.Seek(0, io.SeekStart); err != nil {
		return errors.New("invalid-owner")
	}
	var owner struct {
		SchemaVersion   int    `json:"schemaVersion"`
		Kind            string `json:"kind"`
		Commit          string `json:"commit"`
		DefaultDelivery bool   `json:"defaultDelivery"`
	}
	decoder := json.NewDecoder(io.LimitReader(stream, 1025))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&owner) != nil || owner.SchemaVersion != 1 || owner.Kind != "electron-candidate-workspace" || owner.Commit != commit || owner.DefaultDelivery {
		return errors.New("invalid-owner")
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return errors.New("invalid-owner")
	}
	return nil
}

func removeHeld(files []*held) error {
	var marked []*held
	for _, h := range files {
		if err := h.disposition(true); err != nil {
			for _, pending := range marked {
				_ = pending.disposition(false)
			}
			return errors.New("delete-failed")
		}
		marked = append(marked, h)
	}
	closeHeld(marked)
	return nil
}

func (w *work) remove() (int, error) {
	var ordinary []*held
	for name, h := range w.files {
		if name != StateName && name != OwnerName {
			ordinary = append(ordinary, h)
		}
	}
	if err := removeHeld(ordinary); err != nil {
		return 0, err
	}
	removed := len(ordinary)
	var dirs []string
	for name := range w.dirs {
		if name != "" {
			dirs = append(dirs, name)
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	for _, name := range dirs {
		if err := removeHeld([]*held{w.dirs[name]}); err != nil {
			return removed, err
		}
	}
	if err := removeHeld([]*held{w.files[StateName], w.files[OwnerName]}); err != nil {
		return removed, err
	}
	removed += 2
	if err := removeHeld([]*held{w.dirs[""]}); err != nil {
		return removed, err
	}
	if _, err := os.Lstat(w.root); !os.IsNotExist(err) {
		return removed, errors.New("delete-incomplete")
	}
	return removed, nil
}

func Clean(project string, p Plan) Report {
	out := Report{Commit: p.Commit, State: "preserved", Reason: "invalid-plan"}
	if Validate(p) != nil {
		return out
	}
	w, err := openWork(project, p)
	if err != nil {
		out.Reason = err.Error()
		return out
	}
	defer w.close()
	if err := w.preflight(p); err != nil {
		out.Reason = err.Error()
		return out
	}
	out.Removed, err = w.remove()
	if err != nil {
		out.State, out.Reason = "partial", "partial-cleanup"
		return out
	}
	out.State, out.Reason = "removed", "verified-removal"
	return out
}
