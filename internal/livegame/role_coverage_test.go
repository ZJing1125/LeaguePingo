package livegame

import (
	"strings"
	"testing"
	"time"

	"leaguepingo/internal/core"
)

func roleFrame(t *testing.T, second int, role string) Raw {
	t.Helper()
	body := strings.Replace(tenRows(true), `"riotId":"private0#X","team"`, `"position":`+role+`,"riotId":"private0#X","team"`, 1)
	var raw Raw
	if err := raw.decodeContribution([]byte(body)); err != nil || raw.roster == nil {
		t.Fatal("invalid role rejected the whole frame", err)
	}
	*raw.Game.Time = float64(second)
	return raw
}

func TestRoleOnlyComparesUniqueSelf(t *testing.T) {
	for in, want := range map[string]string{`"MIDDLE"`: "mid", `"UTILITY"`: "support", `"SUPPORT"`: "support", `"MID"`: "mid", `"ADC"`: "adc", `"BOTTOM"`: "adc", `"JUNGLE"`: "jungle", `"TOP"`: "top", `null`: "", `{"name":"PRIVATE"}`: "", `"unknown"`: ""} {
		if roleFrame(t, 100, in).selfRole != want {
			t.Error("incorrect normalization", in)
		}
	}
	body := strings.ReplaceAll(tenRows(false), `"level":10`, `"level":10,"position":"JUNGLE"`)
	for _, variant := range []string{body, strings.ReplaceAll(body, "private1#X", "private0#X")} {
		for _, decode := range []func(*Raw, []byte) error{(*Raw).decodeRanked, (*Raw).decodeContribution, (*Raw).UnmarshalJSON} {
			var raw Raw
			if err := decode(&raw, []byte(variant)); err != nil {
				t.Fatal(err)
			}
			if (variant == body) != (raw.selfRole == "jungle") {
				t.Fatal("ambiguous self or missing role")
			}
		}
	}
}

func TestRoleCoverageCorrectionAndIsolation(t *testing.T) {
	for _, queue := range []int{420, 440} {
		r, _, game := bindingFixture(t)
		r.emit = func(string, any) {}
		r.queue, game.QueueID = queue, queue
		r.history = timeline{}
		setRole := func(role string) {
			for i, p := range game.Participants {
				if p.Key == game.SelfKey {
					game.Participants[i].Position = role
				}
			}
			r.observeOpeningLocked(game)
		}
		observe := func(sec int, role string) {
			raw := roleFrame(t, sec, role)
			r.recordLocked(raw, normalize(raw, queue, nil), time.Now())
		}
		setRole("mid")
		observe(111, `"MIDDLE"`)
		if c, ok := r.RoleCoverageFor(game); !ok || c.Agree != 1 {
			t.Fatal("unpaired", c)
		}
		observe(111, `"JUNGLE"`)
		observe(111, `"JUNGLE"`)
		if c, ok := r.RoleCoverageFor(game); !ok || c.Agree != 0 || c.Conflict != 1 || r.opening.verifiedRole() != "mid" {
			t.Fatal("conflict changed LCU or counted twice", c)
		}
		observe(112, `null`)
		setRole("")
		observe(113, `"ADC"`)
		observe(114, `null`)
		c, ok := r.RoleCoverageFor(game)
		if !ok || c.LCUOnly != 1 || c.LiveOnly != 1 || c.Neither != 1 || c.Conflict != 1 || r.opening.verifiedRole() != "" {
			t.Fatal("single-source fallback", c)
		}
		other := game
		other.Participants = append([]core.Participant(nil), game.Participants...)
		for i, p := range other.Participants {
			if p.Key == game.SelfKey {
				other.Participants[i].IdentityState = core.IdentityUnavailable
			}
		}
		if _, ok := r.RoleCoverageFor(other); ok {
			t.Fatal("hidden identity accepted")
		}
		other = game
		other.GameID++
		if _, ok := r.RoleCoverageFor(other); ok {
			t.Fatal("cross-game read")
		}
		other = game
		other.SelfKey = "different"
		if _, ok := r.RoleCoverageFor(other); ok {
			t.Fatal("cross-account read")
		}
		r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, time.Now())
		if _, ok := r.RoleCoverageFor(game); ok {
			t.Fatal("stale comparison")
		}
		setRole("support")
		observe(120, `"UTILITY"`)
		if c, ok = r.RoleCoverageFor(game); !ok || c.Breaks != 1 || c.Agree != 1 || r.opening.active != nil {
			t.Fatal("reconnect restored history or lost discontinuity", c)
		}
		r.Close()
		if _, ok := r.RoleCoverageFor(game); ok {
			t.Fatal("closed role state")
		}
	}
}

func TestRoleCoverageDoesNotMixModes(t *testing.T) {
	r, _, g := bindingFixture(t)
	g.QueueID = 2400
	r.queue = 2400
	r.emit = func(string, any) {}
	raw := roleFrame(t, 400, `"TOP"`)
	r.recordLocked(raw, normalize(raw, 2400, nil), time.Now())
	if _, ok := r.RoleCoverageFor(g); ok {
		t.Fatal("role coverage on entertainment queue")
	}
}
