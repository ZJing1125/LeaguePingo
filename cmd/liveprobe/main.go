// liveprobe is an explicit source-only G4 tool, not a desktop delivery entry.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"leaguepingo/internal/liveprobe"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, runtime.GOOS, runtime.GOARCH))
}

func run(ctx context.Context, args []string, out, errout io.Writer, goos, arch string) int {
	flags := flag.NewFlagSet("liveprobe", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	duration := flags.Duration("duration", time.Minute, "")
	patch := flags.String("patch", "", "")
	queue := flags.Int("queue", 0, "")
	match := flags.Bool("match", false, "")
	replay := flags.String("replay", "", "")
	var reports []string
	flags.Func("review", "", func(path string) error { reports = append(reports, path); return nil })
	path := flags.String("out", "", "")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			usage(out)
			return 0
		}
		fmt.Fprintln(errout, "Invalid arguments. Use -help.")
		return 2
	}
	if *match || *replay != "" {
		if flags.NArg() != 0 || flags.NFlag() != 1 {
			return 2
		}
		if *replay != "" {
			return replayFile(*replay, out, errout)
		}
		if goos != "windows" || arch != "amd64" {
			return 2
		}
		return oneMatch(ctx, os.Stdin, out, errout)
	}
	if len(reports) > 0 {
		if len(reports) > 64 || flags.NFlag() != 1 || flags.NArg() != 0 {
			usage(errout)
			return 2
		}
		return reviewFiles(reports, out, errout)
	}
	opts := liveprobe.Options{Duration: *duration, Patch: *patch, Queue: *queue}
	if !opts.Valid() || *path == "" || flags.NArg() != 0 {
		usage(errout)
		return 2
	}
	if goos != "windows" || arch != "amd64" {
		fmt.Fprintln(errout, "NOT VERIFIED: sampling requires the Windows amd64 game computer.")
		return 2
	}
	file, err := createOutput(*path)
	if err != nil {
		fmt.Fprintln(errout, "Cannot create a new report; existing files are never overwritten.")
		return 1
	}
	client := liveprobe.NewClient()
	defer client.Close()
	summary, err := liveprobe.Record(ctx, &limitedWriter{out: file, remaining: 64 << 20}, client, opts)
	syncErr := file.Sync()
	closeErr := file.Close()
	if err != nil || syncErr != nil || closeErr != nil {
		fmt.Fprintln(errout, "Probe report incomplete; do not use it as acceptance evidence.")
		return 1
	}
	printStats(summary, out)
	if summary.Successes == 0 {
		return 1
	}
	return 0
}

func printStats(summary liveprobe.Summary, out io.Writer) {
	fmt.Fprintf(out, "Observed %d/%d responses. Rules and G4 remain NOT VERIFIED.\n", summary.Successes, summary.Attempts)
	if stats := summary.Participation; stats != nil {
		if h := stats.LastHits; h != nil {
			fmt.Fprintf(out, "Unique last hitters: epic monsters %s, structures %s. Covered windows: %d/%d. Repeated resource IDs excluded: %d.\n",
				ratio(h.MatchedResources, h.Resources), ratio(h.MatchedStructures, h.Structures), h.Windows, stats.Windows, h.RepeatedResources)
		} else {
			fmt.Fprintln(out, "Unique last hitters: N/A (no audited windows).")
		}
		if v := stats.Structures; v != nil {
			fmt.Fprintf(out, "Structure attribution: %s. Covered windows: %d/%d. Missing assist lists: %d. Repeated IDs excluded: %d.\n", ratio(v.Attributed, v.Events), v.Windows, stats.Windows, v.MissingAssists, v.Repeated)
		} else {
			fmt.Fprintln(out, "Structure attribution: N/A (no audited windows).")
		}
		consistent := stats.Outcomes["consistent"]
		fmt.Fprintf(out, "Closed windows: %d. Usable: %s. Matched kills: %s. Consistent ten-seat counts among comparable windows: %s.\n",
			stats.Windows, ratio(consistent, stats.Windows), ratio(stats.Matched, stats.Events), ratio(consistent, consistent+stats.Outcomes["mismatch"]))
	}
}

func ratio(n, total int) string {
	if total == 0 {
		return "N/A"
	}
	return fmt.Sprintf("%d/%d (%.1f%%)", n, total, 100*float64(n)/float64(total))
}

func usage(out io.Writer) {
	fmt.Fprintln(out, "Whole ranked game: liveprobe -match (interactive); offline: liveprobe -replay artifacts/liveprobe/<file>.jsonl.gz")
	fmt.Fprintln(out, "Offline review: go run ./cmd/liveprobe -review artifacts/liveprobe/session.jsonl (repeat -review for up to 64 reports)")
	fmt.Fprintln(out, "Usage: go run ./cmd/liveprobe -out artifacts/liveprobe/session.jsonl [-duration 1m] [-patch 16.23] [-queue 420]")
	fmt.Fprintln(out, "Explicit read-only sampling: 1s to 45m, fixed local 2999 HTTPS, no raw responses or identities; Ctrl+C stops. Do not run another probe/Sidecar sampler concurrently.")
}

func createOutput(path string) (*os.File, error) {
	return createReport(path, ".jsonl")
}

func createReport(path, suffix string) (*os.File, error) {
	base, err := filepath.Abs(filepath.Join("artifacts", "liveprobe"))
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(base, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || !strings.HasSuffix(rel, suffix) {
		return nil, fmt.Errorf("report must be a new artifacts/liveprobe JSONL file")
	}
	if err := os.MkdirAll(base, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err := root.MkdirAll(filepath.Dir(rel), 0700); err != nil {
		return nil, err
	}
	return root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
}

type limitedWriter struct {
	out       io.Writer
	remaining int
}

func (w *limitedWriter) Write(data []byte) (int, error) {
	if len(data) > w.remaining {
		return 0, fmt.Errorf("report limit exceeded")
	}
	n, err := w.out.Write(data)
	w.remaining -= n
	return n, err
}
