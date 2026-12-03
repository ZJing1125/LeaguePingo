//go:build windows

package processstats

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeIdentityUsesOnlyOwnMetadata(t *testing.T) {
	i, err := ReadIdentity(uint32(os.Getpid()))
	executable, _ := os.Executable()
	if err != nil || i.Created == 0 || !strings.EqualFold(i.Name, filepath.Base(executable)) {
		t.Fatal("own metadata unavailable")
	}
	if _, err := ReadIdentity(0); err == nil {
		t.Fatal("invalid PID accepted")
	}
}
