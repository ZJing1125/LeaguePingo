package liveprobe

import "testing"

func TestArrivalReviewExcludesCensoredObservations(t *testing.T) {
	var a arrivalAudit
	kill := func(id int, at float64) Event { return Event{id, "ChampionKill", at} }
	if !a.observe(5, Present, []Event{kill(1, 1)}) ||
		!a.observe(10, Present, []Event{kill(2, 9), kill(3, 7), kill(4, 6), kill(5, 11), kill(3, 7), kill(2, 8)}) ||
		!a.observe(11, Missing, nil) || !a.observe(20, Present, []Event{kill(6, 14)}) {
		t.Fatal("valid events rejected")
	}
	if a.EventArrival != (EventArrival{Within1: 1, Within3: 1, Later: 1, Future: 1, Baseline: 2, Revisions: 1, Duplicate: 1, Gaps: 1}) {
		t.Fatal(a.EventArrival)
	}
	if a.observe(21, Present, []Event{{7, "PRIVATE", 20}}) {
		t.Fatal("unknown event admitted")
	}
}
