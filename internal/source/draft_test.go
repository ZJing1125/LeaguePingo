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
		if got := readDraft([]byte(raw)).phase; got != want {
			t.Errorf("%s got %q want %q", raw, got, want)
		}
	}
	d := readDraft([]byte(`{"myTeam":[{"cellId":0}],"theirTeam":[{"cellId":5}],"bans":{"myTeamBans":[-1,23],"theirTeamBans":[23,55]},"actions":[[{"type":"ban","championId":76},{"type":"ban","actorCellId":0,"championId":64,"completed":true},{"type":"ban","actorCellId":5,"championId":99,"completed":true},{"type":"ban","championId":11,"completed":true}]]}`))
	if d.bans != [10]int{23, 55, 64, 99, 11} || d.allyBans != [5]int{23, 64} || d.enemyBans != [5]int{23, 55, 99} {
		t.Fatalf("unexpected draft bans: all=%v ally=%v enemy=%v", d.bans, d.allyBans, d.enemyBans)
	}
}
