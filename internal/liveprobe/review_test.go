package liveprobe

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestReviewRecountsRealRecorderFormat(t *testing.T) {
	var b bytes.Buffer
	b.WriteString(`{"type":"header","schema":3,"evidence":"unverified-observation","durationMs":320000,"declaredPatch":"16.23","declaredQueue":420}` + "\n")
	r := newRecorder(&b)
	r.patch = "16.23"
	r.summary.Type = "summary"
	r.summary.Reason = "duration"
	r.summary.Participation = &ParticipationStats{}
	for sec := 0; sec <= 241; sec++ {
		r.summary.Attempts++
		if stop, err := r.sample(int64(sec)*1000, auditFrame(t, sec, "consistent"), nil); err != nil || stop != "" {
			t.Fatal("write sample")
		}
	}
	if err := json.NewEncoder(&b).Encode(r.summary); err != nil {
		t.Fatal(err)
	}
	data := b.String()
	s, err := Review(strings.NewReader(data))
	if err != nil || s.Participation.Windows != 2 || s.Participation.Events != 1 || s.Participation.Outcomes["consistent"] != 1 {
		t.Fatal(err)
	}
	for _, bad := range []string{
		data + "{}\n", data[:len(data)-100],
		strings.Replace(data, `"matched":1`, `"matched":2`, 1),
		strings.Replace(data, `"startSec":120`, `"startSec":119`, 1),
		strings.Replace(data, `"windows":2`, `"windows":1`, 1),
		strings.Replace(data, `"consistent":1`, `"consistent":2`, 1),
		strings.Replace(data, `"declaredQueue":420`, `"declaredQueue":2400`, 1),
		strings.Replace(data, `"schema":3`, `"schema":2`, 1),
	} {
		if _, err := Review(strings.NewReader(bad)); err == nil {
			t.Fatal("accepted inconsistent report")
		}
	}
}
