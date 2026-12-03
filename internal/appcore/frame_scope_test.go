package appcore

import (
	"context"
	"encoding/json"
	"testing"

	"leaguepingo/internal/settings"
	"leaguepingo/internal/source"
	"leaguepingo/internal/windowstate"
)

func TestBootstrapCannotReuseFrameFromAnotherConnection(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := Open(ctx, t.TempDir(), func() (source.Source, error) { return nil, source.ErrNotConnected }, nil)
	t.Cleanup(func() { _ = r.Close() })
	r.native.frame = windowstate.Frame{ConnectionID: 99, Supported: true, ClientActive: true, Client: settings.Rect{Width: 1200, Height: 800}, Access: windowstate.Access{Self: windowstate.ElevationElevated}}
	data, err := json.Marshal(r.Bootstrap())
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Host struct {
			Frame windowstate.Frame `json:"frame"`
		} `json:"host"`
	}
	if json.Unmarshal(data, &out) != nil || out.Host.Frame.ConnectionID != 0 || out.Host.Frame.ClientActive || out.Host.Frame.Client.Width != 0 || out.Host.Frame.Access.Self != windowstate.ElevationUnknown {
		t.Fatal("stale native frame escaped bootstrap")
	}
}
