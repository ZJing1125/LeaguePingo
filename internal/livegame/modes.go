package livegame

func mode(mapID int, gameMode string, queue int) string {
	if queue == 2400 {
		if mapID == 12 && gameMode == "ARAM" {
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
