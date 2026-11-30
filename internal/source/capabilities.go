package source

// Compile-time assertions (AR3): TencentLCU must implement every role
// interface this package defines, so a method that is renamed, dropped or
// given a different signature fails the build instead of silently
// degrading at runtime, where the engine's comma-ok assertions would turn
// the missing role into a silent "unsupported" state. Previously the whole
// repository had zero compile-time assertions and 35 runtime ones.
var (
	_ AccountSource           = (*TencentLCU)(nil)
	_ AnalysisBriefSource     = (*TencentLCU)(nil)
	_ BasicProfileSource      = (*TencentLCU)(nil)
	_ CachedAccountNameSource = (*TencentLCU)(nil)
	_ CachedAccountSource     = (*TencentLCU)(nil)
	_ ChampSelectEventSource  = (*TencentLCU)(nil)
	_ ChampSelectSource       = (*TencentLCU)(nil)
	_ GroupingSource          = (*TencentLCU)(nil)
	_ HistoryPager            = (*TencentLCU)(nil)
	_ HonorCompletionSource   = (*TencentLCU)(nil)
	_ HonorSource             = (*TencentLCU)(nil)
	_ LobbySource             = (*TencentLCU)(nil)
	_ MatchDetailSource       = (*TencentLCU)(nil)
	_ MatchTimelineSource     = (*TencentLCU)(nil)
	_ PhaseEventSource        = (*TencentLCU)(nil)
	_ PlayerSource            = (*TencentLCU)(nil)
	_ PostGameSequenceSource  = (*TencentLCU)(nil)
	_ PostGameSource          = (*TencentLCU)(nil)
	_ ProfileSource           = (*TencentLCU)(nil)
	_ QueueHistorySource      = (*TencentLCU)(nil)
	_ QueueSource             = (*TencentLCU)(nil)
	_ RankSource              = (*TencentLCU)(nil)
	_ ReadyCheckEventSource   = (*TencentLCU)(nil)
	_ ReadyCheckSource        = (*TencentLCU)(nil)
	_ ScoutSource             = (*TencentLCU)(nil)
	_ SelectionVerifier       = (*TencentLCU)(nil)
	_ SessionEventSource      = (*TencentLCU)(nil)
	_ SessionRosterSource     = (*TencentLCU)(nil)
	_ SessionSource           = (*TencentLCU)(nil)
	_ Source                  = (*TencentLCU)(nil)
)

// Capability is one optional role a source client may implement. The engine
// probes these roles with runtime assertions when it needs them; this
// inventory is the one place that lists them all at once, so a client that
// lost a role is visible at startup instead of degrading feature by feature.
type Capability struct {
	Name    string
	Present bool
}

// capabilityChecks is the single table of optional roles, in alphabetical
// order. Source is excluded: it is the base type every client already is,
// not an optional capability. SelectionVerifier is included even though
// nothing probes for it yet, so the inventory covers the whole interface
// surface and a future caller can rely on it.
var capabilityChecks = []struct {
	name  string
	check func(any) bool
}{
	{"AccountSource", func(c any) bool { _, ok := c.(AccountSource); return ok }},
	{"AnalysisBriefSource", func(c any) bool { _, ok := c.(AnalysisBriefSource); return ok }},
	{"BasicProfileSource", func(c any) bool { _, ok := c.(BasicProfileSource); return ok }},
	{"CachedAccountNameSource", func(c any) bool { _, ok := c.(CachedAccountNameSource); return ok }},
	{"CachedAccountSource", func(c any) bool { _, ok := c.(CachedAccountSource); return ok }},
	{"ChampSelectEventSource", func(c any) bool { _, ok := c.(ChampSelectEventSource); return ok }},
	{"ChampSelectSource", func(c any) bool { _, ok := c.(ChampSelectSource); return ok }},
	{"GroupingSource", func(c any) bool { _, ok := c.(GroupingSource); return ok }},
	{"HistoryPager", func(c any) bool { _, ok := c.(HistoryPager); return ok }},
	{"HonorCompletionSource", func(c any) bool { _, ok := c.(HonorCompletionSource); return ok }},
	{"HonorSource", func(c any) bool { _, ok := c.(HonorSource); return ok }},
	{"LobbySource", func(c any) bool { _, ok := c.(LobbySource); return ok }},
	{"MatchDetailSource", func(c any) bool { _, ok := c.(MatchDetailSource); return ok }},
	{"MatchTimelineSource", func(c any) bool { _, ok := c.(MatchTimelineSource); return ok }},
	{"PhaseEventSource", func(c any) bool { _, ok := c.(PhaseEventSource); return ok }},
	{"PlayerSource", func(c any) bool { _, ok := c.(PlayerSource); return ok }},
	{"PostGameSequenceSource", func(c any) bool { _, ok := c.(PostGameSequenceSource); return ok }},
	{"PostGameSource", func(c any) bool { _, ok := c.(PostGameSource); return ok }},
	{"ProfileSource", func(c any) bool { _, ok := c.(ProfileSource); return ok }},
	{"QueueHistorySource", func(c any) bool { _, ok := c.(QueueHistorySource); return ok }},
	{"QueueSource", func(c any) bool { _, ok := c.(QueueSource); return ok }},
	{"RankSource", func(c any) bool { _, ok := c.(RankSource); return ok }},
	{"ReadyCheckEventSource", func(c any) bool { _, ok := c.(ReadyCheckEventSource); return ok }},
	{"ReadyCheckSource", func(c any) bool { _, ok := c.(ReadyCheckSource); return ok }},
	{"ScoutSource", func(c any) bool { _, ok := c.(ScoutSource); return ok }},
	{"SelectionVerifier", func(c any) bool { _, ok := c.(SelectionVerifier); return ok }},
	{"SessionEventSource", func(c any) bool { _, ok := c.(SessionEventSource); return ok }},
	{"SessionRosterSource", func(c any) bool { _, ok := c.(SessionRosterSource); return ok }},
	{"SessionSource", func(c any) bool { _, ok := c.(SessionSource); return ok }},
}

// Capabilities inspects client once and reports every optional role, in
// alphabetical order. It performs no I/O and calls no client method; it only
// checks which interfaces the value implements.
func Capabilities(client any) []Capability {
	caps := make([]Capability, 0, len(capabilityChecks))
	for _, check := range capabilityChecks {
		caps = append(caps, Capability{Name: check.name, Present: check.check(client)})
	}
	return caps
}

// MissingCapabilities returns the names of the optional roles client does
// not implement. An empty result means the client offers the full surface.
func MissingCapabilities(client any) []string {
	var missing []string
	for _, cap := range Capabilities(client) {
		if !cap.Present {
			missing = append(missing, cap.Name)
		}
	}
	return missing
}
