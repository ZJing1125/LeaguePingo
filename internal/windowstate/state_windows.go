package windowstate

import (
	"path/filepath"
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

func (b *GameBinding) Capture(scope GameScope, clientPID uint32, clientCreated uint64) (Frame, bool) {
	root := foregroundRoot()
	game, changed := b.Refresh(scope, clientPID, clientCreated)
	_, revision := b.Context()
	out := Frame{Supported: true, GameRevision: revision, GameAvailable: game.window != 0, GameActive: game.window != 0 && root == game.window}
	if out.GameActive {
		out.Access = captureAccess(0, game.processKey, 0)
		bounds := gameClientBounds(game.window)
		if b.current(scope, game, revision) && foregroundRoot() == game.window {
			out.GameClient = bounds
		} else {
			out.GameActive = false
		}
		return out, changed
	}
	client, born := b.resolveClient(clientPID, clientCreated)
	out.Access = captureAccess(client, game.processKey, born)
	if client == 0 {
		return out, changed
	}
	var rect rectangle
	result, _, _ := dwm.NewProc("DwmGetWindowAttribute").Call(client, 9, uintptr(unsafe.Pointer(&rect)), unsafe.Sizeof(rect))
	if int32(result) < 0 {
		user.NewProc("GetWindowRect").Call(client, uintptr(unsafe.Pointer(&rect)))
	}
	if rect.R <= rect.L || rect.B <= rect.T {
		return out, changed
	}
	out.Client = settings.Rect{X: int(rect.L), Y: int(rect.T), Width: int(rect.R - rect.L), Height: int(rect.B - rect.T)}
	out.ClientActive = root == client
	return out, changed
}

func (b *GameBinding) resolveClient(clientPID uint32, clientCreated uint64) (uintptr, uint64) {
	if clientPID == 0 || clientCreated == 0 {
		b.mu.Lock()
		b.clientTarget = gameTarget{}
		b.mu.Unlock()
		return 0, 0
	}
	b.mu.Lock()
	cached := b.clientTarget
	b.mu.Unlock()
	if cached.window != 0 && cached.rootPID == clientPID && cached.rootCreated == clientCreated && validClientWindow(cached) {
		return cached.window, cached.created
	}
	h, born := findOwnedWindow(clientPID, clientCreated, "LeagueClientUx.exe")
	next := gameTarget{}
	if h != 0 {
		key := windowKey(h)
		key.created = born
		next = gameTarget{key, clientPID, clientCreated}
	}
	b.mu.Lock()
	b.clientTarget = next
	b.mu.Unlock()
	return h, born
}

func validClientWindow(t gameTarget) bool {
	if t.window == 0 || t.pid == 0 || t.created == 0 || windowKey(t.window).pid != t.pid {
		return false
	}
	visible, _, _ := user.NewProc("IsWindowVisible").Call(t.window)
	iconic, _, _ := user.NewProc("IsIconic").Call(t.window)
	return visible != 0 && iconic == 0
}

// The Sidecar runs per-monitor DPI aware. Exclude borders and the title bar;
// negative desktop coordinates on secondary displays are valid.
func gameClientBounds(hwnd uintptr) settings.Rect {
	var area rectangle
	var origin struct{ X, Y int32 }
	ok, _, _ := user.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&area)))
	if ok == 0 || area.R <= 0 || area.B <= 0 {
		return settings.Rect{}
	}
	ok, _, _ = user.NewProc("ClientToScreen").Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	if ok == 0 {
		return settings.Rect{}
	}
	return settings.Rect{X: int(origin.X), Y: int(origin.Y), Width: int(area.R), Height: int(area.B)}
}
