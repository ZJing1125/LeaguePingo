package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"leaguepingo/internal/liveprobe"
)

type batch struct {
	recordings int
	totals     liveprobe.Summary
}

// Validate every input before printing any totals. Byte-identical reports
// count once, even when copied to another name. No identifiers are emitted.
func reviewFiles(paths []string, out, errout io.Writer) int {
	base := filepath.Join("artifacts", "liveprobe")
	root, err := os.OpenRoot(base)
	if err != nil {
		fmt.Fprintln(errout, "Cannot open the report directory.")
		return 1
	}
	defer root.Close()
	groups := map[string]*batch{}
	seen := map[[32]byte]bool{}
	var order []string
	for i, path := range paths {
		s, scope, digest, ok := readReport(root, base, path)
		if !ok {
			fmt.Fprintf(errout, "Cannot verify schema 3 ranked recording #%d. No totals produced.\n", i+1)
			return 1
		}
		if seen[digest] {
			continue
		}
		seen[digest] = true
		key := fmt.Sprintf("%s / %d", scope.Patch, scope.Queue)
		if s.EventMatcher != "" {
			key += " / " + s.EventMatcher
		}
		if groups[key] == nil {
			groups[key] = &batch{}
			order = append(order, key)
		}
		groups[key].add(s)
	}
	slices.Sort(order)
	fmt.Fprintf(out, "Reports: %d unique, %d duplicate copies ignored.\n", len(seen), len(paths)-len(seen))
	for _, key := range order {
		g := groups[key]
		p := g.totals.Participation
		fmt.Fprintf(out, "Declared patch / queue: %s (%d reports).\n", key, g.recordings)
		printStats(g.totals, out)
		a := g.totals.Arrival
		fmt.Fprintf(out, "First-seen kill/structure age (game seconds): <=1: %d, (1,3]: %d, >3: %d. Excluded baseline: %d, future: %d. All-event revisions: %d, duplicate rows: %d, gap frames: %d.\n", a.Within1, a.Within3, a.Later, a.Baseline, a.Future, a.Revisions, a.Duplicate, a.Gaps)
		fmt.Fprintf(out, "Missing roster frames: %d. Continuity resets: %d. Outcomes: %v\n", p.MissingRoster, p.Resets, p.Outcomes)
	}
	return 0
}

func readReport(root *os.Root, base, path string) (liveprobe.Summary, liveprobe.Options, [32]byte, bool) {
	rel, err := filepath.Rel(base, filepath.Clean(path))
	if err == nil && filepath.IsLocal(rel) && filepath.Ext(rel) == ".jsonl" {
		if info, err := root.Stat(rel); err == nil && info.Mode().IsRegular() && info.Size() <= 64<<20 {
			if f, err := root.Open(rel); err == nil {
				defer f.Close()
				hash := sha256.New()
				s, scope, err := liveprobe.ReviewRecording(io.TeeReader(f, hash))
				if err == nil {
					return s, scope, [32]byte(hash.Sum(nil)), true
				}
			}
		}
	}
	return liveprobe.Summary{}, liveprobe.Options{}, [32]byte{}, false
}

func (g *batch) add(s liveprobe.Summary) {
	g.recordings++
	g.totals.Arrival.Merge(s.Arrival)
	g.totals.Attempts += s.Attempts
	g.totals.Successes += s.Successes
	if g.totals.Participation == nil {
		g.totals.Participation = &liveprobe.ParticipationStats{Outcomes: map[string]int{}}
	}
	dst, p := g.totals.Participation, s.Participation
	dst.AddStructures(p.Structures)
	dst.AddLastHits(p.LastHits)
	dst.Windows += p.Windows
	dst.Events += p.Events
	dst.Matched += p.Matched
	dst.MissingRoster += p.MissingRoster
	dst.Resets += p.Resets
	for k, n := range p.Outcomes {
		dst.Outcomes[k] += n
	}
}
