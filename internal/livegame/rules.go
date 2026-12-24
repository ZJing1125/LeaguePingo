package livegame

// Rules must be selected for a verified patch, queue and map by the owner.
// No current-season defaults are inferred from old API examples.
type ObjectiveRule struct {
	Key            string
	Label          string
	KillEventNames []string
	FirstSpawnSec  int
	RespawnSec     int
	RetireAtSec    int
	// StopAfterKills halts timer generation once matched kills reach this cap
	// (e.g., post-Soul Dragon -> Elder transition where respawn rules change).
	StopAfterKills int
}

type ObjectiveCard struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	State        string `json:"state"`
	RemainingSec int    `json:"remainingSec"`
	Urgent       bool   `json:"urgent"`
}
