package livegame

// RiftGaps describes two scoreboard facts within Summary.Recent. Neither
// is a proxy for gold, overall advantage or the ability to finish the game.
type RiftGaps struct {
	Kills, Levels TeamGap
}

// Signed differences from the local player's perspective. A tied endpoint
// is observable even when an earlier gap makes the path incomparable.
type TeamGap struct {
	Start, End int
	EndKnown   bool
	Movement   GapMovement
}

type GapMovement uint8

const (
	GapUnknown GapMovement = iota
	GapUnchanged
	GapOpened
	GapWidened
	GapNarrowed
	GapTied
	GapReversed
)

// Only reconstruct the start from all ten uninterrupted counters. A single
// missing or regressed counter invalidates the change, even if it recovered.
func gapOver(end, gain TeamPair) TeamGap {
	if !end.Known {
		return TeamGap{}
	}
	g := TeamGap{EndKnown: true, End: end.Allies - end.Opponents}
	if !gain.Known {
		return g
	}
	g.Start = g.End - (gain.Allies - gain.Opponents)
	switch {
	case g.Start == g.End:
		g.Movement = GapUnchanged
	case g.Start == 0:
		g.Movement = GapOpened
	case g.End == 0:
		g.Movement = GapTied
	case (g.Start > 0) != (g.End > 0):
		g.Movement = GapReversed
	case g.Start > 0 && g.End < g.Start, g.Start < 0 && g.End > g.Start:
		g.Movement = GapNarrowed
	default:
		g.Movement = GapWidened
	}
	return g
}
