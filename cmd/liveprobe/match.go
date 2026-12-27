package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"leaguepingo/internal/livegame"
	"leaguepingo/internal/liveprobe"
)

func settings(in io.Reader, out io.Writer) (string, int) {
	s := bufio.NewScanner(in)
	var patch string
	for {
		fmt.Fprint(out, "Actual patch (major.minor): ")
		if !s.Scan() {
			return "", 0
		}
		patch = strings.TrimSpace(s.Text())
		if patch != "" && (liveprobe.Options{Duration: time.Second, Patch: patch}).Valid() {
			break
		}
	}
	for {
		fmt.Fprint(out, "Solo/Duo 420 or Flex 440: ")
		if !s.Scan() {
			return "", 0
		}
		switch strings.TrimSpace(s.Text()) {
		case "420":
			return patch, 420
		case "440":
			return patch, 440
		}
	}
}
func oneMatch(ctx context.Context, in io.Reader, out, errout io.Writer) int {
	fmt.Fprintln(out, "One ranked match, local only. Close other samplers first. No upload.")
	if err := liveprobe.CheckArchive(); err != nil {
		fmt.Fprintln(errout, "Offline self-check failed. No game required. No data recorded.")
		return 1
	}
	fmt.Fprintln(out, "Offline self-check passed.")
	patch, queue := settings(in, out)
	if queue == 0 {
		return 2
	}
	path := filepath.Join("artifacts", "liveprobe", fmt.Sprintf("match-%d-%s.jsonl.gz", queue, time.Now().Format("20060102-150405")))
	file, err := createReport(path, ".jsonl.gz")
	if err != nil {
		fmt.Fprintln(errout, "Cannot create a new report. Extract to a writable folder.")
		return 1
	}
	c := liveprobe.NewClient()
	defer c.Close()
	if err = file.Sync(); err != nil {
		file.Close()
		fmt.Fprintln(errout, "Cannot write in this folder. No game required.")
		return 1
	}
	fmt.Fprintln(out, "Ready. Waiting up to 60 minutes for one game. Minimize this window.")
	fmt.Fprintln(out, "Output:", path)
	reason, err := liveprobe.RecordMatch(ctx, &limitedWriter{out: file, remaining: 64 << 20}, c, patch, queue, func() {
		fmt.Fprintln(out, "Recording. Stops automatically after the game. Do not close this window.")
	})
	syncErr := file.Sync()
	closeErr := file.Close()
	if err != nil || syncErr != nil || closeErr != nil {
		fmt.Fprintln(errout, "Write interrupted. Keep the partial file for offline recovery.")
		return 1
	}
	fmt.Fprintln(out, "Stopped:", reason)
	if reason == "no-game" {
		return 1
	}
	return replayFile(path, out, errout)
}

