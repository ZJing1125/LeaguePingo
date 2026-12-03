//go:build windows

package windowstate

import (
	"os"
	"testing"
)

func TestNativeOwnTokenAndInvalidProcessAreDistinct(t *testing.T) {
	if status := queryElevation(uint32(os.Getpid())); status != ElevationStandard && status != ElevationElevated {
		t.Fatal("could not query own token")
	}
	if queryElevation(0) != ElevationUnknown || queryElevation(^uint32(0)) != ElevationUnknown {
		t.Fatal("invalid process became a non-elevated claim")
	}
}
