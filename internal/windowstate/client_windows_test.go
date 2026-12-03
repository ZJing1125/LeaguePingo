//go:build windows

package windowstate

import (
	"os"
	"testing"

	"leaguepingo/internal/processstats"
)

func TestNativeClientRejectsUnrelatedOwnProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	i, err := processstats.ReadIdentity(pid)
	if err != nil {
		t.Fatal("own metadata unavailable")
	}
	window, born := findOwnedWindow(pid, i.Created, "LeagueClientUx.exe")
	if window != 0 || born != 0 {
		t.Fatal("unrelated executable selected as client")
	}
	if window, born := findOwnedWindow(0, 0, "LeagueClientUx.exe"); window != 0 || born != 0 {
		t.Fatal("missing native target")
	}
}
