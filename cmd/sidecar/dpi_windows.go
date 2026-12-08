//go:build windows

package main

import "golang.org/x/sys/windows"

// Match Electron's PerMonitorV2 DPI coordinates so DwmGetWindowAttribute returns
// physical pixels instead of virtualized 96-DPI coordinates.
func enableDPIAwareness() {
	user32 := windows.NewLazySystemDLL("user32.dll")
	proc := user32.NewProc("SetProcessDpiAwarenessContext")
	if proc.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
		_, _, _ = proc.Call(^uintptr(3))
	}
}
