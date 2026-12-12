package candidateupdate

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func safeDirectory(dir string) bool {
	if filepath.Clean(dir) != dir || !filepath.IsAbs(dir) || strings.HasPrefix(dir, `\\`) {
		return false
	}
	for at := dir; ; at = filepath.Dir(at) {
		info, err := os.Lstat(at)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return false
		}
		if filepath.Dir(at) == at {
			return true
		}
	}
}
func plainFile(name string) (*os.File, error) {
	if !safeDirectory(filepath.Dir(name)) {
		return nil, ErrStage
	}
	stat, err := os.Lstat(name)
	if err != nil || !stat.Mode().IsRegular() || stat.Mode()&os.ModeSymlink != 0 {
		return nil, ErrStage
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, ErrStage
	}
	return f, nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}
func verifyReader(ctx context.Context, reader io.Reader, a Artifact) error {
	s256, s512 := sha256.New(), sha512.New()
	bytes, err := io.CopyBuffer(io.MultiWriter(s256, s512), io.LimitReader(contextReader{ctx, reader}, a.Bytes+1), make([]byte, 65536))
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrIntegrity
	}
	if bytes != a.Bytes || hex.EncodeToString(s256.Sum(nil)) != a.SHA256 || base64.StdEncoding.EncodeToString(s512.Sum(nil)) != a.SHA512 {
		return ErrIntegrity
	}
	return nil
}
