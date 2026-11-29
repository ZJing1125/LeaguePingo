//go:build !windows

package updatecheck

import "errors"

func canSelfUpdate() bool { return false }

func canWriteExecutableDir() (string, bool) { return "", false }

func applyVerifiedFile(string, string, bool, func()) error {
	return errors.New("self-update is only supported on Windows")
}
