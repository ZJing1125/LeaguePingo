package candidateupdate

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	InstallReceiptName    = ".leaguepingo-install-receipt.json"
	InstallMarkerName     = ".leaguepingo-candidate.ini"
	CandidateAppID        = "top.lolpingo.candidate"
	InstallReceiptKind    = "electron-candidate-install"
	InstallReceiptVersion = 1
	maxInstallReceiptSize = 2 << 20
)

var (
	ErrInstallReceipt     = errors.New("invalid or missing candidate install receipt")
	ErrInstallUnknownFile = errors.New("unknown file in candidate install directory")
	ErrInstallSymlink     = errors.New("symlink or reparse point in candidate install directory")
)

var allowedInstallAuxiliary = map[string]struct{}{
	"Uninstall LeaguePingoCandidate.exe": {},
	"uninstallerIcon.ico":                {},
	InstallMarkerName:                    {},
	InstallReceiptName:                   {},
}

// InstallFile describes one managed file inside an audited Electron candidate install directory.
type InstallFile struct {
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// InstallReceipt is the full per-file identity manifest required before any
// future upgrade transaction may touch a candidate installation directory.
type InstallReceipt struct {
	SchemaVersion int           `json:"schemaVersion"`
	Kind          string        `json:"kind"`
	AppID         string        `json:"appId"`
	Version       string        `json:"version"`
	Commit        string        `json:"commit"`
	Files         []InstallFile `json:"files"`
	Auxiliary     []string      `json:"auxiliary"`
}

// ValidateInstallReceipt verifies structural and path invariants of an InstallReceipt.
func ValidateInstallReceipt(r *InstallReceipt) error {
	if r == nil || r.SchemaVersion != InstallReceiptVersion ||
		r.Kind != InstallReceiptKind || r.AppID != CandidateAppID ||
		strings.TrimSpace(r.Version) == "" || !isHexString(r.Commit, 40) || len(r.Files) == 0 {
		return ErrInstallReceipt
	}
	seen := make(map[string]struct{}, len(r.Files))
	for _, f := range r.Files {
		if err := validateRelPath(f.Name); err != nil {
			return ErrInstallReceipt
		}
		if _, dup := seen[f.Name]; dup || f.Bytes < 0 || !isHexString(f.SHA256, 64) {
			return ErrInstallReceipt
		}
		if _, isAux := allowedInstallAuxiliary[f.Name]; isAux {
			return ErrInstallReceipt
		}
		seen[f.Name] = struct{}{}
	}
	auxSeen := make(map[string]struct{}, len(r.Auxiliary))
	for _, a := range r.Auxiliary {
		if _, ok := allowedInstallAuxiliary[a]; !ok {
			return ErrInstallReceipt
		}
		if _, dup := auxSeen[a]; dup {
			return ErrInstallReceipt
		}
		auxSeen[a] = struct{}{}
	}
	return nil
}

// WriteInstallReceipt writes a validated receipt exclusively to a new file.
func WriteInstallReceipt(dir string, r InstallReceipt) error {
	if err := ValidateInstallReceipt(&r); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dst := filepath.Join(dir, InstallReceiptName)
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	cerr := f.Close()
	if werr != nil {
		_ = os.Remove(dst)
		return werr
	}
	return cerr
}

// VerifyInstallDir audits an existing candidate installation directory against
// its full InstallReceipt. Legacy directories lacking a full receipt, unknown
// extra files, symlinks/reparse points, or hash/size mismatches all fail closed.
func VerifyInstallDir(dir string) (*InstallReceipt, error) {
	receipt, err := readInstallReceipt(dir)
	if err != nil {
		return nil, err
	}

	expectedFiles := make(map[string]InstallFile, len(receipt.Files))
	allowedDirs := map[string]struct{}{".": {}}
	for _, f := range receipt.Files {
		expectedFiles[f.Name] = f
		for d := path.Dir(f.Name); d != "." && d != "/"; d = path.Dir(d) {
			allowedDirs[d] = struct{}{}
		}
	}
	allowedAux := make(map[string]struct{}, len(receipt.Auxiliary)+1)
	allowedAux[InstallReceiptName] = struct{}{}
	for _, a := range receipt.Auxiliary {
		allowedAux[a] = struct{}{}
	}

	foundFiles := make(map[string]struct{}, len(receipt.Files))
	err = filepath.WalkDir(dir, func(current string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if current == dir {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return ErrInstallSymlink
		}
		rel, err := filepath.Rel(dir, current)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if _, ok := allowedDirs[rel]; !ok {
				return ErrInstallUnknownFile
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return ErrInstallUnknownFile
		}
		if _, ok := allowedAux[rel]; ok {
			if rel == InstallMarkerName {
				return verifyInstallMarker(current, receipt.AppID, receipt.Commit)
			}
			return nil
		}
		spec, ok := expectedFiles[rel]
		if !ok {
			return ErrInstallUnknownFile
		}
		if err := verifyRegularFileHash(current, spec.Bytes, spec.SHA256); err != nil {
			return err
		}
		foundFiles[rel] = struct{}{}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(foundFiles) != len(expectedFiles) {
		return nil, ErrIntegrity
	}
	return receipt, nil
}

func readInstallReceipt(dir string) (*InstallReceipt, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, ErrInstallSymlink
	}
	if !info.IsDir() {
		return nil, ErrInstallReceipt
	}

	receiptPath := filepath.Join(dir, InstallReceiptName)
	rInfo, err := os.Lstat(receiptPath)
	if err != nil {
		return nil, ErrInstallReceipt
	}
	if rInfo.Mode()&os.ModeSymlink != 0 {
		return nil, ErrInstallSymlink
	}
	if !rInfo.Mode().IsRegular() || rInfo.Size() <= 0 || rInfo.Size() > maxInstallReceiptSize {
		return nil, ErrInstallReceipt
	}
	raw, err := os.ReadFile(receiptPath)
	if err != nil {
		return nil, ErrInstallReceipt
	}
	var receipt InstallReceipt
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&receipt); err != nil {
		return nil, ErrInstallReceipt
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, ErrInstallReceipt
	}
	if err := ValidateInstallReceipt(&receipt); err != nil {
		return nil, err
	}
	return &receipt, nil
}

func verifyRegularFileHash(filePath string, expectedBytes int64, expectedSHA256 string) error {
	info, err := os.Lstat(filePath)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return ErrInstallSymlink
	}
	if !info.Mode().IsRegular() || info.Size() != expectedBytes {
		return ErrIntegrity
	}
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return err
	}
	if n != expectedBytes || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), expectedSHA256) {
		return ErrIntegrity
	}
	return nil
}

func verifyInstallMarker(markerPath, expectedAppID, expectedCommit string) error {
	f, err := os.Open(markerPath)
	if err != nil {
		return ErrInstallReceipt
	}
	defer f.Close()
	var inSection bool
	var gotAppID, gotCommit string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inSection = strings.EqualFold(line, "[Candidate]")
			continue
		}
		if !inSection {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "AppId":
			gotAppID = v
		case "Commit":
			gotCommit = v
		}
	}
	if err := sc.Err(); err != nil {
		return ErrInstallReceipt
	}
	if gotAppID != expectedAppID || !strings.EqualFold(gotCommit, expectedCommit) {
		return ErrInstallReceipt
	}
	return nil
}

func validateRelPath(name string) error {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, ":") {
		return ErrInstallReceipt
	}
	clean := path.Clean(name)
	if clean != name || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return ErrInstallReceipt
	}
	return nil
}

func isHexString(s string, length int) bool {
	if len(s) != length {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
