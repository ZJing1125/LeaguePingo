package livegame

// Player identity is used transiently to match the active player. It never
// leaves this package, enters the HUD snapshot, or gets written to disk.
type Raw struct {
	Active struct {
		RiotID string   `json:"riotId"`
		Gold   *float64 `json:"currentGold"`
	} `json:"activePlayer"`
	Players []struct {
		RiotID   string `json:"riotId"`
		Champion string `json:"championName"`
		Team     string `json:"team"`
		Items    []struct {
			ID    int `json:"itemID"`
			Count int `json:"count"`
		} `json:"items"`
	} `json:"allPlayers"`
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
