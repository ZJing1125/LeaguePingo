//go:build !windows

package windowstate

func (b *GameBinding) Capture(GameScope, uint32, uint64) (Frame, bool) {
	return Frame{Access: UnknownAccess()}, false
}
