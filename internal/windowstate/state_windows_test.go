//go:build windows

package windowstate

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
	"leaguepingo/internal/settings"
)

func TestGameClientBoundsUsesScreenOriginAndExcludesBorders(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, err := windows.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	// A hidden local test window never needs the game or foreground focus.
	const popup, border = 0x80000000, 0x00800000
	hwnd, _, err := user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0,
		popup|border, 80, 60, 640, 360, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer user.NewProc("DestroyWindow").Call(hwnd)
	got := gameClientBounds(hwnd)
	if got.X <= 80 || got.Y <= 60 || got.Width <= 0 || got.Height <= 0 ||
		got.X+got.Width >= 720 || got.Y+got.Height >= 420 {
		t.Fatalf("expected inset game content, got %+v", got)
	}
	if got := gameClientBounds(0); got != (settings.Rect{}) {
		t.Fatalf("invalid window retained geometry: %+v", got)
	}
}
