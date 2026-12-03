// Package windowstate exposes verified client bounds and guarded focus changes.
package windowstate

import "leaguepingo/internal/settings"

type Frame struct {
	Supported    bool          `json:"supported"`
	ClientActive bool          `json:"clientActive"`
	GameActive   bool          `json:"gameActive"`
	Client       settings.Rect `json:"client"`
	Access       Access        `json:"access"`
}
