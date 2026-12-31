// Package voice plays only local, curated facts. A busy channel drops competing
// facts rather than accumulating advice that would arrive after the decision.
package voice

import (
	"context"
	"strconv"
	"sync"
	"time"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/livegame"
	"leaguepingo/internal/settings"
)

type Speaker func(context.Context, string, int) error

type session struct {
	connection uint64
	game       int64
	queue      int
}
type Scheduler struct {
	mu       sync.Mutex
	root     context.Context
	speak    Speaker
	cfg      settings.Voice
	session  session
	seq      uint64
	second   int
	combat   bool
	seen     map[string]bool
	cooldown map[string]time.Time
	cancel   context.CancelFunc
	token    uint64
	category string
}

func New(ctx context.Context, c settings.Voice, speaker Speaker) *Scheduler {
	if speaker == nil {
		speaker = systemSpeak
	}
	return &Scheduler{root: ctx, cfg: c, speak: speaker}
}

func (s *Scheduler) stop() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
		s.token++
	}
	s.category = ""
}
func (s *Scheduler) Configure(c settings.Voice) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg != c {
		s.stop()
		s.cfg = c
	}
}
func (s *Scheduler) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stop()
	s.cfg.Enabled = false
}

func (s *Scheduler) allowed(category string) bool {
	c := s.cfg
	if !c.Enabled || c.Muted || c.Volume <= 0 {
		return false
	}
	var r settings.VoiceRule
	switch category {
	case "resource":
		r = c.Resource
	case "personal":
		r = c.Personal
	case "item":
		r = c.Item
	case "positive":
		r = c.Positive
	case "situation":
		r = c.Situation
	case "mayhem":
		r = c.Mayhem
	default:
		return false
	}
	return r.Enabled && (s.combat && r.Combat || !s.combat && r.Unknown)
}

type cue struct{ category, key, text string }

func cues(f livegame.Snapshot, now time.Time) []cue {
	if f.QueueID == 2400 && f.Mode == "hextech_aram" {
		if f.Participation {
			return []cue{{"mayhem", "join" + strconv.Itoa(f.GameTime), "这波有你参与，漂亮！"}}
		}
		return nil
	}
	if (f.QueueID != 420 && f.QueueID != 440) || f.Mode != "rift" {
		return nil
	}
	var out []cue
	focus := f.Focus
	if focus != nil && (focus.ExpiresAt <= now.UnixMilli() || focus.End != f.GameTime) {
		focus = nil
	}
	if focus != nil && (focus.Feedback == "deaths" || focus.RepeatedKiller > 0) {
		out = append(out, cue{"personal", "risk", "近期阵亡风险偏高。"})
	}
	if f.RulesStatus == "configured" {
		for _, t := range f.Timers {
			if t.State != "upcoming" && t.State != "respawning" {
				continue
			}
			name := map[string]string{"dragon": "小龙", "baron": "大龙", "grubs": "虚空巢虫", "herald": "峡谷先锋"}[t.Key]
			if name == "" {
				continue
			}
			switch t.RemainingSec {
			case 58, 59, 60:
				out = append(out, cue{"resource", t.Key + "60", name + "还有约一分钟刷新。"})
			case 43, 44, 45:
				out = append(out, cue{"resource", t.Key + "45", name + "还有约四十五秒刷新。"})
			}
		}
	}
	if f.Builds.Status == "ready" && len(f.Builds.Suggestions) > 0 {
		item := f.Builds.Suggestions[0]
		if item.ID > 0 && item.Affordable != nil && *item.Affordable {
			out = append(out, cue{"item", "ready" + strconv.Itoa(item.ID), "目标装备金币已够。"})
		}
	}
	if focus != nil {
		switch focus.Situation.Growth {
		case "accelerate":
			out = append(out, cue{"situation", "accelerate", "我方领先，对方后期成长更强。"})
		case "scale":
			out = append(out, cue{"situation", "scale", "我方暂时落后，阵容偏后期。"})
		}
		if focus.Feedback == "steady" {
			out = append(out, cue{"positive", "steady", "参战稳定，阵亡减少。"})
		}
	}
	return out
}

func (s *Scheduler) Observe(f livegame.Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if f.Seq != 0 && f.Seq <= s.seq {
		return
	}
	s.seq = f.Seq
	id := session{f.ConnectionID, f.GameID, f.QueueID}
	if id != s.session || (f.Status == "active" && f.GameTime < s.second) {
		s.cooldown = make(map[string]time.Time)
		s.seen = nil
		s.stop()
		s.session = id
	}
	ranked := (id.queue == 420 || id.queue == 440) && f.Mode == "rift"
	mayhem := id.queue == 2400 && f.Mode == "hextech_aram"
	if f.Status != "active" || id.game <= 0 || id.connection == 0 || (!ranked && !mayhem) {
		if s.category != "preview" {
			s.stop()
		}
		return
	}
	s.second = f.GameTime
	s.combat = f.RecentCombat
	if s.cancel != nil && s.category != "preview" && !s.allowed(s.category) {
		s.stop()
	}
	expiry := time.UnixMilli(f.CapturedAt).Add(4 * time.Second)
	next := make(map[string]bool)
	for _, c := range cues(f, now) {
		next[c.key] = true
		if s.seen[c.key] || s.cancel != nil || !s.allowed(c.category) || now.Before(s.cooldown[c.category]) || !now.Before(expiry) {
			continue
		}
		gap := 45 * time.Second
		if c.category == "resource" {
			gap = 10 * time.Second
		}
		s.cooldown[c.category] = now.Add(gap)
		if c.category == "personal" || c.category == "positive" || c.category == "situation" {
			if until := time.UnixMilli(f.Focus.ExpiresAt); until.Before(expiry) {
				expiry = until
			}
		}
		go s.play(s.begin(c.category, expiry), c.text)
	}
	s.seen = next
}

type playback struct {
	ctx    context.Context
	token  uint64
	volume int
}

func (s *Scheduler) begin(category string, expiry time.Time) playback {
	ctx, cancel := context.WithDeadline(s.root, expiry)
	s.cancel = cancel
	s.category = category
	s.token++
	return playback{ctx, s.token, s.cfg.Volume}
}
func (s *Scheduler) play(p playback, text string) error {
	err := p.ctx.Err()
	if err == nil {
		err = s.speak(p.ctx, text, p.volume)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token == p.token {
		s.stop()
	}
	return err
}
func (s *Scheduler) Preview() error {
	s.mu.Lock()
	if s.cfg.Muted || s.cfg.Volume <= 0 {
		s.mu.Unlock()
		return apperrors.New(apperrors.VoiceMuted)
	}
	s.stop()
	p := s.begin("preview", time.Now().Add(6*time.Second))
	s.mu.Unlock()
	if err := s.play(p, "小龙还有三十秒刷新"); err != nil {
		return apperrors.Normalize(err, apperrors.VoiceUnavailable)
	}
	return nil
}
