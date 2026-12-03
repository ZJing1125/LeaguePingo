//go:build windows

package windowstate

import (
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var processAccess = accessReader{now: time.Now, query: queryElevation}

func queryElevation(pid uint32) Elevation {
	if pid == 0 {
		return ElevationUnknown
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ElevationUnknown
	}
	defer windows.CloseHandle(process)
	var token windows.Token
	if windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token) != nil {
		return ElevationUnknown
	}
	defer token.Close()
	var elevated, returned uint32
	if windows.GetTokenInformation(token, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), uint32(unsafe.Sizeof(elevated)), &returned) != nil || returned != uint32(unsafe.Sizeof(elevated)) {
		return ElevationUnknown
	}
	if elevated != 0 {
		return ElevationElevated
	}
	return ElevationStandard
}

func windowKey(handle uintptr) processKey {
	if handle == 0 {
		return processKey{}
	}
	var pid uint32
	user.NewProc("GetWindowThreadProcessId").Call(handle, uintptr(unsafe.Pointer(&pid)))
	return processKey{pid: pid, window: handle}
}

func captureAccess(client uintptr, game processKey, clientCreated uint64) Access {
	key := windowKey(client)
	key.created = clientCreated
	return processAccess.snapshot(processKey{pid: uint32(os.Getpid())}, key, game)
}
