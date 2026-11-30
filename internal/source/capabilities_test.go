package source

import (
	"context"
	"testing"

	"leaguepingo/internal/core"
)

// partialClient implements only the base Source roles plus RankSource, so it
// pins the inventory's behaviour for a client that lost the other roles.
type partialClient struct{}

func (partialClient) Region() string { return "CN" }
func (partialClient) Phase(context.Context) (string, error) {
	return "Lobby", nil
}
func (partialClient) Roster(context.Context) (int64, []core.Participant, error) {
	return 0, nil, nil
}
func (partialClient) Name(context.Context, string) (string, error) { return "", nil }
func (partialClient) History(context.Context, string) (core.HistoryResult, error) {
	return core.HistoryResult{}, nil
}
func (partialClient) FindByRiotID(context.Context, string) (core.Participant, error) {
	return core.Participant{}, nil
}
func (partialClient) Ranks(context.Context, string) core.Profile { return core.Profile{} }

func TestCapabilitiesTencentLCUComplete(t *testing.T) {
	missing := MissingCapabilities(&TencentLCU{})
	if len(missing) != 0 {
		t.Fatalf("TencentLCU missing roles: %v", missing)
	}
	caps := Capabilities(&TencentLCU{})
	if len(caps) != len(capabilityChecks) {
		t.Fatalf("capabilities = %d; want %d", len(caps), len(capabilityChecks))
	}
	for _, c := range caps {
		if !c.Present {
			t.Fatalf("role %s not present on TencentLCU", c.Name)
		}
	}
}

func TestCapabilitiesPartialClient(t *testing.T) {
	present := map[string]bool{}
	for _, c := range Capabilities(partialClient{}) {
		present[c.Name] = c.Present
	}
	for _, want := range []string{"SessionSource", "PlayerSource", "RankSource"} {
		if !present[want] {
			t.Fatalf("role %s not reported present", want)
		}
	}
	for _, want := range []string{"ReadyCheckSource", "ChampSelectSource", "PostGameSource"} {
		if present[want] {
			t.Fatalf("role %s reported present on a client that lacks it", want)
		}
	}
	missing := MissingCapabilities(partialClient{})
	if len(missing) != len(capabilityChecks)-3 {
		t.Fatalf("missing roles = %d; want %d", len(missing), len(capabilityChecks)-3)
	}
}

func TestCapabilitiesNilClient(t *testing.T) {
	caps := Capabilities(nil)
	if len(caps) != len(capabilityChecks) {
		t.Fatalf("capabilities = %d; want %d", len(caps), len(capabilityChecks))
	}
	for _, c := range caps {
		if c.Present {
			t.Fatalf("role %s reported present on a nil client", c.Name)
		}
	}
	if missing := MissingCapabilities(nil); len(missing) != len(capabilityChecks) {
		t.Fatalf("missing roles = %d; want %d", len(missing), len(capabilityChecks))
	}
}
