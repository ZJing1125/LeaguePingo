//go:build !windows

package voice

import (
	"context"
	"time"

	"leaguepingo/internal/apperrors"
)

func systemSpeak(context.Context, string, int) error {
	return apperrors.New(apperrors.VoiceUnavailable)
}

func playClip(context.Context, []byte, time.Duration) (bool, error) {
	return false, apperrors.New(apperrors.VoiceUnavailable)
}
