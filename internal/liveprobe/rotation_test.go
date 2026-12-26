package liveprobe

import (
	"bytes"
	"testing"
	"time"
)

// Drive the recorder and the independent equality-only replay. The last
// two windows have complete counters but no further contributions.
func TestRotationReplay(t *testing.T) {
	var archive bytes.Buffer
	r, err := startMatch(&archive, "16.24", 440)
	if err != nil {
		t.Fatal(err)
	}
	for second := 0; second <= 601; second++ {
		var l links
		o, err := decode(preflightFrame(second), &l)
		if err != nil {
			t.Fatal(err)
		}
		if reason, err := r.accept(time.Duration(second)*time.Second, time.Millisecond, o, l, nil); err != nil || reason != "" {
			t.Fatal(reason, err)
		}
	}
	if err := r.finish(602*time.Second, "cancelled"); err != nil {
		t.Fatal(err)
	}
	m, err := ReplayMatch(bytes.NewReader(archive.Bytes()))
	if m.Counters.PushProofs != 3 || m.Counters.ResourceProofs != 3 || m.Counters.PushPairs != 2 || m.ShiftedWindows != 4 || m.ShiftedConsistent != 2 || m.Arrival.Later != 6 || m.Arrival.Within3 != 3 || m.Arrival.Duplicate != 0 {
		t.Fatalf("unexpected rotation counts: %+v, shifted %d/%d, arrival %+v", m.Counters, m.ShiftedConsistent, m.ShiftedWindows, m.Arrival)
	}
	a := m.Rotation
	// The sweep re-runs the same archive: it must exist, stay within the
	// recorded window budget and never feed the primary (unpooled) counters.
	if len(m.Sweep) != len(sweepOffsets) || m.Sweep[0].Offset != 30 || m.Sweep[1].Offset != 90 {
		t.Fatalf("unexpected sweep points: %+v", m.Sweep)
	}
	for _, p := range m.Sweep {
		if p.Windows < 0 || p.Consistent < 0 || p.Consistent > p.Windows || p.Windows > m.Successes {
			t.Fatalf("inconsistent sweep point: %+v", p)
		}
	}
	if err != nil || m.ChangedWindows != 0 || a.Windows != 5 || a.Entered != 1 || a.Continued != 3 || a.Unconfirmed != 0 || a.Lost != 0 || a.Objective != 2 || a.ObjectivePush != 2 || a.PersonalRisk != 0 || a != r.audit.Rotation() {
		t.Fatalf("incorrect replay: %+v changed=%d error=%v", a, m.ChangedWindows, err)
	}
}

func TestSingleMatchPreflight(t *testing.T) {
	if err := CheckArchive(); err != nil {
		t.Fatal(err)
	}
}

func TestDelayedAssistReplayPreservesRecordedMismatches(t *testing.T) {
	var archive bytes.Buffer
	r, err := startMatch(&archive, "16.24", 440)
	if err != nil {
		t.Fatal(err)
	}
	for second := 0; second <= 241; second++ {
		data := preflightFrame(second)
		if second >= 40 && second < 130 {
			data = bytes.Replace(data, []byte(`"kills":0,"deaths":0,"assists":1`), []byte(`"kills":0,"deaths":0,"assists":0`), 1)
		}
		var l links
		o, err := decode(data, &l)
		if err != nil {
			t.Fatal(err)
		}
		if reason, err := r.accept(time.Duration(second)*time.Second, 0, o, l, nil); err != nil || reason != "" {
			t.Fatal(err, reason)
		}
	}
	if reason, err := r.accept(300*time.Second, 0, Observation{}, links{}, errInvalid); err != nil || reason != "connection-lost" {
		t.Fatal(err, reason)
	}
	if err := r.finish(301*time.Second, "connection-lost"); err != nil {
		t.Fatal(err)
	}
	m, err := ReplayMatch(bytes.NewReader(archive.Bytes()))
	if d := m.AssistDrift; d.Started != 1 || d.Rejoined != 1 || d.Crossed != 1 || d.Over30 != 1 || d.Over60 != 1 || d.MinSeconds != 90 || d.MaxSeconds != 90 {
		t.Fatalf("expected a single continuous 90-second discrepancy: %+v", d)
	}
	if err != nil || m.ChangedWindows != 0 || m.TrailingFailures != 1 || m.Participation.Outcomes["mismatch"] != 2 || m.Counters.AssistOnly != 2 || m.Counters.OffsetPairs != 1 || m.Rotation.Entered != 0 || m.ShiftedWindows != 1 || m.ShiftedConsistent != 0 {
		t.Fatalf("counter replay: %+v, outcomes %v, shifted %d, err %v", m.Counters, m.Participation.Outcomes, m.ShiftedConsistent, err)
	}
}
