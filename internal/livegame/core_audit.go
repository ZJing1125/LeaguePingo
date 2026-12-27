package livegame

import "math/bits"

// CoreAudit counts observed transitions in the production ledger, not
// repeated frames or the next 120s seal. It has no opening-history input,
// so neither a surprise promotion nor the absence of one can be inferred.
type CoreAudit struct {
	FirstAt                         float64
	ObservedFrames                  int
	Entered, Exited, Retracted      int
	SoloTransfers, MultiCoreEntries int
}

type coreTrace struct {
	stats CoreAudit
	solo  [2]uint16
}

func (a *ParticipationAudit) CoreTransitions() CoreAudit { return a.trace.stats }

// Correcting an earlier attribution is not a performance decline. Break
// continuity on that side even if other members remain eligible.
func (t *coreTrace) correct(before, after uint16) {
	lost := before &^ after
	t.stats.Retracted += bits.OnesCount16(lost)
	for side := range t.solo {
		if lost&(31<<(side*5)) != 0 {
			t.solo[side] = 0
		}
	}
}

func (t *coreTrace) observe(before, after uint16, at float64) {
	gained := bits.OnesCount16(after &^ before)
	if gained > 0 && t.stats.Entered == 0 {
		t.stats.FirstAt = at
	}
	t.stats.Entered += gained
	t.stats.Exited += bits.OnesCount16(before &^ after)
	for side := range t.solo {
		mask := uint16(31 << (side * 5))
		group := after & mask
		switch bits.OnesCount16(group) {
		case 0:
			t.solo[side] = 0
		case 1:
			if t.solo[side] != 0 && t.solo[side] != group {
				t.stats.SoloTransfers++
			}
			t.solo[side] = group
		default:
			if bits.OnesCount16(before&mask) < 2 {
				t.stats.MultiCoreEntries++
			}
		}
	}
}
