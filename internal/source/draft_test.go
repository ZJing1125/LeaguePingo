package source

import "testing"

func TestDraftEvidence(t *testing.T) {
	for raw, want := range map[string]string{
		`{"timer":{"phase":"PLANNING"}}`:                                                                         "hover",
		`{"actions":[[{"type":"ban","isInProgress":true}]]}`:                                                     "ban",
		`{"actions":[[{"type":"pick","isInProgress":true}]]}`:                                                    "pick",
		`{"localPlayerCellId":0,"actions":[[{"actorCellId":0,"type":"pick","championId":23,"completed":true}]]}`: "lock",
		`{"actions":[[{"actorCellId":0,"type":"pick","championId":23,"completed":true}]]}`:                       "",
		`{"timer":{"phase":"FINALIZATION","adjustedTimeLeftInPhase":10000}}`:                                     "last10",
		`{"timer":{"phase":"FINALIZATION","adjustedTimeLeftInPhase":10001}}`:                                     "lock",
		`{"timer":{"phase":"BAN_PICK","adjustedTimeLeftInPhase":3000}}`:                                          "",
	} {
		if got, _ := readDraft([]byte(raw)); got != want {
			t.Errorf("%s got %q want %q", raw, got, want)
		}
	}
	_, bans := readDraft([]byte(`{"bans":{"myTeamBans":[-1,23],"theirTeamBans":[23,55]},"actions":[[{"type":"ban","championId":76},{"type":"ban","championId":64,"completed":true}]]}`))
	if bans != [10]int{23, 55, 64} {
		t.Fatal(bans)
	}
}
