//go:build !windows

package windowstate

func Capture(bool) Frame     { return Frame{Access: UnknownAccess()} }
func FocusGame(uintptr) bool { return false }
