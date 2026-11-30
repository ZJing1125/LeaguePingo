// Package atomicfile replaces a file atomically: it writes the new content
// to a random temporary file in the target directory, fsyncs it, closes it,
// then renames it over the target. The temporary file is removed on every
// failure path, so a crash or power loss leaves either the old file or the
// new one, never a half-written target and never a stale fixed-name .tmp.
//
// It is the single implementation shared by the history cache, the settings
// store and the guide cache (AR7); previously each had its own variant, with
// the guide cache using a fixed .tmp name and no fsync at all.
package atomicfile

import (
	"io"
	"os"
	"path/filepath"
	"time"
)

// renameAttempts is how many times the rename is tried before giving up.
// Three matches the history cache's previous policy; Windows rename failures
// (a reader holding the file briefly) usually clear within a few tries.
const renameAttempts = 3

// renameRetryPause is the base pause between rename attempts; the pause
// grows linearly (pause, 2*pause) so a transient lock has time to clear.
const renameRetryPause = 25 * time.Millisecond

// WriteFile atomically replaces target with data. pattern is the temporary
// file pattern passed to os.CreateTemp (for example "history-*.tmp"); the
// file is created with mode 0600 regardless of the umask. rename is the
// rename operation (os.Rename in production); it is a parameter, not a
// package variable, so tests can inject failures without touching the
// filesystem. The parent directory must already exist; callers create it
// (0700) before calling, as before.
func WriteFile(target, pattern string, data []byte, rename func(string, string) error) error {
	f, err := os.CreateTemp(filepath.Dir(target), pattern)
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err := f.Chmod(0600); err != nil {
		_ = f.Close()
		return err
	}
	n, err := f.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	var renameErr error
	for attempt := 0; attempt < renameAttempts; attempt++ {
		if renameErr = rename(name, target); renameErr == nil {
			return nil
		}
		if attempt < renameAttempts-1 {
			time.Sleep(time.Duration(attempt+1) * renameRetryPause)
		}
	}
	return renameErr
}
