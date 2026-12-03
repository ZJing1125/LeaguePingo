package engine

import (
	"testing"

	"leaguepingo/internal/core"
)

type processClient struct{ *fakeClient }

func (*processClient) NativeProcess() (uint32, uint64) { return 42, 100 }

func TestClientProcessIsConnectionScopedAndOptional(t *testing.T) {
	e := &Engine{client: &processClient{&fakeClient{}}, clientVersion: 7, snapshot: core.Snapshot{Connected: true, ConnectionID: 7}}
	if p, b := e.ClientProcess(7); p != 42 || b != 100 {
		t.Fatal("lost native source identity")
	}
	for _, epoch := range []uint64{0, 6, 8} {
		if p, b := e.ClientProcess(epoch); p != 0 || b != 0 {
			t.Fatal("cross-connection identity")
		}
	}
	e.snapshot.Connected = false
	if p, _ := e.ClientProcess(7); p != 0 {
		t.Fatal("disconnected identity")
	}
	e.snapshot.Connected = true
	e.client = &fakeClient{}
	if p, _ := e.ClientProcess(7); p != 0 {
		t.Fatal("invented optional source identity")
	}
	e.client = nil
	if p, _ := e.ClientProcess(7); p != 0 {
		t.Fatal("nil source")
	}
}
