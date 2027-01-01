// Package voice plays only local, curated facts. A busy channel drops competing
// facts rather than accumulating advice that would arrive after the decision.
package voice

import (
	"context"
	"slices"
	"strconv"
	"strings"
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
	pack     audioPack
	cores    []int
	hasFocus bool
	mu       sync.Mutex
	root     context.Context
	speak    Speaker
	cfg      settings.Voice
	session  session
	seq      uint64
	second   int
	combat   bool
	seen     map[string]bool
	styles   map[string]bool
	cooldown map[string]time.Time
	cancel   context.CancelFunc
	token    uint64
	category string
}

func New(ctx context.Context, c settings.Voice, speaker Speaker, directory ...string) *Scheduler {
	if speaker == nil {
		speaker = systemSpeak
	}
	s := &Scheduler{root: ctx, cfg: c, speak: speaker}
	if len(directory) > 0 {
		s.pack = audioPack{directory[0], playClip}
	}
	return s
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

func readyCue(f livegame.Snapshot) cue {
	if f.Builds.Status == "ready" && len(f.Builds.Suggestions) > 0 {
		item := f.Builds.Suggestions[0]
		if item.ID > 0 && item.Affordable != nil && *item.Affordable {
			return cue{"item", "ready:" + strconv.Itoa(item.ID), "目标装备金币已够。"}
		}
	}
	return cue{}
}

// Only these local templates are speakable. Never read guide text or names.
var styleLines = map[string]string{
	"barrage":  "暴击风暴成型，连射更带劲！",
	"burn":     "灼烧暴击流成型，火力升级！",
	"guardian": "移动堡垒成型，续航更稳了！",
	"spell":    "法术暴击流成型，技能也能暴击！",
	"flurry":   "特效机关枪成型，攻速和特效搭上了！",
	"tank":     "烈焰重装成型，贴身也有火力！",
	"blaze":    "无限灼烧流成型，持续输出更顺手！",
	"sustain":  "团队续航站成型，支援更频繁了！",
	"shield":   "护盾壁垒成型，防护升级！",
	"chase":    "疾风走砍流成型，拉扯更灵活！",
	"ultimate": "大招永动机成型，节奏加快了！",
	"health":   "重装特效流成型，能扛又能打！",
	"weave":    "咒刃连击流成型，技能普攻更合拍！",
}

func cues(f livegame.Snapshot, now time.Time) []cue {
	if f.QueueID == 2400 && f.Mode == "hextech_aram" {
		if ready := readyCue(f); ready.key != "" {
			ready.text = "金币够啦，目标装备可以合成了！"
			return []cue{ready}
		}
		if f.Participation {
			return []cue{{"mayhem", "join:" + strconv.Itoa(f.GameTime), "这波有你参与，漂亮！"}}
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
			key := t.Key
			name := map[string]string{"elder": "远古巨龙", "dragon": "小龙", "baron": "大龙", "grubs": "虚空巢虫", "herald": "峡谷先锋"}[t.Key]
			if name == "" {
				continue
			}
			if key == "dragon" && strings.Contains(t.Label, "魂点") {
				key = "soul"
				name = "龙魂点小龙"
			}
			switch t.RemainingSec {
			case 28, 29, 30:
				out = append(out, cue{"resource", key + "30", name + "还有约三十秒刷新。"})
			case 58, 59, 60:
				out = append(out, cue{"resource", key + "60", name + "还有约一分钟刷新。"})
			case 43, 44, 45:
				out = append(out, cue{"resource", key + "45", name + "还有约四十五秒刷新。"})
			}
		}
	}
	if ready := readyCue(f); ready.key != "" {
		out = append(out, ready)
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
		s.styles = make(map[string]bool)
		s.hasFocus = false
		s.cores = nil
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
	options := cues(f, now)
	if line := styleLines[f.MayhemStyle]; mayhem && line != "" && !s.styles[f.MayhemStyle] {
		// Consume the first occurrence even if muted, in combat or expired.
		s.styles[f.MayhemStyle] = true
		options = append([]cue{{"mayhem", "flow-" + f.MayhemStyle, line}}, options...)
	}
	if ranked && f.Focus != nil && f.Focus.End == f.GameTime && f.Focus.ExpiresAt > now.UnixMilli() {
		cores := livegame.ConfirmedCoreIDs(f.Focus.Opponents)
		if s.hasFocus {
			for _, id := range cores {
				if !slices.Contains(s.cores, id) {
					options = append(options, cue{"situation", "promotion:" + strconv.Itoa(id), "敌方出现新的推进核心。"})
					break
				}
			}
		}
		s.cores, s.hasFocus = cores, true
		if len(cores) > 0 && f.Focus.Spikes != "" {
			options = append(options, cue{"situation", "spike:" + f.Focus.Spikes, "敌方核心近期完成关键装备。"})
		}
	} else {
		s.hasFocus = false
	}
	for _, c := range options {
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
		p := s.begin(c.category, expiry)
		p.style = "ranked"
		if mayhem {
			p.style = "mayhem"
		}
		p.key, _, _ = strings.Cut(c.key, ":")
		go s.play(p, c.text)
	}
	s.seen = next
}

type playback struct {
	style, key string
	ctx        context.Context
	token      uint64
	volume     int
}

func (s *Scheduler) begin(category string, expiry time.Time) playback {
	ctx, cancel := context.WithDeadline(s.root, expiry)
	s.cancel = cancel
	s.category = category
	s.token++
	return playback{ctx: ctx, token: s.token, volume: s.cfg.Volume}
}
func (s *Scheduler) play(p playback, text string) error {
	err := p.ctx.Err()
	started := false
	if err == nil && p.key != "" && s.pack.dir != "" {
		if data, d := s.pack.clip(p.style, p.key, p.volume); len(data) > 0 && p.ctx.Err() == nil {
			started, err = s.pack.play(p.ctx, data, d)
		}
	}
	if !started && p.ctx.Err() == nil {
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
