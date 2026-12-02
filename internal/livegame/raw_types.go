package livegame

// Decode only the current clock/gold/event inputs. Player identity and unused
// statistics in the raw response are ignored and never enter a HUD snapshot.
type Raw struct {
	Active struct {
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
