package candidateupdate

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type stage struct {
	dir      string
	root     *os.Root
	file     *os.File
	verified bool
}

func newStage(parent string, m Manifest) (*stage, error) {
	if !safeDirectory(parent) {
		return nil, ErrStage
	}
	dir, err := os.MkdirTemp(parent, "candidate-fetch-")
	if err != nil {
		return nil, ErrStage
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, ErrStage
	}
	s := &stage{dir: dir, root: root}
	owner := struct {
		Kind   string `json:"kind"`
		Commit string `json:"commit"`
		SHA256 string `json:"sha256"`
	}{"electron-internal-download", m.Commit, m.Artifact.SHA256}
	raw, _ := json.Marshal(owner)
	if s.writeNew("FETCH-OWNER.json", append(raw, '\n')) != nil {
		root.Close()
		return nil, ErrStage
	}
	file, err := root.OpenFile("download.part", os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		root.Close()
		return nil, ErrStage
	}
	s.file = file
	return s, nil
}
func (s *stage) writeNew(name string, raw []byte) error {
	file, err := s.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return ErrStage
	}
	_, writeErr := file.Write(raw)
	syncErr := file.Sync()
	closeErr := file.Close()
	if writeErr != nil || syncErr != nil || closeErr != nil {
		return ErrStage
	}
	return nil
}
func (s *stage) reset() error {
	if s.file.Truncate(0) != nil {
		return ErrStage
	}
	if _, err := s.file.Seek(0, 0); err != nil {
		return ErrStage
	}
	return nil
}
func (s *stage) publish(result Result) error {
	if s.file.Sync() != nil {
		return ErrStage
	}
	if s.file.Close() != nil {
		return ErrStage
	}
	s.file = nil
	if s.root.Link("download.part", ArtifactName) != nil {
		return ErrStage
	}
	raw, _ := json.Marshal(result)
	if s.writeNew("VERIFIED.json", append(raw, '\n')) != nil {
		_ = s.root.Remove(ArtifactName)
		return ErrStage
	}
	s.verified = true
	_ = s.root.Remove("download.part")
	return nil
}
func (s *stage) close() {
	if s.file != nil {
		_ = s.file.Close()
	}
	if !s.verified {
		_ = s.root.Remove("download.part")
	}
	_ = s.root.Close()
}
func (s *stage) finalPath() string { return filepath.Join(s.dir, ArtifactName) }

// Preserve disk-write errors as local failures rather than retrying a mirror.
func (s *stage) Write(p []byte) (int, error) {
	n, err := s.file.Write(p)
	if err != nil {
		return n, ErrStage
	}
	return n, nil
}
