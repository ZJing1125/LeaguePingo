package voice

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/livegame"
	"leaguepingo/internal/settings"
)

func frame() livegame.Snapshot {
	return livegame.Snapshot{ConnectionID: 1, GameID: 2, QueueID: 420, GameTime: 240, Mode: "rift", Status: "active", CapturedAt: time.Now().UnixMilli(), RulesStatus: "configured",
		Timers: []livegame.ObjectiveCard{{Key: "dragon", Label: "external", State: "upcoming", RemainingSec: 60}}}
}
func TestPermissionsAndExpiry(t *testing.T) {
	for _, blocked := range []string{"off", "muted", "unknown", "combat", "category", "expired", "volume"} {
		t.Run(blocked, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := settings.Default().Voice
				if c.Enabled {
					t.Fatal("default on")
				}
				c.Enabled = blocked != "off"
				f := frame()
				switch blocked {
				case "muted":
					c.Muted = true
				case "unknown":
					c.Resource.Unknown = false
				case "combat":
					f.RecentCombat = true
				case "category":
					c.Resource.Enabled = false
					c.Item.Enabled = true
				case "expired":
					f.CapturedAt -= 5000
				case "volume":
					c.Volume = 0
				}
				s := New(t.Context(), c, func(context.Context, string, int) error { t.Error("blocked or replayed"); return nil })
				s.Observe(f)
				synctest.Wait()
				c = settings.Default().Voice
				c.Enabled = true
				s.Configure(c)
				s.Observe(frame())
				synctest.Wait()
			})
		})
	}
}

func TestPriorityCooldownAndMode(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := settings.Default().Voice
		c.Enabled = true
		c.Personal = settings.VoiceRule{Enabled: true, Combat: true, Unknown: true}
		c.Mayhem = c.Personal
		var spoken []string
		s := New(t.Context(), c, func(_ context.Context, line string, v int) error {
			if v != c.Volume || strings.Contains(line, "external") {
				t.Error(line)
			}
			spoken = append(spoken, line)
			return nil
		})
		send := func(f livegame.Snapshot) { f.CapturedAt = time.Now().UnixMilli(); s.Observe(f); synctest.Wait() }
		f := frame()
		f.Focus = &livegame.FocusSnapshot{Feedback: "deaths", End: f.GameTime, ExpiresAt: time.Now().Add(time.Second).UnixMilli()}
		send(f)
		f.Focus = nil
		send(f)
		if len(spoken) != 1 || !strings.Contains(spoken[0], "阵亡") {
			t.Fatal(spoken)
		}
		f.Timers[0].RemainingSec = 45
		send(f)
		send(f)
		f.Timers[0].RemainingSec = 60
		send(f)
		time.Sleep(12 * time.Second)
		send(f)
		if len(spoken) != 2 || !strings.Contains(spoken[1], "四十五") {
			t.Fatal(spoken)
		}
		f.GameID++
		f.QueueID = 2400
		f.Mode = "hextech_aram"
		f.RecentCombat = true
		f.Participation = true
		send(f)
		if len(spoken) != 3 || !strings.Contains(spoken[2], "漂亮") {
			t.Fatal(spoken)
		}
		f.QueueID = 450
		send(f)
		if len(spoken) != 3 {
			t.Fatal(spoken)
		}
	})
}

func TestInterruptionAndNoBacklog(t *testing.T) {
	for _, action := range []string{"mute", "game", "disable", "permission", "expire"} {
		t.Run(action, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := settings.Default().Voice
				c.Enabled = true
				var started, stopped atomic.Int32
				s := New(t.Context(), c, func(ctx context.Context, _ string, _ int) error {
					started.Add(1)
					<-ctx.Done()
					stopped.Add(1)
					return ctx.Err()
				})
				f := frame()
				s.Observe(f)
				synctest.Wait()
				if started.Load() != 1 || stopped.Load() != 0 {
					t.Fatal(started.Load(), stopped.Load())
				}
				switch action {
				case "mute":
					c.Muted = true
					s.Configure(c)
				case "game":
					f.GameID++
					f.Status = "loading"
					s.Observe(f)
				case "disable":
					c.Resource.Enabled = false
					s.Configure(c)
				case "permission":
					f.RecentCombat = true
					s.Observe(f)
				case "expire":
					time.Sleep(5 * time.Second)
				}
				synctest.Wait()
				if stopped.Load() != 1 || started.Load() != 1 {
					t.Fatal(started.Load(), stopped.Load())
				}
			})
		})
	}
}

