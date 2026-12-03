package windowstate

import (
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"leaguepingo/internal/settings"
)

var user = windows.NewLazySystemDLL("user32.dll")
var dwm = windows.NewLazySystemDLL("dwmapi.dll")

func Matches(handle uintptr, executable string) bool {
	var pid uint32
	user.NewProc("GetWindowThreadProcessId").Call(handle, uintptr(unsafe.Pointer(&pid)))
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(p)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(p, 0, &buf[0], &n) != nil {
		return false
	}
	return strings.EqualFold(filepath.Base(windows.UTF16ToString(buf[:n])), executable)
}

type rectangle struct{ L, T, R, B int32 }

var enumerate = syscall.NewCallback(func(handle uintptr, data unsafe.Pointer) uintptr {
	s := (*scan)(data)
	visible, _, _ := user.NewProc("IsWindowVisible").Call(handle)
	minimized, _, _ := user.NewProc("IsIconic").Call(handle)
	if visible == 0 || minimized != 0 {
		return 1
	}
	var rect rectangle
	ok, _, _ := user.NewProc("GetWindowRect").Call(handle, uintptr(unsafe.Pointer(&rect)))
	area := int64(rect.R-rect.L) * int64(rect.B-rect.T)
	if ok != 0 && rect.R > rect.L && rect.B > rect.T && s.accepts(handle) && area > s.area {
		s.handle = handle
		s.area = area
	}
	return 1
})

func find(game bool) uintptr {
	if !game {
		return 0
	} // Client windows require an explicitly pinned LCU owner.
	s := scan{game: game}
	var pin runtime.Pinner
	pin.Pin(&s)
	defer pin.Unpin()
	user.NewProc("EnumWindows").Call(enumerate, uintptr(unsafe.Pointer(&s)))
	return s.handle
}

func Capture(gameExpected bool, clientPID uint32, clientCreated uint64) Frame {
	foreground, _, _ := user.NewProc("GetForegroundWindow").Call()
	root, _, _ := user.NewProc("GetAncestor").Call(foreground, 2)
	out := Frame{Supported: true, GameActive: Matches(root, "League of Legends.exe")}
	game := gameWindow(root, out.GameActive, gameExpected)
	if out.GameActive {
		out.Access = captureAccess(0, game, 0)
		return out
	}
	client, born := findClient(clientPID, clientCreated)
	out.Access = captureAccess(client, game, born)
	if client == 0 {
		return out
	}
	var rect rectangle
	result, _, _ := dwm.NewProc("DwmGetWindowAttribute").Call(client, 9, uintptr(unsafe.Pointer(&rect)), unsafe.Sizeof(rect))
	if int32(result) < 0 {
		user.NewProc("GetWindowRect").Call(client, uintptr(unsafe.Pointer(&rect)))
	}
	if rect.R <= rect.L || rect.B <= rect.T {
		return out
	}
	out.Client = settings.Rect{X: int(rect.L), Y: int(rect.T), Width: int(rect.R - rect.L), Height: int(rect.B - rect.T)}
	out.ClientActive = root == client
	return out
}

// Only return focus from our active HUD, or accept an already active game.
func FocusGame(own uintptr) bool {
	foreground, _, _ := user.NewProc("GetForegroundWindow").Call()
	if Matches(foreground, "League of Legends.exe") {
		return true
	}
	if own == 0 || foreground != own {
		return false
	}
	game := find(true)
	if game == 0 {
		return false
	}
	// Recheck after enumeration, since Alt+Tab may have occurred during it.
	current, _, _ := user.NewProc("GetForegroundWindow").Call()
	if current != own {
		return false
	}
	ok, _, _ := user.NewProc("SetForegroundWindow").Call(game)
	return ok != 0
}
