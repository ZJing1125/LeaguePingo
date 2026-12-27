package livegame

// Identity is used only during decoding to match inventory and event participants, then
// discarded. It is never retained in Raw or in a HUD snapshot.
type Raw struct {
	selfRole           string
	mapSides           map[int]string // Local-team perspective for ranked map events only.
	pushes, objectives []conversionEvent
	kills              []killRecord
	roster             *roster
	inventory          *inventory
	Active             rawActive `json:"activePlayer"`
	Events             rawEvents `json:"events"`
	Game               rawGame   `json:"gameData"`
}

type rawActive struct {
	Gold *float64 `json:"currentGold"`
}
type rawEvents struct {
	Events []Event `json:"Events"`
}
type rawGame struct {
	Time      *float64 `json:"gameTime"`
	Mode      string   `json:"gameMode"`
	MapNumber int      `json:"mapNumber"`
}

type Event struct {
	ID   int     `json:"EventID"`
	Name string  `json:"EventName"`
	Time float64 `json:"EventTime"`
}
