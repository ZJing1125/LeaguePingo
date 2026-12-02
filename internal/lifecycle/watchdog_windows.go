package lifecycle

import (
	"context"
	"errors"

	"golang.org/x/sys/windows"
)

func parentExit(ctx context.Context, pid int) (<-chan struct{}, error) {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return nil, errors.New("cannot watch parent process")
	}
	dead := make(chan struct{})
	go func() {
		defer windows.CloseHandle(h)
		for ctx.Err() == nil {
			result, waitErr := windows.WaitForSingleObject(h, 100)
			if waitErr != nil || result == windows.WAIT_OBJECT_0 {
				close(dead)
				return
			}
		}
	}()
	return dead, nil
}
