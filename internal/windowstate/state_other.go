//go:build !windows

package windowstate

func Capture(bool, uint32, uint64) Frame { return Frame{Access: UnknownAccess()} }
func FocusGame(uintptr) bool             { return false }
