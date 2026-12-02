// Package lifecycle watches the owning desktop process and its stdin pipe.
package lifecycle

import (
	"context"
	"io"
	"sync"
)

// Watch cancels once on parent exit or EOF. The owner closes input on shutdown.
func Watch(ctx context.Context, parent int, input io.Reader, stop context.CancelFunc) error {
	dead, err := parentExit(ctx, parent)
	if err != nil {
		return err
	}
	var once sync.Once
	finish := func() { once.Do(stop) }
	go func() {
		select {
		case <-ctx.Done():
		case <-dead:
			finish()
		}
	}()
	go func() { _, _ = io.Copy(io.Discard, input); finish() }()
	return nil
}
