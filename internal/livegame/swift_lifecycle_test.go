package livegame

import (
	"strings"
	"testing"
	"time"
)

func TestLiveQueueContracts(t *testing.T) {
	for _, tc := range []struct {
		queue, mapID int
		tag, want    string
	}{
		{480, 11, "SWIFTPLAY", "rift"}, {480, 11, "CLASSIC", "rift"},
		{490, 11, "SWIFTPLAY", "other"}, {490, 11, "CLASSIC", "rift"},
		{480, 12, "CLASSIC", "other"}, {420, 11, "SWIFTPLAY", "other"},
		{2400, 12, "ARAM_MAYHEM", "hextech_aram"}, {2400, 12, "ARAM", "hextech_aram"},
		{2400, 11, "ARAM_MAYHEM", "other"}, {450, 12, "ARAM_MAYHEM", "other"},
	} {
		if got := mode(tc.mapID, tc.tag, tc.queue); got != tc.want {
			t.Fatalf("%+v returned %s", tc, got)
		}
	}
}

func TestSwiftOpeningNoDraftUsesOwnHistory(t *testing.T) {
	for _, queue := range []int{420, 480} {
		r, _, game := bindingFixture(t)
		r.history = timeline{}
		game.QueueID, game.GameMode = 480, "SWIFTPLAY"
		r.queue, r.connection, r.game = game.QueueID, game.ConnectionID, game.GameID
		r.emit = func(string, any) {}
		scores := openingRows(92, 92, 65, 58, 50)
		for i := range game.Participants {
			game.Participants[i].Scout = scores[i%5].Scout
			game.Participants[i].Scout.Queues[0].QueueID = queue
		}
		r.observeOpeningLocked(game)
		raw := readTen(t, tenRows(true))
		raw.Game.Mode = "SWIFTPLAY"
		for second := 118; second <= 119; second++ {
			*raw.Game.Time = float64(second)
			r.recordLocked(raw, normalize(raw, game.QueueID, nil), time.Now())
		}
		s := r.Snapshot()
		if (s.Focus != nil && strings.HasPrefix(s.Focus.Allies, "seed5:")) != (queue == 480) {
			t.Fatal("swift opening history crossed queues or did not appear", queue, s.Focus)
		}
		if r.quick.Situation != "" || s.RulesStatus != "unverified" {
			t.Fatal("ranked weights or timers leaked")
		}
	}
}