func TestPreviewAndTemplates(t *testing.T) {
	calls := 0
	s := New(t.Context(), settings.Default().Voice, func(_ context.Context, line string, _ int) error {
		calls++
		if line != "小龙还有三十秒刷新" {
			t.Error(line)
		}
		return errors.New("missing")
	})
	if apperrors.CodeOf(s.Preview()) != apperrors.VoiceUnavailable || calls != 1 || s.cfg.Enabled {
		t.Fatal("preview")
	}
	f := frame()
	f.Timers = nil
	ok := true
	f.Builds = livegame.BuildAdvice{Status: "ready", Suggestions: []livegame.BuildItem{{ID: 1, Name: "external", Affordable: &ok}}}
	f.Focus = &livegame.FocusSnapshot{End: f.GameTime, Feedback: "steady", ExpiresAt: time.Now().Add(time.Second).UnixMilli()}
	f.Focus.Situation.Growth = "scale"
	got := cues(f, time.Now())
	if len(got) != 3 || got[0].category != "item" || got[1].key != "scale" || got[2].category != "positive" || strings.Contains(got[0].text, "external") {
		t.Fatal(got)
	}
	f.Focus.Situation.Growth = "accelerate"
	if cues(f, time.Now())[1].key != "accelerate" || len(cues(f, time.Now().Add(2*time.Second))) != 1 {
		t.Fatal("growth")
	}
	f.Mode = "hextech_aram"
	if len(cues(f, time.Now())) != 0 {
		t.Fatal("mode mismatch")
	}
}

func TestUnavailablePlaybackDoesNotRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := settings.Default().Voice
		c.Enabled = true
		count := 0
		s := New(t.Context(), c, func(context.Context, string, int) error { count++; return errors.New("no voice") })
		s.Observe(frame())
		synctest.Wait()
		s.Observe(frame())
		synctest.Wait()
		if count != 1 {
			t.Fatal("automatic retry", count)
		}
	})
}

func TestResourceAndMayhemCues(t *testing.T) {
	f := frame()
	f.Timers[0].RemainingSec = 30
	f.Timers[0].Label = "小龙（敌方魂点）"
	if got := cues(f, time.Now())[0]; got.key != "soul30" || !strings.Contains(got.text, "三十") {
		t.Fatal(got)
	}
	f.Timers[0].Key = "elder"
	if cues(f, time.Now())[0].key != "elder30" {
		t.Fatal("elder")
	}
	f.QueueID = 2400
	f.Mode = "hextech_aram"
	yes := true
	f.Builds = livegame.BuildAdvice{Status: "ready", Suggestions: []livegame.BuildItem{{ID: 3031, Affordable: &yes}}}
	if out := cues(f, time.Now()); len(out) != 1 || out[0].category != "item" || !strings.Contains(out[0].text, "够啦") {
		t.Fatal(out)
	}
}

func TestPromotionFromEvidence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := settings.Default().Voice
		cfg.Enabled = true
		cfg.Resource.Enabled = false
		cfg.Situation = settings.VoiceRule{Enabled: true, Unknown: true}
		var spoken []string
		s := New(t.Context(), cfg, func(_ context.Context, line string, _ int) error { spoken = append(spoken, line); return nil })
		f := frame()
		f.Focus = &livegame.FocusSnapshot{End: f.GameTime, ExpiresAt: f.CapturedAt + 4000, Opponents: "push:23e"}
		s.Observe(f)
		synctest.Wait()
		f.Focus.Opponents = "push:23"
		s.Observe(f)
		synctest.Wait()
		if len(spoken) != 1 || !strings.Contains(spoken[0], "新") {
			t.Fatal(spoken)
		}
		f.GameID++
		f.Focus.Spikes = "23:3031"
		s.Observe(f)
		synctest.Wait()
		if len(spoken) != 2 || !strings.Contains(spoken[1], "装备") {
			t.Fatal(spoken)
		}
	})
}

func TestConfirmedStyleOncePerGame(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := settings.Default().Voice
		c.Enabled = true
		c.Mayhem = settings.VoiceRule{Enabled: true, Unknown: true}
		var lines []string
		s := New(t.Context(), c, func(_ context.Context, line string, _ int) error { lines = append(lines, line); return nil })
		f := frame()
		f.QueueID, f.Mode = 2400, "hextech_aram"
		send := func(style string) {
			f.Seq++
			f.MayhemStyle = style
			f.CapturedAt = time.Now().UnixMilli()
			s.Observe(f)
			synctest.Wait()
		}
		send("")
		send("external")
		send("flurry")
		if len(lines) != 1 || !strings.Contains(lines[0], "特效机关枪") {
			t.Fatal(lines)
		}
		time.Sleep(time.Minute)
		send("")
		send("flurry")
		f.RecentCombat = true
		send("barrage")
		f.RecentCombat = false
		send("barrage")
		c.Mayhem.Enabled = false
		s.Configure(c)
		send("burn")
		c.Mayhem.Enabled = true
		s.Configure(c)
		send("burn")
		if len(lines) != 1 {
			t.Fatal("replayed", lines)
		}
		f.GameID++
		send("flurry")
		if len(lines) != 2 {
			t.Fatal("new session", lines)
		}
	})
}
