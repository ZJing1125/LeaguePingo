package livegame

import (
	"strconv"
	"strings"
)

// PushWindow bounds the fights and conversions supporting currently visible cores.
// Continuing contains public champion IDs also present at the preceding seal.
type PushWindow struct {
	Start      int        `json:"start"`
	End        int        `json:"end"`
	Continuing string     `json:"continuing,omitempty"`
	Routes     CoreRoutes `json:"routes,omitzero"`
}

// Keep live observations independent of mutable LCU history. Opening labels
// are joined only when projecting the current roster, including withdrawals.
type liveRotation struct {
	visible uint16
	changes pushChanges
	window  PushWindow
	prior   activeProofs
}

func (c *contributionWindows) withdrawRotation() {
	c.pressure = pressureState{}
	c.linked = linkedProofs{}
	c.rotation.visible = 0
	c.rotation.changes = pushChanges{}
	c.rotation.window = PushWindow{}
	c.rotation.prior = activeProofs{}
}

// Called only on a sealed 420/440 interval. Visible cores come from coreLedger:
// two independent verified conversions promote a seat, quiet windows retain it,
// and coreMissLimit consecutive >=3-ally teamfights with zero contribution exit.
func (c *contributionWindows) advanceRotation(p *Period) {
	prevVisible := c.sealedVisible
	c.sealedVisible = c.ledger.core
	c.rotation.visible = c.ledger.core
	c.rotation.changes = pushChanges{}
	c.rotation.window = PushWindow{}
	var continuing []string
	for i, v := range p.Seats {
		bit := uint16(1 << i)
		wasVisible := prevVisible&bit != 0
		nowVisible := c.rotation.visible&bit != 0
		switch {
		case !wasVisible && nowVisible:
			c.rotation.changes.entered |= bit
		case wasVisible && nowVisible:
			c.rotation.changes.continued |= bit
			continuing = append(continuing, strconv.Itoa(v.ChampionID))
		case wasVisible && !nowVisible:
			c.rotation.changes.lost |= bit
		}
	}
	if c.rotation.visible != 0 {
		start, end := c.ledger.span(p.End)
		if end == 0 {
			start, end = p.Start, p.End
		}
		c.rotation.window = PushWindow{Start: start, End: end, Continuing: strings.Join(continuing, ",")}
	}
}

// Mid-interval updates never fabricate a continuation or advance the seal cursor.
func (c *contributionWindows) refreshVisible() {
	if c.rotation.visible != c.ledger.core {
		c.rotation.window.Continuing = ""
		c.rotation.prior = activeProofs{}
	}
	c.rotation.visible = c.ledger.core
	c.rotation.window.Start, c.rotation.window.End = c.ledger.span(c.lastSample.at - 1)
}
