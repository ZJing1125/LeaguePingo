package candidateupdate

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"leaguepingo/internal/releaseversion"
	"regexp"
	"strconv"
	"strings"
)

var commitPattern = regexp.MustCompile(`^[a-f0-9]{40}$`)
var hashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[A-Za-z0-9.-]+)?$`)

func uniqueValue(d *json.Decoder, depth int) error {
	if depth > 8 {
		return ErrManifest
	}
	token, err := d.Token()
	if err != nil || token == nil {
		return ErrManifest
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			key, err := d.Token()
			if err != nil {
				return ErrManifest
			}
			name, ok := key.(string)
			if !ok || seen[name] {
				return ErrManifest
			}
			seen[name] = true
			if uniqueValue(d, depth+1) != nil {
				return ErrManifest
			}
		}
		if end, err := d.Token(); err != nil || end != json.Delim('}') {
			return ErrManifest
		}
	case '[':
		for d.More() {
			if uniqueValue(d, depth+1) != nil {
				return ErrManifest
			}
		}
		if end, err := d.Token(); err != nil || end != json.Delim(']') {
			return ErrManifest
		}
	default:
		return ErrManifest
	}
	return nil
}
func keys(raw []byte, names string) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return false
	}
	expected := strings.Split(names, ",")
	if len(fields) != len(expected) {
		return false
	}
	for _, name := range expected {
		if _, ok := fields[name]; !ok {
			return false
		}
	}
	return true
}
func decode(raw []byte, out any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	if uniqueValue(d, 0) != nil {
		return ErrManifest
	}
	if _, err := d.Token(); err != io.EOF {
		return ErrManifest
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return ErrManifest
	}
	return nil
}
func ParseManifest(raw []byte) (Manifest, error) {
	var m Manifest
	if len(raw) > 8192 || !keys(raw, "schemaVersion,kind,channel,platform,commit,version,sourceReceiptSha256,installerReceiptSha256,supportsUpgrade,automaticUpdate,signed,defaultDelivery,realClientAcceptance,artifact,blockmap") || decode(raw, &m) != nil {
		return m, ErrManifest
	}
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(raw, &fields)
	for _, name := range []string{"artifact", "blockmap"} {
		if !keys(fields[name], "name,bytes,sha256,sha512") {
			return m, ErrManifest
		}
	}
	return m, Validate(m)
}
func validArtifact(a Artifact, name string, limit int64) bool {
	digest, err := base64.StdEncoding.DecodeString(a.SHA512)
	return a.Name == name && a.Bytes > 0 && a.Bytes <= limit && hashPattern.MatchString(a.SHA256) && err == nil && len(digest) == 64 && base64.StdEncoding.EncodeToString(digest) == a.SHA512
}
func windowsVersion(raw string) bool {
	if len(raw) > 100 || !versionPattern.MatchString(raw) || !releaseversion.Valid(raw) {
		return false
	}
	core := strings.SplitN(raw, "-", 2)[0]
	for _, part := range strings.Split(core, ".") {
		if _, err := strconv.ParseUint(part, 10, 16); err != nil {
			return false
		}
	}
	return true
}
func Validate(m Manifest) error {
	if m.SchemaVersion != 1 || m.Kind != "electron-internal-update-candidate" || m.Channel != "internal" || m.Platform != "windows-amd64" || !commitPattern.MatchString(m.Commit) || !windowsVersion(m.Version) || !hashPattern.MatchString(m.SourceReceiptSHA256) || !hashPattern.MatchString(m.InstallerReceiptSHA256) || m.SupportsUpgrade || m.AutomaticUpdate || m.Signed || m.DefaultDelivery || m.RealClientAcceptance != "pending" || !validArtifact(m.Artifact, ArtifactName, MaxArtifactBytes) || !validArtifact(m.Blockmap, MapName, MaxMapBytes) {
		return ErrManifest
	}
	return nil
}
func validatePlan(p Plan) error {
	if Validate(p.Target) != nil {
		return ErrManifest
	}
	if len(p.SourceCommits) == 0 || len(p.SourceCommits) > 512 || p.SourceCommits[0] != p.Target.Commit {
		return ErrDirection
	}
	seen := map[string]bool{}
	for _, id := range p.SourceCommits {
		if !commitPattern.MatchString(id) || seen[id] {
			return ErrDirection
		}
		seen[id] = true
	}
	if p.Base != nil {
		if Validate(p.Base.Manifest) != nil {
			return ErrManifest
		}
		if p.Base.Manifest.Commit == p.Target.Commit || !seen[p.Base.Manifest.Commit] || releaseversion.Newer(p.Base.Manifest.Version, p.Target.Version) {
			return ErrDirection
		}
	}
	return nil
}
