package candidateupdate

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"io"
)

type blockFile struct {
	Name      string   `json:"name"`
	Offset    int64    `json:"offset"`
	Checksums []string `json:"checksums"`
	Sizes     []int64  `json:"sizes"`
}
type blockMap struct {
	Version string      `json:"version"`
	Files   []blockFile `json:"files"`
}
type operation struct {
	From, To, Bytes int64
	Copy            bool
}

func parseMap(raw []byte, expected int64) (blockFile, error) {
	var out blockMap
	if int64(len(raw)) > MaxMapBytes {
		return blockFile{}, ErrBudget
	}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return blockFile{}, ErrIntegrity
	}
	decoded, err := io.ReadAll(io.LimitReader(z, MaxMapJSON+1))
	_ = z.Close()
	if err != nil || int64(len(decoded)) > MaxMapJSON {
		return blockFile{}, ErrIntegrity
	}
	if !keys(decoded, "version,files") || decode(decoded, &out) != nil || out.Version != "2" || len(out.Files) != 1 {
		return blockFile{}, ErrIntegrity
	}
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(decoded, &fields)
	var files []json.RawMessage
	_ = json.Unmarshal(fields["files"], &files)
	if !keys(files[0], "name,offset,checksums,sizes") {
		return blockFile{}, ErrIntegrity
	}
	f := out.Files[0]
	if f.Name != "file" || f.Offset != 0 || len(f.Sizes) == 0 || len(f.Sizes) > 70000 || len(f.Sizes) != len(f.Checksums) {
		return blockFile{}, ErrIntegrity
	}
	var total int64
	for i, size := range f.Sizes {
		digest, err := base64.StdEncoding.DecodeString(f.Checksums[i])
		if size <= 0 || size > 32768 || err != nil || len(digest) != 18 || base64.StdEncoding.EncodeToString(digest) != f.Checksums[i] {
			return blockFile{}, ErrIntegrity
		}
		total += size
	}
	if total != expected {
		return blockFile{}, ErrIntegrity
	}
	return f, nil
}
func operations(old, next blockFile) ([]operation, int64) {
	type key struct {
		Hash  string
		Bytes int64
	}
	previous := map[key]int64{}
	var offset int64
	for i, size := range old.Sizes {
		previous[key{old.Checksums[i], size}] = offset
		offset += size
	}
	var ops []operation
	var to, reused int64
	for i, size := range next.Sizes {
		from, found := previous[key{next.Checksums[i], size}]
		op := operation{From: from, To: to, Bytes: size, Copy: found}
		if len(ops) > 0 && ops[len(ops)-1].Copy == found && (!found || ops[len(ops)-1].From+ops[len(ops)-1].Bytes == from) {
			ops[len(ops)-1].Bytes += size
		} else {
			ops = append(ops, op)
		}
		if found {
			reused += size
		}
		to += size
	}
	return ops, reused
}
