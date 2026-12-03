//go:build !windows

package windowstate

func nativeGameOps() gameOps {
	return gameOps{
		foreground: func() uintptr { return 0 }, hint: func() processKey { return processKey{} },
		resolve: func(uint32, uint64) gameTarget { return gameTarget{} },
		valid:   func(gameTarget) bool { return false }, own: func(uintptr) bool { return false }, focus: func(uintptr) bool { return false },
	}
}
