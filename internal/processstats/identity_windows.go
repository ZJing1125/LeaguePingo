//go:build windows

package processstats

import (
	"errors"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func ReadIdentity(pid uint32) (Identity, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return Identity{}, err
	}
	defer windows.CloseHandle(h)
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		return Identity{}, err
	}
	name, err := processBaseName(h)
	if err != nil {
		return Identity{}, err
	}
	return Identity{Created: filetime(created), Name: name}, nil
}

func processBaseName(h windows.Handle) (string, error) {
	for _, size := range []int{1024, 32768} {
		buffer := make([]uint16, size)
		n := uint32(len(buffer))
		err := windows.QueryFullProcessImageName(h, 0, &buffer[0], &n)
		if err == nil {
			return filepath.Base(windows.UTF16ToString(buffer[:n])), nil
		}
		if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
			return "", err
		}
	}
	return "", windows.ERROR_INSUFFICIENT_BUFFER
}
