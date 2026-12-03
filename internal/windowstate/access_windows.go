//go:build windows

package windowstate

import (
	"os"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var processAccess = accessReader{now: time.Now, query: queryElevation}
var observedGame struct {
	sync.Mutex
	key     processKey
	checked time.Time
}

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

// While the game is foreground no enumeration is added. During Alt+Tab reuse
// its verified window or rescan at most once per five seconds, only if the LCU
// phase says a game is expected. Never scan game windows while idle/pregame.
func gameWindow(root uintptr, active, expected bool) uintptr {
	observedGame.Lock()
	defer observedGame.Unlock()
	now := time.Now()
	if active {
		observedGame.key = windowKey(root)
		observedGame.checked = now
		return root
	}
	if !expected {
		observedGame.key = processKey{}
		observedGame.checked = time.Time{}
		return 0
	}
	age := now.Sub(observedGame.checked)
	if !observedGame.checked.IsZero() && age >= 0 && age < accessRefresh {
		valid, _, _ := user.NewProc("IsWindow").Call(observedGame.key.window)
		if valid != 0 && windowKey(observedGame.key.window) == observedGame.key {
			return observedGame.key.window
		}
		return 0
	}
	handle := find(true)
	observedGame.key, observedGame.checked = windowKey(handle), now
	return handle
}

func captureAccess(client, game uintptr, clientCreated uint64) Access {
	key := windowKey(client)
	key.created = clientCreated
	return processAccess.snapshot(processKey{pid: uint32(os.Getpid())}, key, windowKey(game))
}
