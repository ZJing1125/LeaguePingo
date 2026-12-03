//go:build !windows

package processstats

import "errors"

func ReadIdentity(uint32) (Identity, error) { return Identity{}, errors.ErrUnsupported }
