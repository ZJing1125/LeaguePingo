//go:build !windows

package lifecycle

import (
	"context"
	"os"
	"syscall"
	"time"
)

func parentExit(ctx context.Context, pid int) (<-chan struct{}, error) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return nil, err
	}
	dead := make(chan struct{})
	go func() {
		defer p.Release()
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			if err := p.Signal(syscall.Signal(0)); err != nil {
				close(dead)
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return dead, nil
}
