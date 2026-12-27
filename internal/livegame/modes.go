package livegame

func mode(mapID int, gameMode string, queue int) string {
	if queue == 2400 {
		if mapID == 12 && (gameMode == "ARAM" || gameMode == "ARAM_MAYHEM") {
			return "hextech_aram"
		}
		return "other"
	}
	if mapID == 12 && gameMode == "ARAM" && queue == 450 {
		return "aram"
	}
	if mapID == 11 && queue == 480 && gameMode == "SWIFTPLAY" {
		return "rift"
	}
	if mapID == 11 && gameMode == "CLASSIC" {
		switch queue {
		case 400, 420, 430, 440, 480, 490, 830, 840, 850:
			return "rift"
		}
	}
	return "other"
}

// 480 has no draft. Final roster, contribution and personal observations
// can be shared, but match history, clocks and timer rules cannot.
func liveAnalysisQueue(queue int) bool {
	return queue == 420 || queue == 440 || queue == 480
}
