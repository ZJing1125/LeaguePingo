package livegame

// Identity is used only inside UnmarshalJSON to join the active inventory, then
// discarded. It is never retained in Raw or in a HUD snapshot.
type Raw struct {
	inventory *inventory
	Active    struct {
		Gold *float64 `json:"currentGold"`
	} `json:"activePlayer"`
	Events struct {
		Events []Event `json:"Events"`
	} `json:"events"`
	Game struct {
		Time      *float64 `json:"gameTime"`
		Mode      string   `json:"gameMode"`
		MapNumber int      `json:"mapNumber"`
	} `json:"gameData"`
}

type Event struct {
	ID   int     `json:"EventID"`
	Name string  `json:"EventName"`
	Time float64 `json:"EventTime"`
}
