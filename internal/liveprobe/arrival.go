package liveprobe

// EventArrival is calculated during review only. Game-clock age at first
// observation includes polling delay; it cannot isolate transport latency.
type EventArrival struct {
	Within1, Within3, Later, Baseline, Future, Revisions, Duplicate, Gaps int
}

func (a *EventArrival) Merge(b EventArrival) {
	a.Within1 += b.Within1
	a.Within3 += b.Within3
	a.Later += b.Later
	a.Baseline += b.Baseline
	a.Future += b.Future
	a.Revisions += b.Revisions
	a.Duplicate += b.Duplicate
	a.Gaps += b.Gaps
}

type arrivalAudit struct {
	EventArrival
	seen     map[int]Event
	started  bool
	baseline float64
}

func (a *arrivalAudit) observe(clock float64, status Status, events []Event) bool {
	if status != Present {
		a.started = false
		a.Gaps++
		return len(events) == 0
	}
	if a.seen == nil {
		a.seen = make(map[int]Event)
	}
	if !a.started {
		a.baseline = clock
		a.started = true
	}
	for _, e := range events {
		if !knownEvent(e.Name) || e.ID < 0 || e.ID > 1e7 || e.Time < 0 || e.Time > 7*24*3600 {
			return false
		}
		old, ok := a.seen[e.ID]
		if !ok && len(a.seen) >= 4096 {
			return false
		}
		a.seen[e.ID] = e
		if ok {
			if old == e {
				a.Duplicate++
			} else {
				a.Revisions++
			}
			continue
		}
		if e.Name != "ChampionKill" && e.Name != "TurretKilled" && e.Name != "InhibKilled" {
			continue
		}
		switch age := clock - e.Time; {
		case age < 0:
			a.Future++
		case e.Time <= a.baseline:
			a.Baseline++
		case age <= 1:
			a.Within1++
		case age <= 3:
			a.Within3++
		default:
			a.Later++
		}
	}
	return true
}
