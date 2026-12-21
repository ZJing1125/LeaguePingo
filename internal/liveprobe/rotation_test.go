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
	a := m.Rotation
	if err != nil || m.ChangedWindows != 0 || a.Windows != 5 || a.Entered != 1 || a.Continued != 1 || a.Unconfirmed != 1 || a.Lost != 1 || a.Objective != 2 || a.ObjectivePush != 2 || a.PersonalRisk != 0 || a != r.audit.Rotation() {
		t.Fatalf("incorrect replay: %+v changed=%d error=%v", a, m.ChangedWindows, err)
	}
}

func TestSingleMatchPreflight(t *testing.T) {
	if err := CheckArchive(); err != nil {
		t.Fatal(err)
	}
}
