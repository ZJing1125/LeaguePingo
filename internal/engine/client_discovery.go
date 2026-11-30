package engine

import (
	"sync"
	"time"

	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/source"
)

// clientDiscovery owns discovery throttling; the discovery callback is immutable
// and runs without this mutex or Engine's mutex. Engine validates/installs the
// returned connection and retains the existing error/publication policy.
type clientDiscovery struct {
	mu         sync.Mutex
	discover   Discoverer
	lastLookup time.Time
}

func newClientDiscovery(discover Discoverer) *clientDiscovery {
	return &clientDiscovery{discover: discover}
}

func (d *clientDiscovery) claim(now time.Time) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if now.Sub(d.lastLookup) < discoveryThrottle {
		return false
	}
	d.lastLookup = now
	return true
}

func (d *clientDiscovery) find() (Client, error) {
	return d.discover()
}

// recordClientCapabilities builds the explicit capability inventory for a
// newly discovered client and reports it to the diagnostics collector: one
// successful record when the client offers the full surface, otherwise one
// failed record per missing role, so the "source-capabilities" metric's
// Failed count is the number of missing roles. Without this, a client that
// lost a role degrades silently feature by feature (each comma-ok assertion
// just yields nil). It is called at install time from Engine.poll, under
// the engine mutex; discovery happens at most once per 10 seconds, so it
// does not spam the collector.
func recordClientCapabilities(client Client) {
	missing := source.MissingCapabilities(client)
	if len(missing) == 0 {
		diagnostics.Default.Record("/source/capabilities", 0, 200, false)
		return
	}
	for range missing {
		diagnostics.Default.Record("/source/capabilities", 0, 500, true)
	}
}
