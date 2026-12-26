package livegame

import "math/bits"

// These are transitions of a push candidate, not claims about overall skill.
// A missing observation can retire a reason but cannot prove a loss.
type pushChanges struct {
	entered, continued, unconfirmed, lost uint16
}

// RotationAudit is an aggregate for offline diagnosis, never ground truth.
// Counts are seat-intervals except PersonalRisk (intervals). Corrections are
// counted separately from the facts originally available at each seal.
type RotationAudit struct {
	Windows, Entered, Continued, Unconfirmed, Lost                            int
	Objective, ObjectivePush, PersonalRisk                                    int
	PushWithdrawals, ObjectiveWithdrawals, LinkedWithdrawals, RiskWithdrawals int
}

func (a *ParticipationAudit) Rotation() RotationAudit { return a.review }

func (a *RotationAudit) correct(c *contributionWindows, raw Raw) {
	before, objective, linked, risk := c.rotation.visible, c.objectives.paired, c.latest.objectivePushes, c.exposure.champion
	c.checkProofs(raw, nil)
	a.PushWithdrawals += bits.OnesCount16(before &^ c.rotation.visible)
	a.ObjectiveWithdrawals += bits.OnesCount16(objective &^ c.objectives.paired)
	a.LinkedWithdrawals += bits.OnesCount16(linked &^ c.latest.objectivePushes)
	if risk != 0 && c.exposure.champion == 0 {
		a.RiskWithdrawals++
	}
}

func (a *RotationAudit) seal(c *contributionWindows) {
	a.Windows++
	changes := c.rotation.changes
	a.Entered += bits.OnesCount16(changes.entered)
	a.Continued += bits.OnesCount16(changes.continued)
	a.Unconfirmed += bits.OnesCount16(changes.unconfirmed)
	a.Lost += bits.OnesCount16(changes.lost)
	a.Objective += bits.OnesCount16(c.objectives.paired)
	a.ObjectivePush += bits.OnesCount16(c.latest.objectivePushes)
	if c.exposure.champion != 0 {
		a.PersonalRisk++
	}
}
