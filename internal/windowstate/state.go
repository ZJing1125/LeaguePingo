// Package windowstate exposes verified client bounds and guarded focus changes.
package windowstate

import "leaguepingo/internal/settings"

type Frame struct {
	GameRevision  uint64        `json:"gameRevision"`
	GameID        int64         `json:"gameId"`
	GameAvailable bool          `json:"gameAvailable"`
	ConnectionID  uint64        `json:"connectionId"`
	Supported     bool          `json:"supported"`
	ClientActive  bool          `json:"clientActive"`
	GameActive    bool          `json:"gameActive"`
	Client        settings.Rect `json:"client"`
	GameClient    settings.Rect `json:"gameClient"`
	Access        Access        `json:"access"`
}