func replayFile(path string, out, errout io.Writer) int {
	base := filepath.Join("artifacts", "liveprobe")
	rel, err := filepath.Rel(base, filepath.Clean(path))
	if err != nil || !filepath.IsLocal(rel) || !strings.HasSuffix(rel, ".jsonl.gz") {
		return 2
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return 1
	}
	defer root.Close()
	info, err := root.Stat(rel)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 64<<20 {
		return 1
	}
	f, err := root.Open(rel)
	if err != nil {
		return 1
	}
	defer f.Close()
	m, err := liveprobe.ReplayMatch(f)
	if err != nil {
		fmt.Fprintf(errout, "Incomplete archive. %d readable frames. Keep the file; no verified totals.\n", m.Successes)
		return 1
	}
	fmt.Fprintf(out, "Offline replay: %.1f to %.1f game seconds. Stop: %s. Changed interval checks: %d.\n", m.First, m.Last, m.Reason, m.ChangedWindows)
	printStats(m.Summary, out)
	fmt.Fprintf(out, "Read failures before last success: %d. Trailing failures: %d.\n", m.Attempts-m.Successes-m.TrailingFailures, m.TrailingFailures)
	fmt.Fprintf(out, "First observations (anonymous references): game-only %d, legacy %d, ambiguous %d, absent/invalid %d, unlisted %d.\n", m.GameOnly, m.Exact, m.Ambiguous, m.Missing, m.Unlisted)
	fmt.Fprintf(out, "Roster unavailable: %d frames. Resets: %d. Event revisions: %d. Removals: %d.\n", m.Participation.MissingRoster, m.Participation.Resets, m.Corrections, m.Removed)
	v := m.Arrival
	fmt.Fprintf(out, "Kill/structure first observations (game clock): <=1s %d, (1,3]s %d, >3s %d, pre-existing %d, future %d.\n", v.Within1, v.Within3, v.Later, v.Baseline, v.Future)
	d := m.AssistDrift
	fmt.Fprintf(out, "Assist count behind events: %d seat episodes, %d rejoined (%d across a seal), %d interrupted, %d still open.\n", d.Started, d.Rejoined, d.Crossed, d.Interrupted, d.Started-d.Rejoined-d.Interrupted)
	if d.Rejoined > 0 {
		fmt.Fprintf(out, "Observed time to equal totals (game seconds): %.1f to %.1f, >30s %d, >60s %d. No attribution or timing inferred.\n", d.MinSeconds, d.MaxSeconds, d.Over30, d.Over60)
	}
	c := m.Counters
	fmt.Fprintf(out, "Counter mismatches: %d windows, assist-only %d, offsetting adjacent pairs %d (no reclassification).\n", m.Participation.Outcomes["mismatch"], c.AssistOnly, c.OffsetPairs)
	fmt.Fprintf(out, "Single-window seat proofs: push %d, resource %d. Paired push seat-windows: %d.\n", c.PushProofs, c.ResourceProofs, c.PushPairs)
	for _, p := range m.Sweep {
		if p.Windows > 0 {
			fmt.Fprintf(out, "Boundary sweep +%ds (diagnostic, not pooled): %d/%d consistent, single-window push %d, resource %d, paired push %d.\n", p.Offset, p.Consistent, p.Windows, p.PushProofs, p.Resources, p.PushPairs)
		}
	}
	if m.ShiftedWindows > 0 {
		fmt.Fprintf(out, "Offline +60s start (different coverage, not pooled): %d/%d consistent, single-window push %d, resource %d, paired push %d.\n", m.ShiftedConsistent, m.ShiftedWindows, m.Shifted.PushProofs, m.Shifted.ResourceProofs, m.Shifted.PushPairs)
	}
	printCore := func(offset int, counts livegame.CoreAudit) {
		if counts.ObservedFrames == 0 {
			fmt.Fprintf(out, "Live ledger +%ds: no eligible frames.\n", offset)
			return
		}
		first := "N/A"
		if counts.Entered > 0 {
			first = fmt.Sprintf("%.1fs", counts.FirstAt)
		}
		fmt.Fprintf(out, "Live ledger +%ds (%d eligible frames): first entry %s; entries %d, exits %d, corrections %d, solo transfers %d, multi-core starts %d.\n",
			offset, counts.ObservedFrames, first, counts.Entered, counts.Exited, counts.Retracted, counts.SoloTransfers, counts.MultiCoreEntries)
	}
	fmt.Fprintln(out, "Same game, separate anchors. No opening history, surprise label or accuracy inferred.")
	printCore(0, m.Live)
	for _, p := range m.Sweep {
		printCore(p.Offset, p.Live)
	}
	printCore(60, m.ShiftedLive)
	a := m.Rotation
	fmt.Fprintf(out, "Candidate replay only (%d windows, not accuracy). Push seat transitions: entered %d, continued %d, unconfirmed %d, lost %d.\n", a.Windows, a.Entered, a.Continued, a.Unconfirmed, a.Lost)
	fmt.Fprintf(out, "Objective seat-windows %d (also pushed %d). Personal risk windows %d. Withdrawals: push %d, objective %d, linked %d, risk %d.\n", a.Objective, a.ObjectivePush, a.PersonalRisk, a.PushWithdrawals, a.ObjectiveWithdrawals, a.LinkedWithdrawals, a.RiskWithdrawals)
	if m.ChangedWindows != 0 {
		fmt.Fprintln(errout, "Recomputed intervals differ. Keep the archive for investigation.")
		return 1
	}
	fmt.Fprintln(out, "Archive readable. Keep this single .jsonl.gz file. No upload.")
	return 0
}
