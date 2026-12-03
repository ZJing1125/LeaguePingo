//go:build windows

package diagnostics

import (
	"context"
	"os"
	"testing"
)

func TestNativeResourceSampleUsesOwnReadableTree(t *testing.T) {
	r := NewResources()
	r.SetActive(true)
	r.sample(context.Background())
	m := r.Snapshot()
	if !m.Supported || m.MemorySamples != 1 || m.LastProcesses < 1 || m.LastPrivateBytes == nil || *m.LastPrivateBytes == 0 || m.LastWorkingSetBytes == nil || *m.LastWorkingSetBytes == 0 || m.LastCPUPercentMachine != nil {
		t.Fatal("invalid native counter baseline", m)
	}
	r.SetActive(false)
}

func TestNativeResourceTreePinsRootCreationIdentity(t *testing.T) {
	pid := uint32(os.Getpid())
	created, err := processCreated(pid)
	if err != nil || created == 0 {
		t.Fatal("own creation identity unavailable")
	}
	reading, err := readResourceTree(pid, created)
	if err != nil || reading.root != (processIdentity{pid, created}) || len(reading.processes) < 1 {
		t.Fatal("pinned own tree unavailable")
	}
	if _, err := readResourceTree(pid, created+1); err == nil {
		t.Fatal("accepted reused root identity")
	}
}
