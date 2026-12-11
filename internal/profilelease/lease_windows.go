//go:build windows

package profilelease

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

type Lease struct{ handles []*os.File }

func (l *Lease) Close() error {
	for i := len(l.handles) - 1; i >= 0; i-- {
		_ = l.handles[i].Close()
	}
	l.handles = nil
	return nil
}
func open(name string, directory, create bool) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, ErrUnavailable
	}
	access, share, mode, flags := uint32(windows.GENERIC_READ), uint32(windows.FILE_SHARE_READ), uint32(windows.OPEN_EXISTING), uint32(windows.FILE_FLAG_OPEN_REPARSE_POINT)
	if directory {
		access = windows.FILE_READ_ATTRIBUTES
		share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
		flags |= windows.FILE_FLAG_BACKUP_SEMANTICS
	}
	if create {
		access = windows.GENERIC_READ | windows.GENERIC_WRITE
		share = 0
		mode = windows.OPEN_ALWAYS
	}
	h, err := windows.CreateFile(p, access, share, nil, mode, flags, 0)
	if err != nil {
		return nil, unavailable(err)
	}
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(h, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || (info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != directory {
		_ = windows.CloseHandle(h)
		return nil, ErrUnavailable
	}
	return os.NewFile(uintptr(h), "profile-file"), nil
}

// Only a numeric Win32 code is exposed, never PathError paths or raw settings.
func unavailable(err error) error {
	var code syscall.Errno
	if errors.As(err, &code) {
		return fmt.Errorf("%w (win32=%d)", ErrUnavailable, uint32(code))
	}
	return ErrUnavailable
}
func directories(dir string, create bool) (*Lease, error) {
	paths, err := chain(dir)
	if err != nil {
		return nil, err
	}
	l := &Lease{}
	for _, at := range paths {
		// Opening first avoids CreateDirectory on existing drive roots/8.3 aliases.
		// Every existing parent remains pinned before a missing child is created.
		f, err := open(at, true, false)
		if err != nil && create {
			if made := os.Mkdir(at, 0700); made != nil && !os.IsExist(made) {
				_ = l.Close()
				return nil, unavailable(made)
			}
			f, err = open(at, true, false)
		}
		if err != nil {
			_ = l.Close()
			return nil, err
		}
		l.handles = append(l.handles, f)
	}

	return l, nil
}
func Acquire(dir string) (*Lease, error) {
	l, err := directories(dir, true)
	if err != nil {
		return nil, err
	}
	f, err := open(dir+string(os.PathSeparator)+".profile.lock", false, true)
	if err != nil {
		_ = l.Close()
		return nil, err
	}
	l.handles = append(l.handles, f)
	if stat, err := f.Stat(); err != nil || stat.Size() != 0 {
		_ = l.Close()
		return nil, ErrUnavailable
	}
	return l, nil
}
func ReadSettings(dir string, limit int64) ([]byte, error) {
	l, err := directories(dir, false)
	if err != nil {
		return nil, err
	}
	defer l.Close()
	f, err := open(dir+string(os.PathSeparator)+"settings.json", false, false)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, ErrUnavailable
	}
	return data, nil
}
