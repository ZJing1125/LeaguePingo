//go:build !windows

package windowstate

func Capture() Frame         { return Frame{} }
func FocusGame(uintptr) bool { return false }
