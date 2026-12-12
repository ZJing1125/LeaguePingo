package baseline

import (
	"crypto/sha256"
	"errors"
	"io"
	"slices"
	"strconv"
)

type dimension struct {
	Patch           string
	Queue, Champion int
	Position        string
	Minute          int
}
type bucket struct {
	started, ongoing          int
	levels, xp, gold, cs, age []int
}
type Dataset struct {
	seen   map[[32]byte]bool
	groups map[dimension]*bucket
	order  []dimension
}

func (d *Dataset) Add(detail, history io.Reader) error {
	var m match
	var t timeline
	if decode(detail, &m) != nil {
		return errInvalidInput
	}
	patch, err := m.validate()
	if err != nil {
		return err
	}
	key := sha256.Sum256([]byte(m.Metadata.MatchID))
	if d.seen[key] {
		return errors.New("duplicate_match")
	}
	if decode(history, &t) != nil || t.Metadata != m.Metadata {
		return errInvalidInput
	}
	end, err := t.endTime()
	if err != nil {
		return err
	}
	if d.seen == nil {
		d.seen = make(map[[32]byte]bool)
		d.groups = make(map[dimension]*bucket)
	}
	d.seen[key] = true
	frames := t.Info.Frames
	// The last frame may include end rewards. Never select it.
	index := 0
	for minute := 5; minute <= 30; minute += 5 {
		cut := minute * 60000
		for index+1 < len(frames)-1 && *frames[index+1].Timestamp <= cut {
			index++
		}
		f := frames[index]
		for _, p := range m.Info.Participants {
			k := dimension{patch, m.Info.QueueID, p.ChampionID, p.TeamPosition, minute}
			b := d.groups[k]
			if b == nil {
				b = &bucket{}
				d.groups[k] = b
				d.order = append(d.order, k)
			}
			b.started++
			if cut >= end {
				continue
			}
			b.ongoing++
			age := cut - *f.Timestamp
			if age < t.Info.FrameInterval {
				b.add(f.ParticipantFrames[strconv.Itoa(p.ParticipantID)], age)
			}
		}
	}
	return nil
}

func (b *bucket) add(s sample, age int) {
	for _, v := range []*int{s.Level, s.XP, s.TotalGold, s.MinionsKilled, s.JungleMinionsKilled} {
		if v == nil || *v < 0 || *v > 1<<30 {
			return
		}
	}
	if *s.Level < 1 || *s.Level > 18 {
		return
	}
	b.levels = append(b.levels, *s.Level)
	b.xp = append(b.xp, *s.XP)
	b.gold = append(b.gold, *s.TotalGold)
	b.cs = append(b.cs, *s.MinionsKilled+*s.JungleMinionsKilled)
	b.age = append(b.age, age)
}

type Row struct {
	dimension
	Started, Ongoing, Usable        int
	Level, XP, TotalGold, CS, AgeMS *Quartiles
}
type Quartiles struct{ Q1, Median, Q3 float64 }

func quartiles(v []int) *Quartiles {
	if len(v) == 0 {
		return nil
	}
	slices.Sort(v)
	percentile := func(p float64) float64 {
		x := p * float64(len(v)-1)
		i := int(x)
		return float64(v[i]) + (x-float64(i))*float64(v[min(i+1, len(v)-1)]-v[i])
	}
	return &Quartiles{percentile(.25), percentile(.5), percentile(.75)}
}

func (d *Dataset) Rows() []Row {
	rows := make([]Row, 0, len(d.order))
	for _, k := range d.order {
		b := d.groups[k]
		rows = append(rows, Row{k, b.started, b.ongoing, len(b.levels), quartiles(b.levels), quartiles(b.xp), quartiles(b.gold), quartiles(b.cs), quartiles(b.age)})
	}
	return rows
}
