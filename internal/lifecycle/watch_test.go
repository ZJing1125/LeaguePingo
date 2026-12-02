package lifecycle

import (
	"context"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestParentHelper(t *testing.T) {
	if os.Getenv("LP_WATCH_HELPER") != "1" {
		return
	}
	time.Sleep(30 * time.Second)
}

func TestParentExitCancelsWithoutClosingInput(t *testing.T) {
	parent := exec.Command(os.Args[0], "-test.run=^TestParentHelper$")
	parent.Env = append(os.Environ(), "LP_WATCH_HELPER=1", "GORACE=atexit_sleep_ms=0")
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = parent.Process.Kill() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	if err := Watch(ctx, parent.Process.Pid, reader, cancel); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := parent.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = parent.Wait()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("parent death was not detected within one second")
	}
	t.Logf("parent death detected in %s", time.Since(start))
}

func TestEOFCancelsWithParentAlive(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader, writer := io.Pipe()
	defer reader.Close()
	if err := Watch(ctx, os.Getpid(), reader, cancel); err != nil {
		t.Fatal(err)
	}
	_ = writer.Close()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("EOF did not cancel")
	}
}
