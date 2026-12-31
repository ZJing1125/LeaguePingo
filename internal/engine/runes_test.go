package engine

import (
	"context"
	"testing"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
)

type runeClient struct {
	minimalClient
	write func(string, func() bool)
}

func (c runeClient) ApplyGuideRunes(_ context.Context, hero string, _ []int, current func() bool) (string, error) {
	c.write(hero, current)
	return hero, nil
}

func TestApplyGuideRunesSelection(t *testing.T) {
	e := newEngine(nil, nil)
	s := core.Snapshot{Connected: true, Phase: "ChampSelect", SelfKey: "self", QueueID: 420, Participants: []core.Participant{{Key: "self", ChampionID: 103}}}
	e.client = runeClient{write: func(string, func() bool) { t.Fatal("invalid selection reached writer") }}
	for _, tc := range []struct {
		phase           string
		connected       bool
		queue, champion int
		want            apperrors.Code
	}{
		{"InProgress", true, 420, 103, apperrors.RuneSelectionChanged},
		{"ChampSelect", true, 420, 7, apperrors.RuneSelectionChanged},
		{"ChampSelect", true, 2400, 103, apperrors.RuneModeUnsupported},
		{"ChampSelect", true, 1700, 103, apperrors.RuneModeUnsupported},
		{"ChampSelect", true, 1710, 103, apperrors.RuneModeUnsupported},
		{"ChampSelect", false, 420, 103, apperrors.ClientUnavailable},
	} {
		e.snapshot = s
		e.snapshot.Phase, e.snapshot.Connected, e.snapshot.QueueID = tc.phase, tc.connected, tc.queue
		if _, err := e.ApplyGuideRunes(t.Context(), tc.champion, nil); apperrors.CodeOf(err) != tc.want {
			t.Fatal(tc, err)
		}
	}
	e.snapshot = s
	e.client = runeClient{write: func(hero string, current func() bool) {
		if hero != "阿狸" || !current() {
			t.Fatal(hero)
		}
		if _, err := e.ApplyGuideRunes(t.Context(), 103, nil); apperrors.CodeOf(err) != apperrors.RuneApplyBusy {
			t.Fatal("second click", err)
		}
		e.mu.Lock()
		e.clientVersion++
		e.mu.Unlock()
		if current() {
			t.Fatal("retained old session")
		}
	}}
	if _, err := e.ApplyGuideRunes(t.Context(), 103, nil); apperrors.CodeOf(err) != apperrors.RuneSelectionChanged {
		t.Fatal(err)
	}
}

func TestLocalSpellSwapChangesRoster(t *testing.T) {
	read := func(spell string) []core.Participant {
		_, p, err := core.ParseChampSelectSession([]byte(`{"localPlayerCellId":0,"myTeam":[{"cellId":0,"spell1Id":4,"spell2Id":` + spell + `,"assignedPosition":"jungle"},{"cellId":1,"spell1Id":11}],"theirTeam":[]}`))
		if err != nil || len(p) != 2 || p[0].Spell1ID != 4 || p[1].Spell1ID != 0 || p[0].Position != "jungle" {
			t.Fatal(p, err)
		}
		return p
	}
	if !rosterChanged(read("11"), read("14")) {
		t.Fatal("swap lost")
	}
}
