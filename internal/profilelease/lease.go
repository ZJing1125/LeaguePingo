// Package profilelease serializes Sidecar profile use with explicit migration.
package profilelease

import (
	"errors"
	"path/filepath"
	"strings"
)

var ErrUnavailable = errors.New("profile unavailable, linked or in use")

func chain(dir string) ([]string, error) {
	if !filepath.IsAbs(dir) || strings.HasPrefix(dir, `\\`) {
		return nil, ErrUnavailable
	}
	var paths []string
	for at := filepath.Clean(dir); ; at = filepath.Dir(at) {
		paths = append(paths, at)
		if filepath.Dir(at) == at {
			break
		}
	}
	for i, j := 0, len(paths)-1; i < j; i, j = i+1, j-1 {
		paths[i], paths[j] = paths[j], paths[i]
	}
	return paths, nil
}
