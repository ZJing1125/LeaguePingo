//go:build !windows

package profilelease

import (
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

type Lease struct{ file *os.File }

func (l *Lease) Close() error {
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}
func directories(dir string, create bool) error {
	paths, err := chain(dir)
	if err != nil {
		return err
	}
	for _, at := range paths {
		if create {
			if err := os.Mkdir(at, 0700); err != nil && !os.IsExist(err) {
				return ErrUnavailable
			}
		}
		stat, err := os.Lstat(at)
		if err != nil || !stat.IsDir() || stat.Mode()&os.ModeSymlink != 0 {
			return ErrUnavailable
		}
	}
	return nil
}
func Acquire(dir string) (*Lease, error) {
	if directories(dir, true) != nil {
		return nil, ErrUnavailable
	}
	fd, err := unix.Open(filepath.Join(dir, ".profile.lock"), unix.O_CREAT|unix.O_RDWR|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return nil, ErrUnavailable
	}
	f := os.NewFile(uintptr(fd), "profile-file")
	if unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB) != nil {
		f.Close()
		return nil, ErrUnavailable
	}
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() || info.Size() != 0 {
		f.Close()
		return nil, ErrUnavailable
	}
	return &Lease{file: f}, nil
}
func ReadSettings(dir string, limit int64) ([]byte, error) {
	if directories(dir, false) != nil {
		return nil, ErrUnavailable
	}
	fd, err := unix.Open(filepath.Join(dir, "settings.json"), unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, ErrUnavailable
	}
	f := os.NewFile(uintptr(fd), "profile-file")
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, ErrUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, ErrUnavailable
	}
	return data, nil
}
