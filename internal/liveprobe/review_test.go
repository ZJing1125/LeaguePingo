package liveprobe

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestReviewRecountsRealRecorderFormat(t *testing.T) {
	for _, name := range []string{"buildings", "event-names"} {
		t.Run(name, func(t *testing.T) { checkRecorderFormat(t, name) })
	}
}

func checkRecorderFormat(t *testing.T, scenario string) {
	t.Helper()
	var b bytes.Buffer
	b.WriteString(`{"type":"header","schema":3,"evidence":"unverified-observation","durationMs":320000,"declaredPatch":"16.23","declaredQueue":420}` + "\n")
	r := newRecorder(&b)
	r.patch = "16.23"
	r.summary.Type = "summary"
	r.summary.Reason = "duration"
	r.summary.Participation = &ParticipationStats{}
	for sec := 0; sec <= 241; sec++ {
		r.summary.Attempts++
		if stop, err := r.sample(int64(sec)*1000, auditFrame(t, sec, scenario), nil); err != nil || stop != "" {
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
	hits := LastHitCounts{Windows: 2, Resources: 2, MatchedResources: 1, RepeatedResources: 1, Structures: 3, MatchedStructures: 2}
	if !sameCounts(s.Participation.LastHits, &hits) {
		t.Fatal("unexpected last hits", s.Participation.LastHits)
	}
	want := StructureCounts{Windows: 2, Events: 3, Attributed: 1, MissingAssists: 1, Repeated: 1}
	if !sameCounts(s.Participation.Structures, &want) || strings.Contains(data, "PRIVATE") || strings.Contains(data, "legacy") || strings.Contains(data, "riotIdGameName") || strings.Contains(data, "Assisters") {
		t.Fatal("unexpected building audit", s.Participation.Structures)
	}
	for _, bad := range []string{
		strings.Replace(data, `"schema":3`, `"schema":3,"eventMatcher":"unknown"`, 1),
		strings.ReplaceAll(data, `"matchedStructures":2`, `"matchedStructures":4`),
		strings.ReplaceAll(data, `"matchedResources":1`, `"matchedResources":3`),
		strings.Replace(data, `"matchedResources":1`, `"matchedResources":0`, 1),
		strings.ReplaceAll(data, `"repeatedResources":1`, `"repeatedResources":2049`),
		strings.ReplaceAll(data, `"structures":3`, `"structures":2`),
		strings.Replace(data, `"attributed":1`, `"attributed":2`, 1),
		strings.ReplaceAll(data, `"missingAssists":1`, `"missingAssists":3`),
		strings.Replace(data, `"repeated":1`, `"repeated":0`, 1),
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
