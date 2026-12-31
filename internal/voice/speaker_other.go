//go:build !windows

package voice

import (
	"context"

	"leaguepingo/internal/apperrors"
)

func systemSpeak(context.Context, string, int) error {
	return apperrors.New(apperrors.VoiceUnavailable)
}
