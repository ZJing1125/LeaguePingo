// Package analysis shares the game's bundled rune tree with the Go client.
package analysis

import _ "embed"

//go:embed runes.json
var RunesJSON string
